package xpath3

import (
	"context"
	"strconv"
	"strings"
	"testing"
)

// Benchmarki kompilacji i obliczania (ADR 0001, kryteria gotowości). Wyniki z datą i commitem: docs/testing.md.

// benchExprs: wyrażenia od najprostszego (asercja XSD 1.1 na dwóch atrybutach) po pracę na całym dokumencie.
var benchExprs = []struct{ name, src string }{
	{"attr-compare", `@a lt @b`},
	{"attr-cast", `xs:integer(@a) lt xs:integer(@b)`},
	{"attr-exclusive", `not(@a = 'x' and @c)`},
	{"arith", `(1 + 2) * 3 - 4 div 5`},
	{"child-count", `count(item)`},
	{"descendant-filter", `count(//item[@n mod 7 = 0])`},
	{"descendant", `//item`},
	{"descendant-position", `//item[1]`},
	{"last", `item[last()]`},
	{"attr-constant", `xs:integer(@a) le 10 * 1000 - 1`},
	{"decimal-sum", `sum(item/@n/xs:decimal(.)) * 0.5`},
	{"decimal-filter", `count(item[xs:decimal(@n) * 0.01 gt 5.5])`},
	{"string-join", `string-join(item/@n, ',')`},
	{"for-sum", `sum(for $i in item return xs:integer($i/@n))`},
	{"regex", `count(item[matches(@n, '^[0-9]*7$')])`},
	{"sort", `sort(item/@n ! xs:integer(.))[last()]`},
	{"map", `map:size(map:merge(item ! map{string(@n): .}))`},
	{"attr-equals", `count(item[@n = '7'])`},
	{"union", `count(item[@n = '1'] | item[@n = '2'])`},
}

// benchDoc: element z atrybutami a, b i n elementami item.
func benchDoc(tb testing.TB, n int) *Node {
	var b strings.Builder
	b.WriteString(`<r a="3" b="12">`)
	for i := range n {
		b.WriteString(`<item n="` + strconv.Itoa(i) + `">text</item>`)
	}
	b.WriteString(`</r>`)
	return doc(tb, b.String()).Root().FirstChild()
}

