package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Speed: the same document (generated, 5000 items) and the same expressions for every candidate. We measure
// reading the document, compiling the expressions and evaluating each expression. The evaluation time counts
// only when the candidate gives the same result as goxpath3go.

// benchDocument builds a catalog with n items, each with attributes, four elements and text (about 190
// bytes and 14 nodes per item); the same generator as in tools/compare in goxpathgo.
func benchDocument(n int) []byte {
	var b bytes.Buffer
	b.WriteString(`<catalog xmlns:p="urn:p">` + "\n")
	for i := 1; i <= n; i++ {
		id := strconv.Itoa(i)
		b.WriteString(`<item id="` + id + `" kind="k` + strconv.Itoa(i%7) + `"><name>Item ` + id + `</name><price>` +
			strconv.Itoa(i%100) + `.` + strconv.Itoa(i%10) + `0</price><p:tag p:w="` + strconv.Itoa(i%3) + `">t` +
			strconv.Itoa(i%13) + `</p:tag><note>Some text of item ` + id + `.</note></item>` + "\n")
	}
	b.WriteString(`</catalog>`)
	return b.Bytes()
}

const benchItems = 5000

var benchNS = map[string]string{"p": "urn:p"}

// The expressions are valid XPath 2.0, so that every candidate has a chance.
var benchExprs = []struct{ name, expr string }{
	{"child-path", "/catalog/item/name"},
	{"descendant", "//name"},
	{"count-descendant", "count(//item)"},
	{"attribute-equals", "/catalog/item[@id = '2500']"},
	{"descendant-attribute-equals", "//item[@id = '2500']/name"},
	{"position", "/catalog/item[2500]/name"},
	{"last", "/catalog/item[last()]/name"},
	{"decimal-compare", "/catalog/item[xs:decimal(price) gt 90]"},
	{"sum", "sum(/catalog/item/price/xs:decimal(.))"},
	{"string-function", "/catalog/item[contains(note, 'item 49')]"},
	{"prefixed", "//p:tag[@p:w = '1']"},
	{"union", "/catalog/item[@kind = 'k1'] | /catalog/item[@kind = 'k2']"},
	{"following", "count(/catalog/item[4000]/following::name)"},
	{"for-string-join", "string-join(for $i in /catalog/item[position() le 100] return string($i/@id), ',')"},
	{"distinct-values", "count(distinct-values(/catalog/item/@kind))"},
	{"matches", "count(/catalog/item[matches(name, '^Item [0-9]*7$')])"},
	{"some-satisfies", "some $i in /catalog/item satisfies $i/@id = '4999'"},
}

type speedResult struct {
	cand, op, expr string
	result         string // "same", "different", "error", "panic", "timeout", or "" for parse and compile
	note           string
	iterations     int
	median, min    float64 // ns per operation
	bytes          float64 // bytes allocated per operation
}

// task is one measured operation.
type task struct {
	res  *speedResult
	f    func() error
	iter int
}

const (
	batchTime  = 40 * time.Millisecond // how long one measured batch should take
	verifyTime = 20 * time.Second      // limit for one evaluation when checking the result
)

// showResult writes a result for comparison between candidates: the kind (node, atomic value, other)
// and the string value of each item.
func showResult(items []item) string {
	var b strings.Builder
	for _, it := range items {
		switch it.kind {
		case kNode:
			b.WriteString("node ")
		case kOther:
			b.WriteString("other ")
		default:
			b.WriteString("atomic ")
		}
		b.WriteString(strconv.Quote(it.s) + "\n")
	}
	return b.String()
}

