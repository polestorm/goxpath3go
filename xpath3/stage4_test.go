package xpath3

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// uu inserts a JSON escape in place of {U}: writing a backslash and the letter u in the test source would be confusing.
func uu(s string) string { return strings.ReplaceAll(s, "{U}", `\`+"u") }

func uuRows(rows []row) []row {
	out := make([]row, len(rows))
	for i, r := range rows {
		out[i] = row{uu(r.src), uu(r.want)}
	}
	return out
}

// REQ: FO-017
func TestJSON(t *testing.T) {
	runRows(t, nil, CompileOptions{}, uuRows([]row{
		{`parse-json('{"x":1, "y":[3,4,5]}')?y?2, parse-json('"abcd"'), parse-json('null'), parse-json(()), parse-json(' [true, false] ')?*`, `double(4) "abcd" true false`},
		{`parse-json('{"a":1,"a":2}')?a, parse-json('{"a":1,"a":2}', map{"duplicates":"use-last"})?a, map:keys(parse-json('{"b":1,"a":2}'))`, `double(1) double(2) "b" "a"`},
		{`parse-json('{"a":1,"a":2}', map{"duplicates":"reject"})`, `error FOJS0003`},
		{`parse-json('"{U}0025 \\ \/ {U}D834{U}DD1E"'), string-length(parse-json('"{U}D834{U}DD1E"'))`, `"% \ / 𝄞" 1`},
		{`parse-json('"a\\b{U}0000"', map{"escape":true()}), string-to-codepoints(parse-json('"{U}0000"')), parse-json('"{U}DEAD"', map{"fallback":function($s){"[" || $s || "]"}})`, `"a\\b{U}0000" 65533 "[{U}DEAD]"`},
		{`parse-json('-1.5e2'), parse-json('1e400'), parse-json('0')`, `double(-150) double(INF) double(0)`},
		{`parse-json('01')`, `error FOJS0001`},
		{`parse-json('[1,]')`, `error FOJS0001`},
		{`parse-json('{"a":1} x')`, `error FOJS0001`},
		{`parse-json("'a'")`, `error FOJS0001`},
		{`parse-json('"a', map{"liberal":true()})`, `error FOJS0001`},
		{`parse-json('1', map{"duplicates":"retain"})`, `error FOJS0005`},
		{`parse-json('1', map{"escape":true(), "fallback":function($s){$s}})`, `error FOJS0005`},
		{`parse-json('1', map{"liberal":"yes"})`, `error XPTY0004`},
		{`json-to-xml('{"x": 1, "y": [3, null, true, "s"]}')/fn:map/fn:number[@key="x"], json-to-xml('{"x": 1, "y": [3, null, true, "s"]}')/fn:map/fn:array[@key="y"]/*/local-name(), json-to-xml('["s"]')//fn:string/string()`, `<number> "number" "null" "boolean" "string" "s"`},
		{`json-to-xml('{"a\\b":"c\\d"}', map{"escape":true()})/*/*/(string(@key), string(@escaped-key), string(@escaped), string(.))`, `"a\\b" "true" "true" "c\\d"`},
		{`count(json-to-xml('{"a":1,"a":2}')/*/*), count(json-to-xml('{"a":1,"a":2}', map{"duplicates":"use-first"})/*/*), json-to-xml(()), document-uri(json-to-xml('1'))`, `2 1`},
		{`json-to-xml('1', map{"validate":true()})`, `error FOJS0004`},
		{`json-to-xml('1', map{"duplicates":"use-last"})`, `error FOJS0005`},
		{`xml-to-json(json-to-xml('{"x": 1.50, "y": [3, null, true, "a/b\"c"], "z":{}}')), xml-to-json(())`, `"{"x":1.5,"y":[3,null,true,"a\/b\"c"],"z":{}}"`},
		{`xml-to-json(json-to-xml('"{U}0007\\"', map{"escape":true()})), xml-to-json(json-to-xml('"{U}0007\\"'))`, `""{U}0007\\"" ""�\\""`},
		{`xml-to-json(parse-xml('<number xmlns="http://www.w3.org/2005/xpath-functions"> 1e3 </number>')), xml-to-json(parse-xml('<boolean xmlns="http://www.w3.org/2005/xpath-functions">1</boolean>'))`, `"1000" "true"`},
		{`xml-to-json(parse-xml('<number xmlns="http://www.w3.org/2005/xpath-functions">INF</number>'))`, `error FOJS0006`},
		{`xml-to-json(parse-xml('<map xmlns="http://www.w3.org/2005/xpath-functions"><null key="a"/><null key="a"/></map>'))`, `error FOJS0006`},
		{`xml-to-json(parse-xml('<array xmlns="http://www.w3.org/2005/xpath-functions"><null key="a"/></array>'))`, `error FOJS0006`},
		{`xml-to-json(parse-xml('<map xmlns="http://www.w3.org/2005/xpath-functions"><null/></map>'))`, `error FOJS0006`},
		{`xml-to-json(parse-xml('<x/>'))`, `error FOJS0006`},
		{`xml-to-json(parse-xml('<string xmlns="http://www.w3.org/2005/xpath-functions" escaped="true">\x</string>'))`, `error FOJS0007`},
	}))
	// nesting above the limit
	e, err := Compile(`parse-json($s)`, CompileOptions{Variables: []Name{{Local: "s"}}})
	if err != nil {
		t.Fatal(err)
	}
	deep := strings.Repeat("[", maxJSONDepth+1) + strings.Repeat("]", maxJSONDepth+1)
	_, err = e.Evaluate(context.Background(), nil, EvalOptions{Variables: map[Name]Sequence{{Local: "s"}: {String(deep)}}})
	if code(err) != CodeLimitTreeDepth {
		t.Errorf("deep JSON: got %v, want %s", err, CodeLimitTreeDepth)
	}
}

