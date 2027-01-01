package xpath3

import (
	"context"
	"strings"
	"testing"
)

// Tests of docs/adr/0014: functions of the caller in fn, parentless nodes, the default collation, unparsed
// entities, the base URI apart from the document URI and charges to a budget.

// REQ: XP-027
func TestBudgetCharge(t *testing.T) {
	b := NewBudget(EvalOptions{MaxSteps: 100, MaxMemory: 1 << 20})
	if err := b.Charge(60, 400); err != nil {
		t.Fatal(err)
	}
	if b.Steps() != 60 || b.Memory() != 400 {
		t.Errorf("after a charge: %d steps, %d bytes", b.Steps(), b.Memory())
	}
	if err := b.Charge(0, 0); err != nil {
		t.Fatal(err)
	}
	e, _ := Compile(`count(1 to 10)`, CompileOptions{})
	if _, err := e.Evaluate(context.Background(), nil, EvalOptions{Budget: b}); err != nil {
		t.Fatalf("an evaluation within what is left: %v", err)
	}
	if err := b.Charge(1000, 0); code(err) != CodeLimitSteps || !IsLimit(err) {
		t.Errorf("past the step limit: %v", err)
	}
	if _, err := e.Evaluate(context.Background(), nil, EvalOptions{Budget: b}); code(err) != CodeLimitSteps {
		t.Errorf("an evaluation in an exhausted budget: %v", err)
	}
	m := NewBudget(EvalOptions{MaxMemory: 1000})
	if err := m.Charge(0, 1001); code(err) != CodeLimitMemory || !IsLimit(err) {
		t.Errorf("past the memory limit: %v", err)
	}
	// without MaxMemory the memory is not counted
	n := NewBudget(EvalOptions{})
	if err := n.Charge(1, 1<<40); err != nil || n.Memory() != 0 {
		t.Errorf("memory without a limit: %v, %d", err, n.Memory())
	}
}

// REQ: XP-020
func TestLimitsInsideFunctionCall(t *testing.T) {
	// Call.Evaluate with limits of its own: they apply to the nested evaluation only
	inner, _ := Compile(`count(1 to 100000)`, CompileOptions{})
	hostNS := "urn:host"
	var got error
	f := HostFunction{Name: Name{hostNS, "f"}, Call: func(c *Call, _ []Sequence) (Sequence, error) {
		_, got = c.Evaluate(inner, nil, EvalOptions{MaxSequence: 10})
		return Sequence{Integer(1)}, nil
	}}
	e, err := Compile(`h:f()`, CompileOptions{Namespaces: Namespaces{"h": hostNS}, Functions: []HostFunction{f}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Evaluate(context.Background(), nil, EvalOptions{}); err != nil {
		t.Fatal(err)
	}
	if code(got) != CodeLimitSequence {
		t.Errorf("nested evaluation with its own sequence limit: %v", got)
	}
	if got != nil && !strings.Contains(got.Error(), "10") {
		t.Errorf("message: %v", got)
	}
}

// REQ: XP-022
func TestHostFunctionInFn(t *testing.T) {
	current := HostFunction{Name: Name{NamespaceFn, "current"}, Result: mustType(t, "item()?"), Focus: true,
		Call: func(c *Call, _ []Sequence) (Sequence, error) { return Sequence{String("now")}, nil }}
	key2 := HostFunction{Name: Name{NamespaceFn, "key"}, Params: []*SequenceType{mustType(t, "xs:string"), mustType(t, "xs:anyAtomicType*")},
		Call: func(c *Call, a []Sequence) (Sequence, error) {
			return Sequence{String("k:" + a[0][0].(Atomic).String())}, nil
		}}
	opts := CompileOptions{Functions: []HostFunction{current, key2}}
	for _, tc := range []struct{ src, want string }{
		{`current()`, `"now"`},
		{`fn:current()`, `"now"`},
		{`current#0()`, `"now"`},
		{`key('a', 1)`, `"k:a"`},
		{`key('b', ?)(1)`, `"k:b"`},
		{`function-lookup(xs:QName('fn:key'), 2)('c', ())`, `"k:c"`},
	} {
		e, err := Compile(tc.src, opts)
		if err != nil {
			t.Errorf("%s: %v", tc.src, err)
			continue
		}
		v, err := e.Evaluate(context.Background(), nil, EvalOptions{})
		if err != nil {
			t.Errorf("%s: %v", tc.src, err)
			continue
		}
		if got := show(v); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.src, got, tc.want)
		}
	}
	if !HasFunction(Name{NamespaceFn, "current"}, 0, opts) || HasFunction(Name{NamespaceFn, "current"}, 1, opts) {
		t.Error("HasFunction of a host function in fn")
	}
	// replacing a library function, also one of another arity in XPath 2.0 only, is refused
	for _, h := range []HostFunction{
		{Name: Name{NamespaceFn, "count"}, Params: make([]*SequenceType, 1), Call: current.Call},
		{Name: Name{NamespaceFn, "concat"}, Params: make([]*SequenceType, 3), Call: current.Call},
	} {
		if _, err := Compile(`1`, CompileOptions{Functions: []HostFunction{h}}); code(err) != CodeUsage {
			t.Errorf("fn:%s#%d: %v", h.Name.Local, len(h.Params), err)
		}
	}
	// a 3.1 function that XPath 2.0 lacks may come from the caller in the XPath 2.0 mode
	head := HostFunction{Name: Name{NamespaceFn, "head"}, Params: make([]*SequenceType, 1), Call: current.Call}
	if _, err := Compile(`head(1)`, CompileOptions{Language: LanguageXPath20, Functions: []HostFunction{head}}); err != nil {
		t.Errorf("fn:head from the caller in XPath 2.0: %v", err)
	}
	if _, err := Compile(`1`, CompileOptions{Functions: []HostFunction{head}}); code(err) != CodeUsage {
		t.Errorf("fn:head from the caller in XPath 3.1: %v", err)
	}
}

