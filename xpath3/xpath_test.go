package xpath3

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const sampleXML = `<?xml version="1.0"?>
<!-- top --><doc xmlns:p="urn:p" xml:lang="en"><a id="1" p:x="px">one</a><a id="2">two<b>bee</b></a><p:c>3</p:c><?pi data?><e/></doc>`

func sampleDoc(t testing.TB) *Document {
	t.Helper()
	d, err := Parse(strings.NewReader(sampleXML), ParseOptions{URI: "http://example.org/doc.xml"})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// show zapisuje wynik w postaci porównywanej w testach: elementy oddzielone spacją, napisy w cudzysłowach,
// węzły jako rodzaj i nazwa albo wartość.
func show(s Sequence) string {
	parts := make([]string, len(s))
	for i, it := range s {
		switch v := it.(type) {
		case Atomic:
			switch {
			case v.Type().isStringLike():
				parts[i] = `"` + v.String() + `"`
			case v.Type() == TypeInteger || v.Type() == TypeBoolean:
				parts[i] = v.String()
			default:
				parts[i] = v.Type().Local() + "(" + v.String() + ")"
			}
		case *Node:
			switch v.Kind() {
			case KindElement:
				parts[i] = "<" + v.QName() + ">"
			case KindAttribute:
				parts[i] = "@" + v.QName() + "=" + v.Value()
			case KindDocument:
				parts[i] = "document"
			default:
				parts[i] = v.Kind().String() + "(" + v.Value() + ")"
			}
		case *Map:
			parts[i] = "map"
		case *Array:
			parts[i] = "array"
		default:
			parts[i] = "function"
		}
	}
	return strings.Join(parts, " ")
}

var ns = Namespaces{"p": "urn:p"}

func eval(t testing.TB, d *Document, src string) (string, error) {
	t.Helper()
	e, err := Compile(src, CompileOptions{Namespaces: ns})
	if err != nil {
		return "", err
	}
	v, err := e.Evaluate(context.Background(), d.Root(), EvalOptions{})
	if err != nil {
		return "", err
	}
	return show(v), nil
}

// REQ: XP-001 XP-002 XP-003 XP-004 XP-005 XP-006 XP-007 XP-008
// REQ: FO-001 FO-002 FO-003 FO-004 FO-005 FO-006 FO-008 FO-009 FO-010 XDM-008
func TestExpressions(t *testing.T) {
	d := sampleDoc(t)
	for _, tc := range []struct{ src, want string }{
		// literały i arytmetyka
		{`1 + 2 * 3`, `7`},
		{`7 idiv 2, 7 mod 2, -7 idiv 2, -7 mod 2`, `3 1 -3 -1`},
		{`1 div 4`, `decimal(0.25)`},
		{`6 div 3`, `decimal(2)`},
		{`1 div 3`, `decimal(0.333333333333333333)`},
		{`1.5 + 1.5`, `decimal(3)`},
		{`1e0 div 3`, `double(0.3333333333333333)`},
		{`1e21, 1.5e-7, 1e6, 123456.789e0, -0e0, 0.1e0 + 0.2e0`, `double(1.0E21) double(1.5E-7) double(1.0E6) double(123456.789) double(-0) double(0.30000000000000004)`},
		{`9223372036854775807 + 1`, `9223372036854775808`},
		{`9223372036854775807 * 9223372036854775807`, `85070591730234615847396907784232501249`},
		{`-(5)`, `-5`},
		{`--5, - - 5, +-+5`, `5 5 -5`},
		{`"a" || "b" || 1`, `"ab1"`},
		{`'it''s', "say ""x"""`, `"it's" "say "x""`},
		{`(: comment (: nested :) :) 1`, `1`},
		// sekwencje, zakresy, pętle
		{`(1, (2, 3), ())`, `1 2 3`},
		{`1 to 5`, `1 2 3 4 5`},
		{`5 to 1`, ``},
		{`for $i in 1 to 3, $j in ("a", "b") return concat($i, $j)`, `"1a" "1b" "2a" "2b" "3a" "3b"`},
		{`let $x := 2, $y := $x * 3 return $x + $y`, `8`},
		{`some $x in (1, 2, 3) satisfies $x gt 2`, `true`},
		{`every $x in (1, 2, 3) satisfies $x gt 2`, `false`},
		{`if (()) then "t" else "f"`, `"f"`},
		{`(1 to 10)[. mod 2 = 0]`, `2 4 6 8 10`},
		{`(1 to 10)[3]`, `3`},
		{`(1 to 10)[position() gt 8]`, `9 10`},
		{`(1 to 10)[last()]`, `10`},
		{`(1 to 3) ! (. * 2)`, `2 4 6`},
		// porównania
		{`1 = (1, 2), (1, 2) != (1, 2), () = 1`, `true true false`},
		{`1 eq 1.0, 1 lt 2e0, "a" lt "b", () eq 1`, `true true true`},
		{`true() and false(), true() or error()`, `false true`},
		{`xs:untypedAtomic("1") = 1, xs:untypedAtomic("a") = "a"`, `true true`},
		// typy
		{`1 instance of xs:integer, 1 instance of xs:decimal, 1.0 instance of xs:integer`, `true true false`},
		{`(1, 2) instance of xs:integer+, () instance of empty-sequence(), () instance of xs:integer`, `true true false`},
		{`"1" cast as xs:integer, "1.50" cast as xs:decimal, 1 cast as xs:string`, `1 decimal(1.5) "1"`},
		{`"x" castable as xs:integer, "1" castable as xs:integer, () castable as xs:integer?`, `false true true`},
		{`xs:double("INF"), xs:float("1.1"), xs:boolean("1"), xs:integer(3.7)`, `double(INF) float(1.1) true 3`},
		{`xs:hexBinary("0aFF"), xs:base64Binary("AQID") cast as xs:hexBinary`, `hexBinary(0AFF) hexBinary(010203)`},
		{`xs:byte(127), xs:unsignedByte("255"), xs:NCName(" a ")`, `byte(127) unsignedByte(255) "a"`},
		{`5 treat as xs:integer`, `5`},
		{`xs:QName("p:c") eq QName("urn:p", "x:c")`, `true`},
		// ścieżki
		{`/doc/a`, `<a> <a>`},
		{`/doc/a[2]/b`, `<b>`},
		{`//b/..`, `<a>`},
		{`/doc/a/@id`, `@id=1 @id=2`},
		{`/doc/a/@p:x, /doc/a/@*:x, /doc/a/@p:*`, `@p:x=px @p:x=px @p:x=px`},
		{`/doc/p:c, /doc/Q{urn:p}c, /doc/*:c`, `<p:c> <p:c> <p:c>`},
		{`/doc/*`, `<a> <a> <p:c> <e>`},
		{`/doc/node()[last()]`, `<e>`},
		{`/doc/processing-instruction(), /doc/processing-instruction("pi"), /doc/processing-instruction(x)`, `processing-instruction(data) processing-instruction(data)`},
		{`/comment(), //text()`, `comment( top ) text(one) text(two) text(bee) text(3)`},
		{`//b/ancestor::*`, `<doc> <a>`},
		{`//b/ancestor::*[1]`, `<a>`},
		{`//b/ancestor-or-self::node()`, `document <doc> <a> <b>`},
		{`//b/preceding::*, //b/following::*`, `<a> <p:c> <e>`},
		{`/doc/a[1]/following-sibling::*, /doc/e/preceding-sibling::*[1]`, `<a> <p:c> <e> <p:c>`},
		{`/doc/a[1]/@id/following::*[1]`, `<a>`},
		{`//b/(.. | .)`, `<a> <b>`},
		{`(/doc/a | /doc/e) intersect /doc/a, /doc/* except /doc/a`, `<a> <a> <p:c> <e>`},
		{`/doc/a[@id = "2"] is /doc/a[2], /doc/a[1] << /doc/a[2], /doc/a[1] >> /doc/a[2]`, `true true false`},
		{`/doc/a/string()`, `"one" "twobee"`},
		{`/doc/a/(@id + 1)`, `double(2) double(3)`},
		{`count(//node()), count(//@*), count(/doc/namespace::*)`, `12 4 2`},
		{`/doc/element(a)[1], /doc/element(*)[3], /doc/a[1]/attribute(id), /doc/a[1]/attribute()`, `<a> <p:c> @id=1 @id=1 @p:x=px`},
		{`. instance of document-node(), . instance of document-node(element(doc)), /doc instance of element(doc, xs:untyped)`, `true true true`},
		{`/doc/a[1]/@id instance of attribute(*, xs:untypedAtomic), /doc/a[1] instance of element(*, xs:string)`, `true false`},
		// funkcje
		{`string-join(("a", "b", "c"), "-"), concat("a", 1, ())`, `"a-b-c" "a1"`},
		{`substring("12345", 2, 3), substring("12345", 0), substring("12345", 1.5, 2.6), substring("12345", -1, 3)`, `"234" "12345" "234" "1"`},
		{`string-length("żółw"), upper-case("abc"), lower-case("ABC"), translate("bar", "abc", "AB")`, `4 "ABC" "abc" "BAr"`},
		{`normalize-space("  a   b "), contains("abc", "b"), starts-with("abc", "ab"), ends-with("abc", "bc")`, `"a b" true true true`},
		{`substring-before("a=b", "="), substring-after("a=b", "=")`, `"a" "b"`},
		{`abs(-2), abs(-2.5), ceiling(1.2), floor(-1.2), round(2.5), round(-2.5), round(1.125, 2), round-half-to-even(2.5), round(1234, -2)`, `2 decimal(2.5) decimal(2) decimal(-2) decimal(3) decimal(-2) decimal(1.13) decimal(2) 1200`},
		{`sum((1, 2, 3)), sum(()), avg((1, 2)), min((3, 1, 2)), max(("a", "c", "b")), max((1, 2.5e0))`, `6 0 decimal(1.5) 1 "c" double(2.5)`},
		{`distinct-values((1, 1.0, "a", "a", 2)), index-of((1, 2, 1), 1)`, `1 "a" 2 1 3`},
		{`reverse(1 to 3), subsequence(1 to 5, 2, 3), insert-before((1, 2), 2, 9), remove((1, 2, 3), 2), head(1 to 3), tail(1 to 3)`, `3 2 1 2 3 4 1 9 2 1 3 1 2 3`},
		{`deep-equal(/doc/a[1], /doc/a[1]), deep-equal(/doc/a[1], /doc/a[2]), deep-equal((1, "a"), (1.0, "a"))`, `true false true`},
		{`name(/doc/p:c), local-name(/doc/p:c), namespace-uri(/doc/p:c), node-name(/doc/p:c)`, `"p:c" "c" "urn:p" QName(p:c)`},
		{`/doc/a[1]/path(), path(/doc/a[2]/@id), path(/)`, `"/Q{}doc[1]/Q{}a[1]" "/Q{}doc[1]/Q{}a[2]/@id" "/"`},
		{`lang("en", /doc/a[1]), /doc/lang("EN"), root(//b) is /, has-children(/doc/e)`, `true true true false`},
		{`number("12"), number("x"), number(())`, `double(12) double(NaN) double(NaN)`},
		{`boolean("a"), not(0), boolean(/doc)`, `true true true`},
		{`string-to-codepoints("ab"), codepoints-to-string((99, 100))`, `97 98 "cd"`},
		{`tokenize(" a  b "), encode-for-uri("a b/ż")`, `"a" "b" "a%20b%2F%C5%BC"`},
		{`in-scope-prefixes(/doc), namespace-uri-for-prefix("p", /doc)`, `"p" "xml" "urn:p"`},
		{`data(/doc/a[1]/@id) instance of xs:untypedAtomic, document-uri(/)`, `true "http://example.org/doc.xml"`},
		// funkcje wyższego rzędu, mapy, tablice
		{`let $f := function($x as xs:integer) as xs:integer { $x * 2 } return $f(21)`, `42`},
		{`let $n := 10, $f := function($x) { $x + $n } return (1, 2) ! $f(.)`, `11 12`},
		{`let $f := abs#1 return $f(-3)`, `3`},
		{`let $f := substring(?, 2) return $f("abc")`, `"bc"`},
		{`"abc" => upper-case() => substring(2)`, `"BC"`},
		{`(1 to 3)[position#0() = 2]`, `2`},
		{`map { "a": 1, "b": (2, 3) }?b, map { 1: "x" }(1), map { "a": 1 }?*`, `2 3 "x" 1`},
		{`[1, (2, 3), 4](2), [1, 2, 3]?3, array { 1 to 3 }?*, [(1, 2), 3]?*`, `2 3 3 1 2 3 1 2 3`},
		{`(map { "a": [10, 20] })?a?2`, `20`},
		{`map { "a": 1 } instance of map(xs:string, xs:integer), [1, 2] instance of array(xs:integer), abs#1 instance of function(*)`, `true true true`},
		{`data([1, [2, 3]])`, `1 2 3`},
	} {
		got, err := eval(t, d, tc.src)
		if err != nil {
			t.Errorf("%s: %v", tc.src, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s\n got  %s\n want %s", tc.src, got, tc.want)
		}
	}
}

// REQ: API-002 XP-010 XP-009
func TestErrors(t *testing.T) {
	d := sampleDoc(t)
	for _, tc := range []struct{ src, code string }{
		{`1 +`, "XPST0003"},
		{`1 2`, "XPST0003"},
		{`"abc`, "XPST0003"},
		{`(: open`, "XPST0003"},
		{`1div 2`, "XPST0003"},
		{`$x`, "XPST0008"},
		{`q:a`, "XPST0081"},
		{`nosuch()`, "XPST0017"},
		{`abs(1, 2)`, "XPST0017"},
		{`1 instance of xs:nosuch`, "XPST0051"},
		{`1 cast as xs:nosuch`, "XQST0052"},
		{`1 cast as xs:anyAtomicType`, "XPST0080"},
		{`1 + "a"`, "XPTY0004"},
		{`(1, 2) + 1`, "XPTY0004"},
		{`1 eq "a"`, "XPTY0004"},
		{`abs("a")`, "XPTY0004"},
		{`1/a`, "XPTY0019"},
		{`/doc/(a, 1)`, "XPTY0018"},
		{`(1)/a`, "XPTY0019"},
		{`1 idiv 0`, "FOAR0001"},
		{`1 div 0`, "FOAR0001"},
		{`1.0 mod 0`, "FOAR0001"},
		{`"x" cast as xs:integer`, "FORG0001"},
		{`xs:double("NaN") cast as xs:integer`, "FOCA0002"},
		{`boolean((1, 2))`, "FORG0006"},
		{`error()`, "FOER0000"},
		{`error(QName("urn:x", "x:E1"), "msg")`, "E1"},
		{`exactly-one(())`, "FORG0005"},
		{`"a" treat as xs:integer`, "XPDY0050"},
		{`[1, 2](3)`, "FOAY0001"},
		{`map { "a": 1, "a": 2 }`, "XQDY0137"},
		{`string(abs#1)`, "FOTY0014"},
		{`data(abs#1)`, "FOTY0013"},
		{`compare("a", "b", "urn:nosuch")`, "FOCH0002"},
		{`codepoints-to-string(0)`, "FOCH0001"},
		{`/doc/schema-element(a)`, "XPST0008"},
	} {
		_, err := eval(t, d, tc.src)
		x, ok := err.(*Error)
		if !ok {
			t.Errorf("%s: got %v, want an *Error with code %s", tc.src, err, tc.code)
			continue
		}
		if x.Code != tc.code {
			t.Errorf("%s: got %s (%s), want %s", tc.src, x.Code, x.Message, tc.code)
		}
	}
}

// REQ: XP-011
func TestNamespaceAxisOption(t *testing.T) {
	for _, src := range []string{"namespace::*", "//*/namespace::x", "namespace-node()"} {
		for _, mode := range []NamespaceAxis{NamespaceAxisDefault, NamespaceAxisOn} {
			if _, err := Compile(src, CompileOptions{NamespaceAxis: mode}); err != nil {
				t.Errorf("%q with mode %d: %v", src, mode, err)
			}
		}
		_, err := Compile(src, CompileOptions{NamespaceAxis: NamespaceAxisOff})
		var x *Error
		if !errors.As(err, &x) || x.Code != "XPST0010" {
			t.Errorf("%q with the axis off: got %v, want XPST0010", src, err)
		}
	}
	if _, err := Compile("child::namespace", CompileOptions{NamespaceAxis: NamespaceAxisOff}); err != nil {
		t.Errorf("an element named namespace: %v", err)
	}
}
