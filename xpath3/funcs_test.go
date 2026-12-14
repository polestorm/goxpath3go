package xpath3

import (
	"context"
	"strings"
	"testing"
)

const idsXML = `<!DOCTYPE r [<!ATTLIST e i ID #IMPLIED r IDREFS #IMPLIED>]>
<r xml:base="http://example.org/base/"><e i="a" r="b c">A</e><e i="b" xml:base="sub/x.xml">B</e><e xml:id="c" r="a">C</e></r>`

type row struct{ src, want string }

func runRows(t *testing.T, d *Document, opts CompileOptions, rows []row) {
	t.Helper()
	for _, tc := range rows {
		e, err := Compile(tc.src, opts)
		if err != nil {
			t.Errorf("%s: %v", tc.src, err)
			continue
		}
		var item Item
		if d != nil {
			item = d.Root()
		}
		v, err := e.Evaluate(context.Background(), item, EvalOptions{})
		got := show(v)
		if err != nil {
			got = "error " + code(err)
		}
		if got != tc.want {
			t.Errorf("%s\n got  %s\n want %s", tc.src, got, tc.want)
		}
	}
}

// REQ: FO-001 FO-002
func TestAccessorsAndNumbers(t *testing.T) {
	runRows(t, sampleDoc(t), CompileOptions{Namespaces: ns}, []row{
		{`node-name(/doc/p:c), node-name(/doc/a[1]/@p:x), node-name(/)`, `QName(p:c) QName(p:x)`},
		{`string(/doc/a[2]), data(/doc/a[1]/@id) instance of xs:untypedAtomic`, `"twobee" true`},
		{`nilled(/doc), nilled(/doc/a[1]/@id)`, `false`},
		{`base-uri(/), document-uri(/), base-uri(/doc/a[1]/@id)`, `"http://example.org/doc.xml" "http://example.org/doc.xml" "http://example.org/doc.xml"`},
		{`error()`, `error FOER0000`},
		{`error(QName("urn:e", "e:boom"), "x")`, `error boom`},
		{`trace(1 to 2, "label")`, `1 2`},
		{`abs(-2.5), ceiling(2.1), floor(-2.1), round(2.5), round(-2.5), round(2.45, 1)`, `decimal(2.5) decimal(3) decimal(-3) decimal(3) decimal(-2) decimal(2.5)`},
		{`round-half-to-even(2.5), round-half-to-even(3.5), round-half-to-even(2.345, 2)`, `decimal(2) decimal(4) decimal(2.34)`},
		{`round(xs:double("NaN")), round(-0.4e0) eq 0, abs(xs:float(-1))`, `double(NaN) true float(1)`},
		{`number("12"), number("x"), number(())`, `double(12) double(NaN) double(NaN)`},
		{`10 div 4, 10 idiv 4, 10 mod 4, 1 div 3`, `decimal(2.5) 2 2 decimal(0.333333333333333333)`},
		{`2 div 3, 1e0 div 0, -1e0 div 0, 0e0 div 0`, `decimal(0.666666666666666667) double(INF) double(-INF) double(NaN)`},
		{`1 div 0`, `error FOAR0001`},
		{`1 idiv 0`, `error FOAR0001`},
		{`1e0 idiv 0`, `error FOAR0001`},
		{`9223372036854775807 + 1, 2 * 4611686018427387904 * 4`, `9223372036854775808 36893488147419103232`},
		{`0.1 + 0.2 eq 0.3, 0.1e0 + 0.2e0 eq 0.3e0`, `true false`},
		{`math:pi() gt 3.14, math:sqrt(16), math:pow(2, 10), math:exp(0), math:log10(1000)`, `true double(4) double(1024) double(1) double(3)`},
		{`math:sin(0), math:cos(0), math:atan2(0e0, -1e0) eq math:pi(), math:log(()), math:sqrt(-1)`, `double(0) double(1) true double(NaN)`},
	})
}

