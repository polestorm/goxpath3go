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