// REQ: XP-026
func TestBaseURIApartFromDocumentURI(t *testing.T) {
	const src = `<r><a xml:base="sub/"><b/></a></r>`
	e, _ := Compile(`string(base-uri(/)), string(document-uri(/)), string(base-uri(/r/a/b)), string(base-uri(/r))`, CompileOptions{})
	for _, tc := range []struct {
		opts ParseOptions
		want string
	}{
		{ParseOptions{URI: "http://x/d.xml"}, `"http://x/d.xml" "http://x/d.xml" "http://x/sub/" "http://x/d.xml"`},
		{ParseOptions{BaseURI: "http://y/t.xsl"}, `"http://y/t.xsl" "" "http://y/sub/" "http://y/t.xsl"`},
		{ParseOptions{URI: "http://x/d.xml", BaseURI: "http://y/t.xsl"}, `"http://y/t.xsl" "http://x/d.xml" "http://y/sub/" "http://y/t.xsl"`},
	} {
		d, err := Parse(strings.NewReader(src), tc.opts)
		if err != nil {
			t.Fatal(err)
		}
		v, err := e.Evaluate(context.Background(), d.Root(), EvalOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if got := show(v); got != tc.want {
			t.Errorf("%+v: got %s, want %s", tc.opts, got, tc.want)
		}
		if d.URI() != tc.opts.URI {
			t.Errorf("%+v: Document.URI() = %q", tc.opts, d.URI())
		}
		if want := strings.Split(tc.want, `"`)[1]; d.BaseURI() != want {
			t.Errorf("%+v: Document.BaseURI() = %q, want %q", tc.opts, d.BaseURI(), want)
		}
	}
}

// REQ: XP-025
func TestUnparsedEntities(t *testing.T) {
	b := NewBuilder(BuildOptions{})
	if err := b.SetUnparsedEntity("pic", "pic.gif", "-//X//pic"); err != nil {
		t.Fatal(err)
	}
	if err := b.SetUnparsedEntity("pic", "other.gif", ""); err != nil {
		t.Fatal(err)
	}
	if err := b.SetUnparsedEntity("logo", "logo.png", ""); err != nil {
		t.Fatal(err)
	}
	if err := b.StartElement("", "r", "", nil); err != nil {
		t.Fatal(err)
	}
	if err := b.EndElement(); err != nil {
		t.Fatal(err)
	}
	d, err := b.Document()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, sys, pub string
		ok             bool
	}{
		{"pic", "pic.gif", "-//X//pic", true},
		{"logo", "logo.png", "", true},
		{"none", "", "", false},
	} {
		sys, pub, ok := d.UnparsedEntity(tc.name)
		if sys != tc.sys || pub != tc.pub || ok != tc.ok {
			t.Errorf("%s: %q %q %v", tc.name, sys, pub, ok)
		}
	}
	if err := NewBuilder(BuildOptions{}).SetUnparsedEntity("", "x", ""); code(err) != CodeBuild {
		t.Errorf("empty name: %v", err)
	}
	// a parsed document has none until goxmlgo can list them (docs/adr/0014 point 5)
	p, _ := Parse(strings.NewReader(`<!DOCTYPE r [<!NOTATION gif SYSTEM "gif"><!ENTITY pic SYSTEM "pic.gif" NDATA gif>]><r/>`), ParseOptions{})
	if _, _, ok := p.UnparsedEntity("pic"); ok {
		t.Log("Parse keeps unparsed entities now: update ADR 0014 point 5 and this test")
	}
}

