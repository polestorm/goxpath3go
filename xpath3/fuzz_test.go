package xpath3

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

var fuzzSeeds = []string{
	`1 + 2 * 3`, `//a[@id = "1"]/string()`, `for $x in 1 to 3 return $x * 2`, `some $x in //a satisfies $x = "one"`,
	`if (//e) then "y" else "n"`, `(1, 2.5, 1e3, "s") ! (. instance of xs:decimal)`, `"a" || 'b' || 1`,
	`map { "a": 1, 2: (3, 4) }?*`, `[1, [2, 3]]?2?1`, `function($x as xs:integer) as xs:integer { $x + 1 }(2)`,
	`fold-left(1 to 5, 0, function($a, $b) { $a + $b })`, `(1 to 5) => reverse() => string-join("-")`,
	`//a/ancestor-or-self::*/namespace::*`, `Q{http://www.w3.org/2005/xpath-functions}count#1(1 to 3)`,
	`xs:decimal("1.50") div 3`, `1 cast as xs:string castable as xs:double`, `"abc" treat as xs:string+`,
	`/doc/*[last()]/preceding-sibling::node()[1]`, `(: c (: n :) :) 1`, `$v`, `let $x := 1, $y := $x + 1 return ($x, $y)`,
	`array:sort([3, 1, 2])`, `map:merge((map{1: 2}, map{1: 3}), map{"duplicates": "combine"})`, `sort(//a, (), function($a) { -number($a/@id) })`,
	`substring("abcdef", 2, 3) = "bcd"`, `1 to 1000000000`, `string-join((1 to 100000) ! "x")`, `-`, `((((`, `1 div 0`, `xs:date("2020-01-01")`,
	`element(*, xs:untyped)`, `. instance of document-node(element(doc))`, `@*:x | p:c | *:c | p:*`, `1 = (1, 2), 1 eq 1, . is ., . << /doc`,
	`xs:dateTime("2026-12-14T10:30:00.5+01:00") - xs:date("2000-02-29") ! xs:dateTime(.)`, `xs:duration("-P1Y2M3DT4H5M6.7S") div 0`,
	`format-date(current-date(), "[FNn,*-3], [D1o] [MNn] [Y0001] [E] [W] [w] [d]", "pl", "ISO", ())`, `format-time(xs:time("24:00:00"), "[h]:[m01]:[s01].[f001] [PN] [Z0000] [ZZ] [z]")`,
	`format-number(-1234.5678, "#,##0.00;(#,##0.00)")`, `format-number(1e300, "0.0e00%")`, `format-integer(123456789, "Ww;o")`, `format-integer(-42, "#,##0;o", "pl")`,
	`parse-ietf-date("Wed, 06 Jun 1994 07:29:35 +0500 (GMT)")`, `adjust-dateTime-to-timezone(current-dateTime(), xs:dayTimeDuration("-PT14H"))`,
	`matches("abracadabra", "^a.*?(b|c)[a-z-[aeiou]]\p{L}{2,3}$", "smix")`, `replace("a1b22", "(\d)+|\p{IsBasicLatin}", "[$1$0\$]")`,
	`tokenize("a, b;c", "\s*[,;]\s*")`, `analyze-string("banana", "(a(n?))")//fn:group/@nr`, `matches("x", "(x)\1")`, `replace("a.b", ".", "$", "q")`,
	`parse-json('{"a":[1,2.5e3,"x\\n",null,true],"a":0}', map{"duplicates":"use-last"})?a`, `xml-to-json(json-to-xml('[{"k":"v\\/"}]', map{"escape":true()}))`,
	`serialize(parse-xml("<a b='1'><c/>t</a>"), map{"indent":true(), "omit-xml-declaration":false()})`, `serialize(map{"a":[1,(),"x"]}, map{"method":"json"})`,
	`serialize((1,"a",[2,()],map{1:2},abs#1), map{"method":"adaptive"})`, `parse-xml-fragment("a<b/>c")/node()`, `normalize-unicode("z" || codepoints-to-string(775), "NFKC")`,
	`unparsed-text-available("x.txt"), collation-key("a")`,
	`serialize(parse-xml("<html><head/><body><br/><p a='&lt;'>x<i>y</i></p><script>a&lt;b</script><input checked='checked'/></body></html>"), map{"method":"html", "indent":true()})`,
	`serialize(parse-xml("<h:html xmlns:h='http://www.w3.org/1999/xhtml'><h:br/><x/></h:html>"), map{"method":"xhtml", "html-version":4.0})`,
	`math:pow(2, 0.5)`, `random-number-generator(1)?permute(1 to 5)`, `apply(concat#3, ["a", "b", "c"])`, `?a`, `.?1`, `1!2!3`, `a//b/..//@c`,
	`h:id((1, "a")), //a ! h:ctx()`, `h:eval("abc") + h:map()?a`, `$g(3), h:id#1(2), h:eval(?)("x")`, `for-each(1 to 3, $g)`,
	`//a[h:ctx()[2] = 1]`, `h:eval(string-join(1 to 50))`,
	`$n ! (name(), string(), base-uri(), path(), root() is ., ../node())`, `$n[1] is $n[1], $n[2] << $n[3], $n ! /`,
	`"A" = "a", "a" lt "B", compare("Ab", "aB"), default-collation(), sort(("b", "A", "a"))`, `distinct-values(("x", "X")), index-of(("a", "A"), "a")`,
}

