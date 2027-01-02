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

## Release candidate v0.1.0

The library code of `9533ff7` (the candidate) is that of `1defa11`: the two commits after it change only
comments, documentation and one example. `4640663` is older: `1defa11` added the API for schema validators
(`EffectiveBoolean`, `EvaluateBool`, `IsLimit`, `BuildOptions.MaxText`, changes to `SetAttributeType`) to the library code.

### Fuzzing

Two campaigns on the fuzzing stations, built with coverage instrumentation (`go test -c -fuzz=Fuzz`; every log
starts with `gathering baseline coverage`), Go 1.26.6, all six fuzzers at once. Core hours count every
fuzzer separately; on pgx1 only its 10 fast cores count, so 18 processes give wall clock × processes × 10/18.
New inputs are the entries the fuzzer added to its cache; no failure was found, so no input went to
`testdata/fuzz`, and the caches were deleted after the campaign.

`4640663` on M5 Pro (darwin/arm64, Apple M5 Pro), 2026-12-15 19:11 to 2026-12-16 07:11, 12 h wall clock,
2 processes per fuzzer (12 in all):

| Fuzzer | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xpath3`) | 12 h | 2 | 24 | 1 905 562 010 | 1 219 | 0 |
| `FuzzEvaluate` (`./xpath3`) | 12 h | 2 | 24 | 1 724 018 876 | 10 016 | 0 |
| `FuzzJSON` (`./xpath3`) | 12 h | 2 | 24 | 1 966 657 546 | 500 | 0 |
| `FuzzParseDocument` (`./xpath3`) | 12 h | 2 | 24 | 1 922 161 066 | 1 066 | 0 |
| `FuzzString` (`./internal/xnorm`) | 12 h | 2 | 24 | 2 678 389 372 | 145 | 0 |
| `FuzzTranslate` (`./internal/xregex`) | 12 h | 2 | 24 | 4 608 341 121 | 2 412 | 0 |

`1defa11` on pgx1 (linux/arm64, GB10), 2026-12-15 21:45 to 2026-12-16 12:09, 14.4 h wall clock, 3 processes per
fuzzer (18 in all):

| Fuzzer | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xpath3`) | 14.4 h | 3 | 24 | 3 263 338 124 | 1 315 | 0 |
| `FuzzEvaluate` (`./xpath3`) | 14.4 h | 3 | 24 | 3 067 009 540 | 10 864 | 0 |
| `FuzzJSON` (`./xpath3`) | 14.4 h | 3 | 24 | 3 419 204 299 | 505 | 0 |
| `FuzzParseDocument` (`./xpath3`) | 14.4 h | 3 | 24 | 1 978 033 734 | 1 021 | 0 |
| `FuzzString` (`./internal/xnorm`) | 14.4 h | 3 | 24 | 4 378 751 709 | 151 | 0 |
| `FuzzTranslate` (`./internal/xregex`) | 14.4 h | 3 | 24 | 6 211 940 304 | 2 605 | 0 |

On the library code of the candidate (`1defa11`): 24 core hours per fuzzer (144 for the six), 22.3 billion
executions, no failure, 14.4 h of wall clock. With the campaign on `4640663`: 48 core hours per fuzzer, 37.1
billion executions.

### Test runs

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-16 | `9533ff7`, clean tree | comparison with speedata/goxpath v1.0.23, knroy/go-xml v1.8.1 and lestrrat-go/helium v0.12.0: agreement on 19 872 selected QT3 cases, speed (20 runs), size; owner's Mac (Apple M4) on AC power, other sessions open but none running tests during the comparison | goxpath3go 19 815 passed, no panic, timeout or crash in any library; speedata/goxpath 17 168 (one more than on 2026-12-15, see docs/methodology.md); all numbers in `docs/results/compare.md` | `go -C tools/compare run . -root ../../testdata/qt3 -out ../../docs/results -runs 20 all` (docs/methodology.md) |
| 2026-12-16 | `9533ff7`, clean tree | benchmarks of compilation and evaluation, 5 runs, owner's Mac (Apple M4) on AC power, 15:42 to 15:46, other sessions open but no tests running; an earlier attempt at 14:49 ran during tests of another session and was discarded | medians within noise of 2026-12-15 (docs/testing.md); raw output `docs/results/bench-2026-12-16.txt` | `go test ./xpath3 -run '^$' -bench . -count 5` |

## v0.1.0 (2026-12-16)

Released from the commit that follows `9533ff7` (documentation only); tag `v0.1.0`, signed. The library code is that
of `1defa11`, fuzzed as recorded above. Checked on the release tree on 2026-12-16: `gofmt`, `go vet ./...`,
`go test ./...` pass; QT3 `-check` 21 636 pass, 72 fail, 10 113 skipped, as `known.tsv`; QT3 `-xpath20 -check`
15 172 pass, 26 fail, 16 623 skipped, as `known-xpath20.tsv` (docs/conformance.md).

## After v0.1.0

### goregexgo v0.2.0 (working tree on `255b986`, `go.mod` of the module and of `tools/qt3run` and `tools/compare` moved from v0.1.0 to v0.2.0)

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-16 | working tree on `255b986` | `gofmt`, `go vet ./...`, unit tests of both variants; `tools/compare` vet and tests; `go list -deps ./xpath3` names no goregexgo package in the default build | pass | `go test ./...`, `go test -tags goregexgo ./...` |
| 2026-12-16 | the same | QT3 at `201a6e4`: default variant `-check`, XPath 2.0 mode `-check`, variant `goregexgo` | 21 636 / 72 / 10 113, 15 172 / 26 / 16 623, 21 662 / 46 / 10 113 (the five test sets with regular expressions 1 343 / 0 / 24); all as with v0.1.0, no case reaches a limit (`docs/results/qt3-run-2026-12-16-goregexgo.tsv`) | as in the release entries |
| 2026-12-16 | the same | `BenchmarkRegex` (new), 10 runs in each of three variants: `regexp`, goregexgo v0.2.0, goregexgo v0.1.0; size of the program of `tools/compare/size/goxpath3go` in both variants | medians in docs/testing.md; raw output `docs/results/regex-engines-2026-12-16.txt` | `go test [-tags goregexgo] ./xpath3 -run '^$' -bench Regex -count 10` |

