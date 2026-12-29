package xpath3

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func code(err error) string {
	var x *Error
	if errors.As(err, &x) {
		return x.Code
	}
	if err == nil {
		return ""
	}
	return "not an *Error: " + err.Error()
}

func evalCode(src string, opts EvalOptions) string {
	e, err := Compile(src, CompileOptions{})
	if err != nil {
		return code(err)
	}
	_, err = e.Evaluate(context.Background(), nil, opts)
	return code(err)
}

// REQ: SAFE-001
func TestExpressionDepthLimit(t *testing.T) {
	for name, src := range map[string]string{
		"parentheses": strings.Repeat("(", 5000) + "1" + strings.Repeat(")", 5000),
		"predicates":  "a" + strings.Repeat("[a", 5000) + strings.Repeat("]", 5000),
		"unary":       strings.Repeat("-", 100000) + "1",
		"arrays":      strings.Repeat("[", 5000) + strings.Repeat("]", 5000),
		"calls":       strings.Repeat("not(", 5000) + "1" + strings.Repeat(")", 5000),
		"types":       "1 instance of " + strings.Repeat("array(", 5000) + "*" + strings.Repeat(")", 5000),
		"comments":    strings.Repeat("(:", 100000) + strings.Repeat(":)", 100000) + "1",
	} {
		_, err := Compile(src, CompileOptions{})
		if name == "comments" {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if got := code(err); got != CodeLimitExprDepth {
			t.Errorf("%s: got %q, want %s", name, got, CodeLimitExprDepth)
		}
	}
	if _, err := Compile("((1))", CompileOptions{MaxDepth: 2}); code(err) != CodeLimitExprDepth {
		t.Errorf("MaxDepth 2: %v", err)
	}
	// a long chain of operators is not endless nesting, but it must not overflow the stack either
	if _, err := Compile("1"+strings.Repeat("+1", 200000), CompileOptions{}); err != nil && code(err) != CodeLimitExprDepth {
		t.Errorf("long chain: %v", err)
	}
}

// REQ: SAFE-002
func TestStepLimitAndCancel(t *testing.T) {
	const heavy = `count(for $a in 1 to 1000, $b in 1 to 1000, $c in 1 to 1000 return 1[. = 2])`
	if got := evalCode(heavy, EvalOptions{}); got != CodeLimitSteps {
		t.Errorf("default limit: got %q, want %s", got, CodeLimitSteps)
	}
	if got := evalCode(`sum(1 to 1000)`, EvalOptions{MaxSteps: 100}); got != CodeLimitSteps {
		t.Errorf("MaxSteps 100: got %q", got)
	}
	e, err := Compile(heavy, CompileOptions{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = e.Evaluate(ctx, nil, EvalOptions{MaxSteps: 1 << 40})
	if code(err) != CodeCanceled || !errors.Is(err, context.Canceled) {
		t.Errorf("canceled context: %v", err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err = e.Evaluate(ctx, nil, EvalOptions{MaxSteps: 1 << 40})
	if code(err) != CodeCanceled || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("deadline: %v", err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("the evaluation stopped %v after the deadline", d)
	}
}

// REQ: SAFE-003
func TestValueLimits(t *testing.T) {
	for _, tc := range []struct {
		src  string
		opts EvalOptions
		want string
	}{
		{`1 to 10000000`, EvalOptions{}, CodeLimitSequence},
		{`count((1 to 600000, 1 to 600000))`, EvalOptions{}, CodeLimitSequence},
		{`(1 to 100) ! (1 to 100)`, EvalOptions{MaxSequence: 1000}, CodeLimitSequence},
		{`for $i in 1 to 100 return (1 to 100)`, EvalOptions{MaxSequence: 1000}, CodeLimitSequence},
		{`1 to 5`, EvalOptions{MaxSequence: 5}, ""},
		{`string-join((1 to 1000) ! "0123456789")`, EvalOptions{MaxStringLength: 5000}, CodeLimitString},
		{`concat("0123456789", "0123456789")`, EvalOptions{MaxStringLength: 15}, CodeLimitString},
		{`"0123456789" || "0123456789"`, EvalOptions{MaxStringLength: 15}, CodeLimitString},
		{`let $f := function($f, $n) { $f($f, $n + 1) } return $f($f, 0)`, EvalOptions{}, CodeLimitCallDepth},
		{`let $f := function($f, $n) { if ($n = 0) then 0 else $f($f, $n - 1) } return $f($f, 20)`, EvalOptions{MaxCallDepth: 10}, CodeLimitCallDepth},
		{`let $f := function($f, $n) { if ($n = 0) then 0 else $f($f, $n - 1) } return $f($f, 20)`, EvalOptions{}, ""},
		// the number of digits of xs:integer and xs:decimal: W3C codes for exceeding an implementation limit
		{`xs:integer(string-join((1 to 5000) ! "9"))`, EvalOptions{}, "FOCA0003"},
		{`fold-left(1 to 100000, 1, function($a, $b) { $a * 1000000007 })`, EvalOptions{}, "FOAR0002"},
		{`1e0 * 1e308 * 10`, EvalOptions{}, ""},
	} {
		if got := evalCode(tc.src, tc.opts); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.src, got, tc.want)
		}
	}
}

// REQ: SAFE-004
func TestDocumentLimits(t *testing.T) {
	wide := "<r>" + strings.Repeat("<a/>", 100) + "</r>"
	if _, err := Parse(strings.NewReader(wide), ParseOptions{MaxNodes: 50}); code(err) != CodeLimitNodes {
		t.Errorf("MaxNodes: %v", err)
	}
	if _, err := Parse(strings.NewReader(wide), ParseOptions{MaxNodes: 102}); err != nil {
		t.Errorf("MaxNodes 102: %v", err)
	}
	deep := strings.Repeat("<a>", 20) + strings.Repeat("</a>", 20)
	if _, err := Parse(strings.NewReader(deep), ParseOptions{MaxDepth: 10}); code(err) != CodeLimitTreeDepth && code(err) != CodeDocument {
		t.Errorf("MaxDepth: %v", err)
	}
	b := NewBuilder(BuildOptions{MaxDepth: 3})
	var err error
	for i := 0; i < 5 && err == nil; i++ {
		err = b.StartElement("", "a", "", nil)
	}
	if code(err) != CodeLimitTreeDepth {
		t.Errorf("Builder MaxDepth: %v", err)
	}
}

// REQ: SAFE-006
func TestNoAmbientAccess(t *testing.T) {
	for src, want := range map[string]string{
		`doc("file:///etc/passwd")`:           "FODC0002",
		`doc("http://example.org/")`:          "FODC0002",
		`doc-available("file:///etc/passwd")`: "",
		`collection()`:                        "FODC0002",
		`collection("file:///tmp")`:           "FODC0002",
		`environment-variable("PATH")`:        "",
		`available-environment-variables()`:   "",
	} {
		if got := evalCode(src, EvalOptions{}); got != want {
			t.Errorf("%s: got %q, want %q", src, got, want)
		}
	}
	for _, src := range []string{`doc-available("file:///etc/passwd")`, `exists(environment-variable("PATH"))`, `exists(available-environment-variables())`} {
		e, _ := Compile(src, CompileOptions{})
		v, err := e.Evaluate(context.Background(), nil, EvalOptions{})
		if err != nil || show(v) != "false" {
			t.Errorf("%s: %s, %v", src, show(v), err)
		}
	}
	// only the caller gives documents; the same URI is the same node, and an error of the caller is wrapped
	d := sampleDoc(t)
	calls := 0
	broken := errors.New("broken")
	opts := EvalOptions{Doc: func(uri string) (*Document, error) {
		calls++
		switch uri {
		case "http://example.org/a.xml":
			return d, nil
		case "http://example.org/broken.xml":
			return nil, broken
		}
		return nil, nil
	}}
	e, err := Compile(`doc("a.xml") is doc("http://example.org/a.xml"), doc("a.xml")/doc/a[1]/string()`, CompileOptions{BaseURI: "http://example.org/x/../"})
	if err != nil {
		t.Fatal(err)
	}
	v, err := e.Evaluate(context.Background(), nil, opts)
	if err != nil || show(v) != `true "one"` || calls != 1 {
		t.Errorf("doc: %s, %v, %d calls", show(v), err, calls)
	}
	e, _ = Compile(`doc("http://example.org/broken.xml")`, CompileOptions{})
	if _, err = e.Evaluate(context.Background(), nil, opts); code(err) != "FODC0002" || !errors.Is(err, broken) {
		t.Errorf("broken document: %v", err)
	}
}

// TestTextCountsAsSteps: a step includes the text that the evaluation reads or builds, so repeated work on
// a long string ends with the step limit instead of lasting arbitrarily long (ADR 0008).
// REQ: SAFE-011
func TestTextCountsAsSteps(t *testing.T) {
	long := String(strings.Repeat("abcabcab", 1<<17)) // 1 MiB
	name := Name{Local: "long"}
	d := doc(t, `<r>`+strings.Repeat(`<i>`+strings.Repeat("text ", 200)+`</i>`, 1000)+`</r>`)
	for _, src := range []string{
		`count(for $i in 1 to 100000 return upper-case($long))`,
		`count(for $i in 1 to 100000 return translate($long, 'abc', 'xyz'))`,
		`count(for $i in 1 to 100000 return normalize-space($long))`,
		`count(for $i in 1 to 100000 return encode-for-uri($long))`,
		`count(for $i in 1 to 100000 return contains($long, 'zz'))`,
		`count(for $i in 1 to 100000 return $long eq ($long || 'x'))`,
		`count(for $i in 1 to 100000 return $long = ($long || 'x'))`,
		`count(for $i in 1 to 100000 return matches($long, 'c$'))`,
		`count(for $i in 1 to 100000 return string(/))`,
		`count(for $i in 1 to 100000 return / = 'x')`,
		`count(for $i in 1 to 100000 return string-length(/))`,
		`let $f := upper-case#1 return count(for $i in 1 to 100000 return $f($long))`,
	} {
		e, err := Compile(src, CompileOptions{Variables: []Name{name}})
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		start := time.Now()
		_, err = e.Evaluate(context.Background(), d.Root(), EvalOptions{Variables: map[Name]Sequence{name: {long}}})
		if got := code(err); got != CodeLimitSteps {
			t.Errorf("%s: got %q, want %s", src, got, CodeLimitSteps)
		}
		// under the race detector the time says nothing (more than ten times slower)
		if took := time.Since(start); took > 10*time.Second && !raceEnabled {
			t.Errorf("%s: stopped only after %v", src, took)
		}
	}
	// ordinary work on short strings does not get noticeably more expensive
	e, err := Compile(`count(for $i in 1 to 100000 return upper-case('abc'))`, CompileOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, u, err := e.evaluate(context.Background(), nil, EvalOptions{}); err != nil || u.steps > 1_000_000 {
		t.Errorf("short strings: %d steps, %v", u.steps, err)
	}
}

// REQ: SAFE-012
func TestBuilderTextLimit(t *testing.T) {
	b := NewBuilder(BuildOptions{MaxText: 10})
	if err := b.StartElement("", "r", "", nil); err != nil {
		t.Fatal(err)
	}
	if err := b.Attribute("", "a", "", "12345"); err != nil {
		t.Fatal(err)
	}
	if err := b.Text("12345"); err != nil {
		t.Fatal(err)
	}
	err := b.Text("6")
	if code(err) != CodeLimitText || !IsLimit(err) {
		t.Fatalf("got %v", err)
	}
	if _, err := b.Document(); code(err) != CodeLimitText {
		t.Fatalf("Document: %v", err)
	}
}

// REQ: API-010
func TestIsLimitAndEffectiveBoolean(t *testing.T) {
	e, err := Compile(`count(1 to 1000000)`, CompileOptions{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.EvaluateBool(context.Background(), nil, EvalOptions{MaxSteps: 10})
	if !IsLimit(err) || !IsLimit(fmt.Errorf("wrapped: %w", err)) {
		t.Errorf("limit not recognized: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = e.EvaluateBool(ctx, nil, EvalOptions{}); IsLimit(err) || err == nil {
		t.Errorf("canceled: %v", err)
	}
	if IsLimit(nil) || IsLimit(xerr("FORG0006", "x")) || IsLimit(errors.New("xpath3-limit-steps")) {
		t.Error("IsLimit accepts what is not a limit")
	}
	for src, want := range map[string]string{
		`()`: "false", `0`: "false", `'a'`: "true", `''`: "false", `xs:double('NaN')`: "false",
		`(1, 2)`: "FORG0006", `1 = 1`: "true", `xs:date('2026-01-01')`: "FORG0006",
	} {
		e, err := Compile(src, CompileOptions{})
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if v, err := e.EvaluateBool(context.Background(), nil, EvalOptions{}); err != nil {
			got = code(err)
		} else {
			got = fmt.Sprint(v)
		}
		if got != want {
			t.Errorf("%s: %s, want %s", src, got, want)
		}
	}
}

// REQ: API-011
func TestEmptyDefaultCollection(t *testing.T) {
	for _, tc := range []struct {
		src   string
		empty bool
		want  string
	}{
		{`collection()`, false, "FODC0002"},
		{`collection()`, true, ""},
		{`collection(())`, true, ""},
		{`uri-collection()`, true, ""},
		{`uri-collection(())`, true, ""},
		{`empty(collection())`, true, "true"},
		{`collection("urn:c")`, true, "FODC0002"},
		{`uri-collection("urn:c")`, true, "FODC0002"},
		{`collection("%zz")`, true, "FODC0004"},
	} {
		e, err := Compile(tc.src, CompileOptions{})
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if v, err := e.Evaluate(context.Background(), nil, EvalOptions{EmptyDefaultCollection: tc.empty}); err != nil {
			got = code(err)
		} else {
			got = seqString(v)
		}
		if got != tc.want {
			t.Errorf("%s (empty %v): %q, want %q", tc.src, tc.empty, got, tc.want)
		}
	}
	// The same in XPath 2.0 mode (XSD 1.1 assertions).
	e, err := Compile(`empty(collection())`, CompileOptions{Language: LanguageXPath20})
	if err != nil {
		t.Fatal(err)
	}
	if v, err := e.EvaluateBool(context.Background(), nil, EvalOptions{EmptyDefaultCollection: true}); err != nil || !v {
		t.Errorf("XPath 2.0: %v %v", v, err)
	}
}
