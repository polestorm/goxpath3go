package xpath3

import (
	"context"
	"io"
	"strings"
	"testing"
)

var errEOF = io.EOF

// REQ: XDM-002
func TestBuilder(t *testing.T) {
	b := NewBuilder(BuildOptions{URI: "urn:out", Sequence: 4})
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(b.Comment("head"))
	must(b.StartElement("urn:h", "html", "h", []Binding{{"h", "urn:h"}}))
	must(b.Attribute("", "lang", "", "pl"))
	must(b.Attribute("urn:x", "a", "x", "1"))
	must(b.Attribute("", "lang", "", "en")) // replaces, stays in the first place
	must(b.Namespace("x", "urn:x"))
	must(b.Text("a"))
	must(b.Text(""))
	must(b.Text("b"))
	must(b.Text("c"))
	must(b.StartElement("", "br", "", nil))
	must(b.EndElement())
	must(b.Text("d"))
	must(b.ProcInst("pi", "data"))
	must(b.EndElement())
	must(b.Text("tail"))
	d, err := b.Document()
	must(err)
	got := dump(d.Root())
	want := `document #0 {} "" @0:0
  comment #1 {} "head" @0:0
  element #2 {urn:h}h:html "" xmlns:h="urn:h" xmlns:x="urn:x" @0:0
    attribute #3 {}lang "en" @0:0
    attribute #4 {urn:x}x:a "1" @0:0
    text #5 {} "abc" @0:0
    element #6 {}br "" @0:0
    text #7 {} "d" @0:0
    processing-instruction #8 {}pi "data" @0:0
  text #9 {} "tail" @0:0
`
	if got != want {
		t.Errorf("built:\n%s\nwant:\n%s", got, want)
	}
	if d.URI() != "urn:out" || d.Sequence() != 4 || d.NumNodes() != 10 {
		t.Errorf("URI %q, Sequence %d, NumNodes %d", d.URI(), d.Sequence(), d.NumNodes())
	}
	// a built document behaves like a read one
	if got := showAt(t, d.Root(), "//*[namespace-uri()='urn:h']/@*[local-name()='a'] | //br/preceding-sibling::text()"); got != "{1|abc}" {
		t.Errorf("expression on a built document: %q", got)
	}
	if d2, err := b.Document(); err != nil || d2 != d {
		t.Error("Document called twice")
	}
	if err := b.Text("x"); codeOf(err) != CodeBuild {
		t.Errorf("adding to a finished document: %v", err)
	}
}

// REQ: XDM-002
func TestBuilderRefusals(t *testing.T) {
	b := NewBuilder(BuildOptions{})
	if err := b.Attribute("", "a", "", "1"); codeOf(err) != CodeBuild {
		t.Errorf("attribute on the root: %v", err)
	}
	if err := b.Namespace("p", "urn:p"); codeOf(err) != CodeBuild {
		t.Errorf("namespace on the root: %v", err)
	}
	if err := b.EndElement(); codeOf(err) != CodeBuild {
		t.Errorf("EndElement on the root: %v", err)
	}
	if err := b.StartElement("", "e", "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Document(); codeOf(err) != CodeBuild {
		t.Errorf("Document with an open element: %v", err)
	}
	if err := b.Text("t"); err != nil {
		t.Fatal(err)
	}
	if err := b.Attribute("", "a", "", "1"); codeOf(err) != CodeBuild || !strings.Contains(err.Error(), "after children of element e") {
		t.Errorf("attribute after text: %v", err)
	}
	if err := b.Namespace("p", "urn:p"); codeOf(err) != CodeBuild {
		t.Errorf("namespace after text: %v", err)
	}
	// a refusal does not spoil the building
	if err := b.EndElement(); err != nil {
		t.Fatal(err)
	}
	d, err := b.Document()
	if err != nil || d.Root().StringValue() != "t" {
		t.Errorf("Document after refusals: %v", err)
	}
}

