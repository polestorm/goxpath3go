# Measurements

Dated measurements of speed and limits. Every number has a date, a commit and a method of measurement.

## Library benchmarks (2026-12-15)

`go test ./xpath3 -run '^$' -bench . -count 5`, working tree after commit `2e9d20c` (with the text cost from ADR 0008;
`BenchmarkAssertion` added and measured separately after adding node types), Apple M4 (MacBook Air) on mains power,
Go 1.26, darwin/arm64. Median of 5 runs; raw result: `docs/results/bench-2026-12-15.txt`. Other work of this session
was running in the background, so differences below about 10% mean nothing.

| Operation | Time | Memory | Allocations |
|---|---:|---:|---:|
| compiling `@a lt @b` | 0.56 µs | 2.3 kB | 15 |
| compiling `count(//item[@n mod 7 = 0])` | 1.37 µs | 4.2 kB | 30 |
| compiling `map:size(map:merge(item ! map{string(@n): .}))` | 2.07 µs | 7.2 kB | 32 |
| evaluating `@a lt @b` (untyped attributes) | 242 ns | 624 B | 11 |
| evaluating `xs:integer(@a) lt xs:integer(@b)` | 444 ns | 864 B | 17 |
| evaluating `not(@a = 'x' and @c)` | 286 ns | 728 B | 13 |
| evaluating `(1 + 2) * 3 - 4 div 5` | 1.05 µs | 1.7 kB | 59 |
| evaluating `count(item)`, 1000 children | 12.5 µs | 35.6 kB | 17 |
| evaluating `count(//item[@n mod 7 = 0])`, 1000 items | 371 µs | 643 kB | 10 043 |
| evaluating `string-join(item/@n, ',')`, 1000 items | 110 µs | 284 kB | 3 043 |
| evaluating `sum(for $i in item return xs:integer($i/@n))`, 1000 items | 237 µs | 367 kB | 7 031 |
| evaluating `count(item[matches(@n, '^[0-9]*7$')])`, 1000 items | 357 µs | 492 kB | 10 091 |
| evaluating `sort(item/@n ! xs:integer(.))[last()]`, 1000 items | 370 µs | 732 kB | 13 045 |
| reading a document of 1000 items (about 27 kB) | 371 µs | 879 kB | 4 031 |
| XSD 1.1 assertion `@a lt @b`, 2.0 mode, untyped attributes | 253 ns | 656 B | 13 |
| XSD 1.1 assertion `@a lt @b`, 2.0 mode, `xs:integer` attributes | 202 ns | 464 B | 9 |
| assertion `not(@a = 3 and @c)`, typed attributes | 264 ns | 648 B | 12 |

The cost of an `xs:alternative` test counted the way a validator pays it (`BenchmarkTypeAlternative`, 5 runs,
working tree after `4640663`, the same hardware): building a tree from an element and three attributes with `Builder` 260 ns,
1.9 kB, 7 allocations; building and evaluating `@kind = 'circle' and not(@side)` together 594 ns, 2.6 kB, 21 allocations. A million
elements with a type table is therefore about 0.6 s and 21 million allocations; a path without building a tree is not done.

Conclusions: the fixed cost of one evaluation is about 200–250 ns and about 10 allocations (dynamic context, frame, result);
the constant expression `(1 + 2) * 3 - 4 div 5` is not folded at compilation and costs 59 allocations; on paths
every result node costs about 10 allocations with a predicate. A cheap evaluation path and constant folding are not done.

## Comparison with other libraries (2026-12-15)

`tools/compare`, method in `docs/methodology.md`, result in `docs/results/compare.md` (20 runs, the same working
tree from before adding node types, the same hardware; during the measurement the session ran short tests, so the
measurement has to be repeated on the release commit). In short: conformance on 19 872 selected QT3 test cases: knroy/go-xml
19 843, lestrrat-go/helium 19 835, goxpath3go 19 815, speedata/goxpath 17 167; geometric mean of evaluating 17
expressions: goxpath3go 848 µs, speedata 961 µs, knroy 1.01 ms, helium 1.72 ms; `//name` and `count(//item)` we evaluate
about 10 times slower than knroy/go-xml (1.9 ms against 0.18 ms), and we read a document 2 times slower than helium.

## Library benchmarks, repeated on commit `9533ff7` (2026-12-16)

