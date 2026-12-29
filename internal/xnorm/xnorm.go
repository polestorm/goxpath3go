// Package xnorm normalizes Unicode strings (UAX #15): forms NFC, NFD, NFKC and NFKD. The tables are built from the
// Unicode data in the version of Go's unicode package (gentables.go); the algorithm is written from UAX #15.
package xnorm

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// Form is a normalization form.
type Form uint8

const (
	NFC Form = iota
	NFD
	NFKC
	NFKD
)

func (f Form) compat() bool  { return f == NFKC || f == NFKD }
func (f Form) compose() bool { return f == NFC || f == NFKC }

type cccRange struct {
	lo, hi rune
	class  uint8
}

// class returns the combining class of a character (Canonical_Combining_Class).
func class(r rune) uint8 {
	if r < 0x300 {
		return 0
	}
	i := sort.Search(len(cccRanges), func(i int) bool { return cccRanges[i].hi >= r })
	if i < len(cccRanges) && cccRanges[i].lo <= r {
		return cccRanges[i].class
	}
	return 0
}

// Hangul syllables are composed and decomposed arithmetically (section 3.12 of the Unicode Standard).
const (
	hangulS, hangulL, hangulV, hangulT = 0xAC00, 0x1100, 0x1161, 0x11A7
	hangulLCount, hangulVCount         = 19, 21
	hangulTCount                       = 28
	hangulNCount                       = hangulVCount * hangulTCount
	hangulSCount                       = hangulLCount * hangulNCount
)

// decompose appends the full decomposition of a character to out.
func decompose(out []rune, r rune, compat bool) []rune {
	if r < 0xA0 {
		return append(out, r)
	}
	if r >= hangulS && r < hangulS+hangulSCount {
		s := r - hangulS
		out = append(out, hangulL+s/hangulNCount, hangulV+s%hangulNCount/hangulTCount)
		if t := s % hangulTCount; t != 0 {
			out = append(out, hangulT+t)
		}
		return out
	}
	keys, offs, data := canonKeys, canonOffsets, canonData
	if compat {
		keys, offs, data = compatKeys, compatOffsets, compatData
	}
	i := sort.Search(len(keys), func(i int) bool { return keys[i] >= r })
	if i < len(keys) && keys[i] == r {
		for _, x := range data[offs[i]:offs[i+1]] {
			out = append(out, x)
		}
		return out
	}
	return append(out, r)
}

// composePair returns the character composed from a pair, or 0.
func composePair(a, b rune) rune {
	switch {
	case a >= hangulL && a < hangulL+hangulLCount && b >= hangulV && b < hangulV+hangulVCount:
		return hangulS + ((a-hangulL)*hangulVCount+(b-hangulV))*hangulTCount
	case a >= hangulS && a < hangulS+hangulSCount && (a-hangulS)%hangulTCount == 0 && b > hangulT && b < hangulT+hangulTCount:
		return a + (b - hangulT)
	}
	key := uint64(a)<<32 | uint64(b)
	i := sort.Search(len(pairKeys), func(i int) bool { return pairKeys[i] >= key })
	if i < len(pairKeys) && pairKeys[i] == key {
		return pairValues[i]
	}
	return 0
}

// String returns the string in form f. Bytes that are not valid UTF-8 become the character U+FFFD.
func String(s string, f Form) string {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			ascii = false
			break
		}
	}
	if ascii {
		return s
	}
	// decomposition
	runes := make([]rune, 0, len(s))
	for _, r := range s {
		runes = decompose(runes, r, f.compat())
	}
	// canonical ordering: characters with a class other than 0 are sorted stably by class
	classes := make([]uint8, len(runes))
	for i, r := range runes {
		classes[i] = class(r)
	}
	for i := 0; i < len(runes); {
		if classes[i] == 0 {
			i++
			continue
		}
		j := i
		for j < len(runes) && classes[j] != 0 {
			j++
		}
		// runs are short: insertion sort, stable
		for a := i + 1; a < j; a++ {
			r, c := runes[a], classes[a]
			b := a
			for b > i && classes[b-1] > c {
				runes[b], classes[b] = runes[b-1], classes[b-1]
				b--
			}
			runes[b], classes[b] = r, c
		}
		i = j
	}
	if f.compose() && len(runes) > 0 {
		// canonical composition (UAX #15, 1.3): a character combines with the last character of class 0 when no
		// character of class 0 or of a class not lower than its own stands between them
		out := runes[:0]
		starter := -1 // position of the last character of class 0 in out
		last := 0     // class of the last appended character; 0 means it is a starter
		for i, r := range runes {
			c := int(classes[i])
			if starter >= 0 && (last < c || last == 0) {
				if p := composePair(out[starter], r); p != 0 {
					out[starter] = p
					continue
				}
			}
			if c == 0 {
				starter = len(out)
			}
			last = c
			out = append(out, r)
		}
		runes = out
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range runes {
		b.WriteRune(r)
	}
	return b.String()
}
