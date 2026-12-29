package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/gob"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/metrics"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Agreement: every selected test case of the W3C QT3 suite goes to every candidate, and the result is checked with
// the assertions of the test case. The check is the same for every candidate, goxpath3go included (its own result
// does not come from qt3run): value assertions (assert-eq, assert-deep-eq, assert-type) are computed by the
// candidate itself as an expression built from the test expression, the rest read the result in the common form.

// Statuses of one test case.
const (
	statusPass    = "pass"    // the result satisfies the assertions
	statusFail    = "fail"    // a value that does not satisfy the assertions
	statusError   = "error"   // an error where the test case expects a value
	statusPanic   = "panic"   // a panic of the library (recovered)
	statusTimeout = "timeout" // no result within the time limit
	statusCrash   = "crash"   // the process did not survive the test case: a fatal Go runtime error or the memory limit
)

var statuses = []string{statusPass, statusFail, statusError, statusPanic, statusTimeout, statusCrash}

// outcome is the result of one evaluation: items or a status ("error", "panic", "timeout") with a description.
type outcome struct {
	items  []item
	status string
	detail string
}

// evaluator evaluates an expression with the same candidate and in the same context as the test expression.
type evaluator func(expr string) outcome

// checker checks the assertions of one test case; it remembers whether any evaluation ended in a panic or a
// timeout.
type checker struct {
	expr           string
	ev             evaluator
	res            outcome
	panic, timeout bool
	why            string // the first unsatisfied assertion
}

func (c *checker) run(expr string) outcome {
	o := c.ev(expr)
	switch o.status {
	case statusPanic:
		c.panic = true
		c.note("panic: " + o.detail)
	case statusTimeout:
		c.timeout = true
		c.note("timeout: " + o.detail)
	}
	return o
}

func (c *checker) note(why string) {
	if c.why == "" {
		c.why = why
	}
}

func isTrue(o outcome) bool {
	return o.status == "" && len(o.items) == 1 && o.items[0].kind == kBoolean && o.items[0].s == "true"
}

func showItems(items []item) string {
	if len(items) == 0 {
		return "()"
	}
	var b strings.Builder
	for i, it := range items {
		if i == 5 {
			fmt.Fprintf(&b, " … (%d items)", len(items))
			break
		}
		if i > 0 {
			b.WriteString(", ")
		}
		switch it.kind {
		case kNode:
			b.WriteString("node " + strconv.Quote(it.s))
		case kOther:
			b.WriteString("map/array/function")
		default:
			b.WriteString(strconv.Quote(it.s))
		}
	}
	return b.String()
}

// derived evaluates an expression built from the test expression and expects a single value true.
func (c *checker) derived(kind, expr string) bool {
	o := c.run(expr)
	if isTrue(o) {
		return true
	}
	if o.status != "" {
		c.note(kind + ": " + o.status + ": " + o.detail)
	} else {
		c.note(kind + ": the check gives " + showItems(o.items) + "; result " + showItems(c.res.items))
	}
	return false
}

