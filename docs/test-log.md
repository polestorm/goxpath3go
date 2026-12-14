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
