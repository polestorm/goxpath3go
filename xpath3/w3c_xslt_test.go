package xpath3

import (
	"context"
	"testing"
)

// Differences found by the W3C XSLT 3.0 suite in goxslt3go (2026-12-30), checked against the Recommendations.

func evalNS(t *testing.T, src string, ns Namespaces) (Sequence, error) {
	t.Helper()
	e, err := Compile(src, CompileOptions{Namespaces: ns})
	if err != nil {
		return nil, err
	}
	return e.Evaluate(context.Background(), nil, EvalOptions{})
}

// REQ: XP-003
func TestUntypedAtomicEqualsQName(t *testing.T) {
	// xslt30-test choose-0106: the prefix is resolved with the statically known namespaces (F&O 3.1, 19.2)
	for _, uri := range []string{"http://uri.one/", "http://uri.three/"} {
		v, err := evalNS(t, `xs:untypedAtomic('my:problem') = QName('http://uri.three/', 'problem')`, Namespaces{"my": uri})
		if err != nil {
			t.Fatal(err)
		}
		if got, want := v[0].(Atomic).Bool(), uri == "http://uri.three/"; got != want {
			t.Errorf("my=%s: got %v, want %v", uri, got, want)
		}
		v, err = evalNS(t, `QName('http://uri.three/', 'problem') != xs:untypedAtomic('my:problem')`, Namespaces{"my": uri})
		if err != nil {
			t.Fatal(err)
		}
		if got, want := v[0].(Atomic).Bool(), uri != "http://uri.three/"; got != want {
			t.Errorf("my=%s, !=: got %v, want %v", uri, got, want)
		}
	}
	_, err := evalNS(t, `xs:untypedAtomic('nope:problem') = QName('u', 'problem')`, nil)
	if x, ok := err.(*Error); !ok || x.Code != "FONS0004" {
		t.Errorf("unbound prefix: got %v, want FONS0004", err)
	}
}

