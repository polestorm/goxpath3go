# Test log

Release, fuzzing and corpus runs, newest last. Entries are appended, never edited. Times are local
(Europe/Warsaw).

## Unreleased (stage 1; the working tree has no commit yet)

### Test runs

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-14 | working tree, no commit yet | unit tests of the package, with the race detector | pass | `go test -race ./xpath3` |
| 2026-12-14 | working tree, no commit yet | QT3 test suite at `201a6e4`, all 428 test sets (31 821 test cases) | 13 589 pass, 7 385 fail, 10 847 skipped; the failing cases are exactly those of `testdata/qt3/known.tsv` (3 433 dates and durations, 3 799 missing functions, 7 sequence limit, 146 wrong result) | `go -C tools/qt3run run . -root ../../testdata/qt3 -known ../../testdata/qt3/known.tsv -check -summary ../../docs/results/qt3-run-2026-12-14.tsv`; counts by test set in docs/results/qt3-run-2026-12-14.tsv |

### Fuzzing

Short local checks only (owner's Mac, Apple M4, darwin/arm64, `-parallel 2`, Go 1.26.6); the release campaign
will run on the fuzzing stations.

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xpath3`) | owner's Mac (darwin/arm64) | 2026-12-14 | 30 s | 2 | 0.02 | 1 053 583 | 307 | 0 |
| `FuzzEvaluate` (`./xpath3`) | owner's Mac (darwin/arm64) | 2026-12-14 | 30 s | 2 | 0.02 | 1 602 338 | 627 | 0 |
| `FuzzParseDocument` (`./xpath3`) | owner's Mac (darwin/arm64) | 2026-12-14 | 30 s | 2 | 0.02 | 1 878 788 | 226 | 0 |

## Unreleased (stage 2; working tree on top of commit `76897d4`, not committed)

### Test runs

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-14 | working tree on `76897d4` | unit tests of the package, with the race detector | pass | `go test -race ./xpath3` |
| 2026-12-14 | working tree on `76897d4` | QT3 test suite at `201a6e4`, all 428 test sets (31 821 test cases) | 19 447 pass, 2 112 fail, 10 262 skipped; the failing cases are exactly those of `testdata/qt3/known.tsv` (2 020 missing functions of stages 3 and 4, 7 limits, 85 wrong result: 55 `function-lookup` of missing functions, 24 UCA collation, 4 date formatting differences of ADR 0003, 1 case mapping, 1 assertion that needs `fn:matches`) | `go -C tools/qt3run run . -root ../../testdata/qt3 -known ../../testdata/qt3/known.tsv -check -summary ../../docs/results/qt3-run-2026-12-14-stage2.tsv`; counts by test set in docs/results/qt3-run-2026-12-14-stage2.tsv |

### Fuzzing

Short local checks only (owner's Mac, Apple M4, darwin/arm64, `-parallel 2`, Go 1.26.6), with seeds for dates and
formatting added in this stage.

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzEvaluate` (`./xpath3`) | owner's Mac (darwin/arm64) | 2026-12-14 | 40 s | 2 | 0.02 | 996 237 | 97 | 0 |
| `FuzzCompile` (`./xpath3`) | owner's Mac (darwin/arm64) | 2026-12-14 | 30 s | 2 | 0.02 | 748 308 | 67 | 0 |

## Unreleased (stage 3; working tree on top of commit `1c86f63`, not committed)

### Test runs

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-14 | working tree on `1c86f63` | unit tests of both packages, with the race detector | pass | `go test -race ./xpath3 ./internal/xregex` |
| 2026-12-14 | working tree on `1c86f63` | QT3 test suite at `201a6e4`, all 428 test sets (31 821 test cases) | 20 894 pass, 665 fail, 10 262 skipped; the failing cases are exactly those of `testdata/qt3/known.tsv` (564 missing functions of stage 4, 9 limits, 92 wrong result: 39 `function-lookup` of missing functions, 24 UCA collation, 23 back-references and 1 multi-line anchor of ADR 0004, 4 date formatting differences of ADR 0003, 1 case mapping) | `go -C tools/qt3run run . -root ../../testdata/qt3 -known ../../testdata/qt3/known.tsv -check -summary ../../docs/results/qt3-run-2026-12-14-stage3.tsv`; counts by test set in docs/results/qt3-run-2026-12-14-stage3.tsv |

### Fuzzing

Short local checks only (owner's Mac, Apple M4, darwin/arm64, `-parallel 2`, Go 1.26.6).

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzTranslate` (`./internal/xregex`) | owner's Mac (darwin/arm64) | 2026-12-14 | 30 s | 2 | 0.02 | 823 239 | 205 | 0 |
| `FuzzEvaluate` (`./xpath3`) | owner's Mac (darwin/arm64) | 2026-12-14 | 40 s | 2 | 0.02 | 1 906 258 | 127 | 0 |

The stage 3 runs above were made on the tree that became the commit "Stage 3: regular expressions" (the next
commit after `1c86f63`).

## Unreleased (stage 4; working tree on top of commit `c325490`, not committed)

### Test runs

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-14 | working tree on `c325490` | unit tests of the three packages, with the race detector | pass | `go test -race ./xpath3 ./internal/...` |
| 2026-12-14 | working tree on `c325490` | Unicode normalization conformance test (NormalizationTest.txt of Unicode 15.0.0, 18 000+ lines, forms NFC, NFD, NFKC, NFKD, and every code point not listed in its part 1) | pass | `go test ./internal/xnorm -run TestConformance`; the file is internal/xnorm/testdata/NormalizationTest-15.0.0.txt.gz |
| 2026-12-14 | working tree on `c325490` | QT3 test suite at `201a6e4`, all 428 test sets (31 821 test cases) | 21 634 pass, 74 fail, 10 113 skipped; the failing cases are exactly those of `testdata/qt3/known.tsv` (26 regular expressions of ADR 0004, 25 UCA collation, 8 functions out of scope, 7 sequence limits, 4 date formatting differences of ADR 0003, 2 the `html` output method, 1 external entity in `parse-xml`, 1 case mapping) | `go -C tools/qt3run run . -root ../../testdata/qt3 -known ../../testdata/qt3/known.tsv -check -summary ../../docs/results/qt3-run-2026-12-14-stage4.tsv`; counts by test set in docs/results/qt3-run-2026-12-14-stage4.tsv |

The runner changed in this stage: it gives the text resources of an environment to `EvalOptions.Text`, compares
the expected XML of `assert-xml` without the white space around it, understands an error code written as
`Q{uri}local`, and runs the test cases that need the features `serialization` and the normalization forms NFC,
NFD, NFKC and NFKD. That is why fewer test cases are skipped than in stage 3.

### Fuzzing

Short local checks only (owner's Mac, Apple M4, darwin/arm64, `-parallel 2`, Go 1.26.6).

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzString` (`./internal/xnorm`) | owner's Mac (darwin/arm64) | 2026-12-14 | 20 s | 2 | 0.01 | 241 479 | 64 | 0 |
| `FuzzJSON` (`./xpath3`) | owner's Mac (darwin/arm64) | 2026-12-14 | 18 s | 2 | 0.01 | 691 726 | 170 | 1: the invariant of the fuzzer itself (it compared the errors of `parse-json` and `json-to-xml` at the nesting limit, which the two reach one level apart); the fuzzer now ignores limits, the input is kept in testdata/fuzz |
| `FuzzJSON` (`./xpath3`) | owner's Mac (darwin/arm64) | 2026-12-14 | 40 s | 2 | 0.02 | 1 821 118 | 70 | 0 |
| `FuzzEvaluate` (`./xpath3`) | owner's Mac (darwin/arm64) | 2026-12-14 | 40 s | 2 | 0.02 | 804 057 | 102 | 0 |

The stage 4 runs above were made on the tree that became the commit "Stage 4: JSON, text resources, parse-xml,
normalization and serialization" (the next commit after `c325490`).

### After the output methods `html` and `xhtml` (tree that became the commit after `e4b82ed`)

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-14 | working tree on `e4b82ed` | unit tests, also with the race detector | pass | `go test ./...`, `go test -race ./xpath3` |
| 2026-12-14 | working tree on `e4b82ed` | QT3 test suite at `201a6e4`, all 428 test sets | 21 636 pass, 72 fail, 10 113 skipped; the failing cases are exactly those of `testdata/qt3/known.tsv` (the two cases of the `html` output method now pass) | the same command with `-summary ../../docs/results/qt3-run-2026-12-14-stage4-html.tsv` |
| 2026-12-14 | working tree on `e4b82ed` | `FuzzEvaluate` with seeds for the two methods, owner's Mac (darwin/arm64), 40 s, 2 processes, 0.02 core hours | no failure; the number of executions was not recorded | `go test ./xpath3 -run '^$' -fuzz '^FuzzEvaluate$' -fuzztime 40s -parallel 2` |

### The regular expression engine `goregexgo` as a build variant (working tree on `abcc7d5`, goregexgo at `c380d13`)

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-14 | working tree on `abcc7d5` | unit tests of both variants; the variant `goregexgo` also with the race detector | pass | `go test ./...`; `GOWORK=out/go.work go test -tags goregexgo -race ./xpath3` (the workspace file lists `.`, `tools/qt3run` and `../goregexgo`) |
| 2026-12-14 | working tree on `abcc7d5` | QT3 at `201a6e4`, default variant | 21 636 pass, 72 fail, 10 113 skipped, as `known.tsv` | `-check`, as above |
| 2026-12-14 | working tree on `abcc7d5`, goregexgo `c380d13` | QT3 at `201a6e4`, variant `goregexgo` | 21 662 pass, 46 fail, 10 113 skipped; the five test sets with regular expressions: 1 343 pass, 0 fail, 24 skipped (default variant: 1 317, 26, 24). The 26 cases that differ all pass only with `goregexgo`; no case reaches the work limit | runner built with `-tags goregexgo`; `-summary ../../docs/results/qt3-run-2026-12-14-goregexgo.tsv` |
| 2026-12-14 | the same | `FuzzEvaluate`, variant `goregexgo`, owner's Mac (darwin/arm64), 45 s, 2 processes, 0.03 core hours | 1 547 631 executions, 174 new inputs, no failure | `go test -tags goregexgo ./xpath3 -run '^$' -fuzz '^FuzzEvaluate$' -fuzztime 45s -parallel 2` |
| 2026-12-14 | working tree on `abcc7d5`, goregexgo working tree on `c380d13` (calls with a step budget) | the variant `goregexgo` after matching was charged to `EvalOptions.MaxSteps`: unit tests with the race detector and QT3 | pass; QT3 as two rows above (21 662 / 46 / 10 113; the five test sets 1 343 / 0 / 24), no case reaches a limit | as above; docs/results/qt3-run-2026-12-14-goregexgo.tsv was written again by this run |
| 2026-12-14 | working tree on `abcc7d5`, goregexgo `b884bdf` | the variant `goregexgo` on the commit of goregexgo that has the calls with a step budget: unit tests with the race detector and QT3 | pass; QT3 21 662 / 46 / 10 113, the five test sets 1 343 / 0 / 24, no case reaches a limit | as above; docs/results/qt3-run-2026-12-14-goregexgo.tsv is the result of this run |
| 2026-12-14 | working tree on `abcc7d5`, goregexgo `1fd3de3` (transition tables) | the variant `goregexgo`: unit tests with the race detector and QT3 | pass; QT3 21 662 / 46 / 10 113, the five test sets 1 343 / 0 / 24, no case reaches a limit | as above; docs/results/qt3-run-2026-12-14-goregexgo.tsv is the result of this run |
| 2026-12-14 | working tree on `abcc7d5`, goregexgo `a4728be` (required characters, large counters) | the variant `goregexgo`: unit tests with the race detector and QT3 | pass; QT3 21 662 / 46 / 10 113, the five test sets 1 343 / 0 / 24, no case reaches a limit. Two limit tests of this package needed new inputs, because the engine now answers at once when the input lacks a character the expression requires | as above; docs/results/qt3-run-2026-12-14-goregexgo.tsv is the result of this run |
| 2026-12-14 | working tree on `0e5a554`, goregexgo `a5f6397` | the variant `goregexgo`: unit tests (with the race detector and `-short`) and QT3 | pass; QT3 21 662 / 46 / 10 113, the five test sets 1 343 / 0 / 24, no case reaches a limit. The test of the engine's state limit needed a new input again | as above; docs/results/qt3-run-2026-12-14-goregexgo.tsv is the result of this run |
| 2026-12-15 | working tree on `2e9d20c` (text counted as steps, ADR 0008; `go.mod` requires goregexgo v0.1.0) | unit tests of both variants, without a Go workspace | pass | `go test ./...`; `go test -tags goregexgo ./xpath3` |
| 2026-12-15 | the same | QT3 at `201a6e4`, default variant | 21 636 pass, 72 fail, 10 113 skipped, as `known.tsv` (`docs/results/qt3-run-2026-12-15.tsv`) | `go -C tools/qt3run run . -root ../../testdata/qt3 -known ../../testdata/qt3/known.tsv -check -summary …` |
| 2026-12-15 | the same, goregexgo v0.1.0 (`0bf4257`) from `go.mod` | QT3 at `201a6e4`, variant `goregexgo` | 21 662 pass, 46 fail, 10 113 skipped (`docs/results/qt3-run-2026-12-15-goregexgo.tsv`) | `go -C tools/qt3run run -tags goregexgo . -root ../../testdata/qt3 -summary …` |
| 2026-12-15 | the same | resource budget at the default limits: 61 hostile expressions (`TestLimitBudget`), owner's Mac (Apple M4), one run | longest evaluation 1.39 s (2.46 s before text counted as steps), largest sampled heap 874 MB; raw output `docs/results/budget-2026-12-15.txt`, ADR 0008 | `GOXPATH3GO_BUDGET=1 go test -count=1 -run TestLimitBudget -v ./xpath3` |
| 2026-12-15 | working tree on `2e9d20c` with the XPath 2.0 mode (ADR 0007) | QT3 at `201a6e4`, the test cases for XPath 2.0 run with `LanguageXPath20` | 15 172 pass, 26 fail, 16 623 skipped, as `testdata/qt3/known-xpath20.tsv` (`docs/results/qt3-run-2026-12-15-xpath20.tsv`); the default mode unchanged at 21 636 / 72 / 10 113 | `go -C tools/qt3run run . -root ../../testdata/qt3 -xpath20 -known ../../testdata/qt3/known-xpath20.tsv -check` |
| 2026-12-15 | working tree on `2e9d20c` (before typed nodes) | comparison with speedata/goxpath v1.0.23, knroy/go-xml v1.8.1 and lestrrat-go/helium v0.12.0: agreement on 19 872 selected QT3 cases, speed (20 runs), size; owner's Mac (Apple M4) on AC power, short tests of this session ran during the measurement | goxpath3go 19 815 passed, no panic, timeout or crash in any library; all numbers in `docs/results/compare.md` | `go -C tools/compare run . -root ../../testdata/qt3 -out ../../docs/results -runs 20 all` (docs/methodology.md) |
| 2026-12-15 | working tree on `2e9d20c` | benchmarks of compilation and evaluation, 5 runs; `BenchmarkAssertion` measured separately after typed nodes were added | medians in docs/testing.md, raw output `docs/results/bench-2026-12-15.txt` | `go test ./xpath3 -run '^$' -bench . -count 5` |