The same command, clean tree at `9533ff7`, Apple M4 on mains power, 5 runs, 15:42–15:46, 1-minute load
about 3.7 (other sessions open, no tests); raw result: `docs/results/bench-2026-12-16.txt`. The medians
differ from the table of 2026-12-15 by −15% to +14%, mostly by less than 5%; the direction is not consistent, so
it is noise, and the table above stays current. Examples: evaluating `@a lt @b` 254 ns, XSD 1.1 assertion on
`xs:integer` attributes 207 ns, building and evaluating a type alternative 597 ns, reading a document of 1000 items 408 µs. The first
attempt that day (14:49–14:53) ran into the tests of another session (load up to 10) and gave times 1.5–3 times longer;
discarded, not recorded.

## Regular expression engines: `regexp` and goregexgo (2026-12-16)

`BenchmarkRegex` (7 expressions on a document of 1000 items, patterns without back-references, so the same result in both
variants), working tree at `255b986` with goregexgo v0.2.0 in `go.mod`, Apple M4 on mains power, 10 runs per
variant, 1-minute load 2.5–3.4 (other sessions open); medians, raw result
`docs/results/regex-engines-2026-12-16.txt`. The goregexgo v0.1.0 variant through `-modfile` with the `go.mod` of commit `255b986`.

| Expression | `regexp` | goregexgo v0.2.0 | goregexgo v0.1.0 |
|---|---:|---:|---:|
| `matches(@n, '^[0-9]*7$')` | 357 µs | 335 µs | 309 µs |
| `matches(., 'TEXT', 'i')` | 354 µs | 330 µs | 331 µs |
| `matches(., '^\p{L}+$')` | 504 µs | 329 µs | 333 µs |
| `matches` with a pattern built for every item | 720 µs | 748 µs | 760 µs |
| `replace(…, '([0-9])([0-9])', '$2$1')` | 277 µs | 216 µs | 365 µs |
| `tokenize(…, '\s+')` | 252 µs | 194 µs | 229 µs |
| `analyze-string(…, '[0-9]+7')` | 251 µs | 278 µs | 277 µs |

goregexgo v0.2.0 against `regexp`: from −35% (Unicode class) to +11% (`analyze-string`), mostly faster;
against v0.1.0 faster in `replace` (−41%) and `tokenize` (−15%), the rest within noise. Evaluation time is dominated by
XPath (about 11 allocations per item), not by the engine. Program size from `tools/compare/size/goxpath3go`
(`-trimpath -ldflags="-s -w"`): `regexp` 3 668 066 B, goregexgo 3 650 930 B (17 kB less, because without the
`regexp` package). Conclusion for ADR 0006: speed and size do not argue against changing the default engine.

## Comparison with other libraries, repeated on commit `9533ff7` (2026-12-16)

The same tool and the same method, clean tree at `9533ff7` (library code as at the release), Apple M4 on
mains power, 20 runs; a backup finished before the start, during the measurement other sessions were running, but
not their tests (load about 4 with 10 cores). Result: `docs/results/compare.md`. Conformance: knroy/go-xml
19 843, lestrrat-go/helium 19 835, goxpath3go 19 815 (as on 2026-12-15), speedata/goxpath 17 168 (one more:
a few of its test cases with `deep-equal` on maps give a different result in different runs, `docs/methodology.md`).
Geometric mean of evaluating 17 expressions: goxpath3go 893 µs, speedata 949 µs, knroy 1.03 ms, helium 1.73 ms;
reading a document: helium 4.02 ms, knroy 5.66 ms, goxpath3go 7.90 ms, speedata 16.0 ms; size unchanged.
The differences from 2026-12-15 are within noise (up to about 5%), the medals in the README did not change.

## Comparison with other libraries, repeated on commit `8c275d5` (2026-12-17)

The same tool and the same method, clean tree at `8c275d5` (library code of v0.2.0: goregexgo v0.3.0 as the default
engine), Apple M4 on mains power, 20 runs. Result: `docs/results/compare.md`. Conformance: knroy/go-xml 19 843,
goxpath3go 19 840 (was 19 815; 25 test cases are regular expressions that goregexgo supports: back-references,
large repetitions, multi-line mode), lestrrat-go/helium 19 835, speedata/goxpath 17 168. Geometric mean
of evaluating 17 expressions: goxpath3go 845 µs, speedata 927 µs, knroy 985 µs, helium 1.69 ms; reading a document: helium
3.76 ms, knroy 5.68 ms, goxpath3go 7.81 ms, speedata 15.7 ms; program size: goxpath3go 1993 kB (with goregexgo),
speedata 3364 kB, knroy 4475 kB, helium 10 830 kB. `//name` steps still about nine times slower than in knroy
(1.81 ms against 0.20 ms). In the README the conformance medal of goxpath3go changed (silver, bronze before).