func measureSpeed(runs int) ([]*speedResult, error) {
	src := benchDocument(benchItems)
	bg := context.Background()
	var results []*speedResult
	var tasks []*task
	add := func(r *speedResult, f func() error) {
		results = append(results, r)
		if f != nil {
			tasks = append(tasks, &task{res: r, f: f})
		}
	}
	var reference []string
	for ci, cand := range candidates {
		var doc any
		o, _ := guardedEval(verifyTime, func(context.Context) ([]item, error) {
			var err error
			doc, err = cand.parse(src)
			return nil, err
		})
		if o.status != "" {
			return nil, fmt.Errorf("%s: parse: %s: %s", cand.name, o.status, o.detail)
		}
		add(&speedResult{cand: cand.name, op: "parse"}, func() error { _, err := cand.parse(src); return err })
		if cand.separate {
			add(&speedResult{cand: cand.name, op: "compile"}, nil)
		} else {
			add(&speedResult{cand: cand.name, op: "compile", result: "n/a",
				note: "no separate compilation; the library keeps the expressions it has read, so the time of evaluation does not include reading the expression"}, nil)
		}
		compileResult := results[len(results)-1]
		var compilable []string
		for ei, be := range benchExprs {
			r := &speedResult{cand: cand.name, op: "eval:" + be.name, expr: be.expr}
			var compiled any
			o, _ := guardedEval(verifyTime, func(context.Context) ([]item, error) {
				var err error
				compiled, err = cand.compile(be.expr, benchNS)
				return nil, err
			})
			if o.status != "" {
				if ci == 0 {
					return nil, fmt.Errorf("goxpath3go: %s: %s", be.expr, o.detail)
				}
				r.result, r.note = o.status, "compile: "+oneLine(o.detail)
				add(r, nil)
				continue
			}
			compilable = append(compilable, be.expr)
			o, leaked := guardedEval(verifyTime, func(ctx context.Context) ([]item, error) {
				return cand.eval(ctx, compiled, doc, true)
			})
			if leaked {
				return nil, fmt.Errorf("%s: %s does not stop after %v; remove the expression or the candidate", cand.name,
					be.expr, verifyTime)
			}
			got := showResult(o.items)
			if ci == 0 {
				if o.status != "" {
					return nil, fmt.Errorf("goxpath3go: %s: %s", be.expr, o.detail)
				}
				reference = append(reference, got)
			}
			switch {
			case o.status != "":
				r.result, r.note = o.status, oneLine(o.detail)
				add(r, nil)
				continue
			case got != reference[ei]:
				r.result = "different"
				if len(o.items) == 1 && len(got) < 80 {
					r.note = "result: " + strings.TrimSpace(got) + "; reference: " + strings.TrimSpace(firstLine(reference[ei]))
				} else {
					r.note = fmt.Sprintf("result: %d items, reference: %d items", len(o.items), strings.Count(reference[ei], "\n"))
				}
			default:
				r.result = "same"
			}
			// the time is measured even with a different result (the result column says it is not comparable)
			add(r, func() error { _, err := cand.run(bg, compiled, doc, true); return err })
		}
		if cand.separate && len(compilable) > 0 {
			compileResult.note = fmt.Sprintf("%d of %d expressions compile; time per expression", len(compilable), len(benchExprs))
			tasks = append(tasks, &task{res: compileResult, f: func() error {
				for _, e := range compilable {
					if _, err := cand.compile(e, benchNS); err != nil {
						return err
					}
				}
				return nil
			}})
			compileResult.iterations = -len(compilable) // divisor, set below
		}
	}
	// calibration: how many repetitions fit in one batch
	for _, t := range tasks {
		start := time.Now()
		if err := t.f(); err != nil {
			return nil, fmt.Errorf("%s %s: %v", t.res.cand, t.res.op, err)
		}
		one := time.Since(start)
		t.iter = 1
		if one < batchTime {
			t.iter = int(batchTime/max(one, time.Microsecond)) + 1
		}
	}
	// batches alternate over all operations, so that disturbances are spread evenly
	samples := make([][]float64, len(tasks))
	var ms runtime.MemStats
	for run := 0; run < runs; run++ {
		for ti, t := range tasks {
			runtime.GC()
			var before uint64
			if run == 0 {
				runtime.ReadMemStats(&ms)
				before = ms.TotalAlloc
			}
			start := time.Now()
			for i := 0; i < t.iter; i++ {
				if err := t.f(); err != nil {
					return nil, fmt.Errorf("%s %s: %v", t.res.cand, t.res.op, err)
				}
			}
			elapsed := time.Since(start)
			if run == 0 {
				runtime.ReadMemStats(&ms)
				t.res.bytes = float64(ms.TotalAlloc-before) / float64(t.iter)
			}
			samples[ti] = append(samples[ti], float64(elapsed.Nanoseconds())/float64(t.iter))
		}
		fmt.Fprintf(os.Stderr, "speed: run %d of %d\n", run+1, runs)
	}
	for ti, t := range tasks {
		s := samples[ti]
		slices.Sort(s)
		div := 1.0
		if t.res.iterations < 0 {
			div = float64(-t.res.iterations)
		}
		t.res.iterations = t.iter
		t.res.min = s[0] / div
		t.res.median = (s[(len(s)-1)/2] + s[len(s)/2]) / 2 / div
		t.res.bytes /= div
	}
	return results, nil
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

func writeSpeed(path string, e env, rs []*speedResult) error {
	var w strings.Builder
	e.header(&w)
	fmt.Fprintf(&w, "# document: generated catalog with %d items (%d bytes), benchDocument in tools/compare/speed.go\n",
		benchItems, len(benchDocument(benchItems)))
	fmt.Fprintf(&w, "# %d timed runs of every operation, taken in turn; a run repeats the operation `iterations` times\n", e.runs)
	w.WriteString("# median_ns, min_ns: time of one operation; bytes: memory allocated by one operation (first run)\n")
	w.WriteString("# evaluation: the context item is the document node; the time does not include turning the result into text\n")
	w.WriteString("# result: same = the items of the result (node or atomic value, and string value) equal those of goxpath3go;\n")
	w.WriteString("# a time with another result is not comparable\n")
	w.WriteString("candidate\toperation\texpression\tresult\tmedian_ns\tmin_ns\tbytes\titerations\tnote\n")
	for _, r := range rs {
		if r.iterations == 0 {
			fmt.Fprintf(&w, "%s\t%s\t%s\t%s\t\t\t\t\t%s\n", r.cand, r.op, r.expr, r.result, r.note)
			continue
		}
		fmt.Fprintf(&w, "%s\t%s\t%s\t%s\t%.0f\t%.0f\t%.0f\t%d\t%s\n", r.cand, r.op, r.expr, r.result, r.median, r.min,
			r.bytes, r.iterations, r.note)
	}
	return os.WriteFile(path, []byte(w.String()), 0o644)
}
