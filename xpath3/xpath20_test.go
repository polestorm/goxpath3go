package xpath3

import (
	"context"
	"strings"
	"testing"
)

// XPath 2.0 mode and the subset for XSD 1.1 type alternatives (ADR 0007).

func seqString(s Sequence) string {
	parts := make([]string, len(s))
	for i, it := range s {
		parts[i], _ = itemString(it)
	}
	return strings.Join(parts, " ")
}

func compileCode(src string, lang Language) string {
	_, err := Compile(src, CompileOptions{Language: lang, Namespaces: Namespaces{"p": "urn:p"},
		Variables: []Name{{Local: "v"}}})
	return code(err)
}

// REQ: XP-012
func TestXPath20RejectsLaterSyntax(t *testing.T) {
	for _, tc := range []struct{ src, code string }{
		{`1 || 2`, "XPST0003"},
		{`(1, 2) ! (. + 1)`, "XPST0003"},
		{`1 => string()`, "XPST0003"},
		{`let $x := 1 return $x`, "XPST0003"},
		{`function() { 1 }`, "XPST0017"}, // in 2.0 function is not a reserved name: this is a function call
		{`abs#1`, "XPST0003"},
		{`map { 1: 2 }`, "XPST0003"},
		{`[1, 2]`, "XPST0003"},
		{`array { 1 }`, "XPST0003"},
		{`$v(1)`, "XPST0003"},
		{`$v?a`, "XPST0003"},
		{`?a`, "XPST0003"},
		{`abs(?)`, "XPST0003"},
		{`Q{http://www.w3.org/2005/xpath-functions}abs(1)`, "XPST0003"},
		{`Q{urn:p}a`, "XPST0003"},
		{`Q{urn:p}*`, "XPST0003"},
		{`. instance of namespace-node()`, "XPST0003"},
		{`namespace-node()`, "XPST0017"},
		{`. instance of function(*)`, "XPST0003"},
		{`. instance of map(*)`, "XPST0003"},
		{`. instance of array(*)`, "XPST0003"},
		{`1 instance of (xs:integer)`, "XPST0003"},
		{`1 instance of xs:numeric`, "XPST0051"},
		{`1 cast as xs:numeric`, "XQST0052"},
		// functions outside F&O 2.0 or with an arity added later
		{`head((1, 2))`, "XPST0017"},
		{`string-join(('a', 'b'))`, "XPST0017"},
		{`round(1.5, 1)`, "XPST0017"},
		{`data()`, "XPST0017"},
		{`node-name()`, "XPST0017"},
		{`format-number(1, '0')`, "XPST0017"},
		{`parse-json('1')`, "XPST0017"},
		{`math:pi()`, "XPST0017"},
		{`map:size($v)`, "XPST0017"},
		{`array:size($v)`, "XPST0017"},
		{`xs:numeric(1)`, "XPST0017"},
		{`sort((2, 1))`, "XPST0017"},
		{`analyze-string('a', 'a')`, "XPST0017"},
	} {
		if got := compileCode(tc.src, LanguageXPath20); got != tc.code {
			t.Errorf("XPath 2.0, %s: got %q, want %s", tc.src, got, tc.code)
		}
		if got := compileCode(tc.src, LanguageXPath31); got != "" {
			t.Errorf("XPath 3.1, %s: %s", tc.src, got)
		}
	}
}

// REQ: XP-012
func TestXPath20Evaluates(t *testing.T) {
	d := doc(t, `<r a="3" b="12"><i n="1"/><i n="2"/><i n="3"/></r>`)
	root := d.Root().FirstChild()
	for _, tc := range []struct{ src, want string }{
		{`@a lt @b`, "false"}, // untyped attributes compare as strings: "3" and "12"
		{`xs:integer(@a) lt xs:integer(@b)`, "true"},
		{`for $i in i return xs:integer($i/@n) * 2`, "2 4 6"},
		{`some $i in i satisfies $i/@n = '2'`, "true"},
		{`every $i in i satisfies $i/@n castable as xs:integer`, "true"},
		{`if (count(i) eq 3) then 'three' else 'other'`, "three"},
		{`string-join(i/@n, '-')`, "1-2-3"},
		{`string-join(for $s in tokenize('a b c', ' ') return upper-case($s), '')`, "ABC"},
		{`(1 to 5)[. mod 2 = 1]`, "1 3 5"},
		{`sum(i/@n) idiv 2`, "3"},
		{`concat('a', 'b', 'c')`, "abc"},
		{`@a cast as xs:integer + 1`, "4"},
		{`i[2]/@n instance of attribute()`, "true"},
		{`i[last()] is i[3]`, "true"},
		{`count(i union i[1]) + count(i except i[1]) + count(i intersect i[1])`, "6"},
		{`matches(@b, '^[0-9]+$') and not(@c)`, "true"},
		{`xs:dateTimeStamp('2026-12-15T10:00:00Z') gt xs:dateTime('2026-01-01T00:00:00Z')`, "true"},
		{`xs:yearMonthDuration('P1Y') + xs:yearMonthDuration('P2M')`, "P1Y2M"},
		{`string(round-half-to-even(2.5))`, "2"},
		{`local-name(.)`, "r"},
		{`(: comment :) 1 + 1`, "2"},
		{`namespace::xml instance of node()`, "true"},
		{`$v treat as xs:integer`, "7"},
	} {
		e, err := Compile(tc.src, CompileOptions{Language: LanguageXPath20, Variables: []Name{{Local: "v"}}})
		if err != nil {
			t.Errorf("%s: %v", tc.src, err)
			continue
		}
		v, err := e.Evaluate(context.Background(), root, EvalOptions{Variables: map[Name]Sequence{{Local: "v"}: {Integer(7)}}})
		if err != nil {
			t.Errorf("%s: %v", tc.src, err)
			continue
		}
		if got := seqString(v); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.src, got, tc.want)
		}
	}
}

