package main

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The test executable is also the worker process: this is how the test checks restarting.
func TestMain(m *testing.M) {
	if w := os.Getenv("COMPARE_TEST_WORKER"); w != "" {
		f := strings.Split(w, "\t")
		from, _ := strconv.Atoi(f[2])
		if err := worker(candidateByName(f[0]), f[1], from, 5*time.Second); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// A worker process that dies during a test case gives status crash, and the remaining test cases are evaluated;
// after a test case with a goroutine left behind, the process is restarted from the next one.
func TestWorkerRestart(t *testing.T) {
	cases := make([]qt3Case, 5)
	for i := range cases {
		cases[i] = qt3Case{Set: "s", Name: "c" + strconv.Itoa(i), Expr: strconv.Itoa(i) + " + 1",
			Assert: leaf("assert-eq", strconv.Itoa(i+1))}
	}
	cases[4].Assert = leaf("assert-eq", "0")
	file := filepath.Join(t.TempDir(), "cases.gob")
	if err := writeCases(file, cases); err != nil {
		t.Fatal(err)
	}
	old := workerCommand
	defer func() { workerCommand = old }()
	for fault, want := range map[string]string{
		"":       "pass pass pass pass fail",
		"0:exit": "crash pass pass pass fail",
		"2:exit": "pass pass crash pass fail",
		"4:exit": "pass pass pass pass crash",
		"1:leak": "pass pass pass pass fail",
		"4:leak": "pass pass pass pass fail",
	} {
		workerCommand = func(exe, cand, casesFile string, from int, _ time.Duration) *exec.Cmd {
			cmd := exec.Command(exe)
			cmd.Env = append(os.Environ(), "COMPARE_TEST_WORKER="+cand+"\t"+casesFile+"\t"+strconv.Itoa(from),
				"COMPARE_TEST_FAULT="+fault)
			return cmd
		}
		status, detail, err := runWorkers(candidates[0], file, len(cases), time.Second)
		if err != nil {
			t.Fatalf("%q: %v", fault, err)
		}
		if got := strings.Join(status, " "); got != want {
			t.Errorf("%q: %s, want %s (%q)", fault, got, want, detail)
		}
		if strings.HasSuffix(fault, ":exit") && !slices.Contains(detail, "fatal error: simulated") {
			t.Errorf("%q: reasons %q", fault, detail)
		}
	}
}

func leaf(name, text string) assertion {
	return assertion{XMLName: xml.Name{Local: name}, Text: text}
}

func group(name string, children ...assertion) assertion {
	return assertion{XMLName: xml.Name{Local: name}, Children: children}
}

// Checking assertions on synthetic results: the evaluator is a table expression -> result.
func TestJudge(t *testing.T) {
	atom := func(s ...string) outcome {
		o := outcome{}
		for _, x := range s {
			o.items = append(o.items, item{kAtomic, x})
		}
		return o
	}
	boolean := func(b string) outcome { return outcome{items: []item{{kBoolean, b}}} }
	failed := outcome{status: statusError, detail: "FOAR0001"}
	norm := leaf("assert-string-value", " a  b ")
	norm.Norm = "true"
	errCode := leaf("error", "")
	errCode.Code = "XPTY0004"
	for _, tc := range []struct {
		name   string
		a      assertion
		table  map[string]outcome
		status string
	}{
		{"true", leaf("assert-true", ""), map[string]outcome{"E": boolean("true")}, statusPass},
		{"true but string", leaf("assert-true", ""), map[string]outcome{"E": atom("true")}, statusFail},
		{"false", leaf("assert-false", ""), map[string]outcome{"E": boolean("false")}, statusPass},
		{"false but true", leaf("assert-false", ""), map[string]outcome{"E": boolean("true")}, statusFail},
		{"empty", leaf("assert-empty", ""), map[string]outcome{"E": {}}, statusPass},
		{"not empty", leaf("assert-empty", ""), map[string]outcome{"E": atom("1")}, statusFail},
		{"count", leaf("assert-count", " 2 "), map[string]outcome{"E": atom("1", "2")}, statusPass},
		{"count differs", leaf("assert-count", "3"), map[string]outcome{"E": atom("1", "2")}, statusFail},
		{"string value", leaf("assert-string-value", "1 2"), map[string]outcome{"E": atom("1", "2")}, statusPass},
		{"string value differs", leaf("assert-string-value", "1  2"), map[string]outcome{"E": atom("1", "2")}, statusFail},
		{"string value normalized", norm, map[string]outcome{"E": atom("a", "b")}, statusPass},
		{"string value of a map", leaf("assert-string-value", ""), map[string]outcome{"E": {items: []item{{kind: kOther}}}}, statusFail},
		{"eq", leaf("assert-eq", "2"), map[string]outcome{"E": atom("2"), "(E) eq (2)": boolean("true")}, statusPass},
		{"eq false", leaf("assert-eq", "2"), map[string]outcome{"E": atom("3"), "(E) eq (2)": boolean("false")}, statusFail},
		{"eq check fails", leaf("assert-eq", "2"), map[string]outcome{"E": atom("3"), "(E) eq (2)": failed}, statusFail},
		{"deep-eq", leaf("assert-deep-eq", "1, 2"), map[string]outcome{"E": atom("1", "2"), "deep-equal((E), (1, 2))": boolean("true")}, statusPass},
		{"type", leaf("assert-type", "xs:integer"), map[string]outcome{"E": atom("1"), "(E) instance of xs:integer": boolean("true")}, statusPass},
		{"type false", leaf("assert-type", "xs:integer"), map[string]outcome{"E": atom("1"), "(E) instance of xs:integer": boolean("false")}, statusFail},
		{"error", errCode, map[string]outcome{"E": failed}, statusPass},
		{"error but value", errCode, map[string]outcome{"E": atom("1")}, statusFail},
		{"value but error", leaf("assert-true", ""), map[string]outcome{"E": failed}, statusError},
		{"all-of", group("all-of", leaf("assert-count", "1"), leaf("assert-string-value", "1")), map[string]outcome{"E": atom("1")}, statusPass},
		{"all-of one false", group("all-of", leaf("assert-count", "1"), leaf("assert-string-value", "2")), map[string]outcome{"E": atom("1")}, statusFail},
		{"any-of value or error", group("any-of", leaf("assert-string-value", "1"), errCode), map[string]outcome{"E": failed}, statusPass},
		{"any-of none", group("any-of", leaf("assert-string-value", "1"), errCode), map[string]outcome{"E": atom("2")}, statusFail},
		{"not", group("not", leaf("assert-empty", "")), map[string]outcome{"E": atom("2")}, statusPass},
		{"not holds", group("not", leaf("assert-empty", "")), map[string]outcome{"E": {}}, statusFail},
		{"panic", errCode, map[string]outcome{"E": {status: statusPanic, detail: "index out of range"}}, statusPanic},
		{"timeout", leaf("assert-empty", ""), map[string]outcome{"E": {status: statusTimeout}}, statusTimeout},
		{"panic in the check", leaf("assert-eq", "2"), map[string]outcome{"E": atom("2"), "(E) eq (2)": {status: statusPanic}}, statusPanic},
	} {
		ev := func(expr string) outcome {
			o, ok := tc.table[expr]
			if !ok {
				t.Errorf("%s: unexpected expression %q", tc.name, expr)
			}
			return o
		}
		status, detail := judge(&tc.a, "E", ev)
		if status != tc.status {
			t.Errorf("%s: status %s (%s), want %s", tc.name, status, detail, tc.status)
		}
		if (status == statusPass) != (detail == "") {
			t.Errorf("%s: status %s with reason %q", tc.name, status, detail)
		}
	}
}

func TestSelectionRules(t *testing.T) {
	if !assertionCheckable(ptr(group("all-of", leaf("assert-eq", "1"), group("not", leaf("error", ""))))) {
		t.Error("all-of(assert-eq, not(error)) is checkable")
	}
	for _, name := range []string{"assert", "assert-xml", "assert-permutation", "assert-serialization-error", "serialization-matches"} {
		if assertionCheckable(ptr(group("any-of", leaf("assert-true", ""), leaf(name, "")))) {
			t.Errorf("%s is not checkable", name)
		}
	}
	var env environment
	if err := xml.Unmarshal([]byte(`<environment><source role="." file="a.xml"/><namespace prefix="p" uri="urn:p"/></environment>`), &env); err != nil {
		t.Fatal(err)
	}
	if ok, reason := environmentFair(&env); !ok {
		t.Errorf("one context source and a namespace: %s", reason)
	}
	for _, src := range []string{
		`<environment><source role="." file="a.xml"/><source role="." file="b.xml"/></environment>`,
		`<environment><source role="$x" file="a.xml"/></environment>`,
		`<environment><source file="a.xml" uri="http://example.org/a"/></environment>`,
		`<environment><source role="." file="a.xml" uri="http://example.org/a"/></environment>`,
		`<environment><param name="x" select="1"/></environment>`,
		`<environment><collation uri="urn:c"/></environment>`,
		`<environment><static-base-uri uri="urn:b"/></environment>`,
		`<environment><decimal-format name="f"/></environment>`,
		`<environment><resource file="a.txt" uri="urn:a"/></environment>`,
		`<environment><collection uri="urn:a"/></environment>`,
		`<environment><schema uri="urn:a"/></environment>`,
		`<environment><context-item select="1"/></environment>`,
		`<environment><namespace prefix="" uri="urn:d"/></environment>`,
	} {
		var env environment
		if err := xml.Unmarshal([]byte(src), &env); err != nil {
			t.Fatal(err)
		}
		if ok, _ := environmentFair(&env); ok {
			t.Errorf("%s: selected", src)
		}
	}
}

func ptr[T any](v T) *T { return &v }

func TestBenchDocumentDeterministic(t *testing.T) {
	a, b := benchDocument(50), benchDocument(50)
	if !bytes.Equal(a, b) {
		t.Fatal("benchDocument gives two different documents")
	}
	if !bytes.HasPrefix(a, []byte(`<catalog xmlns:p="urn:p">`+"\n"+`<item id="1" kind="k1"><name>Item 1</name><price>1.10</price><p:tag p:w="1">t1</p:tag><note>Some text of item 1.</note></item>`)) {
		t.Errorf("benchDocument starts with %q", a[:160])
	}
	if n := bytes.Count(a, []byte("<item ")); n != 50 {
		t.Errorf("%d items, want 50", n)
	}
}

// Every candidate reads a small document and evaluates simple expressions through the tool's adapter.
func TestCandidates(t *testing.T) {
	src := benchDocument(3)
	for _, c := range candidates {
		doc, err := c.parse(src)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		for _, tc := range []struct {
			expr string
			want []item
		}{
			{"count(//item)", []item{{kAtomic, "3"}}},
			{"1 + 1", []item{{kAtomic, "2"}}},
			{"count(//item) eq 3", []item{{kBoolean, "true"}}},
			{"//p:tag[@p:w = '2']", []item{{kNode, "t2"}}},
			{"/catalog/item/@id", []item{{kNode, "1"}, {kNode, "2"}, {kNode, "3"}}},
			{"()", nil},
		} {
			compiled, err := c.compile(tc.expr, benchNS)
			if err != nil {
				t.Errorf("%s: %s: %v", c.name, tc.expr, err)
				continue
			}
			got, err := c.eval(context.Background(), compiled, doc, true)
			if err != nil {
				t.Errorf("%s: %s: %v", c.name, tc.expr, err)
				continue
			}
			if showResult(got) != showResult(tc.want) || len(got) != len(tc.want) {
				t.Errorf("%s: %s = %v, want %v", c.name, tc.expr, got, tc.want)
				continue
			}
			for i := range got {
				if got[i].kind != tc.want[i].kind {
					t.Errorf("%s: %s: item %d has kind %d, want %d", c.name, tc.expr, i+1, got[i].kind, tc.want[i].kind)
				}
			}
		}
		// without a context item, an expression that does not need one gives a result; a path is an error for a
		// candidate that can be run without one
		compiled, err := c.compile("1 + 1", nil)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got, err := c.eval(context.Background(), compiled, emptyDocument(c), !c.absent); err != nil || len(got) != 1 || got[0].s != "2" {
			t.Errorf("%s: 1 + 1 without a document = %v, %v", c.name, got, err)
		}
		if c.absent {
			compiled, err := c.compile("/", nil)
			if err == nil {
				_, err = c.eval(context.Background(), compiled, nil, false)
			}
			if err == nil {
				t.Errorf("%s: / without a context item is not an error", c.name)
			}
		}
	}
}

func TestGuardedEval(t *testing.T) {
	o, leaked := guardedEval(time.Second, func(context.Context) ([]item, error) { panic("boom") })
	if o.status != statusPanic || o.detail != "boom" || leaked {
		t.Errorf("panic: %+v, leaked %v", o, leaked)
	}
	o, leaked = guardedEval(20*time.Millisecond, func(ctx context.Context) ([]item, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	if o.status != statusTimeout || leaked {
		t.Errorf("canceled: %+v, leaked %v", o, leaked)
	}
	o, _ = guardedEval(time.Second, func(context.Context) ([]item, error) { return []item{{kAtomic, "1"}}, nil })
	if o.status != "" || len(o.items) != 1 {
		t.Errorf("value: %+v", o)
	}
}

// The candidate versions are pinned in go.mod.
func TestPinnedVersions(t *testing.T) {
	b, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"github.com/speedata/goxpath v1.0.23",
		"github.com/knroy/go-xml v1.8.1",
		"github.com/lestrrat-go/helium v0.12.0",
		"replace github.com/polestorm/goxpath3go => ../..",
	} {
		if !strings.Contains(string(b), want+"\n") {
			t.Errorf("go.mod does not have %q", want)
		}
	}
}

// compare.md is built from the TSV files: the summary counts what is in them.
func TestSummary(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(dir+"/"+name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("compare-agreement.tsv", "# goxpath3go tools/compare; date 2026-01-01\n# module a v1\n"+
		"test_set\tcase\tA\tB\nfn/x.xml\tc1\tpass\tfail\nfn/x.xml\tc2\tpass\tpanic\nop/y.xml\tc3\terror\tpass\n")
	write("compare-speed.tsv", "# goxpath3go tools/compare; date 2026-01-01\n# 3 timed runs of every operation\n"+
		"candidate\toperation\texpression\tresult\tmedian_ns\tmin_ns\tbytes\titerations\tnote\n"+
		"A\tparse\t\t\t1000\t900\t10\t5\t\nA\tcompile\t\t\t100\t90\t10\t5\t\nA\teval:e1\t//a\tsame\t200\t190\t1\t5\t\nA\teval:e2\t//b\tsame\t800\t700\t1\t5\t\n"+
		"B\tparse\t\t\t2000\t900\t10\t5\t\nB\tcompile\t\tn/a\t\t\t\t\t\nB\teval:e1\t//a\tsame\t400\t190\t1\t5\t\nB\teval:e2\t//b\tdifferent\t100\t90\t1\t5\t\n")
	write("compare-size.tsv", "# goxpath3go tools/compare; date 2026-01-01\ncandidate\tbytes\tadded_bytes\tmodules\tmodule_list\toutput\n"+
		"baseline\t1000000\t0\t0\t\t\nA\t3000000\t2000000\t1\tm1\tx\nB\t4000000\t3000000\t2\tm1 m2\tx\n")
	if err := writeSummary(dir); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(dir + "/compare.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"| A | 2 | 0 | 0 | 0 | 200 ns | 1.00 µs | 100 ns | 2000 kB | 1 |",
		"| B | 1 | 1 | 0 | 0 | 400 ns | 2.00 µs | n/a | 3000 kB | 2 |",
		"covers the 1 of 2 expressions",
		"| `//b` | 800 ns | (100 ns, different) |",
		"| fn | 2 | 2 | 0 |",
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("compare.md does not have %q:\n%s", want, b)
		}
	}
}
