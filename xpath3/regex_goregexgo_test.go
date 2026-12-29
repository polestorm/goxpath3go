//go:build !stdregexp

package xpath3

import (
	"context"
	"testing"
)

// The goregexgo variant: back-references work, large counters compile (ADR 0006).
var engineRegexRows = []row{
	{`matches("aa", "(a)\1"), matches("ab", "(a)\1"), matches("aA", "(a)\1", "i"), matches("abcabc", "^(abc)\1$")`, `true false true true`},
	{`replace("abab-cdcd", "(..)\1", "[$1]"), tokenize("aXXbYYc", "(.)\1")`, `"[ab]-[cd]" "a" "b" "c"`},
	{`matches("a", "(a{1000}){1000}"), matches("a", "((((a{10}){10}){10}){10}){10}")`, `false false`},
	{`matches("a", "(a)\2")`, `error FORX0002`},
}

// engineLimitCase: a counter above the engine's limit; QT3 (cbcl-matches-004) expects FORX0002 here.
const engineLimitCase = `matches("a", "a{99999999999}")`

// engineLimitCode: the error code for engineLimitCase.
const engineLimitCode = "FORX0002"

// REQ: SAFE-010
func TestRegexStepLimit(t *testing.T) {
	// the work of matching is deducted from the step limit of the evaluation
	// the string contains a character required by the expression (b), otherwise the engine answers at once
	const heavy = `matches(string-join((1 to 20000) ! "a") || "cb", "(a?){500}a{500}b")`
	if got := evalCode(heavy, EvalOptions{MaxSteps: 100_000}); got != CodeLimitSteps {
		t.Errorf("%s: got %q, want %s", heavy, got, CodeLimitSteps)
	}
	const cheap = `matches("abcabc", "^(abc)\1$")`
	if got := evalCode(cheap, EvalOptions{MaxSteps: 1000}); got != "" {
		t.Errorf("%s: got %q, want no error", cheap, got)
	}
}

// REQ: SAFE-010
func TestRegexStateLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("takes about 3 s")
	}
	// the engine's limit of states at one position of the string: an error, not an answer (the string has a match)
	const src = `count(tokenize(string-join((1 to 10000) ! "a") || "c", "(a{1,300}){1,300}c"))`
	if got := evalCode(src, EvalOptions{}); got != CodeLimitRegex {
		t.Errorf("%s: got %q, want %s", src, got, CodeLimitRegex)
	}
}

// REQ: SAFE-010
func TestRegexFindAllLinear(t *testing.T) {
	// a.*b|a: in regexp from Go FindAll is quadratic here (78 s for 100,000 characters, ADR 0010); goregexgo since v0.3.0
	// finds all matches in linear time, so the result fits in the default step limit.
	for src, want := range map[string]string{
		`count(tokenize(string-join((1 to 100000) ! "a"), "a.*b|a"))`:                "100001",
		`string-length(replace(string-join((1 to 100000) ! "a"), "a.*b|a", "x"))`:    "100000",
		`count(analyze-string(string-join((1 to 100000) ! "a"), "a.*b|a")/fn:match)`: "100000",
	} {
		if got := evalCode(src, EvalOptions{}); got != "" {
			t.Errorf("%s: error %s", src, got)
			continue
		}
		e, err := Compile(src, CompileOptions{})
		if err != nil {
			t.Fatal(err)
		}
		v, err := e.Evaluate(context.Background(), nil, EvalOptions{})
		if err != nil || seqString(v) != want {
			t.Errorf("%s: %s %v, want %s", src, seqString(v), err, want)
		}
	}
}