// TestXPath20Functions: every function from the F&O 2.0 table exists in the library or is on the list of missing ones.
// REQ: XP-012
func TestXPath20Functions(t *testing.T) {
	missing := map[string]bool{}
	for key := range functions20 {
		if findBuiltin(Name{Space: NamespaceFn, Local: key.name}, key.arity) == nil {
			missing[key.name] = true
		}
	}
	for name := range missing {
		if !functions20Missing[name] {
			t.Errorf("fn:%s is in the table of F&O 2.0 but not in the library", name)
		}
	}
	for name := range functions20Missing {
		if !missing[name] {
			t.Errorf("fn:%s is listed as missing but the library has it", name)
		}
	}
	if len(functions20) < 150 {
		t.Errorf("only %d signatures in the table", len(functions20))
	}
}

// TestXPath20Differences: the places where XPath 2.0 gives a different result than 3.1 (ADR 0007).
// REQ: XP-012
func TestXPath20Differences(t *testing.T) {
	for _, tc := range []struct{ src, v20, v31 string }{
		{`string-join(1 to 3, '')`, "XPTY0004", "123"},
		{`error(())`, "XPTY0004", "FOER0000"},
		{`xs:untypedAtomic('a') cast as xs:QName`, "XPTY0004", "a"},
		{`for $s in 'a' return $s castable as xs:QName`, "false", "true"},
		{`for $s in 'a' return xs:QName($s)`, "XPTY0004", "a"},
		{`'a' cast as xs:QName`, "a", "a"},
		{`xs:QName('a') cast as xs:QName`, "a", "a"},
		{`xs:QName('p:a') castable as xs:QName`, "true", "true"},
		{`function()`, "XPST0017", "XPST0003"},
		{`switch()`, "XPST0017", "XPST0003"},
	} {
		for lang, want := range map[Language]string{LanguageXPath20: tc.v20, LanguageXPath31: tc.v31} {
			got := ""
			e, err := Compile(tc.src, CompileOptions{Language: lang, Namespaces: Namespaces{"p": "urn:p"}})
			if err == nil {
				var v Sequence
				if v, err = e.Evaluate(context.Background(), nil, EvalOptions{}); err == nil {
					got = seqString(v)
				}
			}
			if err != nil {
				got = code(err)
			}
			if got != want {
				t.Errorf("language %d, %s: got %q, want %q", lang, tc.src, got, want)
			}
		}
	}
}

// REQ: XP-013
func TestTypeAlternativeSubset(t *testing.T) {
	for _, src := range []string{
		`@a = 'x'`,
		`@a`,
		`@a = 'x' and not(@b)`,
		`(@a > 1 or @b < 2) and @c != ''`,
		`xs:integer(@a) >= 3`,
		`@a cast as xs:integer? <= 3`,
		`@a cast as xs:decimal = 3.5`,
		`fn:not(@p:a = "1")`,
		`@* = 'x'`,
		`@p:* = 1e0`,
		`attribute::a = 'x'`,
		`xs:date(@d) < xs:date('2026-01-01')`,
		`not((@a = 1))`,
		`'x' = @a`,
	} {
		if got := compileCode(src, LanguageXSDTypeAlternative); got != "" {
			t.Errorf("%s: %s", src, got)
		}
	}
	for _, src := range []string{
		`count(@a) = 1`,
		`a = 1`,
		`@a lt 1`,
		`1 + 1 = 2`,
		`. = 'x'`,
		`@a[1] = 'x'`,
		`-1 = @a`,
		`$v = 1`,
		`xs:integer(1 + 1) = 2`,
		`(1, 2) = 1`,
		`@a = (1, 2)`,
		`@a/string() = 'x'`,
		`a/@b = 'x'`,
		`string(@a) = 'x'`,
		`@a castable as xs:integer`,
		`@a instance of attribute()`,
		`if (@a) then @b else @c`,
		`true()`,
		`not(@a) = not(@b)`,
	} {
		if got := compileCode(src, LanguageXSDTypeAlternative); got != CodeSubset {
			t.Errorf("%s: got %q, want %s", src, got, CodeSubset)
		}
	}
	// syntax outside XPath 2.0 stays a static error, not a subset error
	if got := compileCode(`@a || @b`, LanguageXSDTypeAlternative); got != "XPST0003" {
		t.Errorf("||: got %q", got)
	}
}
