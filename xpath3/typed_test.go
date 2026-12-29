package xpath3

import (
	"context"
	"testing"
)

// Nodes with types from the caller (ADR 0007, stage 7): the type annotation and the typed value come from the schema validator.

// typedTree builds a tree such as an XSD 1.1 validator would give to an assertion: the root is an element.
func typedTree(t *testing.T) *Node {
	t.Helper()
	b := NewBuilder(BuildOptions{ElementRoot: true})
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	el := func(name, text string, nt *NodeType) {
		must(b.StartElement("", name, "", nil))
		if nt != nil {
			must(b.SetElementType(*nt))
		}
		if text != "" {
			must(b.Text(text))
		}
		must(b.EndElement())
	}
	must(b.StartElement("", "r", "", nil))
	must(b.Attribute("", "a", "", "3"))
	must(b.Attribute("", "b", "", "12"))
	must(b.Attribute("", "u", "", "12"))
	must(b.SetAttributeType("", "a", NodeType{Type: TypeInteger, Kind: ValueTyped, Value: []Atomic{Integer(3)}}))
	must(b.SetAttributeType("", "b", NodeType{Type: TypeInt, Kind: ValueTyped, Value: []Atomic{Integer(12)}}))
	el("n", "5", &NodeType{Type: TypeInteger, Kind: ValueTyped, Value: []Atomic{Integer(5)}})
	must(b.StartElement("", "e", "", nil))
	must(b.SetElementType(NodeType{Type: TypeAnyType, Kind: ValueAbsent}))
	el("x", "inner", nil)
	must(b.EndElement())
	el("l", "1 2 3", &NodeType{Type: TypeAnySimpleType, Kind: ValueTyped, Value: []Atomic{Integer(1), Integer(2), Integer(3)}})
	el("nil", "", &NodeType{Type: TypeInteger, Kind: ValueTyped, Nilled: true})
	el("empty", "", &NodeType{Type: TypeAnyType, Kind: ValueTyped})
	el("plain", "7", nil)
	must(b.EndElement())
	d, err := b.Document()
	must(err)
	return d.Root()
}

// REQ: XDM-011
func TestTypedNodes(t *testing.T) {
	root := typedTree(t)
	for _, tc := range []struct{ src, want string }{
		// attributes with types compare as numbers, without types as strings
		{`@a lt @b`, `true`},
		{`@a lt @u`, `XPTY0004`},
		{`string(@a) lt string(@u)`, `false`},
		{`@a + 1`, `4`},
		{`@a = 3.0`, `true`},
		{`data(@b) instance of xs:integer`, `true`},
		{`data(@u) instance of xs:untypedAtomic`, `true`},
		{`@a instance of attribute(*, xs:integer)`, `true`},
		{`@a instance of attribute(*, xs:decimal)`, `true`},
		{`@b instance of attribute(b, xs:int)`, `true`},
		{`@a instance of attribute(*, xs:string)`, `false`},
		{`@a instance of attribute(*, xs:anySimpleType)`, `true`},
		{`@u instance of attribute(*, xs:untypedAtomic)`, `true`},
		{`@u instance of attribute(*, xs:integer)`, `false`},
		{`string(@a)`, `"3"`},
		// elements
		{`n = 5`, `true`},
		{`n + n`, `10`},
		{`n instance of element(*, xs:integer)`, `true`},
		{`n instance of element(n, xs:anyType)`, `true`},
		{`n instance of element(*, xs:untyped)`, `false`},
		{`plain instance of element(*, xs:untyped)`, `true`},
		{`plain instance of element(*, xs:integer)`, `false`},
		{`data(plain) instance of xs:untypedAtomic`, `true`},
		{`. instance of element(*, xs:untyped)`, `true`},
		{`n/text() instance of text()`, `true`},
		{`data(n/text()) instance of xs:untypedAtomic`, `true`},
		// list: the typed value is a sequence
		{`count(data(l))`, `3`},
		{`sum(l)`, `6`},
		{`l = 2`, `true`},
		{`string(l)`, `"1 2 3"`},
		// element-only content: atomization is an error, the string value is not
		{`data(e)`, `FOTY0012`},
		{`e = 'inner'`, `FOTY0012`},
		{`string(e)`, `"inner"`},
		{`e/x = 'inner'`, `true`},
		{`count(e/x)`, `1`},
		// nil and empty content
		{`nilled(nil)`, `true`},
		{`nilled(n)`, `false`},
		{`nilled(plain)`, `false`},
		{`count(data(nil))`, `0`},
		{`count(data(empty))`, `0`},
		{`empty(nil[. = 1])`, `true`},
		// functions that atomize their argument
		{`string-length(n)`, `XPTY0004`}, // xs:integer is not a string; without a type it would be xs:untypedAtomic
		{`string-length(plain)`, `1`},
		{`max((@a, @b, n))`, `12`},
		{`distinct-values((@a, n, l))`, `3 5 1 2`},
	} {
		got := ""
		e, err := Compile(tc.src, CompileOptions{})
		if err == nil {
			var v Sequence
			if v, err = e.Evaluate(context.Background(), root, EvalOptions{}); err == nil {
				got = show(v)
			}
		}
		if err != nil {
			got = code(err)
		}
		if got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.src, got, tc.want)
		}
	}
	a := root.AttrAt(0)
	if a.TypeAnnotation() != TypeInteger || root.TypeAnnotation() != TypeUntyped || root.AttrAt(2).TypeAnnotation() != TypeUntypedAtomic {
		t.Errorf("annotations: %v %v %v", a.TypeAnnotation(), root.TypeAnnotation(), root.AttrAt(2).TypeAnnotation())
	}
	if v, err := a.TypedValue(); err != nil || len(v) != 1 || v[0].Type() != TypeInteger {
		t.Errorf("typed value of @a: %v %v", v, err)
	}
	if v, err := root.Child(1).TypedValue(); code(err) != "FOTY0012" || v != nil {
		t.Errorf("typed value of e: %v %v", v, err)
	}
	if v, err := root.Child(5).TypedValue(); err != nil || len(v) != 1 || v[0].Type() != TypeUntypedAtomic || v[0].String() != "7" {
		t.Errorf("typed value of plain: %v %v", v, err)
	}
	if !root.Child(3).Nilled() || root.Child(0).Nilled() {
		t.Error("nilled")
	}
}