func (c *checker) check(a *assertion) bool {
	name := a.XMLName.Local
	switch name {
	case "any-of":
		for i := range a.Children {
			if c.check(&a.Children[i]) {
				return true
			}
		}
		return false
	case "all-of":
		for i := range a.Children {
			if !c.check(&a.Children[i]) {
				return false
			}
		}
		return true
	case "not":
		if len(a.Children) != 1 {
			return false
		}
		if c.check(&a.Children[0]) {
			c.note("not: the inner assertion holds")
			return false
		}
		return true
	case "error":
		// any error counts; the code is not compared (the candidates have no common way of reporting it)
		if c.res.status == statusError {
			return true
		}
		if c.res.status == "" {
			c.note("expected error " + a.Code + ", got " + showItems(c.res.items))
		}
		return false
	}
	if c.res.status != "" {
		c.note(c.res.status + ": " + c.res.detail)
		return false
	}
	items := c.res.items
	switch name {
	case "assert-true", "assert-false":
		if len(items) == 1 && items[0].kind == kBoolean && items[0].s == strings.TrimPrefix(name, "assert-") {
			return true
		}
		c.note(name + ": result " + showItems(items))
		return false
	case "assert-empty":
		if len(items) == 0 {
			return true
		}
		c.note("assert-empty: result " + showItems(items))
		return false
	case "assert-count":
		n, _ := strconv.Atoi(strings.TrimSpace(a.Text))
		if len(items) == n {
			return true
		}
		c.note("assert-count " + strings.TrimSpace(a.Text) + ": result has " + strconv.Itoa(len(items)) + " items")
		return false
	case "assert-string-value":
		parts := make([]string, len(items))
		for i, it := range items {
			if it.kind == kOther {
				c.note("assert-string-value: the result has no string value: " + showItems(items))
				return false
			}
			parts[i] = it.s
		}
		got, want := strings.Join(parts, " "), a.Text
		if a.Norm == "true" {
			got, want = strings.Join(strings.Fields(got), " "), strings.Join(strings.Fields(want), " ")
		}
		if got == want {
			return true
		}
		c.note("assert-string-value " + strconv.Quote(want) + ": got " + strconv.Quote(got))
		return false
	case "assert-eq":
		return c.derived("assert-eq "+a.Text, "("+c.expr+") eq ("+a.Text+")")
	case "assert-deep-eq":
		return c.derived("assert-deep-eq "+a.Text, "deep-equal(("+c.expr+"), ("+a.Text+"))")
	case "assert-type":
		return c.derived("assert-type "+a.Text, "("+c.expr+") instance of "+a.Text)
	}
	c.note("assertion " + name + " is not checked")
	return false
}

// judge evaluates the test expression and checks the assertions: the status of the test case and the reason when it is not pass.
func judge(a *assertion, expr string, ev evaluator) (status, detail string) {
	c := &checker{expr: expr, ev: ev}
	c.res = c.run(expr)
	ok := c.check(a)
	switch {
	case c.panic:
		return statusPanic, c.why
	case c.timeout:
		return statusTimeout, c.why
	case ok:
		return statusPass, ""
	case c.res.status == statusError:
		return statusError, c.why
	}
	return statusFail, c.why
}

// guardedEval calls f with panic recovery and a time limit. The context ends after the limit; a candidate that
// ignores it gets one more second, then the test case is a timeout and the goroutine stays behind (leaked): the
// worker process then exits after writing the result, so that the goroutine does not occupy the CPU.
func guardedEval(limit time.Duration, f func(ctx context.Context) ([]item, error)) (o outcome, leaked bool) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	ch := make(chan outcome, 1)
	go func() {
		var r outcome
		defer func() {
			if p := recover(); p != nil {
				r = outcome{status: statusPanic, detail: fmt.Sprint(p)}
			}
			ch <- r
		}()
		items, err := f(ctx)
		if err != nil {
			r = outcome{status: statusError, detail: err.Error()}
			return
		}
		r = outcome{items: items}
	}()
	select {
	case r := <-ch:
		if r.status != "" && ctx.Err() != nil {
			return outcome{status: statusTimeout, detail: "no result after " + limit.String()}, false
		}
		return r, false
	case <-time.After(limit + time.Second):
		return outcome{status: statusTimeout, detail: "no result after " + limit.String() + ", not canceled"}, true
	}
}

func oneLine(s string) string {
	s = strings.NewReplacer("\t", " ", "\n", " ", "\r", " ").Replace(strings.ToValidUTF8(s, "\uFFFD"))
	if r := []rune(s); len(r) > 300 {
		s = string(r[:300]) + "…"
	}
	return s
}

// ---- worker process

// A candidate evaluates the test cases in a separate process: a fatal Go runtime error (stack overflow, out of
// memory) is not a recoverable panic and would kill the whole run. The worker process prints one line per test
// case; the main process restarts it from the next test case when it exits early.