// REQ: XP-004
func TestElementTestSubtypes(t *testing.T) {
	// xslt30-test higher-order-functions-034; XPath 3.1, 2.5.6.2, rules 13-18
	const f = `function($x as xs:long, $y as xs:NCName) as element(e)? {()} instance of function(xs:long, xs:NCName) as `
	for _, tc := range []struct {
		typ  string
		want bool
	}{
		{"element()", false},
		{"element()+", false},
		{"element()?", true},
		{"element()*", true},
		{"element(e)*", true},
		{"element(e, xs:anyType)*", false},
		{"element(*, xs:anyType)?", false},
		{"element(*, xs:untyped)?", false},
		{"element(e, xs:anyType?)*", true},
		{"element(*, xs:anyType?)?", true},
		{"element(f)?", false},
	} {
		v, err := evalNS(t, f+tc.typ, nil)
		if err != nil {
			t.Fatalf("%s: %v", tc.typ, err)
		}
		if got := v[0].(Atomic).Bool(); got != tc.want {
			t.Errorf("element(e)? as %s: got %v, want %v", tc.typ, got, tc.want)
		}
	}
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"element(*, xs:untyped)", "element(*, xs:anyType)", true},
		{"element(e, xs:untyped)", "element(*, xs:anyType)", true},
		{"element(e, xs:untyped)", "element(e)", true},
		{"element(e, xs:untyped)", "element(e, xs:anyType?)", true},
		{"element(e, xs:untyped?)", "element(e, xs:anyType)", false},
		{"element(e, xs:untyped?)", "element(*, xs:anyType?)", true},
		{"element(*, xs:anyType)", "element(*, xs:untyped)", false},
		{"element(e, xs:anyType)", "element(e)", true},
		{"element(e)", "element(e, xs:anyType?)", true},
		{"element(e, xs:anyType?)", "element(e)", true},
		{"element(e)", "element(*)", true},
		{"attribute(a, xs:untypedAtomic)", "attribute(*, xs:anyAtomicType)", true},
		{"attribute(a)", "attribute(*, xs:untypedAtomic)", false},
		{"attribute(a)", "attribute(a, xs:anySimpleType)", true},
		{"document-node(element(e, xs:untyped))", "document-node(element(*, xs:anyType))", true},
		{"document-node(element(e))", "document-node(element(*, xs:untyped))", false},
	} {
		src := `function() as ` + tc.a + ` {error()} instance of function() as ` + tc.b
		v, err := evalNS(t, src, nil)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if got := v[0].(Atomic).Bool(); got != tc.want {
			t.Errorf("%s subtype of %s: got %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func serializeOf(t *testing.T, src string) string {
	t.Helper()
	v, err := evalNS(t, src, nil)
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	return v[0].(Atomic).String()
}

// REQ: FO-021 FO-022
func TestSerializeW3CXSLT(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"output-0311", `serialize(parse-xml('<a/>'), map{'doctype-public':'ABC''DEF', 'doctype-system':'ABC"DEF'})`,
			`<!DOCTYPE a PUBLIC "ABC'DEF" 'ABC"DEF'><a/>`},
		{"output-0115", `serialize(parse-xml('<e>foo &#xAA; bar</e>'), map{'encoding':'US-ASCII','cdata-section-elements':QName('','e')})`,
			`<e><![CDATA[foo ]]>&#xAA;<![CDATA[ bar]]></e>`},
		{"cdata-only-unencodable", `serialize(parse-xml('<e>&#xAA;&#xAB;</e>'), map{'encoding':'US-ASCII','cdata-section-elements':QName('','e')})`,
			`<e>&#xAA;&#xAB;</e>`},
		{"cdata-utf8", `serialize(parse-xml('<e>foo &#xAA; bar</e>'), map{'cdata-section-elements':QName('','e')})`,
			"<e><![CDATA[foo \u00aa bar]]></e>"},
		{"character-map-009", `serialize(parse-xml('<html><body><a href="z-l.html">z</a></body></html>'), map{'method':'html','use-character-maps':map{'z':'[Z]'}})`,
			`<!DOCTYPE html><html><body><a href="z-l.html">[Z]</a></body></html>`},
		{"character-map-uri-off", `serialize(parse-xml('<html><body><a href="z-l.html">z</a></body></html>'), map{'method':'html','escape-uri-attributes':false(),'use-character-maps':map{'z':'[Z]'}})`,
			`<!DOCTYPE html><html><body><a href="[Z]-l.html">[Z]</a></body></html>`},
		{"output-0602", `serialize(parse-xml('<html xmlns="http://www.w3.org/1999/xhtml"><body><svg:svg xmlns:svg="http://www.w3.org/2000/svg"><svg:g/></svg:svg></body></html>'), map{'method':'html','html-version':5})`,
			`<!DOCTYPE html><html xmlns="http://www.w3.org/1999/xhtml"><body><svg xmlns="http://www.w3.org/2000/svg"><g/></svg></body></html>`},
		// the prefix left out on the unprefixed math is declared again where a descendant attribute uses it
		{"output-0603b", `serialize(parse-xml('<body><m:math xmlns:m="http://www.w3.org/1998/Math/MathML"><mi xmlns="http://www.w3.org/1998/Math/MathML" m:att="1">a</mi><mi m:b="2" xmlns="http://www.w3.org/1998/Math/MathML"><mn m:c="3"/></mi></m:math></body>'), map{'method':'html','html-version':5})`,
			`<body><math xmlns="http://www.w3.org/1998/Math/MathML"><mi xmlns="http://www.w3.org/1998/Math/MathML" xmlns:m="http://www.w3.org/1998/Math/MathML" m:att="1">a</mi><mi xmlns="http://www.w3.org/1998/Math/MathML" xmlns:m="http://www.w3.org/1998/Math/MathML" m:b="2"><mn m:c="3"/></mi></math></body>`},
		{"hidden-prefix-redeclared", `serialize(parse-xml('<body><m:math xmlns:m="http://www.w3.org/1998/Math/MathML"><x:y xmlns:x="X" xmlns:m="M" m:a="1"/></m:math></body>'), map{'method':'html','html-version':5})`,
			`<body><math xmlns="http://www.w3.org/1998/Math/MathML"><x:y xmlns:x="X" xmlns:m="M" m:a="1"/></math></body>`},
		{"output-0134", `serialize(parse-xml('<html xmlns="http://www.w3.org/1999/xhtml"><body><br/></body></html>'), map{'method':'xhtml','html-version':5})`,
			`<!DOCTYPE html><html xmlns="http://www.w3.org/1999/xhtml"><body><br /></body></html>`},
		// Serialization 3.1, 10.1.6: a declaration before every node the adaptive method gives to the XML method
		{"output-0721", `serialize(parse-xml('<test>AAA</test>'), map{'method':'adaptive','omit-xml-declaration':false()})`,
			`<?xml version="1.0" encoding="UTF-8"?><test>AAA</test>`},
		{"adaptive-decl-each-node", `serialize((parse-xml('<a/>')/a, 1, [parse-xml('<b/>')/b]), map{'method':'adaptive','omit-xml-declaration':false()})`,
			"<?xml version=\"1.0\" encoding=\"UTF-8\"?><a/>\n1\n[<?xml version=\"1.0\" encoding=\"UTF-8\"?><b/>]"},
		{"adaptive-decl-default", `serialize(parse-xml('<test>AAA</test>'), map{'method':'adaptive'})`,
			`<test>AAA</test>`},
	} {
		if got := serializeOf(t, tc.src); got != tc.want {
			t.Errorf("%s:\n got %s\nwant %s", tc.name, got, tc.want)
		}
	}
}