// REQ: XDM-011
func TestTypedNodeRefusals(t *testing.T) {
	b := NewBuilder(BuildOptions{})
	if err := b.SetElementType(NodeType{Type: TypeInteger}); code(err) != CodeBuild {
		t.Errorf("no open element: %v", err)
	}
	if err := b.StartElement("", "r", "", nil); err != nil {
		t.Fatal(err)
	}
	for name, nt := range map[string]NodeType{
		"invalid type":         {Type: Type(250)},
		"zero value in Value":  {Type: TypeInteger, Kind: ValueTyped, Value: []Atomic{{}}},
		"value without typed":  {Type: TypeInteger, Value: []Atomic{Integer(1)}},
		"unknown kind":         {Type: TypeInteger, Kind: ValueKind(9)},
		"absent with a value":  {Type: TypeAnyType, Kind: ValueAbsent, Value: []Atomic{Integer(1)}},
		"nilled with a value":  {Type: TypeInteger, Kind: ValueTyped, Value: []Atomic{Integer(1)}, Nilled: true},
		"nilled, not typed":    {Type: TypeInteger, Nilled: true},
		"nilled, absent":       {Type: TypeAnyType, Kind: ValueAbsent, Nilled: true},
		"xs:numeric as a type": {Type: typeNumeric},
	} {
		if err := b.SetElementType(nt); code(err) != CodeBuild {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := b.SetAttributeType("", "missing", NodeType{Type: TypeInteger}); code(err) != CodeBuild {
		t.Errorf("missing attribute: %v", err)
	}
	if err := b.Attribute("", "a", "", "1"); err != nil {
		t.Fatal(err)
	}
	for name, nt := range map[string]NodeType{
		"absent value of an attribute": {Type: TypeInteger, Kind: ValueAbsent},
		"nilled attribute":             {Type: TypeInteger, Nilled: true},
		"xs:untyped on an attribute":   {Type: TypeUntyped},
	} {
		if err := b.SetAttributeType("", "a", nt); code(err) != CodeBuild {
			t.Errorf("%s: %v", name, err)
		}
	}
	// an error leaves the building usable
	if err := b.SetAttributeType("", "a", NodeType{Type: TypeInteger, Kind: ValueTyped, Value: []Atomic{Integer(1)}}); err != nil {
		t.Error(err)
	}
	if err := b.EndElement(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Document(); err != nil {
		t.Fatal(err)
	}
}

// REQ: XDM-011
func TestTypedIdentifiers(t *testing.T) {
	b := NewBuilder(BuildOptions{})
	steps := []error{
		b.StartElement("", "r", "", nil),
		b.StartElement("", "a", "", nil),
		b.Attribute("", "key", "", " k1 "),
		b.SetAttributeType("", "key", NodeType{Type: TypeID, Kind: ValueTyped, Value: []Atomic{String("k1")}}),
		b.EndElement(),
		b.StartElement("", "b", "", nil),
		b.Attribute("", "refs", "", "k1 k2"),
		b.SetAttributeType("", "refs", NodeType{Type: TypeIDREFS, Kind: ValueTyped, Value: []Atomic{String("k1"), String("k2")}}),
		b.Attribute("", "plain", "", "k1"),
		b.EndElement(),
		b.EndElement(),
	}
	for i, err := range steps {
		if err != nil {
			t.Fatal(i, err)
		}
	}
	d, err := b.Document()
	if err != nil {
		t.Fatal(err)
	}
	for src, want := range map[string]string{
		`name(id('k1'))`:     `"a"`,
		`count(id('k2'))`:    `0`,
		`idref('k1')/name()`: `"refs"`,
		`r/b/@refs instance of attribute(*, xs:IDREFS)`: `true`,
	} {
		e, err := Compile(src, CompileOptions{})
		if err != nil {
			t.Fatal(src, err)
		}
		v, err := e.Evaluate(context.Background(), d.Root(), EvalOptions{})
		if err != nil || show(v) != want {
			t.Errorf("%s: %s %v, want %s", src, show(v), err, want)
		}
	}
}