// REQ: FO-018 API-009 SAFE-009
func TestTextResources(t *testing.T) {
	calls := 0
	resources := map[string]*TextResource{
		"http://example.org/a.txt":      {Data: []byte("zażółć\r\ngęślą\n\njaźń\n")},
		"http://example.org/bom.txt":    {Data: []byte("\xEF\xBB\xBFabc")},
		"http://example.org/latin1.txt": {Data: []byte("caf\xE9")},
		"http://example.org/said.txt":   {Data: []byte("caf\xE9"), Encoding: "iso-8859-1"},
		"http://example.org/u16.txt":    {Data: []byte{0xFF, 0xFE, 'h', 0, 'i', 0}},
		"http://example.org/u16be.txt":  {Data: []byte{0, 'h', 0, 'i'}},
		"http://example.org/doc.xml":    {Data: []byte("<?xml version='1.0' encoding='iso-8859-1'?><a>\xE9</a>"), MediaType: "application/xml"},
		"http://example.org/ctl.txt":    {Data: []byte("a\x01b")},
		"http://example.org/d.json":     {Data: []byte(`{"a":[1,"x` + "\x01" + `"]}`)},
		"http://example.org/half.txt":   {Data: []byte{0xD8, 0x00, 0, 'a'}, Encoding: "utf-16be"},
	}
	opts := EvalOptions{Text: func(uri string) (*TextResource, error) {
		calls++
		if uri == "http://example.org/broken" {
			return nil, errors.New("connection refused")
		}
		return resources[uri], nil
	}}
	for _, tc := range uuRows([]row{
		{`unparsed-text("a.txt") eq "zażółć` + "\r" + `` + "\n" + `gęślą` + "\n" + `` + "\n" + `jaźń` + "\n" + `", unparsed-text-lines("a.txt"), unparsed-text(())`, `true "zażółć" "gęślą" "" "jaźń"`},
		{`unparsed-text("bom.txt"), unparsed-text("latin1.txt", "iso-8859-1"), unparsed-text("said.txt"), unparsed-text("said.txt", "utf-8")`, `"abc" "café" "café" "café"`},
		{`unparsed-text("u16.txt"), unparsed-text("u16be.txt", "utf-16"), unparsed-text("doc.xml") => substring-after("<a>")`, `"hi" "hi" "é</a>"`},
		{`unparsed-text-available("a.txt"), unparsed-text-available("none.txt"), unparsed-text-available("latin1.txt"), unparsed-text-available(()), unparsed-text-available("ctl.txt"), unparsed-text-available("broken")`, `true false false false false false`},
		{`unparsed-text("none.txt")`, `error FOUT1170`},
		{`unparsed-text("a.txt#frag")`, `error FOUT1170`},
		{`unparsed-text("broken")`, `error FOUT1170`},
		{`unparsed-text("latin1.txt")`, `error FOUT1200`},
		{`unparsed-text("latin1.txt", "utf-8")`, `error FOUT1190`},
		{`unparsed-text("a.txt", "ebcdic-x")`, `error FOUT1190`},
		{`unparsed-text("a.txt", "not a name")`, `error FOUT1190`},
		{`unparsed-text("ctl.txt")`, `error FOUT1190`},
		{`unparsed-text("half.txt")`, `error FOUT1190`},
		{`json-doc("d.json")?a?1, string-to-codepoints(json-doc("d.json")?a?2), json-doc("d.json", map{"escape":true()})?a?2, json-doc(())`, `double(1) 120 65533 "x{U}0001"`},
		{`json-doc("a.txt")`, `error FOJS0001`},
	}) {
		e, err := Compile(tc.src, CompileOptions{BaseURI: "http://example.org/"})
		if err != nil {
			t.Errorf("%s: %v", tc.src, err)
			continue
		}
		v, err := e.Evaluate(context.Background(), nil, opts)
		got := show(v)
		if err != nil {
			got = "error " + code(err)
		}
		if got != tc.want {
			t.Errorf("%s\n got  %s\n want %s", tc.src, got, tc.want)
		}
	}
	// the same resource is fetched once in one evaluation
	calls = 0
	e, err := Compile(`unparsed-text("a.txt") eq unparsed-text("a.txt") and unparsed-text-available("a.txt")`, CompileOptions{BaseURI: "http://example.org/"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Evaluate(context.Background(), nil, opts); err != nil || calls != 1 {
		t.Errorf("one resource read %d times, error %v", calls, err)
	}
	// without a Text function and without a base URI there are no resources: the package itself opens nothing
	runRows(t, nil, CompileOptions{}, []row{
		{`unparsed-text("file:///etc/passwd")`, `error FOUT1170`},
		{`unparsed-text("relative.txt")`, `error FOUT1170`},
		{`unparsed-text-available("file:///etc/passwd"), json-doc("file:///etc/passwd")`, `error FOUT1170`},
	})
}

// REQ: FO-019 SAFE-009
func TestParseXML(t *testing.T) {
	runRows(t, nil, CompileOptions{BaseURI: "http://example.org/base/"}, []row{
		{`parse-xml("<alpha>abcd</alpha>")/alpha/string(), parse-xml(()), parse-xml("<a/>") instance of document-node(element(a))`, `"abcd" true`},
		{`base-uri(parse-xml("<a/>")), document-uri(parse-xml("<a/>")), parse-xml("<a/>") is parse-xml("<a/>")`, `"http://example.org/base/" false`},
		{`parse-xml('<?xml version="1.0" encoding="utf-16"?><a>é</a>')/a/string(), parse-xml("<!DOCTYPE a [<!ENTITY e 'x'>]><a>&e;</a>")/a/string()`, `"é" "x"`},
		{`parse-xml("<a>")`, `error FODC0006`},
		{`parse-xml("<a/><b/>")`, `error FODC0006`},
		{`parse-xml("text")`, `error FODC0006`},
		{`parse-xml("<p:a/>")`, `error FODC0006`},
		{`parse-xml("<!DOCTYPE a [<!ENTITY e SYSTEM 'file:///etc/passwd'>]><a>&e;</a>")`, `error FODC0006`},
		{`parse-xml-fragment("<alpha>abcd</alpha><beta>abcd</beta>")/*/local-name(), count(parse-xml-fragment("He was <i>so</i> kind")/node()), count(parse-xml-fragment("")/node())`, `"alpha" "beta" 3 0`},
		{`parse-xml-fragment(" ")/text() eq " ", parse-xml-fragment(()), parse-xml-fragment('<?xml version="1.0" encoding="utf-8"?>a<b/>')/string(), document-uri(parse-xml-fragment("a"))`, `true "a"`},
		{`parse-xml-fragment("<!--c--><?p d?>t")/node()/local-name(), parse-xml-fragment("a&lt;b")/string()`, `"" "p" "" "a<b"`},
		{`parse-xml-fragment('<?xml version="1.0" encoding="utf8" standalone="yes"?><a/>')`, `error FODC0006`},
		{`parse-xml-fragment('<?xml version="1.0"?><a/>')`, `error FODC0006`},
		{`parse-xml-fragment("<a>")`, `error FODC0006`},
		{`parse-xml-fragment("</w><w>")`, `error FODC0006`},
		{`parse-xml-fragment("a</w>")`, `error FODC0006`},
		{`parse-xml-fragment("<!DOCTYPE a><a/>")`, `error FODC0006`},
		{`parse-xml-fragment("&nbsp;")`, `error FODC0006`},
	})
}

// REQ: FO-020
func TestNormalizeUnicodeAndCollationKey(t *testing.T) {
	runRows(t, nil, CompileOptions{}, []row{
		{`string-to-codepoints(normalize-unicode(codepoints-to-string((122, 775)))), string-to-codepoints(normalize-unicode("ż", "NFD")), normalize-unicode("ﬁ", " nfkc "), normalize-unicode(()), normalize-unicode("ﬁ", "")`, `380 122 775 "fi" "" "ﬁ"`},
		{`string-length(normalize-unicode("각", "NFKD")), normalize-unicode("abc", "nfd")`, `3 "abc"`},
		{`normalize-unicode("a", "FULLY-NORMALIZED")`, `error FOCH0003`},
		{`normalize-unicode("a", "x")`, `error FOCH0003`},
		{`collation-key("a") lt collation-key("b"), collation-key("a") eq collation-key("a"), collation-key("A", "http://www.w3.org/2005/xpath-functions/collation/html-ascii-case-insensitive") eq collation-key("a", "http://www.w3.org/2005/xpath-functions/collation/html-ascii-case-insensitive"), collation-key("a") instance of xs:base64Binary`, `true true true true`},
		{`collation-key("a", "http://example.org/none")`, `error FOCH0002`},
	})
}

// REQ: FO-021
func TestSerialize(t *testing.T) {
	const params = `<output:serialization-parameters xmlns:output="http://www.w3.org/2010/xslt-xquery-serialization" xmlns:q="urn:q">%s</output:serialization-parameters>`
	el := func(s string) string {
		return `parse-xml('` + strings.Replace(params, "%s", s, 1) + `')/*`
	}
	runRows(t, nil, CompileOptions{}, uuRows([]row{
		{`serialize(parse-xml('<a xmlns:p="urn:p" b="1&amp;&lt;&quot;&#10;"><p:c/>x&lt;&gt;&amp;&#13;y<!--k--><?pi d?></a>'))`, `"<a xmlns:p="urn:p" b="1&amp;&lt;&quot;&#xA;"><p:c/>x&lt;&gt;&amp;&#xD;y<!--k--><?pi d?></a>"`},
		{`serialize((1, "a", 2.5, true())), serialize(()), serialize((1, 2), map{"item-separator":"|"}), serialize([1, [2, 3]])`, `"1 a 2.5 true" "" "1|2" "1 2 3"`},
		{`serialize(parse-xml('<a xmlns="urn:d"><b xmlns=""/><c xmlns:p="urn:p"/></a>')/*/*)`, `"<b/><c xmlns="urn:d" xmlns:p="urn:p"/>"`},
		{`serialize(parse-xml("<a>1</a>"), map{"omit-xml-declaration":false(), "standalone":true()}), serialize(parse-xml("<a/>"), map{"doctype-system":"a.dtd", "doctype-public":"-//P"})`, `"<?xml version="1.0" encoding="UTF-8" standalone="yes"?><a>1</a>" "<!DOCTYPE a PUBLIC "-//P" "a.dtd"><a/>"`},
		{`serialize(parse-xml("<a><b>x]]&gt;y</b><c>z</c></a>"), map{"cdata-section-elements":QName("", "b")})`, `"<a><b><![CDATA[x]]]]><![CDATA[>y]]></b><c>z</c></a>"`},
		{`serialize(parse-xml("<a><b><c/></b><d>t<e/></d></a>"), map{"indent":true()}) eq "<a>` + "\n" + `  <b>` + "\n" + `    <c/>` + "\n" + `  </b>` + "\n" + `  <d>t<e/></d>` + "\n" + `</a>", serialize(parse-xml("<a><b><c/></b></a>"), map{"indent":true(), "suppress-indentation":QName("", "b")}) eq "<a>` + "\n" + `  <b><c/></b>` + "\n" + `</a>"`, `true true`},
		{`serialize(parse-xml("<a b='$'>$é</a>"), map{"use-character-maps":map{"$":"<x/>"}, "encoding":"us-ascii"}), serialize(codepoints-to-string((122, 775)), map{"normalization-form":"NFC", "method":"text"}) eq "ż"`, `"<a b="<x/>"><x/>&#xE9;</a>" true`},
		{`serialize(parse-xml("<a>x<b>y</b></a>"), map{"method":"text"}), serialize(("a", parse-xml("<b>&lt;</b>")), map{"method":"text"})`, `"xy" "a<"`},
		{`serialize(map{"a":[1, 2.5, 1e3, "x/y", true(), ()], "b":xs:date("2026-12-14")}, map{"method":"json"})`, `"{"a":[1,2.5,1000,"x\/y",true,null],"b":"2026-12-14"}"`},
		{`serialize(parse-xml("<a>&lt;</a>"), map{"method":"json"}), serialize("é𝄞", map{"method":"json", "encoding":"us-ascii"}), serialize([1], map{"method":"json", "indent":true()}) eq "[` + "\n" + `  1` + "\n" + `]"`, `""<a>&lt;<\/a>"" ""{U}00E9{U}D834{U}DD1E"" true`},
		{`serialize((1, "a""b", 1.5, 2e0, true(), xs:date("2026-12-14"), QName("urn:x", "p:l"), [1, (), (2, 3)], map{"k":()}, abs#1, function($x){$x}), map{"method":"adaptive", "item-separator":" "})`, `"1 "a""b" 1.5 2.0e0 true() xs:date("2026-12-14") Q{urn:x}l [1,(),(2,3)] map{"k":()} fn:abs#1 (anonymous-function)#1"`},
		{`serialize((parse-xml("<a b='c' xmlns:p='urn:p'/>")/a/@b, parse-xml("<a b='c' xmlns:p='urn:p'/>")/a/namespace::p, xs:double("INF")), map{"method":"adaptive"}) eq 'b="c"` + "\n" + `xmlns:p="urn:p"` + "\n" + `INF'`, `true`},
		{`serialize(parse-xml("<a><b/></a>"), ` + el(`<output:indent value="yes"/><output:omit-xml-declaration value="no"/><output:cdata-section-elements value="q:x Q{}y"/>`) + `) eq '<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<a>` + "\n" + `  <b/>` + "\n" + `</a>'`, `true`},
		{`serialize("$", ` + el(`<output:method value="text"/><output:use-character-maps><output:character-map character="$" map-string="USD"/></output:use-character-maps>`) + `)`, `"USD"`},
		{`serialize(1, ` + el(`<output:indent value="maybe"/>`) + `)`, `error SEPM0017`},
		{`serialize(1, ` + el(`<output:nothing value="x"/>`) + `)`, `error SEPM0017`},
		{`serialize(1, ` + el(`<output:indent value="yes"/><output:indent value="yes"/>`) + `)`, `error SEPM0019`},
		{`serialize(1, ` + el(`<output:use-character-maps><output:character-map character="a" map-string="b"/><output:character-map character="a" map-string="c"/></output:use-character-maps>`) + `)`, `error SEPM0018`},
		{`serialize(1, parse-xml("<a/>")/*)`, `error XPTY0004`},
		{`serialize(1, "xml")`, `error XPTY0004`},
		{`serialize(1, map{"indent":"yes"})`, `error XPTY0004`},
		{`serialize(1, map{"method":"nope"})`, `error SEPM0016`},
		{`serialize(1, map{"version":"2.0"})`, `error SESU0013`},
		{`serialize(1, map{"encoding":"ebcdic-x"})`, `error SESU0007`},
		{`serialize(1, map{"normalization-form":"fully-normalized"})`, `error SESU0011`},
		{`serialize(parse-xml("<a b='c'/>")/a/@b)`, `error SENR0001`},
		{`serialize(abs#1)`, `error SENR0001`},
		{`serialize(map{})`, `error SENR0001`},
		{`serialize("a", map{"doctype-system":"x"})`, `error SEPM0004`},
		{`serialize(parse-xml("<a/>"), map{"standalone":true()})`, `error SEPM0009`},
		{`serialize(parse-xml("<a/>"), map{"undeclare-prefixes":true()})`, `error SEPM0010`},
		{`serialize((1, 2), map{"method":"json"})`, `error SERE0023`},
		{`serialize(abs#1, map{"method":"json"})`, `error SERE0021`},
		{`serialize(xs:double("NaN"), map{"method":"json"})`, `error SERE0020`},
		{`serialize(map{1:1, "1":2}, map{"method":"json"})`, `error SERE0022`},
		{`serialize(map{1:1, "1":2}, map{"method":"json", "allow-duplicate-names":true()})`, `"{"1":1,"1":2}"`},
	}))
}

// REQ: FO-021
func TestSerializeUndeclaredPrefix(t *testing.T) {
	// a tree in which a child unbinds a prefix can only be made by a Builder (the reader is XML 1.0)
	b := NewBuilder(BuildOptions{})
	steps := []error{
		b.StartElement("", "a", "", []Binding{{Prefix: "p", URI: "urn:p"}}),
		b.StartElement("", "b", "", []Binding{{Prefix: "p", URI: ""}}),
		b.Text("x\x01"),
		b.EndElement(),
		b.EndElement(),
	}
	for _, err := range steps {
		if err != nil {
			t.Fatal(err)
		}
	}
	d, err := b.Document()
	if err != nil {
		t.Fatal(err)
	}
	runRows(t, d, CompileOptions{}, []row{
		{`serialize(., map{"version":"1.1", "undeclare-prefixes":true()})`, `"<a xmlns:p="urn:p"><b xmlns:p="">x&#x1;</b></a>"`},
		{`serialize(., map{"version":"1.1"})`, `"<a xmlns:p="urn:p"><b>x&#x1;</b></a>"`},
		{`serialize(.)`, `error SERE0006`},
	})
}

// REQ: FO-022
func TestSerializeHTML(t *testing.T) {
	const x = `xmlns="http://www.w3.org/1999/xhtml"`
	h := func(doc, params string) string {
		return `serialize(parse-xml('` + doc + `'), map{"method":"html"` + params + `})`
	}
	xh := func(doc, params string) string {
		return `serialize(parse-xml('` + doc + `'), map{"method":"xhtml"` + params + `})`
	}
	nl := "\n"
	runRows(t, nil, CompileOptions{}, []row{
		// empty elements, boolean attributes, a script without escapes, the HTML5 type declaration, meta with the content type
		{h(`<html><head><title>t</title></head><body><br/><BR></BR><p/><input disabled="disabled" checked="x"/><option selected="SELECTED"/></body></html>`, ``),
			`"<!DOCTYPE html><html><head><meta http-equiv="Content-Type" content="text/html; charset=UTF-8"><title>t</title></head><body><br><BR><p></p><input disabled checked="x"><option selected></option></body></html>"`},
		{h(`<script a="&lt;&amp;">if (a &lt; b &amp;&amp; c) x()</script>`, ``), `"<script a="<&amp;">if (a < b && c) x()</script>"`},
		{h(`<p a="&lt;&gt;&amp;&quot;&amp;{x};">&lt;&gt;&amp;"&#160;</p>`, ``), `"<p a="<&gt;&amp;&quot;&{x};">&lt;&gt;&amp;"&nbsp;</p>"`},
		{h(`<head><meta HTTP-EQUIV=" content-type " content="x"/><meta name="k"/></head>`, `, "media-type":"text/x", "encoding":"us-ascii"`), `"<head><meta http-equiv="Content-Type" content="text/x; charset=us-ascii"><meta name="k"></head>"`},
		{h(`<head/>`, `, "include-content-type":false()`), `"<head></head>"`},
		{h(`<a href="é x" title="é"/>`, ``) + `, ` + h(`<a href="é"/>`, `, "escape-uri-attributes":false()`), `"<a href="%C3%A9 x" title="é"></a>" "<a href="é"></a>"`},
		// the document type declaration
		{h(`<html/>`, `, "html-version":4.01`) + `, ` + h(`<HTML/>`, `, "doctype-public":"-//W3C//DTD HTML 4.01//EN"`) + `, ` + h(`<x/>`, `, "doctype-system":"s.dtd"`),
			`"<html></html>" "<!DOCTYPE html PUBLIC "-//W3C//DTD HTML 4.01//EN"><HTML></HTML>" "<!DOCTYPE html SYSTEM "s.dtd"><x></x>"`},
		{h(`<html/>`, `, "version":"4.0"`) + `, ` + h(`<html/>`, `, "version":"5.0"`), `"<html></html>" "<!DOCTYPE html><html></html>"`},
		// an XML island and XHTML elements in the html method
		{h(`<p><x:a xmlns:x="urn:x" b="&lt;"/><br/></p>`, ``), `"<p><x:a xmlns:x="urn:x" b="&lt;"/><br></p>"`},
		{h(`<h:p xmlns:h="http://www.w3.org/1999/xhtml"><h:br/></h:p>`, ``) + `, ` + h(`<h:br xmlns:h="http://www.w3.org/1999/xhtml"/>`, `, "html-version":4.0`),
			`"<p xmlns="http://www.w3.org/1999/xhtml"><br></p>" "<h:br xmlns:h="http://www.w3.org/1999/xhtml"/>"`},
		// processing instructions and control characters
		{h(`<p><?pi d?></p>`, ``), `"<p><?pi d></p>"`},
		{h(`<p><?pi a>b?></p>`, ``), `error SERE0015`},
		{h(`<p>&#x80;</p>`, `, "html-version":4.0`), `error SERE0014`},
		{h(`<p>&#x80;</p>`, ``), `"<p>&#x80;</p>"`},
		{h(`<p/>`, `, "html-version":6.0`), `error SESU0013`},
		// indentation: not next to elements in text and not in pre
		{h(`<div><p>a<b>c</b></p><ul><li>x</li></ul><p><i>k</i></p><pre><div/></pre></div>`, `, "indent":true()`) + ` eq "<div>` + nl + `  <p>a<b>c</b></p>` + nl + `  <ul>` + nl + `    <li>x</li>` + nl + `  </ul>` + nl + `  <p><i>k</i></p>` + nl + `  <pre><div></div></pre>` + nl + `</div>"`, `true`},
		// xhtml: empty elements with a space (before HTML5), non-empty ones in full form, the rest as xml
		{xh(`<html `+x+`><head/><body><br/><p/><x xmlns=""/></body></html>`, `, "html-version":4.0`),
			`"<html xmlns="http://www.w3.org/1999/xhtml"><head><meta http-equiv="Content-Type" content="text/html; charset=UTF-8" /></head><body><br /><p></p><x xmlns=""/></body></html>"`},
		{xh(`<html `+x+`><body><br/><p a="&lt;">&lt;</p></body></html>`, ``),
			`"<!DOCTYPE html><html xmlns="http://www.w3.org/1999/xhtml"><body><br /><p a="&lt;">&lt;</p></body></html>"`},
		{xh(`<h:html xmlns:h="http://www.w3.org/1999/xhtml"><h:br/><s:svg xmlns:s="http://www.w3.org/2000/svg"/></h:html>`, ``),
			`"<!DOCTYPE html><html xmlns="http://www.w3.org/1999/xhtml"><br /><svg xmlns="http://www.w3.org/2000/svg"/></html>"`},
		{xh(`<html><BR/><p/><zz/></html>`, ``) + `, ` + xh(`<html><br/></html>`, `, "html-version":4.0`), `"<!DOCTYPE html><html><BR /><p></p><zz/></html>" "<html><br/></html>"`},
		{xh(`<a `+x+`/>`, `, "omit-xml-declaration":false()`) + `, ` + xh(`<html `+x+`/>`, `, "doctype-system":"x.dtd"`),
			`"<?xml version="1.0" encoding="UTF-8"?><a xmlns="http://www.w3.org/1999/xhtml"></a>" "<!DOCTYPE html SYSTEM "x.dtd"><html xmlns="http://www.w3.org/1999/xhtml"></html>"`},
		{xh(`<a/>`, `, "version":"2.0"`), `error SESU0013`},
	})
}