// REQ: FO-003 FO-004
func TestStringsAndNames(t *testing.T) {
	runRows(t, sampleDoc(t), CompileOptions{Namespaces: ns, BaseURI: "http://example.org/dir/file.xml"}, []row{
		{`codepoints-to-string((104, 105)), string-to-codepoints("hé")`, `"hi" 104 233`},
		{`codepoints-to-string(0)`, `error FOCH0001`},
		{`compare("a", "b"), compare("b", "a"), compare("a", "a"), compare((), "a")`, `-1 1 0`},
		{`compare("A", "a", "http://www.w3.org/2005/xpath-functions/collation/html-ascii-case-insensitive")`, `0`},
		{`compare("a", "b", "http://www.w3.org/2013/collation/UCA?lang=en")`, `-1`},
		{`compare("a", "b", "http://www.w3.org/2013/collation/UCA?lang=en;fallback=no")`, `error FOCH0002`},
		{`compare("a", "b", "urn:unknown")`, `error FOCH0002`},
		{`codepoint-equal("a", "a"), codepoint-equal("a", ())`, `true`},
		{`concat("a", 1, (), true()), string-join(("a", "b"), "-"), string-join(1 to 3)`, `"a1true" "a-b" "123"`},
		{`substring("12345", 2, 3), substring("12345", 0), substring("12345", 1.5, 2.6), substring("12345", -1 div 0e0, 3)`, `"234" "12345" "234" ""`},
		{`string-length("żółw"), string-length(()), normalize-space("  a   b "), upper-case("aż"), lower-case("AŻ")`, `4 0 "a b" "AŻ" "aż"`},
		{`translate("bar", "abc", "ABC"), translate("--aaa--", "abc-", "ABC")`, `"BAr" "AAA"`},
		{`contains("tattoo", "tt"), contains("", ""), starts-with("tattoo", "tat"), ends-with("tattoo", "too")`, `true true true true`},
		{`substring-before("tattoo", "tt"), substring-after("tattoo", "tt"), substring-after("a", "")`, `"ta" "oo" "a"`},
		{`tokenize("  a b   c "), contains-token(("a b", "c"), " b "), contains-token("a", "A")`, `"a" "b" "c" true false`},
		{`resolve-uri("x.xml"), resolve-uri("../y", "http://a/b/c/d"), resolve-uri("?q", "http://a/b"), resolve-uri("http://z/")`, `"http://example.org/dir/x.xml" "http://a/b/y" "http://a/b?q" "http://z/"`},
		{`resolve-uri("g/../h", "http://a/b/c/d;p?q"), resolve-uri("//g", "http://a/b"), resolve-uri("#s", "http://a/b?q")`, `"http://a/b/c/h" "http://g" "http://a/b?q#s"`},
		{`resolve-uri("x", "relative")`, `error FORG0002`},
		{`resolve-uri("%zz", "http://a/")`, `error FORG0002`},
		{`encode-for-uri("a b/ż~"), iri-to-uri("http://a/ż b"), escape-html-uri("a b ż")`, `"a%20b%2F%C5%BC~" "http://a/%C5%BC%20b" "a b %C5%BC"`},
		{`true(), false(), not(()), boolean("a"), boolean(0), boolean(/doc)`, `true false true true false true`},
		{`boolean((1, 2))`, `error FORG0006`},
		{`QName("urn:q", "q:n"), prefix-from-QName(QName("urn:q", "q:n")), local-name-from-QName(QName("", "n")), namespace-uri-from-QName(QName("urn:q", "n"))`, `QName(q:n) "q" "n" "urn:q"`},
		{`resolve-QName("p:z", /doc) eq QName("urn:p", "z"), namespace-uri-for-prefix("p", /doc), in-scope-prefixes(/doc/e) = "xml"`, `true "urn:p" true`},
		{`QName("", "p:n")`, `error FOCA0002`},
	})
}

