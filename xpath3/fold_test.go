package xpath3

import (
	"context"
	"testing"
)

// Constant folding (XP-016): the result and the error code must be the same as without folding.

var foldExprs = []string{
	`1 + 2`,
	`2 * 3 - 4 div 5`,
	`-1`,
	`- -1.5`,
	`7 idiv 2, 7 mod 2`,
	`1e0 div 0`,
	`1 div 0`,
	`1 idiv 0`,
	`1 + "a"`,
	`"a" || "b" || 1`,
	`"abc" eq "abd"`,
	`"abc" = "abc"`,
	`1 lt 2 and 3 gt 2`,
	`1 eq 2 or true()`,
	`not(false())`,
	`true()`,
	`boolean("")`,
	`string-length("abcd")`,
	`upper-case("aß")`,
	`substring("abcdef", 2, 3)`,
	`concat("a", 1, true())`,
	`contains("abc", "b")`,
	`normalize-space("  a  b ")`,
	`abs(-3), floor(2.5), ceiling(2.5), round(2.5), round-half-to-even(2.5)`,
	`number("12")`,
	`number("x")`,
	`xs:integer("12") + 1`,
	`xs:integer("x")`,
	`"12" cast as xs:integer`,
	`"x" castable as xs:integer`,
	`xs:double("1e3") * 2`,
	`xs:decimal("1.10") + 0.2`,
	`if (1 lt 2) then "yes" else "no"`,
	`if (()) then 1 else 2`,
	`if ((1, 2)) then 1 else 2`,
	`if (false()) then 1 div 0 else 3`,
	`if (true()) then 3 else 1 div 0`,
	`xs:date("2020-01-01") lt xs:date("2020-01-02")`,
	`current-dateTime() eq current-dateTime()`,
	`(1, 2)[1 + 1]`,
	`(1, 2, 3)[-1 + 3]`,
	`(1, 2, 3)[1.5 + 1]`,
	`string-join(("a", "b"), "-")`,
	`1 to 3`,
	`-(1 to 2)`,
	`"abc" lt 1`,
	`xs:untypedAtomic("1") + 1`,
	`9223372036854775807 + 1`,
	`0.1 + 0.2 eq 0.3`,
}

// REQ: XP-016
func TestConstantFolding(t *testing.T) {
	for _, src := range foldExprs {
		got, gerr := evalFold(t, src, true, EvalOptions{})
		want, werr := evalFold(t, src, false, EvalOptions{})
		if got != want || code(gerr) != code(werr) {
			t.Errorf("%s: folded %q %s, unfolded %q %s", src, got, code(gerr), want, code(werr))
		}
	}
}

// REQ: XP-016 SAFE-003
func TestConstantFoldingLimits(t *testing.T) {
	// a folded string is subject to the length limit just like one computed during evaluation
	for _, src := range []string{
		`"abcdef" || "ghijkl"`,
		`concat("abcdef", "ghijkl")`,
		`upper-case("abcdefghijkl")`,
		`upper-case("abcdef" || "ghijkl")`,
		`string-length("abcdef" || "ghijkl")`,
		`substring("abcdef" || "ghijkl", 1, 2)`,
		`"abcdefghijkl" || ""`,
		`if (true()) then "abcdef" || "ghijkl" else 1`,
	} {
		for _, limit := range []int{5, 10, 11, 12, 13} {
			_, gerr := evalFold(t, src, true, EvalOptions{MaxStringLength: limit})
			_, werr := evalFold(t, src, false, EvalOptions{MaxStringLength: limit})
			if code(gerr) != code(werr) {
				t.Errorf("%s with MaxStringLength %d: folded %s, unfolded %s", src, limit, code(gerr), code(werr))
			}
		}
	}
}

// REQ: XP-016
func TestConstantFoldingRewrite(t *testing.T) {
	for _, tc := range []struct {
		src  string
		fold bool
	}{
		{`1 + 2`, true},
		{`-1`, true},
		{`"a" || "b"`, true},
		{`not(false())`, true},
		{`true()`, true},
		{`xs:integer("12") + 1`, true},
		{`if (1 lt 2) then "yes" else "no"`, true},
		{`1 div 0`, false},
		{`xs:date("2020-01-01") lt xs:date("2020-01-02")`, false},
		{`current-dateTime()`, false},
		{`string()`, false},
		{`1 to 3`, false},
		{`@a + 1`, false},
	} {
		e, err := compile(tc.src, CompileOptions{}, true)
		if err != nil {
			t.Fatalf("%s: %v", tc.src, err)
		}
		got := false
		switch e.root.(type) {
		case *constExpr, *literalExpr:
			got = true
		}
		if got != tc.fold {
			t.Errorf("%s: folded %v, want %v", tc.src, got, tc.fold)
		}
	}
	// the constant part of an expression with a context
	e, err := compile(`@a lt 2 * 3`, CompileOptions{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := e.root.(*valueCmp); !ok {
		t.Errorf("@a lt 2 * 3: root %T", e.root)
	} else if _, ok := c.r.(*constExpr); !ok {
		t.Errorf("@a lt 2 * 3: right operand %T, want a constant", c.r)
	}
	// in the XSD 1.1 type alternative mode the subset check sees the expression as it was written
	for _, src := range []string{`@a = 1 + 2`, `@a = -1`, `@a = xs:integer("1")`} {
		_, ferr := compile(src, CompileOptions{Language: LanguageXSDTypeAlternative}, true)
		_, uerr := compile(src, CompileOptions{Language: LanguageXSDTypeAlternative}, false)
		if code(ferr) != code(uerr) {
			t.Errorf("%s in the type alternative subset: folded %s, unfolded %s", src, code(ferr), code(uerr))
		}
	}
	// in XPath 2.0 a cast to xs:QName requires a literal, not a constant expression
	for _, src := range []string{`xs:QName(concat("a", "b"))`, `xs:QName("a")`} {
		_, ferr := compile(src, CompileOptions{Language: LanguageXPath20}, true)
		_, uerr := compile(src, CompileOptions{Language: LanguageXPath20}, false)
		if code(ferr) != code(uerr) {
			t.Errorf("%s in XPath 2.0: folded %s, unfolded %s", src, code(ferr), code(uerr))
		}
	}
}

func evalFold(t *testing.T, src string, fold bool, opts EvalOptions) (string, error) {
	t.Helper()
	e, err := compile(src, CompileOptions{}, fold)
	if err != nil {
		return "", err
	}
	v, err := e.Evaluate(context.Background(), nil, opts)
	if err != nil {
		return "", err
	}
	return show(v), nil
}