// REQ: XP-023
func TestParentlessNodes(t *testing.T) {
	const p = "urn:p"
	for _, tc := range []struct {
		kind       Kind
		name       Name
		value      string
		test, want string
	}{
		{KindAttribute, Name{"", "a"}, "1", `name(.), string(.), . instance of attribute(a), root(.) is ., count(..)`, `"a" "1" true true 0`},
		{KindAttribute, Name{p, "x:b"}, "v", `name(.), namespace-uri(.), local-name(.), . instance of attribute(Q{urn:p}b)`, `"x:b" "urn:p" "b" true`},
		{KindText, Name{}, "hi", `string(.), . instance of text(), root(.) is .`, `"hi" true true`},
		{KindText, Name{}, "", `string-length(.), . instance of text(), count(.)`, `0 true 1`},
		{KindComment, Name{}, " c ", `string(.), . instance of comment()`, `" c " true`},
		{KindProcInst, Name{"", "pi"}, "d", `name(.), string(.), . instance of processing-instruction(pi)`, `"pi" "d" true`},
		{KindNamespace, Name{"", "q"}, p, `name(.), string(.), . instance of namespace-node()`, `"q" "urn:p" true`},
		{KindNamespace, Name{}, p, `name(.), string(.)`, `"" "urn:p"`},
	} {
		n, err := NewNode(tc.kind, tc.name, tc.value, BuildOptions{})
		if err != nil {
			t.Fatalf("%v %v: %v", tc.kind, tc.name, err)
		}
		if n.Parent() != nil {
			t.Errorf("%v: has a parent", tc.kind)
		}
		e, err := Compile(tc.test, CompileOptions{})
		if err != nil {
			t.Fatal(err)
		}
		v, err := e.Evaluate(context.Background(), n, EvalOptions{})
		if err != nil {
			t.Errorf("%v %s: %v", tc.kind, tc.test, err)
			continue
		}
		if got := show(v); got != tc.want {
			t.Errorf("%v %s = %s, want %s", tc.kind, tc.test, got, tc.want)
		}
		slash, _ := Compile(`/`, CompileOptions{})
		if _, err := slash.Evaluate(context.Background(), n, EvalOptions{}); code(err) != "XPDY0050" {
			t.Errorf("%v: / gives %v", tc.kind, err)
		}
	}
	// two parentless namespace nodes with the same prefix are different nodes
	a, _ := NewNode(KindNamespace, Name{"", "q"}, p, BuildOptions{})
	b, _ := NewNode(KindNamespace, Name{"", "q"}, p, BuildOptions{})
	if Same(a, b) || !Same(a, a) {
		t.Error("Same on parentless namespace nodes")
	}
	for _, bad := range []struct {
		kind  Kind
		name  Name
		value string
	}{
		{KindElement, Name{"", "e"}, ""},
		{KindDocument, Name{}, ""},
		{KindAttribute, Name{}, "v"},
		{KindAttribute, Name{"", "x:b"}, "v"},
		{KindText, Name{"", "t"}, "v"},
		{KindProcInst, Name{"", "xml"}, ""},
		{KindProcInst, Name{p, "pi"}, ""},
		{KindNamespace, Name{"", "q"}, ""},
	} {
		if _, err := NewNode(bad.kind, bad.name, bad.value, BuildOptions{}); code(err) != CodeBuild {
			t.Errorf("NewNode(%v, %v, %q): %v", bad.kind, bad.name, bad.value, err)
		}
	}
	if _, err := NewNode(KindText, Name{}, "long", BuildOptions{MaxText: 3}); code(err) != CodeLimitText {
		t.Errorf("MaxText: %v", err)
	}
	// Builder.Copy puts them into a tree
	bld := NewBuilder(BuildOptions{})
	_ = bld.StartElement("", "r", "", nil)
	at, _ := NewNode(KindAttribute, Name{"", "a"}, "1", BuildOptions{})
	tx, _ := NewNode(KindText, Name{}, "t", BuildOptions{})
	cm, _ := NewNode(KindComment, Name{}, "c", BuildOptions{})
	for _, n := range []*Node{at, tx, cm} {
		if err := bld.Copy(n); err != nil {
			t.Fatal(err)
		}
	}
	_ = bld.EndElement()
	d, err := bld.Document()
	if err != nil {
		t.Fatal(err)
	}
	if got := showAt(t, d.Root(), `serialize(/)`); got != `<r a="1">t<!--c--></r>` {
		t.Errorf("copied into a tree: %s", got)
	}
}