### `EvalOptions.EmptyDefaultCollection` (commit `3114505`, 2026-12-17)

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-16 | working tree on `255b986` | new test `TestEmptyDefaultCollection` (API-011), unit tests of both variants, QT3 `-check` in both modes | pass; QT3 21 636 / 72 / 10 113 and 15 172 / 26 / 16 623, unchanged | `go test ./...`, `go test -tags goregexgo ./xpath3`, `qt3run -check` |
| 2026-12-17 | `3114505` | CI | pass on all 6 jobs | GitHub Actions |

### goregexgo as the default engine (docs/adr/0010; working tree on `3114505`)

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-17 | working tree on `3114505` | `a.*b\|a` on a string of `a` in `tokenize`, `replace`, `analyze-string` (temporary test, removed) | `regexp`: 10 000 chars 0.43–0.45 s, 100 000 chars 78 s with no limit stopping it; goregexgo v0.2.0: `xpath3-limit-steps` after 0.46 s; goregexgo `dd5ee30`: 3–5 ms and 16–27 ms, results | `go test -run` on Apple M4, docs/adr/0010 |
| 2026-12-17 | the same | unit tests of both variants after the switch; `go list -deps ./xpath3` names goregexgo, with `-tags stdregexp` it does not | pass | `go test ./xpath3`, `go test -tags stdregexp ./xpath3` |
| 2026-12-17 | the same | QT3 at `201a6e4`, default (goregexgo v0.2.0) `-update`, XPath 2.0 mode `-update`; variant `stdregexp` in both modes | 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623 (known files rewritten); `stdregexp` 21 636 / 72 / 10 113 and 15 172 / 26 / 16 623 | `qt3run [-xpath20] -update -summary`; `docs/results/qt3-run-2026-12-17*.tsv` |

### goregexgo v0.3.0 (working tree on `ca5c1fc`)

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-17 | working tree on `ca5c1fc` | new test `TestRegexFindAllLinear` (`a.*b\|a` on 100 000 characters) on goregexgo v0.2.0, then v0.3.0 | fails on v0.2.0 (`xpath3-limit-steps`), passes on v0.3.0 | `go test ./xpath3 -run TestRegexFindAllLinear` |
| 2026-12-17 | the same | `go vet ./...`, unit tests of both variants, `-race -short`, `tools/compare` vet and tests | pass | `go test ./...`, `go test -tags stdregexp ./...` |
| 2026-12-17 | the same | QT3 at `201a6e4` `-check`, XPath 2.0 mode `-check` | 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, as `known.tsv` and `known-xpath20.tsv` (`docs/results/qt3-run-2026-12-17-goregexgo-v0.3.0.tsv`) | `qt3run [-xpath20] -check` |

### Fuzzing for v0.2.0

Four campaigns on the fuzzing stations, built with coverage instrumentation (`go test -c -fuzz=Fuzz`; every log
starts with `gathering baseline coverage`), Go 1.26.6. Core hours count every fuzzer separately; on pgx1 only
its 10 fast cores count (18 processes: wall clock × processes × 10/18), on P16 only its 8 fast cores (16
processes: × 8/16). No failure was found, so no input went to `testdata/fuzz`, and the caches were deleted after
each campaign. The library code changed between v0.1.0 and v0.2.0 only in `xpath3` (`api.go`, `errors.go`,
`funcs_doc.go`, `regex_engine.go`, `regex_goregexgo.go`, `regex_re2.go`); `FuzzString` (`./internal/xnorm`) and
`FuzzTranslate` (`./internal/xregex`) fuzz code that has not changed since `1defa11`, so their campaigns for v0.1.0
above still apply.

`ca5c1fc` (goregexgo v0.2.0, default build) on pgx1 (linux/arm64, GB10), 2026-12-17 08:53 to 13:41, 4.8 h wall
clock, 9 processes per fuzzer (18 in all):

| Fuzzer | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xpath3`) | 4.8 h | 9 | 24 | 2 795 679 012 | 1 324 | 0 |
| `FuzzEvaluate` (`./xpath3`) | 4.8 h | 9 | 24 | 2 663 318 181 | 11 269 | 0 |

`ca5c1fc` built with `-tags stdregexp` (Go's `regexp`; `GOFLAGS=-tags=stdregexp` in the job's `run.sh`) on P16
(linux/amd64, i9-13980HX), 2026-12-17 08:54 to 14:54, 6 h wall clock, 8 processes per fuzzer (16 in all). The
code of this variant is the same in `8c275d5`: it compiles no goregexgo package.

| Fuzzer | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xpath3`) | 6 h | 8 | 24 | 1 674 512 392 | 1 246 | 0 |
| `FuzzEvaluate` (`./xpath3`) | 6 h | 8 | 24 | 1 555 095 817 | 9 909 | 0 |

`8c275d5` (goregexgo v0.3.0, default build, the library code of v0.2.0) on pgx1 (linux/arm64, GB10), two jobs of
4.8 h wall clock each, 9 processes per fuzzer (18 in all): 2026-12-17 13:57 to 18:45, then 18:49 to 23:37:

