package xpath3

import (
	"context"
	"testing"
)

// Porównanie ogólne i `and`/`or` liczone bez budowania sekwencji, a `@name` w porównaniu wprost z węzła
// kontekstu (XP-017). Wzorcem jest ta sama postać z operandami przez data(...) i predykatem przez if, których
// skrót nie dotyczy.

const boolPredDoc = `<r a="3" b="12" c="x"><item n="1" k="a">t1</item><item n="2" k="b" m="z">text two long enough to count bytes in the step limit</item><item n="7" k="a"><x>7</x></item><!--c--><?p v?></r>`

// REQ: XP-005 XP-017
func TestBoolPredicate(t *testing.T) {
	d := doc(t, boolPredDoc)
	for _, c := range []struct{ fast, slow string }{
		{`/r/item[@n = '7']`, `/r/item[if (data(@n) = '7') then true() else false()]`},
		{`/r/item[@n = 7]`, `/r/item[if (data(@n) = 7) then true() else false()]`},
		{`/r/item[@n = (1, 2)]`, `/r/item[if (data(@n) = (1, 2)) then true() else false()]`},
		{`/r/item[@n != '1']`, `/r/item[if (data(@n) != '1') then true() else false()]`},
		{`/r/item[@zz = 1]`, `/r/item[if (data(@zz) = 1) then true() else false()]`},
		{`/r/item[@* = 'a']`, `/r/item[if (data(@*) = 'a') then true() else false()]`},
		{`/r/item[@n = @k]`, `/r/item[if (data(@n) = data(@k)) then true() else false()]`},
		{`/r/item[@k = 'a' and @n = 7]`, `/r/item[if (data(@k) = 'a' and data(@n) = 7) then true() else false()]`},
		{`/r/item[@m or @n = 1]`, `/r/item[if (@m or data(@n) = 1) then true() else false()]`},
		{`/r/item[not(@k = 'a')]`, `/r/item[if (not(data(@k) = 'a')) then true() else false()]`},
		{`/r/item[. = 't1']`, `/r/item[if (data(.) = 't1') then true() else false()]`},
		{`/r/item[x = 7]`, `/r/item[if (data(x) = 7) then true() else false()]`},
		{`/r/item[text() = 't1']`, `/r/item[if (data(text()) = 't1') then true() else false()]`},
		{`/r[comment() = 'c']`, `/r[if (data(comment()) = 'c') then true() else false()]`},
		{`/r[processing-instruction() = 'v']`, `/r[if (data(processing-instruction()) = 'v') then true() else false()]`},
		{`/r/item[@k = 'a'][last()]`, `/r/item[if (data(@k) = 'a') then true() else false()][last()]`},
		{`/r/item[@n = 1] | /r/item[@n = 2]`, `/r/item[data(@n) = 1] | /r/item[data(@n) = 2]`},
		{`/r/@a = 3`, `data(/r/@a) = 3`},
		{`/r/item[1]/@n < /r/@b`, `data(/r/item[1]/@n) < data(/r/@b)`},
		{`/r/item[@n = xs:date('2020-01-01')]`, `/r/item[data(@n) = xs:date('2020-01-01')]`},
		{`/r/item[@n = 1 and 1 div 0]`, `/r/item[data(@n) = 1 and 1 div 0]`},
		{`(1, 2)[. = 2]`, `(1, 2)[if (data(.) = 2) then true() else false()]`},
	} {
		got, gerr := eval(t, d, c.fast)
		want, werr := eval(t, d, c.slow)
		if got != want || code(gerr) != code(werr) {
			t.Errorf("%s = %s (%v), %s = %s (%v)", c.fast, got, gerr, c.slow, want, werr)
		}
	}
}

// Atrybut z adnotacją typu idzie zwykłą atomizacją: porównanie widzi jego wartość typowaną.
//
// REQ: XP-017
func TestBoolPredicateTyped(t *testing.T) {
	b := NewBuilder(BuildOptions{})
	b.StartElement("", "r", "", nil)
	for _, n := range []int64{1, 10, 100} {
		b.StartElement("", "item", "", nil)
		b.Attribute("", "n", "", "0"+Integer(n).String())
		b.SetAttributeType("", "n", NodeType{Type: TypeInteger, Kind: ValueTyped, Value: []Atomic{Integer(n)}})
		b.EndElement()
	}
	b.EndElement()
	d, err := b.Document()
	if err != nil {
		t.Fatal(err)
	}
	for src, want := range map[string]string{
		`count(/r/item[@n = 10])`:   "1",
		`count(/r/item[@n = '10'])`: "XPTY0004",
		`count(/r/item[@n > 5])`:    "2",
	} {
		got, err := eval(t, d, src)
		if err != nil {
			got = code(err)
		}
		if got != want {
			t.Errorf("%s = %s, want %s", src, got, want)
		}
	}
}

// Skrót nie zmienia liczenia kroków ani pamięci (ADR 0011): najmniejsze MaxSteps i MaxMemory, przy których
// wyrażenie się oblicza, są takie jak na 6dd9ce1, przed skrótem (pomiar 2026-12-27).
//
// REQ: XP-017
func TestBoolPredicateAccounting(t *testing.T) {
	d := doc(t, `<r a="3" b="12" c="x"><item n="1" k="a">t1</item><item n="2" k="b" m="z">text two long enough to count bytes in the step limit of course yes</item><item n="7" k="a"><x>7</x></item><!--c--><?p v?></r>`)
	root := d.Root().FirstChild()
	for _, c := range []struct {
		src        string
		steps, mem int64
	}{
		{`@a = 3`, 5, 113},
		{`@a = @b`, 9, 227},
		{`@zz = 1`, 4, 1},
		{`@* = 'x'`, 7, 340},
		{`@* = @c`, 11, 453},
		{`count(item[@n = '7'])`, 23, 483},
		{`count(item[@n = 1] | item[@n = 2])`, 47, 870},
		{`item[@k = 'a' and @n = 7]/@n/string()`, 34, 726},
		{`item[@m or @n = 1]`, 27, 290},
		{`count(item[. = 't1'])`, 21, 502},
		{`count(item[@n = (1, 2)])`, 26, 1059},
		{`item[comment() = 'c']`, 15, 48},
		{`count(//@*[. = 'a'])`, 56, 1435},
		{`count(item[not(@k = 'a')])`, 26, 771},
		{`item[@k = node()]`, 36, 793},
		{`item[text() = 't1']`, 25, 341},
		{`processing-instruction() = 'v'`, 7, 113},
	} {
		e, err := Compile(c.src, CompileOptions{})
		if err != nil {
			t.Fatal(c.src, err)
		}
		least := func(opts func(int64) EvalOptions) int64 {
			lo, hi := int64(1), int64(1<<20)
			for lo < hi {
				m := (lo + hi) / 2
				if _, err := e.Evaluate(context.Background(), root, opts(m)); err == nil {
					hi = m
				} else {
					lo = m + 1
				}
			}
			return lo
		}
		steps := least(func(n int64) EvalOptions { return EvalOptions{MaxSteps: int(n)} })
		mem := least(func(n int64) EvalOptions { return EvalOptions{MaxMemory: n} })
		if steps != c.steps || mem != c.mem {
			t.Errorf("%s: steps %d, memory %d; want %d, %d", c.src, steps, mem, c.steps, c.mem)
		}
	}
}