// fuzzParentless: parentless nodes from NewNode (ADR 0014) for the variable $n of FuzzEvaluate.
func fuzzParentless(tb testing.TB) Sequence {
	var seq Sequence
	for _, x := range []struct {
		kind  Kind
		name  Name
		value string
	}{
		{KindAttribute, Name{"urn:p", "p:a"}, "v"}, {KindText, Name{}, "t"}, {KindText, Name{}, ""},
		{KindComment, Name{}, "c"}, {KindProcInst, Name{Local: "pi"}, "d"}, {KindNamespace, Name{Local: "q"}, "urn:q"},
	} {
		n, err := NewNode(x.kind, x.name, x.value, BuildOptions{BaseURI: "http://example.org/n/"})
		if err != nil {
			tb.Fatal(err)
		}
		seq = append(seq, n)
	}
	return seq
}

// fuzzHost: functions of the caller for FuzzEvaluate (ADR 0013): h:id, h:ctx with the focus, h:eval with an
// evaluation nested through Call.Evaluate, h:map with a map from Go; $g is a function from NewFunction.
func fuzzHost(tb testing.TB) ([]HostFunction, *Function) {
	s := Name{Local: "s"}
	inner, err := Compile(`string-length($s) + count(1 to string-length($s))`, CompileOptions{Variables: []Name{s}})
	if err != nil {
		tb.Fatal(err)
	}
	m, err := NewMap([]MapEntry{{String("a"), Sequence{Integer(1)}}, {Integer(2), Sequence{String("b")}}})
	if err != nil {
		tb.Fatal(err)
	}
	str, _ := ParseSequenceType("xs:string", CompileOptions{})
	integer, _ := ParseSequenceType("xs:integer", CompileOptions{})
	fns := []HostFunction{
		{Name: Name{hostNS, "id"}, Params: []*SequenceType{nil},
			Call: func(c *Call, args []Sequence) (Sequence, error) { return args[0], nil }},
		{Name: Name{hostNS, "ctx"}, Focus: true,
			Call: func(c *Call, args []Sequence) (Sequence, error) {
				if c.Item() == nil {
					return nil, nil
				}
				return Sequence{c.Item(), Integer(int64(c.Position()))}, nil
			}},
		{Name: Name{hostNS, "eval"}, Params: []*SequenceType{str}, Result: integer,
			Call: func(c *Call, args []Sequence) (Sequence, error) {
				return c.Evaluate(inner, nil, EvalOptions{Variables: map[Name]Sequence{s: args[0]}})
			}},
		{Name: Name{hostNS, "map"},
			Call: func(c *Call, args []Sequence) (Sequence, error) { return Sequence{m}, nil }},
	}
	g := NewFunction(Name{}, []*SequenceType{integer}, integer, func(c *Call, args []Sequence) (Sequence, error) {
		return Sequence{Integer(args[0][0].(Atomic).i % 7)}, nil
	})
	return fns, g
}

// fuzzLimits: small limits, so that one input does not occupy the fuzzer for long.
var fuzzLimits = EvalOptions{MaxSteps: 200_000, MaxSequence: 20_000, MaxStringLength: 1 << 16, MaxCallDepth: 64}

func mustBeError(t *testing.T, what string, err error) {
	t.Helper()
	var x *Error
	if err != nil && (!errors.As(err, &x) || x.Code == "") {
		t.Fatalf("%s: the error is not an *Error with a code: %v", what, err)
	}
}

