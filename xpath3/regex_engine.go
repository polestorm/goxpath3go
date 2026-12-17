package xpath3

import "strconv"

// Silnik wyrażeń regularnych jest wybierany przy kompilacji (ADR 0004, ADR 0006):
//
//   - domyślnie (od ADR 0010) własny silnik github.com/polestorm/goregexgo (regex_goregexgo.go): z odwołaniami
//     wstecznymi, a jego praca idzie na konto limitu kroków obliczenia;
//   - ze znacznikiem budowania stdregexp regexp z Go za warstwą internal/xregex (regex_re2.go): bez odwołań
//     wstecznych i bez limitu pracy dopasowania (FindAll bywa kwadratowe względem napisu, ADR 0010).
//
// Każdy wariant daje compileRegex i stałą regexEngine; binarka linkuje tylko wybrany.

// compiledRegex to skompilowane wyrażenie. Dopasowanie dostaje obliczenie, żeby odliczyć swoją pracę od jego
// limitu kroków; może się nie udać (limit kroków obliczenia albo limit silnika), i błąd jest wtedy błędem tego
// pakietu, nigdy odpowiedzią „nie pasuje”.
type compiledRegex interface {
	// MatchString mówi, czy jakiś fragment s pasuje do wyrażenia.
	MatchString(c *evalCtx, s string) (bool, error)
	// FindAll zwraca kolejne nienakładające się dopasowania w s: pary indeksów bajtów całego dopasowania
	// i grup (−1, gdy grupa nie brała udziału).
	FindAll(c *evalCtx, s string) ([][]int, error)
	// MatchesEmpty mówi, czy wyrażenie pasuje do napisu pustego (FORX0003).
	MatchesEmpty() (bool, error)
	// Groups zwraca liczbę grup przechwytujących.
	Groups() int
	// Parent zwraca numer grupy, w której bezpośrednio leży grupa n (od 1); 0, gdy w żadnej.
	Parent(n int) int
}

func badRegexFlags(flags string) error {
	return xerr("FORX0001", "the flags "+strconv.Quote(flags)+" of a regular expression are not valid")
}

func badRegex(message string) error {
	return xerr("FORX0002", "invalid regular expression: "+message)
}
