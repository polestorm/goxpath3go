# ADR 0011: memory limit of an evaluation (`EvalOptions.MaxMemory`)

Status: **accepted** 2026-12-18 (stage 9 of the roadmap, the owner's instruction "zgoda na te kroki" ("agreed to
these steps") of 2026-12-18; the choice of details left to the implementer, as in ADR 0008). Implements variant
(c) from `open-questions.md` item 17, which ADR 0008 item 4 deferred to after v0.1.0.

## Context

The limits from ADR 0008 bound the time of an evaluation (about 1.5 s), but not memory: the sequence and string
limits apply to one value, and an evaluation can hold many of them. The measured heap peak reached 875 MB
(`map:merge` of a million maps). A caller who evaluates untrusted expressions (XSD 1.1 assertions) had no way to
limit memory directly.

Measuring the heap (`runtime.ReadMemStats`) cannot be used: it is shared by the whole process, depends on garbage
collection and stops the world. The result of the limit would depend on the run, and the family requires
determinism (ROADIE, letter D).

## Decision

1. **`EvalOptions.MaxMemory int64`**: a limit on the estimated memory of the values that the evaluation creates;
   exceeding it gives the code `xpath3-limit-memory` (`CodeLimitMemory`, recognized by `IsLimit`).
2. **An estimate from the sizes of values, not from the heap.** The counter is a sum of fixed costs (64-bit
   architecture, rounded up), so the same threshold gives the same result in every run and on every machine:
   - an item appended to a sequence being built (the `,` constructor, `for`, `/`, `!`, `?`, higher-order
     functions) or an item of the result of a library function: 96 B for an atomic value (16 B slot and an 80 B
     value in an interface), 16 B for a node, function, map and array;
   - a string from the result of a library function, from `||` and from atomizing nodes: its length in bytes;
   - a range `a to b`: 96 B per item, before building;
   - a map: 64 B and 160 B per entry (constructor, `map:entry`, `map:put`, `map:remove`, `map:merge`,
     `parse-json`); an array: 64 B and 24 B per member (constructors, `array:` functions, `parse-json`);
   - a document built by `parse-xml`, `parse-xml-fragment`, `json-to-xml` and `analyze-string`: 256 B per
     node. The node limit of such a document is lowered to the number of nodes that fit in the rest of the memory
     limit, so the document does not grow beyond the limit while it is being built;
   - a sequence being built inside a library function checks, at the sequence limit, whether its slots (16 B)
     fit in the rest of the limit; `string-to-codepoints` checks the result (96 B per character) before building.
3. **A total, not the current state.** The counter adds every value created, including one that the evaluation no
   longer uses; it cannot be decreased without reference counting. Thanks to this it is never lower than the
   memory of the values held at once. The price is that an expression which copies a large map or array many
   times (`fold-left` with `map:put`) reaches the limit sooner than its memory would suggest.
4. **No limit by default** (zero or a negative value), like `BuildOptions.MaxText` (SAFE-012). Reason: with the
   default step limits, valid expressions have an estimate of up to about 1.9 GB (`fold-left` with 5000 calls of
   `map:put`, 0.4 s, heap 11 MB), and the largest measured heap peak is 875 MB with an estimate of 473 MB.
   A default limit that does not break valid expressions would have to be of the order of several GB and would
   protect nothing beyond the step limit. Without a limit the counter does not count at all (the cost of counting
   is about 3% of evaluation time in `BenchmarkEvaluate`, about 1% with the counting skipped, within noise).
5. **Recommendation for untrusted expressions: 64 MiB**, together with the limits from ADR 0008 item 4
   (`MaxSteps` 1 000 000, `MaxSequence` 10 000, `MaxStringLength` 1 MiB). Before garbage collection the heap may
   reach about twice the estimate (Go with `GOGC=100`), which the documentation of the option records.

Rejected: (a) lowering the default `MaxSequence` (does not bound the total, breaks QT3 test cases); (b) measuring the
heap (nondeterministic, shared by the process); (d) a smaller atomic value (a large change of the model, a separate
topic).

## Measurement

`TestLimitBudget` (`xpath3/budget_test.go`) with a new column `estMB` (the estimate), 2026-12-18, working tree
after commit `eae7017` (v0.2.0), Apple M4 (MacBook Air) on mains power, Go 1.26.6, the same 61 expressions as in
ADR 0008. Two runs: `GOXPATH3GO_BUDGET=nomem` (estimate without a limit,
`docs/results/budget-2026-12-18-nomem.txt`) and `GOXPATH3GO_BUDGET=mem64` (limit 64 MiB,
`docs/results/budget-2026-12-18-mem64.txt`). The run with the limit ran in parallel with this session's tests, so
its times are inflated; the memory numbers do not depend on that.

| What | Without a limit | `MaxMemory` 64 MiB |
|---|---|---|
| largest heap peak (sampled every 2 ms) | 876 MB | 124 MB |
| expressions stopped by the memory limit | — | 35 of 61 |
| largest ratio of heap peak to estimate | about 2 (`string(/)` in a loop: 303 MB at 153 MB) | about 1.9 |
| longest evaluation | 1.49 s | 1.26 s |

In the run without a limit, the expressions whose heap peak exceeds the estimate create many short-lived strings
(atomizing the document in a loop, `encode-for-uri` on 1 MiB, `||` in `fold-left`): there the heap contains
garbage that the collector has not yet collected, and the values held at once are smaller than the estimate.
Expressions with many held values (`map:merge`, `array:join`, `remove` on a million items) have an estimate
1.5–2 times larger than the heap peak.

The QT3 suite unchanged (21 662 / 46 / 10 113, in XPath 2.0 mode 15 187 / 11 / 16 623): the limit is off by default.
Tests: `TestMaxMemory` and `TestMaxMemoryDeterministic` (SAFE-013) in `xpath3/memory_test.go`: 16 expressions
with many values end with the limit at 8 MiB, and finish without the limit; a threshold found by bisection gives
the same result in successive runs.

## What the limit does not cover

- **Intermediate memory of library functions**: the `strings.Builder` buffer, working arrays of sorting, the
  automaton of a regular expression. These are bounded by the step limit and the string limit.
- **The call stack**: bounded by `MaxCallDepth`.
- **Documents from the caller** (`Parse`, `EvalOptions.Doc`): their memory belongs to the caller.
- **Accuracy**: the estimate assumes a 64-bit architecture and the struct sizes of Go 1.26; on 32-bit it
  overestimates.