| Fuzzer | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xpath3`) | 4.8 h | 9 | 24 | 2 840 977 812 | 1 288 | 0 |
| `FuzzEvaluate` (`./xpath3`) | 4.8 h | 9 | 24 | 2 678 666 416 | 10 954 | 0 |
| `FuzzJSON` (`./xpath3`) | 4.8 h | 9 | 24 | 3 501 708 030 | 536 | 0 |
| `FuzzParseDocument` (`./xpath3`) | 4.8 h | 9 | 24 | 2 081 627 005 | 1 023 | 0 |

On the library code of v0.2.0 (`8c275d5`): 24 core hours for each of the four fuzzers of `xpath3` (96 in all),
11.1 billion executions, no failure, 9.6 h of wall clock; with the default build of `ca5c1fc` 48 core hours for
`FuzzCompile` and `FuzzEvaluate`, and 24 core hours each on the `stdregexp` variant.

### Test runs for v0.2.0

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-17 | `8c275d5`, clean tree | comparison with speedata/goxpath v1.0.23, knroy/go-xml v1.8.1 and lestrrat-go/helium v0.12.0: agreement on 19 872 selected QT3 cases, speed (20 runs), size; owner's Mac (Apple M4) on AC power | goxpath3go 19 840 passed (was 19 815: the 25 cases are regular expressions that goregexgo handles: back-references, large counted repetitions, multi-line mode), no panic, timeout or crash in any library; all numbers in `docs/results/compare.md` | `go -C tools/compare run . -root ../../testdata/qt3 -out ../../docs/results -runs 20 all` (docs/methodology.md) |

## v0.2.0 (2026-12-18)

Released from the commit that follows `8c275d5` (documentation and comparison results only); tag `v0.2.0`, signed.
The library code is that of `8c275d5`, fuzzed as recorded above. Modules of the family it depends on: goxmlgo
v0.6.0, goregexgo v0.3.0. Checked on the release tree on 2026-12-18: `gofmt`, `go vet ./...`, `go test ./...` and
`go test -tags stdregexp ./...` pass; QT3 `-check` 21 662 pass, 46 fail, 10 113 skipped, as `known.tsv`; QT3
`-xpath20 -check` 15 187 pass, 11 fail, 16 623 skipped, as `known-xpath20.tsv` (docs/conformance.md).

## After v0.2.0

### `EvalOptions.MaxMemory` (docs/adr/0011; working tree on `eae7017`)

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-18 | working tree on `eae7017` | new tests `TestMaxMemory` and `TestMaxMemoryDeterministic` (SAFE-013) | pass: 16 expressions that hold many values end with `xpath3-limit-memory` at 8 MiB and finish without the limit; the threshold found by bisection gives the same result on 10 runs | `go test ./xpath3 -run MaxMemory` |
| 2026-12-18 | the same | `gofmt`, `go vet ./...`, unit tests of both variants, `-race -short` | pass | `go test ./...`, `go test -tags stdregexp ./...`, `go test -race -short ./xpath3` |
| 2026-12-18 | the same | QT3 at `201a6e4` `-check`, XPath 2.0 mode `-check` | 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, unchanged (no limit by default) | `qt3run [-xpath20] -check` |
| 2026-12-18 | the same | `TestLimitBudget` with the estimate and without a limit, and with `MaxMemory` 64 MiB; Apple M4 on AC power, the second run alongside other tests of this session | largest sampled heap 876 MB without a limit, 124 MB with 64 MiB (35 of 61 expressions stop at the limit); `docs/results/budget-2026-12-18-nomem.txt`, `docs/results/budget-2026-12-18-mem64.txt` | `GOXPATH3GO_BUDGET=nomem` / `mem64 go test -v -run TestLimitBudget ./xpath3` |
| 2026-12-18 | the same | `BenchmarkEvaluate`, `BenchmarkPath`, `BenchmarkRegex`, `eae7017` and the working tree interleaved, 3 × 2 runs | geometric mean of the medians +1% with the counter skipped when there is no limit (+3% before the shortcut) | `go test ./xpath3 -run '^$' -bench 'Evaluate\|Path\|Regex' -count 2` |

### `//` as one step of the descendant axis (XP-014; working tree on `8845e8b`)

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-18 | working tree on `8845e8b` | new tests `TestDescendantShortcut` (45 expressions with `//`, each against its long form `/descendant-or-self::node()/child::`, which is not rewritten) and `TestDescendantShortcutRewrite` (which steps are rewritten) | pass | `go test ./xpath3 -run DescendantShortcut` |
| 2026-12-18 | the same | `gofmt`, `go vet ./...`, unit tests of both variants | pass | `go test ./...`, `go test -tags stdregexp ./xpath3` |
| 2026-12-18 | the same | QT3 at `201a6e4` `-check`, XPath 2.0 mode `-check` | 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, unchanged | `qt3run [-xpath20] -check` |
| 2026-12-18 | the same | `BenchmarkEvaluate`, `8845e8b` and the working tree interleaved, 2 × 5 runs, Apple M4 on AC power, load about 3 from other sessions | `//item` on 1000 items 91.0 µs → 11.3 µs, `count(//item[@n mod 7 = 0])` 389 µs → 311 µs, `//item[1]` (not rewritten) unchanged; others within −1% to +12%, noise of the load; `docs/results/bench-2026-12-18-descendant.txt` | `go test ./xpath3 -run '^$' -bench Evaluate -count 5` |
| 2026-12-18 | the same | speed part of `tools/compare`, 10 runs, the same machine | `//name` 0.152 ms (knroy/go-xml 0.180 ms; 1.81 ms at `8c275d5`), `count(//item)` 0.164 ms (knroy 0.168 ms); geometric mean of the 17 evaluations 567 µs (845 µs at `8c275d5`); `docs/results/compare-speed-2026-12-18-descendant.tsv`. Not the release measurement: README keeps the numbers of `docs/results/compare.md` until the full rerun | `go -C tools/compare run . -runs 10 -out <dir> speed` |
| 2026-12-20 | `5c99849` | full rerun of `tools/compare`, 20 runs, Apple M4 on AC power, nothing else run by this session | agreement unchanged (goxpath3go 19 840 of 19 872); geometric mean of the 17 evaluations 572 µs (845 µs at `8c275d5`), `//name` 0.150 ms (knroy/go-xml 0.180 ms); size 2010 kB; `docs/results/compare.md`; README table updated from it | `go -C tools/compare run . -runs 20 all` |

