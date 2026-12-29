package xnorm

import (
	"bufio"
	"compress/gzip"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// goUnicode is the Unicode version of the unicode package in Go 1.26, the version in go.mod: the tables come from it.
const goUnicode = "15.0.0"

// TestTablesVersion: the tables come from the Unicode version of the Go in go.mod. A newer Go has a newer Unicode;
// the tables then keep their version (normalization does not depend on the Go version), and the test logs it.
func TestTablesVersion(t *testing.T) {
	if tablesVersion != goUnicode {
		t.Fatalf("tables are of Unicode %s, want %s: run gentables.go", tablesVersion, goUnicode)
	}
	if tablesVersion != unicode.Version {
		t.Logf("tables are of Unicode %s, this Go has %s", tablesVersion, unicode.Version)
	}
}

// TestConformance: the normalization conformance test file from the Unicode Character Database (NormalizationTest.txt).
func TestConformance(t *testing.T) {
	f, err := os.Open("testdata/NormalizationTest-" + tablesVersion + ".txt.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	listed := map[rune]bool{}
	part1 := false
	lines, failures := 0, 0
	check := func(line int, what, got, want string) {
		if got != want {
			failures++
			if failures <= 20 {
				t.Errorf("line %d: %s = %+q, want %+q", line, what, got, want)
			}
		}
	}
	sc := bufio.NewScanner(z)
	for n := 1; sc.Scan(); n++ {
		line, _, _ := strings.Cut(sc.Text(), "#")
		if strings.HasPrefix(line, "@Part") {
			part1 = strings.HasPrefix(line, "@Part1")
			continue
		}
		cols := strings.Split(line, ";")
		if len(cols) < 5 {
			continue
		}
		var c [5]string
		for i := range c {
			var b strings.Builder
			for _, h := range strings.Fields(cols[i]) {
				v, err := strconv.ParseUint(h, 16, 32)
				if err != nil {
					t.Fatalf("line %d: %v", n, err)
				}
				b.WriteRune(rune(v))
			}
			c[i] = b.String()
		}
		if part1 {
			listed[[]rune(c[0])[0]] = true
		}
		lines++
		for i := 0; i < 5; i++ {
			name := "c" + strconv.Itoa(i+1)
			if i < 3 {
				check(n, "NFC("+name+")", String(c[i], NFC), c[1])
				check(n, "NFD("+name+")", String(c[i], NFD), c[2])
			} else {
				check(n, "NFC("+name+")", String(c[i], NFC), c[3])
				check(n, "NFD("+name+")", String(c[i], NFD), c[4])
			}
			check(n, "NFKC("+name+")", String(c[i], NFKC), c[3])
			check(n, "NFKD("+name+")", String(c[i], NFKD), c[4])
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if lines < 18000 {
		t.Fatalf("only %d test lines were read", lines)
	}
	// a character not listed in part 1 does not change in any form
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if listed[r] || r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		s := string(r)
		for f := NFC; f <= NFKD; f++ {
			if got := String(s, f); got != s {
				failures++
				if failures <= 20 {
					t.Errorf("U+%04X changes in form %d to %+q", r, f, got)
				}
			}
		}
	}
	if failures > 0 {
		t.Fatalf("%d failures in %d lines", failures, lines)
	}
}

func TestString(t *testing.T) {
	for _, tc := range []struct {
		in   string
		form Form
		want string
	}{
		{"", NFC, ""},
		{"abc", NFKD, "abc"},
		{"z\u0307\u0323", NFC, "\u1e93\u0307"},
		{"z\u0307\u0323", NFD, "z\u0323\u0307"},
		{"\u017c", NFD, "z\u0307"},
		{"\ufb01", NFKC, "fi"},
		{"\uac01", NFD, "\u1100\u1161\u11a8"},
		{"\u1100\u1161\u11a8", NFC, "\uac01"},
		{"\u0301a", NFC, "\u0301a"},
	} {
		if got := String(tc.in, tc.form); got != tc.want {
			t.Errorf("String(%+q, %d) = %+q, want %+q", tc.in, tc.form, got, tc.want)
		}
	}
}

func FuzzString(f *testing.F) {
	for _, s := range []string{"", "abc", "z\u0307\u0323", "\ufb01\u0301", "\uac01\u11a8", "\xff\u0300"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for form := NFC; form <= NFKD; form++ {
			once := String(s, form)
			if twice := String(once, form); twice != once {
				t.Fatalf("form %d is not idempotent: %+q, then %+q", form, once, twice)
			}
		}
		if d, c := String(String(s, NFC), NFD), String(s, NFD); d != c {
			t.Fatalf("NFD(NFC(s)) = %+q, NFD(s) = %+q", d, c)
		}
	})
}
