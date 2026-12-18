package xpath3

import (
	"context"
	"testing"
)

// Wyrażenia, które trzymają naraz dużo wartości, ale mieszczą się w pozostałych limitach domyślnych: przy
// MaxMemory 8 MiB każde ma skończyć się limitem pamięci (ADR 0011).
var memoryHeavy = map[string]string{
	"range":       `count(1 to 500000)`,
	"for":         `count(for $i in 1 to 200000 return $i * 2)`,
	"map op":      `count((1 to 100000) ! (. + 1))`,
	"sequences":   `let $a := 1 to 30000, $b := $a ! (. + 1), $c := $b ! (. + 1) return count(($a, $b, $c))`,
	"string":      `string-length(fold-left(1 to 20, "abcdefgh", function($a, $i) { $a || $a }))`,
	"join":        `let $s := string-join((1 to 1000) ! "x") return string-length(string-join((1 to 10000) ! $s))`,
	"maps":        `map:size(map:merge((1 to 100000) ! map { .: . }))`,
	"entries":     `map:size(map:merge((1 to 100000) ! map:entry(., .)))`,
	"array":       `array:size(array { 1 to 200000 })`,
	"array join":  `array:size(array:join((1 to 100000) ! [.]))`,
	"json":        `map:size(parse-json("{" || string-join((1 to 100000) ! ('"k' || . || '":[1]'), ",") || "}"))`,
	"tokenize":    `count(tokenize(string-join((1 to 200000) ! "a", " ")))`,
	"parse-xml":   `count(parse-xml("<a>" || string-join((1 to 100000) ! "<b/>") || "</a>")//b)`,
	"codepoints":  `count(string-to-codepoints(string-join((1 to 200000) ! "a")))`,
	"json-to-xml": `count(json-to-xml("[" || string-join((1 to 100000) ! "1", ",") || "]")//*)`,
	"analyze":     `count(analyze-string(string-join((1 to 100000) ! "ab"), "a")/*)`,
}

// REQ: SAFE-013
func TestMaxMemory(t *testing.T) {
	small := EvalOptions{MaxMemory: 8 << 20}
	for name, src := range memoryHeavy {
		if got := evalCode(src, small); got != CodeLimitMemory {
			t.Errorf("%s: got %q, want %s", name, got, CodeLimitMemory)
		}
		// bez niskiego limitu to samo wyrażenie się kończy
		if got := evalCode(src, EvalOptions{}); got != "" {
			t.Errorf("%s with the default limits: %s", name, got)
		}
	}
	e, err := Compile(`count(1 to 500000)`, CompileOptions{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.Evaluate(context.Background(), nil, small)
	if !IsLimit(err) {
		t.Errorf("IsLimit(%v) = false", err)
	}
	// dokument budowany w obliczeniu kończy się limitem pamięci, zanim osiągnie limit węzłów
	if got := evalCode(`count(parse-xml("<a>" || string-join((1 to 100000) ! "<b/>") || "</a>")//b)`, EvalOptions{MaxMemory: 4 << 20}); got != CodeLimitMemory {
		t.Errorf("parse-xml at 4 MiB: %q", got)
	}
	// małe wyrażenia nie zbliżają się do limitu
	for _, src := range []string{`count(1 to 1000)`, `string-join((1 to 100) ! string(.), ",")`, `map:size(map:merge((1 to 100) ! map { .: . }))`} {
		if got := evalCode(src, EvalOptions{MaxMemory: 1 << 20}); got != "" {
			t.Errorf("%s at 1 MiB: %s", src, got)
		}
	}
}

// REQ: SAFE-013
func TestMaxMemoryDeterministic(t *testing.T) {
	// limit pamięci liczy oszacowanie, nie stertę: ten sam próg daje ten sam wynik przy każdym przebiegu
	src := `count(for $i in 1 to 200000 return $i * 2)`
	e, err := Compile(src, CompileOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var lo, hi int64 = 1, 64 << 20
	for lo < hi {
		mid := (lo + hi) / 2
		_, err := e.Evaluate(context.Background(), nil, EvalOptions{MaxMemory: mid})
		if code(err) == CodeLimitMemory {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	for range 10 {
		if got := evalCode(src, EvalOptions{MaxMemory: lo}); got != "" {
			t.Fatalf("at %d: %s", lo, got)
		}
		if got := evalCode(src, EvalOptions{MaxMemory: lo - 1}); got != CodeLimitMemory {
			t.Fatalf("at %d: %q", lo-1, got)
		}
	}
}