### `[last()]` and constant folding (XP-015, XP-016, docs/adr/0012; working tree on `871a9ae`)

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-20 | working tree on `871a9ae` | new tests `TestLastPredicate` (14 expressions against `[position() = last()]`), `TestConstantFolding` (49 expressions, result and error code with and without folding), `TestConstantFoldingLimits` (8 expressions × 5 values of `MaxStringLength`), `TestConstantFoldingRewrite` | pass | `go test ./xpath3 -run 'LastPredicate\|ConstantFolding'` |
| 2026-12-20 | the same | `gofmt`, `go vet ./...`, `go build ./...`, unit tests of both variants | pass | `go test ./...`, `go test -tags stdregexp ./xpath3` |
| 2026-12-20 | the same | QT3 at `201a6e4` `-check`, XPath 2.0 mode `-check` | 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, unchanged | `qt3run [-xpath20] -check` |
| 2026-12-20 | the same | short local fuzzing, Apple M4 | `FuzzCompile` and `FuzzEvaluate` 60 s each, `-parallel 2`: no failures, no new seeds | `go test ./xpath3 -run '^$' -fuzz '^FuzzCompile$' -fuzztime 60s -parallel 2` |
| 2026-12-20 | the same | `BenchmarkCompile`, `BenchmarkEvaluate`, `871a9ae` and the working tree interleaved, 3 × 3 runs, Apple M4 on AC power, load 2–3.6 | `item[last()]` on 1000 items 71.2 µs → 8.7 µs; `(1 + 2) * 3 - 4 div 5` 1055 ns → 75 ns; compiling it 1.26 µs → 2.64 µs; geometric mean of all medians −18%; `docs/results/bench-2026-12-20-shortcuts.txt` | `go test ./xpath3 -run '^$' -bench '^Benchmark(Compile\|Evaluate)$' -count 3` |

### `xs:decimal` on int64 (FO-002; working tree on `9773c91`)

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-27 | working tree on `9773c91` | new tests `TestSmallDecimalParse` (about 3000 random and 37 edge lexical forms, the fast path and the cast against `math/big`), `TestSmallDecimalArithmetic` (200 000 random pairs, comparison, `+`, `-`, `*` against `math/big`), `TestSmallDecimalExpressions` (12 expressions near the int64 limits) | pass | `go test ./xpath3 -run SmallDecimal` |
| 2026-12-27 | the same | `go vet ./...`, unit tests of both variants | pass | `go test ./...`, `go test -tags stdregexp ./xpath3` |
| 2026-12-27 | the same | QT3 at `201a6e4` `-check`, XPath 2.0 mode `-check` | 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, unchanged | `qt3run [-xpath20] -check` |
| 2026-12-27 | the same | short local fuzzing, Apple M4 | `FuzzEvaluate` 60 s, `-parallel 2`: no failures, no new seeds | `go test ./xpath3 -run '^$' -fuzz '^FuzzEvaluate$' -fuzztime 60s -parallel 2` |
| 2026-12-27 | the same | `BenchmarkEvaluate`, `9773c91` and the working tree interleaved, 3 × 3 runs, load about 3.5 | decimal sum on 1000 items 388 µs → 272 µs, decimal filter 528 µs → 341 µs; none slower by more than 3%; geometric mean −6.6%; `docs/results/bench-2026-12-27-decimal.txt` | `go test ./xpath3 -run '^$' -bench '^BenchmarkEvaluate$' -count 3` |
| 2026-12-27 | the same | speed part of `tools/compare`, 10 runs | `xs:decimal(price) gt 90` 1.41 ms (2.37 ms at `5c99849`; speedata/goxpath 1.35 ms), geometric mean of the 17 evaluations 464 µs (572 µs at `5c99849`); `docs/results/compare-speed-2026-12-27-decimal.tsv`. Not the release measurement | `go -C tools/compare run . -runs 10 -out <dir> speed` |

### General comparisons without a result sequence (XP-017; working tree on `6dd9ce1`)

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-27 | working tree on `6dd9ce1` | new tests `TestBoolPredicate` (22 expressions against the same with operands through `data(…)` and the predicate through `if`, including errors), `TestBoolPredicateTyped` (typed attributes), `TestBoolPredicateAccounting` (least `MaxSteps` and `MaxMemory` of 17 expressions equal to those at `6dd9ce1`) | pass | `go test ./xpath3 -run BoolPredicate` |
| 2026-12-27 | the same | `go vet ./...`, unit tests of both variants | pass | `go test ./...`, `go test -tags stdregexp ./xpath3` |
| 2026-12-27 | the same | QT3 at `201a6e4` `-check`, XPath 2.0 mode `-check` | 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, unchanged | `qt3run [-xpath20] -check` |
| 2026-12-27 | the same | short local fuzzing, Apple M4 | `FuzzEvaluate` and `FuzzCompile` 60 s each, `-parallel 2`: no failures, no new seeds | test binary built with `-fuzz`, `-test.fuzz '^FuzzEvaluate$' -test.fuzztime 60s -test.parallel 2` |
| 2026-12-27 | the same | `BenchmarkEvaluate`, `6dd9ce1` and the working tree interleaved, 3 × 3 runs, load about 3 | union on 1000 items 324 µs → 122 µs, attribute equality 162 µs → 61 µs; none slower by more than 3%; geometric mean −11.4%; `docs/results/bench-2026-12-27-boolpred.txt` | `go test ./xpath3 -run '^$' -bench '^BenchmarkEvaluate$' -count 3` |
| 2026-12-27 | the same | speed part of `tools/compare`, 10 runs | union 0.71 ms (1.72 ms before; speedata/goxpath 1.17 ms), `/catalog/item[@id = '2500']` 0.32 ms (0.80 ms; helium 0.44 ms), geometric mean of the 17 evaluations 368 µs (464 µs); `docs/results/compare-speed-2026-12-27-boolpred.tsv`. Not the release measurement | `go -C tools/compare run . -runs 10 -out <dir> speed` |