const memoryLimit = 4 << 30 // heap bytes after which the worker process ends the test case as crash

func heapBytes() uint64 {
	s := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	metrics.Read(s)
	return s[0].Value.Uint64()
}

// worker evaluates the test cases from index from and prints "index, status, reason". After a test case that left
// a running goroutine or exceeded the memory limit, it prints the line "exit" and ends the process.
func worker(cand *candidate, casesFile string, from int, limit time.Duration) error {
	cases, err := readCases(casesFile)
	if err != nil {
		return err
	}
	out := bufio.NewWriter(os.Stdout)
	var mu sync.Mutex
	current := -1
	report := func(i int, status, detail string, exit bool) {
		mu.Lock()
		defer mu.Unlock()
		if i != current {
			return // test case already written
		}
		current = -1
		fmt.Fprintf(out, "%d\t%s\t%s\n", i, status, oneLine(detail))
		if exit {
			fmt.Fprintln(out, "exit")
			out.Flush()
			os.Exit(0)
		}
		out.Flush()
	}
	go func() {
		for {
			time.Sleep(20 * time.Millisecond)
			if heapBytes() > memoryLimit {
				mu.Lock()
				i := current
				mu.Unlock()
				if i >= 0 {
					report(i, statusCrash, fmt.Sprintf("heap above %d MiB", memoryLimit>>20), true)
				}
			}
		}
	}()
	type parsed struct {
		doc any
		err string
	}
	docs := map[string]*parsed{}
	for i := from; i < len(cases); i++ {
		c := &cases[i]
		mu.Lock()
		current = i
		mu.Unlock()
		leakedAny := false
		if fault := os.Getenv("COMPARE_TEST_FAULT"); fault != "" {
			// only for the restart test: "index:exit" ends the process in the middle of a test case,
			// "index:leak" fakes a goroutine left behind after a timeout
			switch fault {
			case strconv.Itoa(i) + ":exit":
				fmt.Fprintln(os.Stderr, "fatal error: simulated")
				os.Exit(2)
			case strconv.Itoa(i) + ":leak":
				leakedAny = true
			}
		}
		var d *parsed
		if c.Doc != "" {
			if d = docs[c.Doc]; d == nil {
				d = &parsed{}
				src, err := os.ReadFile(c.Doc)
				if err != nil {
					return err
				}
				func() {
					defer func() {
						if p := recover(); p != nil {
							d.err = fmt.Sprintf("panic reading the document: %v", p)
						}
					}()
					doc, err := cand.parse(src)
					if err != nil {
						d.err = "reading the document: " + err.Error()
					}
					d.doc = doc
				}()
				docs[c.Doc] = d
			}
		}
		ev := func(expr string) outcome {
			o, leaked := guardedEval(limit, func(ctx context.Context) ([]item, error) {
				compiled, err := cand.compile(expr, c.NS)
				if err != nil {
					return nil, err
				}
				if d == nil {
					return cand.eval(ctx, compiled, emptyDocument(cand), !cand.absent)
				}
				return cand.eval(ctx, compiled, d.doc, true)
			})
			leakedAny = leakedAny || leaked
			return o
		}
		if d != nil && d.err != "" {
			// the candidate did not read the context document: an error even when the test case expects an error
			report(i, statusError, d.err, false)
			continue
		}
		status, detail := judge(&c.Assert, c.Expr, ev)
		report(i, status, detail, leakedAny)
	}
	return out.Flush()
}

var (
	emptyDocs   = map[string]any{}
	emptyDocsMu sync.Mutex
)

// emptyDocument is the document for a candidate that cannot be run without a context item (absent ==
// false): a test case without a document then gets an empty element. The others get no context item
// and do not need a document.
func emptyDocument(cand *candidate) any {
	if cand.absent {
		return nil
	}
	emptyDocsMu.Lock()
	defer emptyDocsMu.Unlock()
	if d, ok := emptyDocs[cand.name]; ok {
		return d
	}
	d, err := cand.parse([]byte("<empty/>"))
	if err != nil {
		panic(err)
	}
	emptyDocs[cand.name] = d
	return d
}