// REQ: FO-005 FO-006 FO-008
func TestNodesSequencesContext(t *testing.T) {
	runRows(t, sampleDoc(t), CompileOptions{Namespaces: ns, BaseURI: "http://example.org/s"}, []row{
		{`name(/doc/p:c), local-name(/doc/p:c), namespace-uri(/doc/p:c), name(/), /doc/*[3]/name()`, `"p:c" "c" "urn:p" "" "p:c"`},
		{`lang("en", /doc/a[1]), lang("EN-us", /doc), root(/doc/a[1]) is /, has-children(/doc/e), has-children(/doc)`, `true false true false true`},
		{`path(/doc/a[2]/b), path(/doc/a[1]/@id), path(/)`, `"/Q{}doc[1]/Q{}a[2]/Q{}b[1]" "/Q{}doc[1]/Q{}a[1]/@id" "/"`},
		{`outermost(//a | //b)/name(), innermost(//a | //b)/name()`, `"a" "a" "a" "b"`},
		{`empty(()), exists(()), head((1, 2)), tail((1, 2, 3)), reverse(1 to 3)`, `true false 1 2 3 3 2 1`},
		{`insert-before((1, 2), 2, "x"), remove((1, 2, 3), 2), subsequence(1 to 10, 3, 2), subsequence(1 to 5, 4), unordered((2, 1))`, `1 "x" 2 1 3 3 4 4 5 2 1`},
		{`distinct-values((1, 1.0, 1e0, "1", "a", "a")), index-of((1, 2, 1), 1)`, `1 "1" "a" 1 3`},
		{`deep-equal((1, "a"), (1.0, "a")), deep-equal(/doc/a[1], /doc/a[1]), deep-equal(/doc/a[1], /doc/a[2]), deep-equal(map{1: [2]}, map{1: [2]})`, `true true false true`},
		{`zero-or-one(()), one-or-more(1), exactly-one(1)`, `1 1`},
		{`zero-or-one((1, 2))`, `error FORG0003`},
		{`one-or-more(())`, `error FORG0004`},
		{`exactly-one(())`, `error FORG0005`},
		{`count(//a), sum((1, 2.5)), sum(()), sum((), ()), avg((1, 2)), avg(()), max((1, 3e0, 2)), min(("b", "a"))`, `2 decimal(3.5) 0 decimal(1.5) double(3) "a"`},
		{`sum(//a/@id), max(//a/@id), sum(("a"))`, `error FORG0006`},
		{`sum(//a/@id), max(//a/@id)`, `double(3) double(2)`},
		{`max((1, "a"))`, `error FORG0006`},
		{`//a ! position(), (//a)[last()]/@id/string(), (1 to 3)[position() gt 1]`, `1 2 "2" 2 3`},
		{`//a/position(), //a/last()`, `1 2 2 2`},
		{`static-base-uri(), default-collation(), default-language()`, `"http://example.org/s" "http://www.w3.org/2005/xpath-functions/collation/codepoint" "en"`},
	})
	if got := evalCode(`position()`, EvalOptions{}); got != "XPDY0002" {
		t.Errorf("position() without a context item: %q", got)
	}
}

// REQ: FO-007
func TestIdentifiersAndDocuments(t *testing.T) {
	d, err := Parse(strings.NewReader(idsXML), ParseOptions{URI: "http://example.org/ids.xml"})
	if err != nil {
		t.Fatal(err)
	}
	runRows(t, d, CompileOptions{}, []row{
		{`id("a")/string(), id("c b zz")/string(), id(("a", "b c"))/string(), element-with-id("b")/string()`, `"A" "B" "C" "A" "B" "C" "B"`},
		{`idref("a")/name(), idref(("b", "c"))/../string(), idref("zz")`, `"r" "A"`},
		{`//e[1]/@i/id("b", .)/string(), id("a", /r/e[2]) is /r/e[1]`, `"B" true`},
		{`base-uri(/r), base-uri(/r/e[1]), base-uri(/r/e[2]), base-uri(/r/e[2]/text()), base-uri(/)`, `"http://example.org/base/" "http://example.org/base/" "http://example.org/base/sub/x.xml" "http://example.org/base/sub/x.xml" "http://example.org/ids.xml"`},
		{`generate-id(/r) eq generate-id(/r), generate-id(/r) eq generate-id(/r/e[1]), generate-id(())`, `true false ""`},
		{`doc(())`, ``},
		{`doc("http://example.org/none.xml")`, `error FODC0002`},
		{`doc("%zz")`, `error FODC0005`},
		{`collection()`, `error FODC0002`},
		{`uri-collection("urn:c")`, `error FODC0002`},
		{`environment-variable("HOME"), available-environment-variables()`, ``},
		{`let $r := random-number-generator(7) return ($r?number eq random-number-generator(7)?number, $r?number ne $r?next()?number, $r?number ge 0 and $r?number lt 1)`, `true true true`},
		{`let $r := random-number-generator("s") return (deep-equal($r?permute(1 to 20), random-number-generator("s")?permute(1 to 20)), sum($r?permute(1 to 20)), count(distinct-values($r?permute(1 to 20))))`, `true 210 20`},
	})
}

