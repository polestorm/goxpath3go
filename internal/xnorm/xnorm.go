// Package xnorm normalizuje napisy Unicode (UAX #15): postaci NFC, NFD, NFKC i NFKD. Tablice powstają z danych
// Unicode w wersji, którą ma pakiet unicode z Go (gentables.go); algorytm jest napisany z UAX #15.
package xnorm

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// Form to postać normalizacji.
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

// class daje klasę łączenia znaku (Canonical_Combining_Class).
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

// Sylaby hangul składa się i rozkłada rachunkiem (rozdz. 3.12 standardu Unicode).
const (
	hangulS, hangulL, hangulV, hangulT = 0xAC00, 0x1100, 0x1161, 0x11A7
	hangulLCount, hangulVCount         = 19, 21
	hangulTCount                       = 28
	hangulNCount                       = hangulVCount * hangulTCount
	hangulSCount                       = hangulLCount * hangulNCount
)

// decompose dopisuje do out pełny rozkład znaku.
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

// composePair daje znak złożony z pary albo 0.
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

// String zwraca napis w postaci f. Bajty, które nie są poprawnym UTF-8, stają się znakiem U+FFFD.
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
	// rozkład
	runes := make([]rune, 0, len(s))
	for _, r := range s {
		runes = decompose(runes, r, f.compat())
	}
	// porządek kanoniczny: znaki o klasie innej niż 0 układamy stabilnie według klasy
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
		// przebiegi są krótkie: sortowanie przez wstawianie, stabilne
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
		// składanie kanoniczne (UAX #15, 1.3): znak łączy się z ostatnim znakiem o klasie 0, gdy między nimi
		// nie stoi znak o klasie 0 ani o klasie nie mniejszej niż jego własna
		out := runes[:0]
		starter := -1 // pozycja ostatniego znaku o klasie 0 w out
		last := 0     // klasa ostatniego dopisanego znaku; 0 znaczy, że jest nim znak początkowy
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