### Functions of the caller, sequence types, shared budget, values from Go (XP-018 to XP-021, ADR 0013; working tree on `c36f2c2`)

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-29 | working tree on `c36f2c2` | new tests `TestHostFunctions` (call, `name#arity`, partial application, `function-lookup`, conversion of arguments and result, focus, errors), `TestHostFunctionsCompile`, `TestHostFunctionState` (8 goroutines, 200 evaluations each), `TestHostFunctionRecursion` (mutual recursion through `Call.Evaluate`, call depth limit), `TestHostFunctionDescendant` (no `//` shortcut with a focus-dependent host function), `TestSequenceType`, `TestBudget`, `TestValuesFromGo`, `TestHasFunction`, `ExampleHostFunction`, `ExampleBudget` | pass, also with `-race` | `go test -race ./xpath3` |
| 2026-12-29 | the same | `go vet ./...`, unit tests of both variants | pass | `go test ./...`, `go test -tags stdregexp ./xpath3` |
| 2026-12-29 | the same | QT3 at `201a6e4` `-check`, XPath 2.0 mode `-check` | 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, unchanged | `qt3run [-xpath20] -check` |
| 2026-12-29 | the same | short local fuzzing, Apple M4; `FuzzEvaluate` now also has four host functions (one with a nested `Call.Evaluate`), a map from `NewMap` and a function from `NewFunction` | `FuzzEvaluate` and `FuzzCompile` 60 s each, `-parallel 2`: no failures, no new seeds | test binary built with `-fuzz`, `-test.fuzztime 60s -test.parallel 2` |
| 2026-12-29 | the same | `BenchmarkEvaluate` on 10 items, 9 small expressions, `c36f2c2` and the working tree in 8 alternating rounds | from 0% to −14% (`arith` 60.0 → 51.6 ns), one allocation less per evaluation; `docs/results/bench-2026-12-29-host.txt`. Two full runs the same day were discarded because the load changed during them | `-test.bench 'Evaluate/(…)/10$' -test.benchtime 300ms` |

### Release candidate v0.3.0 (`dd4881b`)

The library code of `dd4881b` is that of `521bfe8` (ADR 0013): the two commits after it change only comments and
documents, with the same Go token stream.

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-29 | `dd4881b`, clean tree | full rerun of `tools/compare`, 20 runs, Apple M4 on AC power, nothing else run by this session | agreement unchanged (goxpath3go 19 840 of 19 872, no panic, timeout or crash in any library); geometric mean of the 17 evaluations 370 µs (572 µs at `5c99849`); size 2044 kB (2010 kB); `docs/results/compare.md`; README table updated from it | `go -C tools/compare run . -root ../../testdata/qt3 -out ../../docs/results -runs 20 all` |
| 2026-12-29 | the same | QT3 at `201a6e4` `-check`, XPath 2.0 mode `-check` | 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, unchanged | `qt3run [-xpath20] -check` |
| 2026-12-29 | the same | fuzzing campaign submitted: the four fuzzers of `xpath3`, 24 core hours each, M5 Pro, 3 processes per fuzzer, 8 h wall clock | pending | `fuzzboard submit goxpath3go 24h xpath3:FuzzCompile xpath3:FuzzEvaluate xpath3:FuzzJSON xpath3:FuzzParseDocument` |

### Fuzzing for v0.3.0

`dd4881b` (default build, goregexgo v0.3.0) on M5 Pro (darwin/arm64, Apple M5 Pro), 2026-12-30 00:34 to 08:34,
8 h wall clock, 3 processes per fuzzer (12 in all), built with coverage instrumentation (every log starts with
`gathering baseline coverage`), Go 1.26.6. No failure was found, so no input went to `testdata/fuzz`; the cache of
the job was deleted after the campaign.