// FuzzCompile: compiling any text ends with an expression or an *Error, without a panic and without hanging.
// REQ: SAFE-007
func FuzzCompile(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add(s)
	}
	v := Name{Local: "v"}
	f.Fuzz(func(t *testing.T, src string) {
		e, err := Compile(src, CompileOptions{Namespaces: ns, Variables: []Name{v}})
		mustBeError(t, "Compile", err)
		if err == nil && e.String() != src {
			t.Fatalf("String() = %q, want %q", e.String(), src)
		}
		// XPath 2.0 mode and the type alternative subset: what they accept the wider language accepts too
		_, err20 := Compile(src, CompileOptions{Namespaces: ns, Variables: []Name{v}, Language: LanguageXPath20})
		mustBeError(t, "Compile as XPath 2.0", err20)
		_, errAlt := Compile(src, CompileOptions{Namespaces: ns, Variables: []Name{v}, Language: LanguageXSDTypeAlternative})
		mustBeError(t, "Compile as a type alternative", errAlt)
		if errAlt == nil && err20 != nil {
			t.Fatalf("accepted as a type alternative but not as XPath 2.0: %v", err20)
		}
	})
}

// FuzzEvaluate: evaluating any expression on a sample document ends with a result or an *Error
// within the limits; the result holds only valid items and is the same when repeated.
// REQ: SAFE-007
func FuzzEvaluate(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add(s)
	}
	d, err := Parse(strings.NewReader(sampleXML), ParseOptions{URI: "http://example.org/doc.xml"})
	if err != nil {
		f.Fatal(err)
	}
	v, g, nv := Name{Local: "v"}, Name{Local: "g"}, Name{Local: "n"}
	host, gf := fuzzHost(f)
	hostNs := Namespaces{"p": "urn:p", "h": hostNS}
	opts := fuzzLimits
	opts.Variables = map[Name]Sequence{v: {Integer(3), String("s"), d.Root()}, g: {gf}, nv: fuzzParentless(f)}
	vars := []Name{v, g, nv}
	// a fixed instant: the result must be repeatable also for current-dateTime()
	opts.Now = time.Date(2026, 12, 14, 10, 30, 15, 250_000_000, time.FixedZone("", 3600))
	f.Fuzz(func(t *testing.T, src string) {
		copts := CompileOptions{Namespaces: hostNs, Variables: vars, BaseURI: "http://example.org/", Functions: host}
		e, err := Compile(src, copts)
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		r1, err1 := e.Evaluate(ctx, d.Root(), opts)
		mustBeError(t, "Evaluate", err1)
		if code(err1) == CodeCanceled {
			return
		}
		if err1 == nil && len(r1) > opts.MaxSequence {
			t.Fatalf("the result has %d items, the limit is %d", len(r1), opts.MaxSequence)
		}
		for _, it := range r1 {
			if it == nil {
				t.Fatal("nil item in the result")
			}
		}
		r2, err2 := e.Evaluate(ctx, d.Root(), opts)
		if code(err2) == CodeCanceled {
			return
		}
		if code(err1) != code(err2) || len(r1) != len(r2) {
			t.Fatalf("not repeatable: %d items, %v; then %d items, %v", len(r1), err1, len(r2), err2)
		}

		// ADR 0014, point 4: the codepoint collation named as the default is the same as none; another default
		// collation still ends with a result or an *Error
		copts.DefaultCollation = collationCodepoint
		ecp, err := Compile(src, copts)
		if err != nil {
			t.Fatalf("compiles without DefaultCollation but not with the codepoint one: %v", err)
		}
		r3, err3 := ecp.Evaluate(ctx, d.Root(), opts)
		if code(err3) == CodeCanceled {
			return
		}
		if code(err1) != code(err3) || len(r1) != len(r3) {
			t.Fatalf("the codepoint DefaultCollation differs: %d items, %v; then %d items, %v", len(r1), err1, len(r3), err3)
		}
		copts.DefaultCollation = collationHTMLASCII
		if ehtml, err := Compile(src, copts); err == nil {
			_, err := ehtml.Evaluate(ctx, d.Root(), opts)
			mustBeError(t, "Evaluate with the html-ascii default collation", err)
		} else {
			mustBeError(t, "Compile with the html-ascii default collation", err)
		}

		// ADR 0014, point 7: smaller limits of one evaluation inside a budget with a memory limit only add errors;
		// what succeeds there gives the result of the evaluation without them, and the budget keeps the steps
		b := NewBudget(EvalOptions{MaxSteps: fuzzLimits.MaxSteps, MaxMemory: 64 << 20})
		if err := b.Charge(10, 100); err != nil {
			t.Fatalf("Charge: %v", err)
		}
		bopts := opts
		bopts.MaxSteps, bopts.MaxSequence = 50_000, 5_000
		bopts.Budget = b
		r4, err4 := e.Evaluate(ctx, d.Root(), bopts)
		mustBeError(t, "Evaluate inside a budget", err4)
		if code(err4) == CodeCanceled {
			return
		}
		if err4 == nil && (err1 != nil || len(r1) != len(r4)) {
			t.Fatalf("inside a budget: %d items; without it: %d items, %v", len(r4), len(r1), err1)
		}
		if b.Steps() < 10 {
			t.Fatalf("the budget lost its steps: %d", b.Steps())
		}
	})
}