// REQ: FO-009 FO-010 XP-007 XP-008
func TestFunctionsMapsArrays(t *testing.T) {
	runRows(t, nil, CompileOptions{}, []row{
		{`function-lookup(xs:QName("fn:count"), 1)(1 to 4), function-lookup(xs:QName("fn:nope"), 1), function-lookup(xs:QName("xs:integer"), 1)("7")`, `4 7`},
		{`function-name(count#1), function-name(function() { 1 }), function-arity(concat#5), function-arity(map{}), function-arity([])`, `QName(fn:count) 5 1 1`},
		{`for-each(1 to 3, function($x) { $x * $x }), filter(1 to 6, function($x) { $x mod 2 = 0 })`, `1 4 9 2 4 6`},
		{`fold-left(1 to 4, "", function($a, $b) { $a || $b }), fold-right(1 to 4, "", function($a, $b) { $b || $a })`, `"1234" "4321"`},
		{`for-each-pair(1 to 3, (10, 20), function($a, $b) { $a + $b }), apply(concat#3, ["a", "b", "c"])`, `11 22 "abc"`},
		{`apply(concat#3, ["a"])`, `error FOAP0001`},
		{`sort((3, 1, 2)), sort(("b", "A", "c"), "http://www.w3.org/2005/xpath-functions/collation/html-ascii-case-insensitive"), sort(1 to 3, (), function($x) { -$x })`, `1 2 3 "A" "b" "c" 3 2 1`},
		{`sort((1, "a"))`, `error XPTY0004`},
		{`let $add := function($a, $b) { $a + $b }, $inc := $add(1, ?) return ($inc(41), (1 to 3) ! $inc(.), "a" => upper-case() => concat("b"))`, `42 2 3 4 "Ab"`},
		{`let $k := 3, $f := function($x) { $x * $k } return $f(2), count#1 instance of function(item()*) as xs:integer`, `6 true`},
		{`function($x as xs:integer) { $x }("a")`, `error XPTY0004`},
		{`map:size(map{}), map:keys(map{"b": 1, "a": 2}), map:contains(map{1: 2}, 1.0), map:get(map{1: 2}, 3), map{1: 2}(1)`, `0 "b" "a" true 2`},
		{`map:put(map{1: 2}, 1, 3)?1, map:remove(map{1: 2, 3: 4}, 1)?*, map:entry("k", (1, 2))?k, map:for-each(map{1: 2, 3: 4}, function($k, $v) { $k + $v })`, `3 4 1 2 3 7`},
		{`map:merge((map{1: "a"}, map{1: "b", 2: "c"}))?*, map:merge((map{1: "a"}, map{1: "b"}), map{"duplicates": "use-last"})?*, map:merge((map{1: "a"}, map{1: "b"}), map{"duplicates": "combine"})?*`, `"a" "c" "b" "a" "b"`},
		{`map:merge((map{1: "a"}, map{1: "b"}), map{"duplicates": "reject"})`, `error FOJS0003`},
		{`map{1: 2, 1.0: 3}`, `error XQDY0137`},
		{`map:find((map{"a": 1, "b": map{"a": 2}}, [map{"a": 3}]), "a")?*, map{"a": map{"b": [1, 2]}}?a?b?2, map{"x": 1}?y`, `1 2 3 2`},
		{`array:size([1, (2, 3), []]), array:get([1, 2], 2), [1, 2](1), array:put([1, 2], 1, "x")?*, array:append([1], (2, 3))?2`, `3 2 1 "x" 2 2 3`},
		{`array:get([1], 2)`, `error FOAY0001`},
		{`array:subarray([1, 2, 3], 2)?*, array:subarray([1, 2, 3], 2, 1)?*, array:remove([1, 2, 3], (1, 3))?*, array:insert-before([1, 2], 2, "x")?*`, `2 3 2 2 1 "x" 2`},
		{`array:subarray([1, 2], 1, -1)`, `error FOAY0002`},
		{`array:head([1, 2]), array:tail([1, 2])?*, array:reverse([1, 2])?*, array:join(([1], [2, 3]))?*, array:flatten(([1, [2, [3]]], 4))`, `1 2 2 1 1 2 3 1 2 3 4`},
		{`array:for-each([1, 2], function($x) { $x * 2 })?*, array:filter([1, 2, 3], function($x) { $x gt 1 })?*, array:fold-left([1, 2, 3], 0, function($a, $b) { $a + $b })`, `2 4 2 3 6`},
		{`array:fold-right([1, 2, 3], "", function($a, $b) { $b || $a }), array:for-each-pair([1, 2], [3, 4], function($a, $b) { $a * $b })?*, array:sort([3, 1, 2])?*`, `"321" 3 8 1 2 3`},
		{`array { 1 to 3 }?*, [1 to 3]?*, array:size(array { 1 to 3 }), array:size([1 to 3]), [1, 2]?*[. gt 1]`, `1 2 3 1 2 3 3 1 2`},
		{`[1] instance of array(xs:integer), map{1: "a"} instance of map(xs:integer, xs:string), [1] instance of function(xs:integer) as item()*, map{} instance of array(*)`, `true true true false`},
	})
}

