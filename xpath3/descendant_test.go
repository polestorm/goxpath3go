package xpath3

import (
	"strings"
	"testing"
)

// The `//` abbreviation with a child step without positional predicates is evaluated as one step of the descendant axis (XP-014). The full
// form `descendant-or-self::node()/child::` is not rewritten, so it serves as the reference: both forms must give
// the same result, also where a positional predicate tells "the n-th child" from "the n-th descendant".

const descendantDoc = `<r a="0"><item n="1"><item n="2"><name>x</name></item><item n="3"/>t1</item>` +
	`<g><item n="4"><name>y</name><name>z</name></item></g><item n="5"/><!--c--><?pi d?></r>`

// REQ: XP-005 XP-014
func TestDescendantShortcut(t *testing.T) {
	d := doc(t, descendantDoc)
	long := func(s string) string {
		return strings.ReplaceAll(s, "//", "/descendant-or-self::node()/child::")
	}
	for _, src := range []string{
		`//item`,
		`//item/@n`,
		`//name`,
		`//*`,
		`//node()`,
		`//text()`,
		`//comment()`,
		`//processing-instruction()`,
		`//element()`,
		`//item[@n]`,
		`//item[@n > 2]`,
		`//item[@n mod 2 = 1 and not(name)]`,
		`//item[name]`,
		`//item[name/text()]`,
		`//item[@n = '4'] | //item[@n = '1']`,
		`//item[@n > 1][1]`,
		`//item[1]`,
		`//item[last()]`,
		`//item[position() < 2]`,
		`//item[position() = last()]`,
		`//item[count(item)]`,
		`//item[number(@n) - 2]`,
		`//item[@n > 1][last()]`,
		`//item[item[1]/@n = 2]`,
		`//item[string(@n)]`,
		`//item[exists(name)]`,
		`//item[if (@n = 1) then 1 else 2]`,
		`/r//item`,
		`/r//item[1]`,
		`/r/item//name`,
		`/r/item//name[1]`,
		`/r/item//name[last()]`,
		`count(//item)`,
		`count(//item//name)`,
		`(//item)[2]`,
		`(//name)[last()]`,
		`//item//item`,
		`//item//item[1]`,
		`//item/..//name`,
		`//g//item[@n = 4]//name[2]`,
		`r//item`,
		`*//name`,
		`//item ! string(@n)`,
		`//item/string(@n)`,
		`//item[some $x in name satisfies $x = 'y']`,
	} {
		got, err := eval(t, d, src)
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		want, err := eval(t, d, long(src))
		if err != nil {
			t.Errorf("%s: %v", long(src), err)
			continue
		}
		if got != want {
			t.Errorf("%s = %s, %s = %s", src, got, long(src), want)
		}
	}
}

// REQ: XP-014
func TestDescendantShortcutRewrite(t *testing.T) {
	for _, tc := range []struct {
		src     string
		rewrite bool
	}{
		{`//item`, true},
		{`//item[@n]`, true},
		{`//item[@n = 2]`, true},
		{`//item[@n = 2 or name]`, true},
		{`//item[exists(name)]`, true},
		{`//item[@n > 1][last()]`, false},
		{`//item[1]`, false},
		{`//item[last()]`, false},
		{`//item[position() < 2]`, false},
		{`//item[count(item)]`, false},
		{`//item[string(@n)]`, false},
		{`//item[if (@n = 1) then 1 else 2]`, false},
		{`//@n`, false},
		{`//self::item`, false},
		{`/descendant-or-self::node()/child::item`, false},
	} {
		e, err := Compile(tc.src, CompileOptions{})
		if err != nil {
			t.Fatalf("%s: %v", tc.src, err)
		}
		if got := hasDescendantStep(e.root); got != tc.rewrite {
			t.Errorf("%s: rewritten %v, want %v", tc.src, got, tc.rewrite)
		}
	}
}

// hasDescendantStep: the last step of the path is a step of the descendant axis (after rewriting the `//` abbreviation).
func hasDescendantStep(e expr) bool {
	p, ok := e.(*pathExpr)
	if !ok {
		return false
	}
	s, ok := p.r.(*stepExpr)
	return ok && s.axis == axisDescendant
}