func BenchmarkCompile(b *testing.B) {
	for _, x := range benchExprs {
		b.Run(x.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Compile(x.src, CompileOptions{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkEvaluate(b *testing.B) {
	for _, size := range []int{10, 1000} {
		root := benchDoc(b, size)
		for _, x := range benchExprs {
			e, err := Compile(x.src, CompileOptions{})
			if err != nil {
				b.Fatal(err)
			}
			b.Run(x.name+"/"+strconv.Itoa(size), func(b *testing.B) {
				ctx := context.Background()
				b.ReportAllocs()
				for b.Loop() {
					if _, err := e.Evaluate(ctx, root, EvalOptions{}); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

func BenchmarkParseDocument(b *testing.B) {
	var s strings.Builder
	s.WriteString(`<r>`)
	for i := range 1000 {
		s.WriteString(`<item n="` + strconv.Itoa(i) + `">text</item>`)
	}
	s.WriteString(`</r>`)
	src := s.String()
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Parse(strings.NewReader(src), ParseOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkAssertion: jedna ocena asercji XSD 1.1 (XPath 2.0, element jako korzeń) na drzewie bez typów
// i z typami od wywołującego; koszt, który walidator płaci za każdy element z asercją.
func BenchmarkAssertion(b *testing.B) {
	build := func(typed bool) *Node {
		bld := NewBuilder(BuildOptions{ElementRoot: true})
		bld.StartElement("", "r", "", nil)
		bld.Attribute("", "a", "", "3")
		bld.Attribute("", "b", "", "12")
		if typed {
			bld.SetAttributeType("", "a", NodeType{Type: TypeInteger, Kind: ValueTyped, Value: []Atomic{Integer(3)}})
			bld.SetAttributeType("", "b", NodeType{Type: TypeInteger, Kind: ValueTyped, Value: []Atomic{Integer(12)}})
		}
		bld.EndElement()
		d, err := bld.Document()
		if err != nil {
			b.Fatal(err)
		}
		return d.Root()
	}
	for _, tc := range []struct {
		name, src string
		typed     bool
	}{
		{"untyped/compare", `@a lt @b`, false},
		{"typed/compare", `@a lt @b`, true},
		{"untyped/cast", `xs:integer(@a) lt xs:integer(@b)`, false},
		{"typed/exclusive", `not(@a = 3 and @c)`, true},
	} {
		root := build(tc.typed)
		e, err := Compile(tc.src, CompileOptions{Language: LanguageXPath20})
		if err != nil {
			b.Fatal(err)
		}
		b.Run(tc.name, func(b *testing.B) {
			ctx := context.Background()
			opts := EvalOptions{MaxSteps: 1_000_000, MaxSequence: 10_000, MaxStringLength: 1 << 20}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := e.Evaluate(ctx, root, opts); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkTypeAlternative: pełny koszt jednej oceny testu xs:alternative, tak jak płaci go walidator dla
// każdego elementu: budowa drzewa z elementu i trzech atrybutów przez Builder, potem ocena.
func BenchmarkTypeAlternative(b *testing.B) {
	e, err := Compile(`@kind = 'circle' and not(@side)`, CompileOptions{Language: LanguageXSDTypeAlternative})
	if err != nil {
		b.Fatal(err)
	}
	build := func() *Node {
		bld := NewBuilder(BuildOptions{ElementRoot: true})
		bld.StartElement("urn:x", "shape", "", nil)
		bld.Attribute("", "kind", "", "circle")
		bld.Attribute("", "radius", "", "3")
		bld.Attribute("", "unit", "", "mm")
		bld.EndElement()
		d, err := bld.Document()
		if err != nil {
			b.Fatal(err)
		}
		return d.Root()
	}
	ctx := context.Background()
	opts := EvalOptions{MaxSteps: 1_000_000, MaxSequence: 10_000, MaxStringLength: 1 << 20}
	b.Run("build", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			build()
		}
	})
	b.Run("build+evaluate", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if v, err := e.EvaluateBool(ctx, build(), opts); err != nil || !v {
				b.Fatal(v, err)
			}
		}
	})
}

// BenchmarkRegex: funkcje wyrażeń regularnych na dokumencie 1000 pozycji, wzorce bez odwołań wstecznych, więc
// ten sam wynik w obu wariantach silnika (ADR 0006, ADR 0010): `go test -bench Regex` (goregexgo) i
// `go test -tags stdregexp -bench Regex` (regexp z Go). Wzorce stałe kompilują się raz na ocenę; „dynamic” buduje wzorzec dla każdej pozycji.
func BenchmarkRegex(b *testing.B) {
	root := benchDoc(b, 1000)
	cases := []struct{ name, src string }{
		{"matches-anchored", `count(item[matches(@n, '^[0-9]*7$')])`},
		{"matches-flag-i", `count(item[matches(., 'TEXT', 'i')])`},
		{"matches-class", `count(item[matches(., '^\p{L}+$')])`},
		{"matches-dynamic", `count(item[matches(@n, concat('^', @n mod 10, '[0-9]*$'))])`},
		{"replace", `string-length(replace(string-join(item/@n, ','), '([0-9])([0-9])', '$2$1'))`},
		{"tokenize", `count(tokenize(string-join(item/@n, ' '), '\s+'))`},
		{"analyze-string", `count(analyze-string(string-join(item/@n, ' '), '[0-9]+7')/fn:match)`},
	}
	for _, x := range cases {
		e, err := Compile(x.src, CompileOptions{})
		if err != nil {
			b.Fatal(err)
		}
		b.Run(x.name, func(b *testing.B) {
			ctx := context.Background()
			b.ReportAllocs()
			for b.Loop() {
				if _, err := e.Evaluate(ctx, root, EvalOptions{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
