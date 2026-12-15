package xregex

import (
	"fmt"
	"testing"
	"unicode"
)

// TestBlocksVersion: tablica bloków jest z wersji Unicode, którą ma Go z go.mod (1.26: 15.0.0). Nowsze Go ma
// nowszy Unicode: kategorie (\p{L}) bierze wtedy z siebie, a bloki (\p{IsX}) zostają przy wersji tablicy.
func TestBlocksVersion(t *testing.T) {
	const goUnicode = "15.0.0"
	if blocksVersion != goUnicode {
		t.Fatalf("the block table is of Unicode %s, want %s: run gentables.go", blocksVersion, goUnicode)
	}
	if blocksVersion != unicode.Version {
		t.Logf("the block table is of Unicode %s, this Go has %s", blocksVersion, unicode.Version)
	}
}

func TestMatch(t *testing.T) {
	for _, tc := range []struct {
		pattern, flags, input string
		want                  bool
	}{
		{"bra", "", "abracadabra", true},
		{"^a.*a$", "", "abracadabra", true},
		{"^bra", "", "abracadabra", false},
		{"Kaum.*krähen", "", "Kaum\nkrähen", false},
		{"Kaum.*krähen", "s", "Kaum\nkrähen", true},
		{"^b$", "m", "a\nb\nc", true},
		{"^b$", "", "a\nb\nc", false},
		{"kiki", "i", "KIKI", true},
		{"[A-Z]", "i", "K", true},
		{"[A-Z-[IO]]", "i", "i", false},
		{"[A-Z-[IO]]", "i", "b", true},
		{"[^Q]", "i", "q", false},
		{`\p{Lu}`, "i", "a", false},
		{"hello world", "x", "helloworld", true},
		{"hello[ ]world", "x", "helloworld", false},
		{`hello\ sworld`, "x", "hello world", true},
		{".*", "q", "abcd", false},
		{"B. OBAMA", "iq", "Mr. B. Obama", true},
		{`^\i\c*$`, "", "a:b-1", true},
		{`^\i\c*$`, "", "1a", false},
		{`^\d+$`, "", "٣٤", true},
		{`^\w+$`, "", "a1é", true},
		{`^\w+$`, "", "a_1", false},
		{`^\w+$`, "", "a b", false},
		{`^[\s-[\n]]+$`, "", " \t", true},
		{`^\p{IsBasicLatin}+$`, "", "abc", true},
		{`^\p{IsGreek}+$`, "", "αβγ", true},
		{`^\P{IsGreekandCoptic}+$`, "", "αβγ", false},
		{`^[a-c-]+$`, "", "a-c", true},
		{`^[-a]+$`, "", "-a", true},
		{`^[a-a-x-x]+$`, "", "a-x", true},
		{`^[0-9-.]+$`, "", "1-2.3", true},
		{`^a{2,3}?$`, "", "aaa", true},
		{`^(?:ab)+$`, "", "abab", true},
		{`^a{1200}$`, "", repeat("a", 1200), true},
		{`^\$\^\{\}$`, "", "$^{}", true},
		{"", "", "abc", true},
		{"a|", "", "", true},
	} {
		f, ok := ParseFlags(tc.flags)
		if !ok {
			t.Fatalf("flags %q", tc.flags)
		}
		re, err := Compile(tc.pattern, f)
		if err != nil {
			t.Errorf("%q %q: %v", tc.pattern, tc.flags, err)
			continue
		}
		if got := re.MatchString(tc.input); got != tc.want {
			t.Errorf("%q %q on %q: got %v", tc.pattern, tc.flags, tc.input, got)
		}
	}
}

func repeat(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}

func TestErrors(t *testing.T) {
	for _, tc := range []struct{ pattern, code string }{
		{"(", CodeSyntax}, {")", CodeSyntax}, {"a**", CodeSyntax}, {"[", CodeSyntax}, {"[]", CodeSyntax}, {"[z-a]", CodeSyntax},
		{`\q`, CodeSyntax}, {`\p{IsNoSuchBlock}`, CodeSyntax}, {`\p{Xx}`, CodeSyntax}, {"a{2,1}", CodeSyntax}, {"a{", CodeSyntax},
		{"a{1", CodeSyntax}, {"{1}", CodeSyntax}, {"a}", CodeSyntax}, {"]", CodeSyntax}, {"(?=a)", CodeSyntax}, {`[\1]`, CodeSyntax},
		{`\1`, CodeSyntax}, {`(a\1)`, CodeSyntax}, {`(a)\2`, CodeSyntax}, {"[a[b]", CodeSyntax},
		{`(a)\1`, CodeBackReference}, {`(a)(b)(c)(d)(e)(f)(g)(h)(i)(j)\10`, CodeBackReference},
		{"(a{1000}){1000}", CodeTooLarge}, {"((a{1000}){1000}){1000}", CodeTooLarge}, {"(?:(?:a{1000}){1000}){1000}", CodeTooLarge},
		{"a{99999999999999999999}", CodeTooLarge},
	} {
		_, err := Compile(tc.pattern, Flags{})
		if err == nil || err.Code != tc.code {
			t.Errorf("%q: got %v, want %s", tc.pattern, err, tc.code)
		}
	}
	if _, ok := ParseFlags("smixqz"); ok {
		t.Error("flag z accepted")
	}
}

func TestFindAll(t *testing.T) {
	re, err := Compile("(ab)|(a)", Flags{})
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(re.FindAll("abcda")); got != "[[0 2 0 2 -1 -1] [4 5 -1 -1 4 5]]" || re.Groups() != 2 || re.Parent(2) != 0 || re.MatchesEmpty() {
		t.Errorf("got %s, %d groups", got, re.Groups())
	}
	re, _ = Compile("a*?", Flags{})
	if !re.MatchesEmpty() {
		t.Error("a*? does not match the empty string")
	}
}

// FuzzTranslate: tłumaczenie dowolnego tekstu kończy się wyrażeniem, które RE2 przyjmuje, albo błędem z kodem.
func FuzzTranslate(f *testing.F) {
	for _, s := range []string{"a", "(a|b)*c{2,3}?", `[\p{L}-[a-z]]+`, `^\i\c*$`, "(a)\\1", "a{1000}{1000}", `\p{IsGreek}`, "[^\\s\\d-]", "(?:x)"} {
		f.Add(s, "")
		f.Add(s, "smix")
	}
	f.Fuzz(func(t *testing.T, pattern, flags string) {
		fl, ok := ParseFlags(flags)
		if !ok {
			return
		}
		re, err := Compile(pattern, fl)
		if err != nil {
			if err.Code == "" || err.Message == "" {
				t.Fatalf("error without a code: %+v", err)
			}
			return
		}
		re.MatchString("abc\n K")
	})
}