// REQ: XP-024
func TestDefaultCollation(t *testing.T) {
	const ci = "http://www.w3.org/2005/xpath-functions/collation/html-ascii-case-insensitive"
	cases := []struct{ src, codepoint, ascii string }{
		{`'GREEN' = 'green'`, `false`, `true`},
		{`'GREEN' eq 'green'`, `false`, `true`},
		{`'a' lt 'B'`, `false`, `true`},
		{`xs:untypedAtomic('ABC') = 'abc'`, `false`, `true`},
		{`('x', 'GREEN') != 'green'`, `true`, `true`},
		{`xs:anyURI('HTTP://A') = 'http://a'`, `false`, `true`},
		{`compare('A', 'a')`, `-1`, `0`},
		{`count(distinct-values(('a', 'A', 'b')))`, `3`, `2`},
		{`index-of(('a', 'A', 'b'), 'a')`, `1`, `1 2`},
		{`contains('ABC', 'b'), starts-with('ABC', 'a'), ends-with('ABC', 'c')`, `false false false`, `true true true`},
		{`substring-before('xAy', 'a'), substring-after('xAy', 'a')`, `"" ""`, `"x" "y"`},
		{`min(('b', 'A')), max(('b', 'C'))`, `"A" "b"`, `"A" "C"`},
		{`sort(('b', 'C', 'a'))`, `"C" "a" "b"`, `"a" "b" "C"`},
		{`deep-equal(('A', 'b'), ('a', 'B'))`, `false`, `true`},
		{`1 = 1.0, 'a' = 'a'`, `true true`, `true true`},
		{`compare('A', 'a', 'http://www.w3.org/2005/xpath-functions/collation/codepoint')`, `-1`, `-1`},
	}
	for _, tc := range cases {
		for _, run := range []struct {
			coll, want string
		}{{"", tc.codepoint}, {collationCodepoint, tc.codepoint}, {ci, tc.ascii}} {
			for _, fold := range []bool{true, false} {
				e, err := compile(tc.src, CompileOptions{DefaultCollation: run.coll}, fold)
				if err != nil {
					t.Fatalf("%s: %v", tc.src, err)
				}
				v, err := e.Evaluate(context.Background(), nil, EvalOptions{})
				if err != nil {
					t.Errorf("%s (%s): %v", tc.src, run.coll, err)
					continue
				}
				if got := show(v); got != run.want {
					t.Errorf("%s with default %q, folding %v: %s, want %s", tc.src, run.coll, fold, got, run.want)
				}
			}
		}
	}
	for coll, want := range map[string]string{"": collationCodepoint, ci: ci} {
		e, _ := Compile(`default-collation()`, CompileOptions{DefaultCollation: coll})
		v, _ := e.Evaluate(context.Background(), nil, EvalOptions{})
		if got := show(v); got != `"`+want+`"` {
			t.Errorf("default-collation() with %q: %s", coll, got)
		}
	}
	if _, err := Compile(`1`, CompileOptions{DefaultCollation: "urn:no-such-collation"}); code(err) != "FOCH0002" {
		t.Errorf("unknown collation: %v", err)
	}
	// a relative URI is resolved against the base URI
	if _, err := Compile(`1`, CompileOptions{DefaultCollation: "html-ascii-case-insensitive", BaseURI: "http://www.w3.org/2005/xpath-functions/collation/"}); err != nil {
		t.Errorf("relative collation: %v", err)
	}
	// on nodes: the comparison of an attribute with a string
	d := doc(t, `<r a="GREEN"/>`)
	e, _ := Compile(`/r[@a = 'green']`, CompileOptions{DefaultCollation: ci})
	if v, err := e.Evaluate(context.Background(), d.Root(), EvalOptions{}); err != nil || len(v) != 1 {
		t.Errorf("/r[@a = 'green']: %v, %v", v, err)
	}
}