| Fuzzer | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xpath3`) | 8 h | 3 | 24 | 1 544 576 109 | 2 758 | 0 |
| `FuzzEvaluate` (`./xpath3`) | 8 h | 3 | 24 | 1 618 690 958 | 10 863 | 0 |
| `FuzzJSON` (`./xpath3`) | 8 h | 3 | 24 | 1 800 508 276 | 482 | 0 |
| `FuzzParseDocument` (`./xpath3`) | 8 h | 3 | 24 | 1 822 849 152 | 993 | 0 |

On the library code of v0.3.0 (`dd4881b`): 24 core hours for each of the four fuzzers of `xpath3` (96 in all),
6.8 billion executions, no failure, 8 h of wall clock. `FuzzEvaluate` includes the functions of the caller, a map
from `NewMap` and a function from `NewFunction` (ADR 0013). The variant `stdregexp` differs from the default build
only in `regex_re2.go`, whose token stream is the same as in v0.2.0; its campaign for v0.2.0 (24 core hours each
for `FuzzCompile` and `FuzzEvaluate` on P16) still covers it. `FuzzString` and `FuzzTranslate` fuzz code unchanged
since `1defa11` (only comments changed, same token stream), so their campaigns for v0.1.0 still apply.

## v0.3.0 (2026-12-30)

Released from the commit that follows `6b0e44b` (documentation only; the library code of `dd4881b`, on which the
comparison, the QT3 checks and the fuzzing campaign above ran); tag `v0.3.0`, signed. Depends on goxmlgo v0.6.0 and
goregexgo v0.3.0.

## After v0.3.0

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-30 | working tree on `821e0bd` | CI: since `521bfe8` the `gofmt` step of the job `stable` on ubuntu (Go 1.27.5) failed, so the later steps of that one job did not run; the other five jobs passed. gofmt of Go 1.27.5 indents a composite literal in a multi-value `return` of `fuzzHost` (`xpath3/fuzz_test.go`) differently from Go 1.26.6. The literal now goes into a variable first; the fuzzer is the same | `gofmt -l .` empty with Go 1.26.6 and 1.27.5; `go vet ./...`, `go test ./...` and `go test -short -tags stdregexp ./xpath3` pass with Go 1.27.5 | `$(GOTOOLCHAIN=go1.27.5 go env GOROOT)/bin/gofmt -l .` |
| 2026-12-30 | `f7255a2` (ADR 0014) | full comparison, 20 runs, owner's Mac (Apple M4) on AC power, load about 4.5, go1.27.5 (the run of `dd4881b` used go1.26.11) | agreement unchanged (19 840 of 19 872); geometric mean of the 17 evaluations 402 µs (370 µs at `dd4881b`), but the other libraries moved by up to 8% as well, so the run did not separate the change from the Go version and the load. Not committed: superseded by the run after the fix below | `go -C tools/compare run . -root ../../testdata/qt3 -out ../../docs/results -runs 20 all` |
| 2026-12-30 | `272487d` against `f7255a2`, the same Go | `BenchmarkEvaluate`, test binaries interleaved, 3 × 3 runs, then the comparison benchmarks alone, 5 × 2 runs | attribute equality on 1000 items 59.4 → 63.9 µs (+7.5%), union 118.3 → 126.6 µs (+7.0%); `string-join`, `for-sum` +1.4%. Cause: `compareCollated`, which is not inlined, stood in every comparison also for the codepoint collation; `docs/results/bench-2026-12-30-collation.txt` | `<old>.test` and `<new>.test -test.run '^$' -test.bench 'BenchmarkEvaluate/(union|attr-equals|string-join|for-sum)/1000' -test.count 2` |
| 2026-12-30 | working tree on `f7255a2` | the codepoint collation calls `compareAtomic` directly; against `272487d`, 5 × 2 runs interleaved | attribute equality 59.9 → 60.4 µs (+0.8%), union 119.3 → 120.8 µs (+1.3%), `string-join` +0.7%; the same file | as above |
| 2026-12-30 | the same | adaptive method: XML declaration before each node given to the XML method (`output-0721` of the W3C XSLT suite, reported by goxslt3go; Serialization 3.1, 10.1.6); exact `xs:decimal` to `float64` without the decimal string (reported by goxslt3go); new tests in `TestSerializeW3CXSLT`, `TestSmallDecimalFloat` (200 000 random and 260 edge values against `ParseFloat` of the canonical form) | pass | `go test ./xpath3 -run 'SerializeW3CXSLT|SmallDecimal'` |
| 2026-12-30 | the same | `gofmt` (Go 1.26.6 and 1.27.5), `go vet ./...`, unit tests of both variants; QT3 `-check`, XPath 2.0 mode `-check` | pass; 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, unchanged | `qt3run [-xpath20] -check` |
| 2026-12-30 | `dd4881b` (the code of v0.3.0) | result of the campaign submitted on 2026-12-29: `FuzzCompile`, `FuzzEvaluate`, `FuzzJSON`, `FuzzParseDocument`, M5 Pro (darwin/arm64, Apple M5 Pro), go1.26.6, 2026-12-30 00:34–08:34, 8 h wall clock, 3 processes each, 24 core hours each (96 in all) | 0 failures; executions 1 544 576 109 / 1 618 690 958 / 1 800 508 276 / 1 822 849 152, new inputs 2758 / 10 863 / 482 / 993 (in the order of the fuzzers); no new seeds for `testdata/fuzz`, the fuzz cache of the job removed | `fuzzboard submit goxpath3go 24h …`, `~/fuzz/goxpath3go/goxpath3go-dd4881b/work/journal.tsv` on the station |
| 2026-12-30 | `f7255a2` | campaign submitted on M5 Pro and withdrawn from its queue before it started (`queue.sh --drop`), because `908de1b` changes the library code | not run | `fuzzboard submit`, then `queue.sh --drop` on the station |
| 2026-12-30 | `908de1b` | fuzzing campaign submitted: the four fuzzers of `xpath3`, 24 core hours each, M5 Pro, 3 processes per fuzzer, 8 h wall clock, start expected 2026-12-31 08:39 after the jobs ahead of it | pending | `fuzzboard submit goxpath3go 24h xpath3:FuzzCompile xpath3:FuzzEvaluate xpath3:FuzzJSON xpath3:FuzzParseDocument` |
| 2026-12-30 | `908de1b`, clean tree | full comparison, 20 runs, owner's Mac (Apple M4) on AC power, load about 2.3, go1.27.5 (the run of `dd4881b` used go1.26.11); the part `size` and the summary rerun on a clean tree after a test-log entry had made the first `size` run `+dirty` | agreement unchanged: goxpath3go 19 840 of 19 872, no panic, timeout or crash in any library; geometric mean of the 17 evaluations 350 µs (370 µs at `dd4881b`), reading the document 7.49 ms, size 2047 kB; README table updated; all numbers in `docs/results/compare.md` | `go -C tools/compare run . -root ../../testdata/qt3 -out ../../docs/results -runs 20 all`, then `… size` and `… summary` |
| 2026-12-30 | working tree on `88a2e06` | `FuzzEvaluate` also covers ADR 0014: a variable `$n` with parentless nodes from `NewNode`; every input compiled again with the codepoint collation as `DefaultCollation` (result and error code must be the same as without it) and with the html-ascii collation; every input evaluated inside a `Budget` with a memory limit and smaller limits of its own (a success there must give the result of the evaluation without them). New examples `ExampleBudget_Charge`, `ExampleCompileOptions_defaultCollation`, `ExampleNewNode` | pass; short local fuzzing, Apple M4: `FuzzEvaluate` 110 s, `-parallel 2`, 1.6 million executions, no failures, no new seeds | test binary built with `-fuzz`, `-test.fuzz '^FuzzEvaluate$' -test.fuzztime 110s -test.parallel 2` |
| 2026-12-30 | the same | `gofmt` (Go 1.26.6 and 1.27.5), `go vet ./...`, unit tests of both variants; QT3 `-check`, XPath 2.0 mode `-check` | pass; 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, unchanged | `qt3run [-xpath20] -check` |
| 2026-12-30 | `908de1b` | the campaign submitted above withdrawn from the queue of M5 Pro before it started (`queue.sh --drop`), because `26bb624` extends `FuzzEvaluate`; the library code of `26bb624` is that of `908de1b` | not run | `queue.sh --drop` on the station |
| 2026-12-30 | `26bb624` | fuzzing campaign submitted: the four fuzzers of `xpath3`, 24 core hours each, M5 Pro, 3 processes per fuzzer, 8 h wall clock, start expected 2026-12-31 08:39 | pending | `fuzzboard submit goxpath3go 24h xpath3:FuzzCompile xpath3:FuzzEvaluate xpath3:FuzzJSON xpath3:FuzzParseDocument` |
| 2026-12-31 | working tree on `26bb624` | safety defect reported by goxslt3go: `"a" + strings.Repeat("|a", 5000000)` (also `/a`, `!1`, `||1`) compiles and ends the process in `Evaluate` with `fatal error: stack overflow`. Fixed by `MaxExprLinks` (100 000 links of chains per expression, ADR 0015, SAFE-014); new test `TestLongChains` (19 kinds of chain at 99 999 links compile and evaluate, at 100 001 give `xpath3-limit-expr-depth`; three groups of 50 000 in parentheses are refused; a sequence of 200 000 items compiles) | pass; the reported inputs with 5 000 000 operators of 8 kinds give `xpath3-limit-expr-depth` from `Compile` in 0.5–2.3 s (mostly tokenizing 10–40 MB) | `go test ./xpath3 -run LongChains` |
| 2026-12-31 | the same | stack needed by a chain of 99 999 links, each of the 19 kinds in its own process with `debug.SetMaxStack` of 8, 16, …, 1024 MB, Apple M4, go1.27.5 | compiling: under 8 MB for all; evaluating: 128 MB for `+` and `*`, 64 MB for `|`, `union`, `intersect`, `except`, paths, lookups, 32 MB or less for the rest (Go's default maximum: 1 GB) | throwaway test, not kept |
| 2026-12-31 | the same | `gofmt` (Go 1.26.6 and 1.27.5), `go vet ./...`, unit tests of both variants; QT3 `-check`, XPath 2.0 mode `-check`; short local fuzzing, Apple M4: `FuzzCompile` 60 s, `-parallel 2`, 1.0 million executions | pass; 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, unchanged; no failures, no new seeds | `qt3run [-xpath20] -check`; test binary built with `-fuzz` |
| 2026-12-31 | `c5e586c` | release candidate campaign submitted: the four fuzzers of `xpath3`, 24 core hours each, pgx2 (linux/arm64, GB10), 4 processes per fuzzer (16 in all, counted as 10 fast cores), 9 h 36 min wall clock, started 2026-12-31 15:19, go1.27.5; the campaign on `26bb624` (M5 Pro, go1.26.6) is left to finish at 16:40, because stopping it would not start this one sooner | pending | `fuzzboard submit goxpath3go 24h xpath3:FuzzCompile xpath3:FuzzEvaluate xpath3:FuzzJSON xpath3:FuzzParseDocument` |
| 2026-12-31 | `26bb624` | fuzzing campaign result: the four fuzzers of `xpath3`, M5 Pro (darwin/arm64, Apple M5 Pro), 2026-12-31 08:40–16:40, 8 h wall clock, 3 processes per fuzzer, 24 core hours each (96 in all), go1.26.6 (the station's Go, older than the go1.27.5 of the comparison); executions: `FuzzCompile` 1 515 404 364, `FuzzEvaluate` 1 484 759 619, `FuzzJSON` 1 733 699 753, `FuzzParseDocument` 1 764 096 095 (6 497 959 831 in all); new inputs 2 771 / 10 410 / 533 / 996. The library code differs from the release candidate `c5e586c` only by the chain limit (ADR 0015) | 0 failures, no new seeds in `testdata/fuzz`; fuzz cache removed | `fuzzboard submit goxpath3go 24h …` (row above) |

### Fuzzing for v0.4.0

`c5e586c` (default build, goregexgo v0.3.0) on pgx2 (linux/arm64, GB10), 2026-12-31 15:19 to 2027-01-01 01:12,
built with coverage instrumentation (every log starts with `gathering baseline coverage`), Go 1.27.5 (the Go of the
comparison). 4 processes per fuzzer (16 in all), so the core hours are wall clock × 4 × 10/16. A language model
paused the station from 15:39 to 15:55; the job went on with the time left (two runs per fuzzer, 19 min 39 s and
9 h 16 min 22 s, 9 h 36 min in all). No failure was found, so no input went to `testdata/fuzz`; the cache of the
job was deleted after the campaign.

| Fuzzer | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xpath3`) | 9 h 36 min | 4 | 24 | 2 512 417 505 | 2 892 | 0 |
| `FuzzEvaluate` (`./xpath3`) | 9 h 36 min | 4 | 24 | 2 460 854 989 | 11 383 | 0 |
| `FuzzJSON` (`./xpath3`) | 9 h 36 min | 4 | 24 | 2 789 739 700 | 490 | 0 |
| `FuzzParseDocument` (`./xpath3`) | 9 h 36 min | 4 | 24 | 1 730 348 816 | 1 065 | 0 |

