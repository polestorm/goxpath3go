package xpath3

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Measurement of the budget of one evaluation (ADR 0008): expressions chosen so that a step is as expensive as possible
// or the memory as large as possible, with the default limits. Run by hand:
//
//	GOXPATH3GO_BUDGET=1 go test -run TestLimitBudget -v ./xpath3
//
// Prints for every expression the result (ok or an error code), the number of steps, the time, the time per step, the
// memory allocated in total and the largest observed heap (sampled every 2 ms).
var budgetExprs = []string{
	// loops
	`count(for $a in 1 to 1000, $b in 1 to 1000, $c in 1 to 1000 return 1[. = 2])`,
	`sum(for $a in 1 to 5000, $b in 1 to 5000 return $a * $b)`,
	`count((1 to 1000000)[. mod 3 = 0])`,
	`some $a in 1 to 100000, $b in 1 to 100000 satisfies $a + $b = -1`,
	// sequences
	`count(distinct-values(for $i in 1 to 1000000 return $i mod 100003))`,
	`count(sort(reverse(1 to 1000000)))`,
	`count(index-of((1 to 1000000) ! (. mod 7), 3))`,
	`deep-equal(1 to 1000000, (1 to 999999, 0))`,
	`count(for $i in 1 to 2000 return index-of(1 to 2000, $i))`,
	`count(remove(1 to 1000000, 5)) + count(insert-before(1 to 1000000, 5, 0)) + count(subsequence(1 to 1000000, 2))`,
	`count(fold-left(1 to 3000, (), function($a, $b) { ($a, $b) }))`,
	`count(fold-left(1 to 100000, (), function($a, $b) { ($b, $a)[position() le 500] }))`,
	// arbitrary-precision numbers
	`string-length(string(fold-left(1 to 20000, 1, function($a, $b) { $a * $b })))`,
	`string-length(string(fold-left(1 to 200, 2, function($a, $b) { $a * $a })))`,
	`fold-left(1 to 100000, 1.000000001, function($a, $b) { $a * 1.000000001 }) gt 0`,
	`sum(for $i in 1 to 1000000 return 1 div 3)`,
	`fold-left(1 to 60, 3, function($a, $b) { $a * $a }) idiv fold-left(1 to 59, 3, function($a, $b) { $a * $a }) gt 0`,
	// strings
	`string-length(string-join(for $i in 1 to 1000000 return 'abcdefgh', ''))`,
	`string-length(fold-left(1 to 30, 'ab', function($a, $b) { $a || $a }))`,
	`count(for $i in 1 to 200 return contains($long, 'zz' || $i))`,
	`count(for $i in 1 to 200 return string-length(translate($long, 'abc', 'xyz')))`,
	`count(for $i in 1 to 200 return upper-case($long))`,
	`count(for $i in 1 to 200 return normalize-space($long))`,
	`count(for $i in 1 to 100 return normalize-unicode($long, 'NFKD'))`,
	`count(for $i in 1 to 200 return string-to-codepoints($long)[last()])`,
	`count(for $i in 1 to 200 return compare($long, $long || 'x'))`,
	`count(for $i in 1 to 200 return substring-before($long, 'zzz'))`,
	`count(for $i in 1 to 100 return encode-for-uri($long))`,
	`count(tokenize($long, 'a'))`,
	`string-length(replace($long, '(a)(b)?', '$2$1$1'))`,
	`count(for $i in 1 to 100 return matches($long, '(a|b|c)*d$'))`,
	`count(analyze-string($long, '[a-c]')//*)`,
	`count(for $i in 1 to 100 return xs:hexBinary(string-join(for $j in 1 to 5000 return 'ab', '')))`,
	// maps, arrays, JSON
	`map:size(map:merge(for $i in 1 to 1000000 return map { $i: $i }))`,
	`array:size(array:join(for $i in 1 to 1000000 return [ $i ]))`,
	`array:size(fold-left(1 to 5000, [], function($a, $b) { array:append($a, $b) }))`,
	`map:size(fold-left(1 to 5000, map {}, function($a, $b) { map:put($a, $b, $b) }))`,
	`count(parse-json('[' || string-join(for $i in 1 to 500000 return '1', ',') || ']')?*)`,
	`string-length(serialize(array { 1 to 500000 }, map { 'method': 'json' }))`,
	`count(json-to-xml('[' || string-join(for $i in 1 to 200000 return '1', ',') || ']')//*)`,
	// document
	`count(//*//*)`,
	`count(//*/descendant-or-self::node()/ancestor-or-self::node())`,
	`count(//item[@n = //item/@n])`,
	`count(//item[. = //item])`,
	`count(//item/following::item)`,
	`count(//item/preceding::item)`,
	`count(for $i in //item return string(/))`,
	`string-length(string-join(//item ! string(/), ''))`,
	`count(//item[deep-equal(., /r/item[1])])`,
	`count(for $i in 1 to 50 return parse-xml(serialize(/)))`,
	`count(//item ! path(.))`,
	`count(distinct-values(//item ! generate-id(.)))`,
	`count(innermost(//node())) + count(outermost(//node()))`,
	`count(//item except //item[@n mod 2 = 0])`,
	// dates and formatting
	`count(for $i in 1 to 300000 return format-integer($i, 'w'))`,
	`count(for $i in 1 to 300000 return format-number($i div 7, '#,##0.00'))`,
	`count(for $i in 1 to 300000 return format-dateTime(xs:dateTime('2026-12-15T10:00:00Z') + xs:dayTimeDuration('PT1S') * $i, '[Y0001]-[M01]-[D01] [FNn] [H01]:[m01]:[s01] [MNn]'))`,
	`count(for $i in 1 to 300000 return xs:dateTime('2026-12-15T10:00:00Z') - xs:dateTime('1970-01-01T00:00:00+14:00'))`,
	// recursion
	`let $f := function($f, $n) { if ($n = 0) then 0 else 1 + $f($f, $n - 1) } return $f($f, 400)`,
	`let $f := function($f, $n) { if ($n = 0) then 1 else $f($f, $n - 1) + $f($f, $n - 1) } return $f($f, 30)`,
}