func writeCases(path string, cases []qt3Case) error {
	var b bytes.Buffer
	if err := gob.NewEncoder(&b).Encode(cases); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func readCases(path string) ([]qt3Case, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var cases []qt3Case
	err = gob.NewDecoder(bufio.NewReader(f)).Decode(&cases)
	return cases, err
}

// ---- main process

type agreement struct {
	sel    *selection
	status [][]string // [candidate][test case]
	detail [][]string
	limit  time.Duration
}

// workerCommand builds the worker process command; the test replaces it with its own executable.
var workerCommand = func(exe, cand, casesFile string, from int, limit time.Duration) *exec.Cmd {
	return exec.Command(exe, "-timeout", limit.String(), "worker", cand, casesFile, strconv.Itoa(from))
}

// runWorkers evaluates all test cases with one candidate, starting the worker process as many times as needed.
func runWorkers(cand *candidate, casesFile string, n int, limit time.Duration) (status, detail []string, err error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, nil, err
	}
	status, detail = make([]string, n), make([]string, n)
	next, restarts := 0, 0
	for next < n {
		cmd := workerCommand(exe, cand.name, casesFile, next, limit)
		var stderr bytes.Buffer
		cmd.Stderr = &tail{max: 1 << 16, buf: &stderr}
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return nil, nil, err
		}
		if err := cmd.Start(); err != nil {
			return nil, nil, err
		}
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		clean := false
		for sc.Scan() {
			line := sc.Text()
			if line == "exit" {
				clean = true
				continue
			}
			f := strings.SplitN(line, "\t", 3)
			i, convErr := strconv.Atoi(f[0])
			if convErr != nil || len(f) != 3 || i != next {
				// the candidate's library writes to standard output: such a line is skipped
				continue
			}
			status[i], detail[i] = f[1], f[2]
			next = i + 1
		}
		waitErr := cmd.Wait()
		if next >= n {
			break
		}
		if waitErr != nil && !clean {
			// the process died during test case next
			status[next], detail[next] = statusCrash, oneLine(fatalLine(stderr.String(), waitErr))
			next++
		} else if !clean {
			return nil, nil, fmt.Errorf("%s: worker stopped at case %d without a reason\n%s", cand.name, next, stderr.String())
		}
		restarts++
	}
	fmt.Fprintf(os.Stderr, "agreement: %s done, %d worker restarts\n", cand.name, restarts)
	return status, detail, nil
}

// tail keeps the start of what the worker process wrote to standard error (the reason for a fatal error is there).
type tail struct {
	max int
	buf *bytes.Buffer
}