On the library code of v0.4.0 (`c5e586c`): 24 core hours for each of the four fuzzers of `xpath3` (96 in all),
9.5 billion executions, no failure. `FuzzEvaluate` includes the API of ADR 0014 (parentless nodes from `NewNode`,
`DefaultCollation`, evaluation inside a `Budget` after `Budget.Charge`). The campaign on `26bb624` (rows above, M5 Pro,
go1.26.6, 96 core hours, no failure) covers the same library code except the chain limit of ADR 0015. The variant
`stdregexp` differs from the default build only in `regex_re2.go`, unchanged since v0.2.0; its campaign for v0.2.0
still covers it. `FuzzString` and `FuzzTranslate` fuzz code unchanged since v0.1.0, so their campaigns for v0.1.0
still apply. The comparison in the README was measured on `908de1b`; `c5e586c` changes only the parser (the
count of links), not evaluation, so it was not rerun.

## v0.4.0 (2027-01-01)

Released from the commit that follows `c5e586c` (documentation only; the library code of `c5e586c`, on which the
QT3 checks and the fuzzing campaign above ran); tag `v0.4.0`, signed. Depends on goxmlgo v0.6.0 and goregexgo
v0.3.0.

## After v0.4.0

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2027-01-01 | working tree on `835ee1f` | regression reported by goxslt3go: W3C XSLT case `output-0603b` passed with v0.3.0 and fails with v0.4.0. Since `272487d` the `html` method of HTML5 unprefixes a MathML element and leaves out the declaration of its prefix (Serialization 3.1, 7.1), but a descendant attribute `mathML:att` was then written without a declaration in scope. Fix: the descendant that uses such a prefix declares it; new cases `output-0603b` and `hidden-prefix-redeclared` in `w3c_xslt_test.go` | pass; the source of the W3C case now gives `<mi xmlns:mathML="http://www.w3.org/1998/Math/MathML" … mathML:att="123" …>`; `output-0603a` (wants `xmlns:svg` on `mi`) is not changed: we write it on `body`, where the source declares it, which is namespace-well-formed | `go test ./xpath3 -run SerializeW3CXSLT` |
| 2027-01-01 | the same | `gofmt` (Go 1.26.6 and 1.27.5), `go vet ./...`, unit tests of both variants; QT3 `-check`, XPath 2.0 mode `-check` | pass; 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, unchanged | `qt3run [-xpath20] -check` |
| 2027-01-01 | working tree on `7b47b22` | `Document.BaseURI` (ADR 0014 point 6, request of goxslt3go); `TestBaseURIApartFromDocumentURI` checks it against `fn:base-uri(/)` for the three cases; `gofmt` (Go 1.26.6 and 1.27.5), `go vet ./...`, unit tests of both variants, QT3 `-check` in both modes | pass; 21 662 / 46 / 10 113 and 15 187 / 11 / 16 623, unchanged | `go test ./xpath3 -run BaseURI`; `qt3run [-xpath20] -check` |
| 2027-01-01 | `67902b8` | release candidate v0.4.1 campaign submitted: the four fuzzers of `xpath3`, 24 core hours each, pgx2 (linux/arm64, GB10), 4 processes per fuzzer (16 in all, counted as 10 fast cores), 9 h 36 min wall clock, start expected 2027-01-01 17:15 after the job in the queue, go1.27.5 | pending | `fuzzboard submit goxpath3go 24h xpath3:FuzzCompile xpath3:FuzzEvaluate xpath3:FuzzJSON xpath3:FuzzParseDocument` |
| 2027-01-02 | `67902b8` | pgx2 stopped without a shutdown on 2027-01-01 at 19:51 (the system journal ends there, with no out-of-memory, thermal or kernel message), 2 h 35 min into the first run of the campaign; it was started again at 21:39, paused by `fuzzboard` at 21:50 for a reboot and resumed at 21:56. The first run left no journal line, so its time is not counted; the queue went on with the time the journal still needed. The last lines of the four fuzzers before the stop show ordinary progress | not a failure of the fuzzers; the campaign below counts only the runs in the journal | `journalctl --list-boots`, `journalctl -b -2`, `~/fuzz/queue.log` on pgx2 |