## The `//` step as the `descendant` axis (2026-12-18)

Working tree at `8845e8b` with the rewrite of `E//T[P]` to `E/descendant::T[P]` when no predicate can depend
on the position (XP-014, `xpath3/rewrite.go`). Apple M4 on mains power, load about 3 from other sessions.
`BenchmarkEvaluate`, 2 × 5 runs alternating `8845e8b` and the working tree (medians; raw result
`docs/results/bench-2026-12-18-descendant.txt`): `//item` on 1000 elements 91.0 µs → 11.3 µs,
`count(//item[@n mod 7 = 0])` 389 µs → 311 µs (the predicate takes the rest), `//item[1]` unchanged (it is not
rewritten). The speed part of the `tools/compare` tool, 10 runs (`docs/results/compare-speed-2026-12-18-descendant.tsv`):
`//name` 0.152 ms (knroy/go-xml 0.180 ms; at `8c275d5` it was 1.81 ms), `count(//item)` 0.164 ms (knroy 0.168 ms),
geometric mean of 17 expressions 567 µs (was 845 µs; computed from the tsv file). This is not a release measurement: the
README table stays with `docs/results/compare.md` until a full repetition with the tool.

## Comparison with other libraries, repeated on commit `5c99849` (2026-12-20)

The same tool and the same method, clean tree at `5c99849` (after v0.2.0: `MaxMemory` and `//` as the `descendant` axis),
Apple M4 on mains power, 1-minute load about 1.6 at the start, 20 runs; during the measurement the session did not
run anything else. Result: `docs/results/compare.md`. Conformance unchanged: knroy/go-xml 19 843, goxpath3go
19 840, lestrrat-go/helium 19 835, speedata/goxpath 17 168. Geometric mean of evaluating 17 expressions: goxpath3go
572 µs (was 845 µs), speedata 932 µs, knroy 1.00 ms, helium 1.73 ms; reading a document: helium 3.86 ms, knroy
5.80 ms, goxpath3go 7.85 ms, speedata 16.1 ms; program size: goxpath3go 2010 kB (was 1993 kB), speedata 3364 kB,
knroy 4475 kB, helium 10 830 kB. `//name` 0.150 ms (knroy 0.180 ms), `count(//item)` 0.163 ms (knroy 0.170 ms).
Slowest relative to the best: comparisons and the sum of `xs:decimal` (2.37 and 2.52 ms against 1.35 and 1.25 ms in speedata)
and `last()` (0.336 ms against 0.079 ms). Medals in the README unchanged; the numbers and the footnote about differences changed.

## The `[last()]` shortcut and constant folding (2026-12-20)

Working tree at `871a9ae` (XP-015, XP-016, ADR 0012), Apple M4 on mains power, load 2–3.6 from other sessions;
`BenchmarkCompile` and `BenchmarkEvaluate`, 3 × 3 runs alternating `871a9ae` and the working tree, medians (raw
result `docs/results/bench-2026-12-20-shortcuts.txt`). Evaluation: `item[last()]` on 1000 elements 71.2 µs → 8.7 µs,
`sort(…)[last()]` 384 µs → 316 µs, `(1 + 2) * 3 - 4 div 5` 1055 ns → 75 ns, `xs:integer(@a) le 10 * 1000 - 1`
454 ns → 315 ns; the other expressions within ±1%; geometric mean of all medians (compilation
and evaluation) −18%. Compiling an expression with constants takes longer: `(1 + 2) * 3 - 4 div 5` 1.26 µs → 2.64 µs,
`xs:integer(@a) le 10 * 1000 - 1` 1.16 µs → 1.54 µs; without constants unchanged. Folding expensive constants
(`round(1.5, 999999999)` and similar, 13 expressions) takes at most 0.45 ms at compilation.

## `xs:decimal` on int64 (2026-12-27)