// REQ: XDM-008
func TestAtomicValues(t *testing.T) {
	runRows(t, nil, CompileOptions{}, []row{
		{`xs:integer("  12 "), xs:decimal("1.50"), xs:double("1e3"), xs:float("1.5"), xs:boolean("1"), xs:string(1.0)`, `12 decimal(1.5) double(1000) float(1.5) true "1"`},
		{`string(1e0), string(1.5e10), string(1e21), string(1e-7), string(xs:float("0.1")), string(0.000001e0), string(-0e0)`, `"1" "1.5E10" "1.0E21" "1.0E-7" "0.1" "0.000001" "-0"`},
		{`xs:double("INF"), xs:double("-INF"), xs:double("NaN"), xs:float("INF")`, `double(INF) double(-INF) double(NaN) float(INF)`},
		{`xs:integer("1.5")`, `error FORG0001`},
		{`xs:integer(xs:double("NaN"))`, `error FOCA0002`},
		{`xs:integer(1.9), xs:integer(-1.9), xs:decimal(1e2), xs:byte("127"), xs:unsignedByte(255)`, `1 -1 decimal(100) byte(127) unsignedByte(255)`},
		{`xs:byte(128)`, `error FORG0001`},
		{`xs:positiveInteger(0)`, `error FORG0001`},
		{`xs:hexBinary("0aFF"), xs:base64Binary("AQID"), xs:hexBinary(xs:base64Binary("AQID")), xs:base64Binary(xs:hexBinary("010203"))`, `hexBinary(0AFF) base64Binary(AQID) hexBinary(010203) base64Binary(AQID)`},
		{`xs:anyURI(" http://a/ "), xs:untypedAtomic(1), xs:normalizedString("a	b"), xs:token(" a  b "), xs:NCName("n")`, `"http://a/" "1" "a b" "a b" "n"`},
		{`xs:NCName("a:b")`, `error FORG0001`},
		{`xs:language("en-GB"), xs:Name("a:b"), xs:NMTOKEN("1a"), xs:NMTOKENS("a b") ! string()`, `"en-GB" "a:b" "1a" "a" "b"`},
		{`1 instance of xs:integer, 1 instance of xs:decimal, 1.0 instance of xs:integer, xs:byte(1) instance of xs:short, "a" instance of xs:anyAtomicType`, `true true false true true`},
		{`1 castable as xs:boolean, "x" castable as xs:integer, () castable as xs:integer?, () castable as xs:integer, "1" cast as xs:integer?`, `true false true false 1`},
		{`() cast as xs:integer`, `error XPTY0004`},
		{`xs:QName("xs:x") eq QName("http://www.w3.org/2001/XMLSchema", "x"), xs:untypedAtomic("1") = 1, xs:untypedAtomic("a") = "a"`, `true true true`},
		{`1 eq 1.0, 1 eq 1e0, xs:float(1) eq 1e0, "a" lt "b", true() gt false(), xs:hexBinary("00") lt xs:hexBinary("01")`, `true true true true true true`},
		{`1 eq "1"`, `error XPTY0004`},
		{`xs:decimal("12345678901234567890.123456789") * 10, (2 * 0.5) instance of xs:decimal, (1 + 1e0) instance of xs:double, (xs:float(1) + 1) instance of xs:float`, `decimal(123456789012345678901.23456789) true true true`},
	})
}