func (t *tail) Write(p []byte) (int, error) {
	if room := t.max - t.buf.Len(); room > 0 {
		t.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

func fatalLine(stderr string, waitErr error) string {
	for _, line := range strings.Split(stderr, "\n") {
		if strings.HasPrefix(line, "fatal error:") || strings.HasPrefix(line, "runtime:") || strings.HasPrefix(line, "panic:") {
			return line
		}
	}
	return waitErr.Error()
}

func measureAgreement(root string, limit time.Duration) (*agreement, error) {
	sel, err := selectCases(root)
	if err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp("", "goxpath3go-compare-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	casesFile := filepath.Join(tmp, "cases.gob")
	if err := writeCases(casesFile, sel.cases); err != nil {
		return nil, err
	}
	a := &agreement{sel: sel, limit: limit}
	for _, cand := range candidates {
		s, d, err := runWorkers(cand, casesFile, len(sel.cases), limit)
		if err != nil {
			return nil, err
		}
		a.status, a.detail = append(a.status, s), append(a.detail, d)
	}
	return a, nil
}

func writeAgreement(out string, e env, a *agreement) error {
	var w strings.Builder
	e.header(&w)
	fmt.Fprintf(&w, "# W3C QT3 test suite, https://github.com/w3c/qt3tests commit %s\n", a.sel.commit)
	fmt.Fprintf(&w, "# cases in the catalog: %d; selected: %d\n", a.sel.total, len(a.sel.cases))
	w.WriteString("# selection: the dependency filter of tools/qt3run (XPath 2.0+, 3.0+ or 3.1 and the features of goxpath3go), and\n")
	w.WriteString("# only what every candidate can be given: no environment, or one with at most one source, which is the context\n")
	w.WriteString("# item and has no document URI, and with no param, collation, static-base-uri, decimal-format, resource,\n")
	w.WriteString("# collection, schema, context-item or default element namespace; a result made only of all-of, any-of, not,\n")
	w.WriteString("# assert-true, assert-false, assert-empty, assert-count, assert-string-value, assert-eq, assert-deep-eq,\n")
	w.WriteString("# assert-type and error\n")
	reasons := make([]string, 0, len(a.sel.rejected))
	for r := range a.sel.rejected {
		reasons = append(reasons, r)
	}
	sort.Strings(reasons)
	for _, r := range reasons {
		fmt.Fprintf(&w, "# not selected: %d: %s\n", a.sel.rejected[r], r)
	}
	w.WriteString("# checking, the same for every candidate: assert-true, assert-false, assert-empty, assert-count and\n")
	w.WriteString("# assert-string-value read the result; assert-eq X, assert-deep-eq X and assert-type T are evaluated by the\n")
	w.WriteString("# candidate itself as (E) eq (X), deep-equal((E), (X)) and (E) instance of T, where E is the expression of the\n")
	w.WriteString("# test; error: any error of compilation or evaluation counts, the error code is not compared, which favours\n")
	w.WriteString("# every candidate equally\n")
	w.WriteString("# context item: the document node of the source; none without a source, except for speedata/goxpath, which\n")
	w.WriteString("# cannot be given an absent context item and gets the document node of <empty/>\n")
	fmt.Fprintf(&w, "# status: pass; fail (a value that does not satisfy the result); error (an error where a value is expected);\n")
	fmt.Fprintf(&w, "# panic (recovered); timeout (no result of one evaluation in %v); crash (the process did not survive the\n", a.limit)
	fmt.Fprintf(&w, "# case: fatal error of the Go runtime such as stack overflow, or heap above %d MiB)\n", memoryLimit>>20)
	for ci, c := range candidates {
		counts := map[string]int{}
		for _, s := range a.status[ci] {
			counts[s]++
		}
		fmt.Fprintf(&w, "# total %s:", c.name)
		for _, s := range statuses {
			fmt.Fprintf(&w, " %s %d", s, counts[s])
		}
		w.WriteString("\n")
	}
	w.WriteString("test_set\tcase")
	for _, c := range candidates {
		w.WriteString("\t" + c.name)
	}
	w.WriteString("\n")
	for i, c := range a.sel.cases {
		w.WriteString(c.Set + "\t" + c.Name)
		for ci := range candidates {
			w.WriteString("\t" + a.status[ci][i])
		}
		w.WriteString("\n")
	}
	if err := os.WriteFile(filepath.Join(out, "compare-agreement.tsv"), []byte(w.String()), 0o644); err != nil {
		return err
	}
	w.Reset()
	e.header(&w)
	w.WriteString("# every case that a candidate does not pass, with the reason; see compare-agreement.tsv\n")
	w.WriteString("candidate\ttest_set\tcase\tstatus\treason\n")
	for ci, cand := range candidates {
		for i, c := range a.sel.cases {
			if a.status[ci][i] != statusPass {
				fmt.Fprintf(&w, "%s\t%s\t%s\t%s\t%s\n", cand.name, c.Set, c.Name, a.status[ci][i], a.detail[ci][i])
			}
		}
	}
	return os.WriteFile(filepath.Join(out, "compare-agreement-failures.tsv"), []byte(w.String()), 0o644)
}