### Fuzzing for v0.4.1

`67902b8` (default build, goregexgo v0.3.0) on pgx2 (linux/arm64, GB10), counted runs 2027-01-01 21:40 to
2027-01-02 07:22, built with coverage instrumentation (every log starts with `gathering baseline coverage`), Go 1.27.5.
4 processes per fuzzer (16 in all), so the core hours are wall clock × 4 × 10/16. Two counted runs per fuzzer
(10 min 22 s, paused for the reboot, and 9 h 25 min 38 s); the run of 17:15 to 19:51 ended with the station (row
above) and is not counted. No failure was found, so no input went to `testdata/fuzz`; the cache of the job was
deleted after the campaign. New inputs are those of the counted runs.

| Fuzzer | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xpath3`) | 9 h 36 min | 4 | 24 | 2 524 147 438 | 370 | 0 |
| `FuzzEvaluate` (`./xpath3`) | 9 h 36 min | 4 | 24 | 2 375 630 447 | 2 810 | 0 |
| `FuzzJSON` (`./xpath3`) | 9 h 36 min | 4 | 24 | 2 761 880 515 | 50 | 0 |
| `FuzzParseDocument` (`./xpath3`) | 9 h 36 min | 4 | 24 | 1 657 451 044 | 376 | 0 |

On the library code of v0.4.1 (`67902b8`): 24 core hours for each of the four fuzzers of `xpath3` (96 in all),
9.3 billion executions, no failure. The changes since v0.4.0 are the HTML5 serialization fix (`7b47b22`) and
`Document.BaseURI` (`67902b8`); the fuzzers do not call `Document.BaseURI`, which only returns a field that
`fn:base-uri` already reads. The variant `stdregexp`, `FuzzString` and `FuzzTranslate` are covered as for v0.4.0.
The comparison in the README was measured on `908de1b`; neither change touches the measured evaluations, so it was
not rerun.

## v0.4.1 (2027-01-02)

Released from the commit that follows `67902b8` (documentation only; the library code of `67902b8`, on which the
QT3 checks and the fuzzing campaign above ran); tag `v0.4.1`, signed. Depends on goxmlgo v0.6.0 and goregexgo
v0.3.0.