// Current shows the finished children; text appended later still joins the previous one.
// REQ: XDM-002
func TestBuilderCurrent(t *testing.T) {
	b := NewBuilder(BuildOptions{})
	if b.Current().Kind() != KindDocument {
		t.Error("Current at the start")
	}
	b.StartElement("", "e", "", nil)
	b.Text("one")
	cur := b.Current()
	if cur.Local() != "e" || cur.NumChildren() != 1 || cur.Child(0).Value() != "one" {
		t.Fatalf("Current:\n%s", dump(cur))
	}
	b.Text(" two")
	b.Text(" three")
	if cur := b.Current(); cur.NumChildren() != 1 || cur.Child(0).Value() != "one two three" {
		t.Fatalf("text not merged after Current:\n%s", dump(cur))
	}
	b.Comment("c")
	b.Text("x")
	b.EndElement()
	d, err := b.Document()
	if err != nil {
		t.Fatal(err)
	}
	want := `document #0 {} "" @0:0
  element #1 {}e "" @0:0
    text #2 {} "one two three" @0:0
    comment #3 {} "c" @0:0
    text #4 {} "x" @0:0
`
	if got := dump(d.Root()); got != want {
		t.Errorf("built:\n%s", got)
	}
	if d.NumNodes() != 5 {
		t.Errorf("NumNodes = %d", d.NumNodes())
	}
}

// Many small pieces of text and many nodes: node blocks and the text buffer.
// REQ: XDM-002
func TestBuilderManyNodes(t *testing.T) {
	b := NewBuilder(BuildOptions{})
	b.StartElement("", "list", "", nil)
	var want strings.Builder
	for i := 0; i < 5000; i++ {
		b.StartElement("", "item", "", nil)
		for j := 0; j < 3; j++ {
			b.Text("ab")
			want.WriteString("ab")
		}
		b.EndElement()
	}
	b.EndElement()
	d, err := b.Document()
	if err != nil {
		t.Fatal(err)
	}
	if d.NumNodes() != 2+2*5000 {
		t.Errorf("NumNodes = %d", d.NumNodes())
	}
	if d.Root().StringValue() != want.String() {
		t.Error("text lost")
	}
	list := d.Root().Child(0)
	for i := 0; i < list.NumChildren(); i++ {
		it := list.Child(i)
		if it.order != 2+2*i || it.Parent() != list || it.Child(0).Value() != "ababab" || it.Child(0).order != it.order+1 {
			t.Fatalf("item %d is wrong", i)
		}
	}
	if got := showAt(t, d.Root(), "count(//item[position() mod 2 = 0]/text())"); got != "2500" {
		t.Errorf("count = %s", got)
	}
}

// REQ: XDM-002
func TestBuilderCopy(t *testing.T) {
	src := doc(t, `<a xmlns="urn:d" xmlns:p="urn:p"><b p:x="1" xml:id="i">t<!--c--><c xmlns:q="urn:q"><?pi d?></c></b></a>`)
	a := src.Root().Child(0)
	bEl := a.Child(0)
	b := NewBuilder(BuildOptions{})
	b.StartElement("", "out", "", nil)
	// a namespace and an attribute as nodes, then an element with descendants and text
	if err := b.Copy(bEl.namespaceNodes()[1]); err != nil {
		t.Fatal(err)
	}
	if err := b.Copy(bEl.AttrAt(0)); err != nil {
		t.Fatal(err)
	}
	if err := b.Copy(bEl); err != nil {
		t.Fatal(err)
	}
	if err := b.Copy(bEl.Child(0)); err != nil {
		t.Fatal(err)
	}
	if err := b.Copy(bEl.AttrAt(0)); codeOf(err) != CodeBuild {
		t.Errorf("attribute copied after children: %v", err)
	}
	b.EndElement()
	// the root is copied as its children
	if err := b.Copy(src.Root()); err != nil {
		t.Fatal(err)
	}
	d, err := b.Document()
	if err != nil {
		t.Fatal(err)
	}
	want := `document #0 {} "" @0:0
  element #1 {}out "" xmlns:p="urn:p" @0:0
    attribute #2 {urn:p}p:x "1" @0:0
    element #3 {urn:d}b "" xmlns:="urn:d" xmlns:p="urn:p" @0:0
      attribute #4 {urn:p}p:x "1" @0:0
      attribute #5 {http://www.w3.org/XML/1998/namespace}xml:id "i" @0:0
      text #6 {} "t" @0:0
      comment #7 {} "c" @0:0
      element #8 {urn:d}c "" xmlns:q="urn:q" @0:0
        processing-instruction #9 {}pi "d" @0:0
    text #10 {} "t" @0:0
  element #11 {urn:d}a "" xmlns:="urn:d" xmlns:p="urn:p" @0:0
    element #12 {urn:d}b "" @0:0
      attribute #13 {urn:p}p:x "1" @0:0
      attribute #14 {http://www.w3.org/XML/1998/namespace}xml:id "i" @0:0
      text #15 {} "t" @0:0
      comment #16 {} "c" @0:0
      element #17 {urn:d}c "" xmlns:q="urn:q" @0:0
        processing-instruction #18 {}pi "d" @0:0
`
	if got := dump(d.Root()); got != want {
		t.Errorf("copied:\n%s\nwant:\n%s", got, want)
	}
	if d.ElementByID("i") != nil {
		t.Error("identifiers are not copied")
	}
	// the copy has the same namespaces in scope as the original
	const count = "count(.//*[local-name()='c']/namespace::*)"
	v1 := showAt(t, src.Root(), count)
	v2 := showAt(t, d.Root().Child(1), count)
	if v1 != v2 || v1 != "4" {
		t.Errorf("namespaces in scope: %v and %v", v1, v2)
	}
}