// FuzzParseDocument: building the model from any bytes ends with a document or an *Error; the document can be
// walked along all axes.
// REQ: SAFE-007
func FuzzParseDocument(f *testing.F) {
	f.Add([]byte(sampleXML))
	f.Add([]byte(`<!DOCTYPE a [<!ATTLIST a i ID #IMPLIED r IDREFS #IMPLIED><!ENTITY e "x">]><a i="k" r="k k" xml:id=" z "><![CDATA[x]]>&e;<b xml:base="b/"/></a>`))
	f.Add([]byte(`<a xmlns="urn:d" xmlns:p="urn:p"><p:b p:c="1" xmlns=""/><?t d?><!--c--></a>`))
	walk, err := Compile(`count(//node()/(ancestor-or-self::node() | following::node()[1] | preceding::node()[1] | @* | namespace::*)), //@*/base-uri(), //*/path(), id("k z")/generate-id(), idref("k")/name()`, CompileOptions{})
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		d, err := Parse(strings.NewReader(string(data)), ParseOptions{MaxNodes: 10_000, MaxDepth: 64})
		mustBeError(t, "Parse", err)
		if err != nil {
			return
		}
		_, err = walk.Evaluate(context.Background(), d.Root(), fuzzLimits)
		mustBeError(t, "Evaluate", err)
	})
}

// FuzzJSON: reading any text as JSON ends with a value or an *Error; the value written back
// (serialize with the json method, xml-to-json after json-to-xml) reads as the same value.
// REQ: SAFE-007 SAFE-009
func FuzzJSON(f *testing.F) {
	for _, s := range []string{`{"a":[1,2.5e3,"x\n",null,true,false],"b":{}}`, `[[],[[]],""]`, `"` + "\\" + `ud834` + "\\" + `udd1e` + "\\" + `udead\\\/"`, `{"a":1,"a":2}`, `-0.0e-0`, `1e400`, ` [1 , 2] `, `{"k`, `[1,]`, "\"\x01\""} {
		f.Add(s)
	}
	s := Name{Local: "s"}
	compile := func(src string) *Expr {
		e, err := Compile(src, CompileOptions{Variables: []Name{s}})
		if err != nil {
			f.Fatal(err)
		}
		return e
	}
	read := compile(`parse-json($s)`)
	tree := compile(`json-to-xml($s)`)
	viaText := compile(`deep-equal(parse-json($s), parse-json(serialize(parse-json($s), map{"method":"json"})))`)
	viaTree := compile(`deep-equal(parse-json($s), parse-json(xml-to-json(json-to-xml($s))))`)
	f.Fuzz(func(t *testing.T, text string) {
		opts := fuzzLimits
		opts.Variables = map[Name]Sequence{s: {String(text)}}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := read.Evaluate(ctx, nil, opts)
		mustBeError(t, "parse-json", err)
		_, terr := tree.Evaluate(ctx, nil, opts)
		mustBeError(t, "json-to-xml", terr)
		if strings.HasPrefix(code(err), "xpath3-") || strings.HasPrefix(code(terr), "xpath3-") {
			// a limit or a cancellation: both functions have their own nesting limits
			return
		}
		if (code(err) == "FOJS0001") != (code(terr) == "FOJS0001") {
			t.Fatalf("parse-json: %v; json-to-xml: %v", err, terr)
		}
		if err != nil {
			return
		}
		for _, e := range []*Expr{viaText, viaTree} {
			v, err := e.Evaluate(ctx, nil, opts)
			mustBeError(t, e.String(), err)
			if err == nil && !v[0].(Atomic).Bool() {
				t.Fatalf("%s is false for %q", e.String(), text)
			}
		}
	})
}