Working tree at `9773c91`: casting a string to `xs:decimal`, comparison, `+`, `-` and `*` on values
whose coefficient fits in int64, without `math/big` (`xpath3/decimal_small.go`); `atomize` of a single node
without a copy. Apple M4 on mains power, load about 3.5 from other sessions. `BenchmarkEvaluate`, 3 × 3 runs
alternating `9773c91` and the working tree, medians (raw result `docs/results/bench-2026-12-27-decimal.txt`):
`sum(item/@n/xs:decimal(.)) * 0.5` on 1000 elements 388 µs → 272 µs, `count(item[xs:decimal(@n) * 0.01 gt
5.5])` 528 µs → 341 µs, `@a lt @b` 285 ns → 257 ns (atomization); no expression slowed down by more than 3%;
geometric mean of 34 medians −6.6%. The speed part of `tools/compare`, 10 runs
(`docs/results/compare-speed-2026-12-27-decimal.tsv`, numbers computed from the file): `xs:decimal(price) gt 90`
1.41 ms (speedata 1.35 ms; at `5c99849` it was 2.37 ms), sum 1.45 ms (speedata 1.26 ms; was 2.52 ms),
`[last()]` 0.042 ms (speedata 0.080 ms; was 0.336 ms), geometric mean of 17 expressions 464 µs (at `5c99849`
572 µs; it also includes the `[last()]` shortcut from `9773c91`). The largest loss relative to the best is now `|`
(1.72 ms against 1.19 ms in speedata) and the attribute comparison (0.80 ms against 0.46 ms in helium). This is not a
release measurement: the README stays with `docs/results/compare.md`.

## Comparisons without a result sequence (2026-12-27)

Working tree at `6dd9ce1`: a general comparison, `and` and `or` in a predicate and in a condition give a boolean without
a sequence, a single node without a type annotation and `@name` are operands of a comparison without a sequence (XP-017, ADR 0012
item 5). Profile of `item[@n = '7']` before the change: 6 memory allocations per element (comparison result, attribute
value, result of the `@n` step, predicate context), after the change none. Apple M4 on mains power, load about 3
from other sessions. `BenchmarkEvaluate`, 3 × 3 runs alternating `6dd9ce1` and the working tree, medians (raw result
`docs/results/bench-2026-12-27-boolpred.txt`): `count(item[@n = '1'] | item[@n = '2'])` on 1000 elements
324 µs → 122 µs, `count(item[@n = '7'])` 162 µs → 61 µs, `count(//item[@n mod 7 = 0])` 295 µs → 244 µs,
`not(@a = 'x' and @c)` 306 ns → 223 ns; no expression slowed down by more than 3%; geometric mean of 38
medians −11.4%. Counting of steps and memory unchanged: the smallest `MaxSteps` and `MaxMemory` of 30 expressions are the same at
`6dd9ce1` and in the working tree (17 of them in `TestBoolPredicateAccounting`). The speed part of `tools/compare`,
10 runs (`docs/results/compare-speed-2026-12-27-boolpred.tsv`, numbers computed from the file): `|` 0.71 ms
(was 1.72 ms; speedata 1.17 ms), `/catalog/item[@id = '2500']` 0.32 ms (was 0.80 ms; helium 0.44 ms),
`//item[@id = '2500']/name` 0.43 ms (was 0.93 ms), geometric mean of 17 expressions 368 µs (was 464 µs; speedata
938 µs). The largest losses relative to the best are now the sum of `xs:decimal` (1.43 ms against 1.28 ms in speedata),
`distinct-values` (0.68 ms against 0.53 ms in knroy/go-xml) and the `child` path (0.33 ms against 0.28 ms in knroy/go-xml).
This is not a release measurement: the README stays with `docs/results/compare.md`.

## Limits

ADR 0008 and `docs/results/budget-2026-12-15.txt`. Memory limit (`MaxMemory`, 2026-12-18): ADR 0011,
`docs/results/budget-2026-12-18-nomem.txt` (estimate without a limit) and `docs/results/budget-2026-12-18-mem64.txt`
(limit 64 MiB: the largest heap peak 124 MB instead of 876 MB).

## Earlier state

State 2026-12-14: **there is no measurement of speed or memory yet.** The default values of the limits (ADR 0002,
item 6) are temporary and do not come from a measurement; stage 5 will set them (time and memory budget of one evaluation,
model: goxpathgo ADR 0004). The only number we have: the whole QT3 suite (20 974 test cases run) goes
through `tools/qt3run` in about 0.6 s on the owner's Mac (Apple M4, Go 1.26.6, one run, `time`), which says only
that no test case takes long.