// TestElementRoot: a tree without a document node (BuildOptions.ElementRoot), on which XSD 1.1 evaluates assertions
// and type alternatives: an expression does not reach outside the element (ADR 0007).
// REQ: XDM-010
func TestElementRoot(t *testing.T) {
	b := NewBuilder(BuildOptions{ElementRoot: true})
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(b.StartElement("", "r", "", nil))
	must(b.Attribute("", "a", "", "3"))
	must(b.StartElement("", "i", "", nil))
	must(b.Text("x"))
	must(b.EndElement())
	must(b.StartElement("", "i", "", nil))
	must(b.EndElement())
	must(b.EndElement())
	d, err := b.Document()
	must(err)
	root := d.Root()
	if root.Kind() != KindElement || root.Local() != "r" || root.Parent() != nil || root.NextSibling() != nil || root.PrevSibling() != nil {
		t.Fatalf("root: %v %q parent %v", root.Kind(), root.Local(), root.Parent())
	}
	if root.Document() != d || root.FirstChild().Parent() != root {
		t.Error("the tree is not connected")
	}
	for _, tc := range []struct{ src, want string }{
		{`@a`, `@a=3`},
		{`count(i)`, `2`},
		{`count(..)`, `0`},
		{`count(ancestor::node())`, `0`},
		{`count(ancestor-or-self::node())`, `1`},
		{`count(following::node()) + count(preceding::node()) + count(following-sibling::node()) + count(preceding-sibling::node())`, `0`},
		{`root() is .`, `true`},
		{`root(i[1]) is .`, `true`},
		{`root() instance of element(r)`, `true`},
		{`count(.//i)`, `2`},
		{`count(descendant-or-self::node())`, `4`},
		{`i[1]/.. is .`, `true`},
		{`i[2] >> i[1]`, `true`},
		{`string(.)`, `"x"`},
		{`empty(document-uri(root()))`, `true`},
		{`path(i[2])`, `"Q{http://www.w3.org/2005/xpath-functions}root()/Q{}i[2]"`},
	} {
		if got := show(evalAt(t, root, tc.src)); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.src, got, tc.want)
		}
	}
	for _, src := range []string{`/`, `/r`, `//i`, `i[1][/]`} {
		e, err := Compile(src, CompileOptions{})
		must(err)
		if _, err := e.Evaluate(context.Background(), root, EvalOptions{}); code(err) != "XPDY0050" {
			t.Errorf("%s: got %v, want XPDY0050", src, err)
		}
	}
	// at the top exactly one element and nothing else
	for name, build := range map[string]func(b *Builder){
		"empty": func(b *Builder) {},
		"two elements": func(b *Builder) {
			b.StartElement("", "a", "", nil)
			b.EndElement()
			b.StartElement("", "b", "", nil)
			b.EndElement()
		},
		"comment": func(b *Builder) { b.Comment("c"); b.StartElement("", "a", "", nil); b.EndElement() },
	} {
		b := NewBuilder(BuildOptions{ElementRoot: true})
		build(b)
		if _, err := b.Document(); code(err) != CodeBuild {
			t.Errorf("%s: got %v, want %s", name, err, CodeBuild)
		}
	}
}