// REQ: SAFE-002
// budgetMaxMemory: the memory limit of the measurement. None by default (then the estimate is not computed, the estMB
// column has zeros); GOXPATH3GO_BUDGET=nomem computes the estimate without a limit, GOXPATH3GO_BUDGET=mem64 measures with a 64 MiB limit.
func budgetMaxMemory() int64 {
	switch os.Getenv("GOXPATH3GO_BUDGET") {
	case "nomem":
		return 1 << 62
	case "mem64":
		return 64 << 20
	}
	return 0
}

func TestLimitBudget(t *testing.T) {
	if os.Getenv("GOXPATH3GO_BUDGET") == "" {
		t.Skip("set GOXPATH3GO_BUDGET=1 to measure")
	}
	var b strings.Builder
	b.WriteString(`<r>`)
	for i := range 5000 {
		b.WriteString(`<item n="` + strconv.Itoa(i) + `"><a>text ` + strconv.Itoa(i) + `</a><b/></item>`)
	}
	b.WriteString(`</r>`)
	root := doc(t, b.String()).Root()
	long := String(strings.Repeat("abcabcab", 1<<17)) // 1 MiB
	fmt.Printf("%-10s %10s %9s %8s %9s %9s %9s  %s\n", "outcome", "steps", "ms", "ns/step", "allocMB", "peakMB", "estMB", "expression")
	var worst time.Duration
	var worstPeak uint64
	for _, src := range budgetExprs {
		e, err := Compile(src, CompileOptions{Variables: []Name{{Local: "long"}}})
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		runtime.GC()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		base, total := ms.HeapAlloc, ms.TotalAlloc
		var peak atomic.Uint64
		stop := make(chan struct{})
		done := make(chan struct{})
		go func() {
			defer close(done)
			var m runtime.MemStats
			for {
				select {
				case <-stop:
					return
				case <-time.After(2 * time.Millisecond):
					runtime.ReadMemStats(&m)
					if m.HeapAlloc > peak.Load() {
						peak.Store(m.HeapAlloc)
					}
				}
			}
		}()
		start := time.Now()
		_, u, err := e.evaluate(context.Background(), root, EvalOptions{Variables: map[Name]Sequence{{Local: "long"}: {long}}, MaxMemory: budgetMaxMemory()})
		steps := u.steps
		d := time.Since(start)
		close(stop)
		<-done
		runtime.ReadMemStats(&ms)
		outcome := "ok"
		if err != nil {
			outcome = strings.TrimPrefix(code(err), "xpath3-")
		}
		pk := uint64(0)
		if p := peak.Load(); p > base {
			pk = p - base
		}
		worst = max(worst, d)
		worstPeak = max(worstPeak, pk)
		fmt.Printf("%-10s %10d %9.1f %8.1f %9.1f %9.1f %9.1f  %s\n", outcome, steps, float64(d.Microseconds())/1000,
			float64(d.Nanoseconds())/float64(max(steps, 1)), float64(ms.TotalAlloc-total)/(1<<20), float64(pk)/(1<<20),
			float64(u.mem)/(1<<20), src)
	}
	fmt.Printf("longest %v, largest sampled heap %.1f MB\n", worst, float64(worstPeak)/(1<<20))
}
