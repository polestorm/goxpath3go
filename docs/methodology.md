# How the comparison is measured

The table at the top of the README compares goxpath3go with the other libraries for Go that evaluate XPath 2.0
or later. Everything needed to repeat it is in this repository or is downloaded from a pinned public source.

## Candidates

| Library | Module and version | How it is used |
|---|---|---|
| goxpath3go | the working tree named in the result files, default build (regular expressions on goregexgo since 2026-12-17, docs/adr/0010; Go's `regexp` before) | `xpath3.Parse`, `Compile`, `Evaluate` |
| [speedata/goxpath](https://github.com/speedata/goxpath) | `github.com/speedata/goxpath` v1.0.23 | `NewParser`, `Evaluate`; no separate compilation, so it has no compile time, and after the first call its cache holds the parsed expression |
| [knroy/go-xml](https://github.com/knroy/go-xml) | `github.com/knroy/go-xml` v1.8.1, package `xpath` | `CompileVersion` for XPath 3.1, the usual prefixes bound, the current time given |
| [lestrrat-go/helium](https://github.com/lestrrat-go/helium) | `github.com/lestrrat-go/helium` v0.12.0, package `xpath3` | `NewCompiler().Compile`, `NewEvaluator` |

The versions are pinned in `tools/compare/go.mod`; `go` downloads them. The candidates are run only through the
public API shown by `go doc` and their README files: their source code was not read (docs/provenance.md). The
settings of every candidate are in `tools/compare/candidates.go`. Libraries for XPath 1.0 only are compared in
[goxpathgo](https://github.com/polestorm/goxpathgo), not here. Saxon and other implementations outside Go are
not measured: the machine has no Java, and the table is about libraries a Go program can link.

## Commands

```
go -C tools/qt3fetch run . fetch -root ../../testdata/qt3
go -C tools/compare run . -root ../../testdata/qt3 -out ../../docs/results -runs 20 all
```

The first downloads the W3C QT3 test suite at the commit pinned in `testdata/qt3/manifest.tsv` and verifies the
checksum of every file. The second writes `docs/results/compare-agreement.tsv`, `compare-agreement-failures.tsv`,
`compare-speed.tsv`, `compare-size.tsv` and the summary `compare.md`. Each file starts with the date, the commit
of goxpath3go, the Go version, the machine and the versions of the candidates. The numbers in the README are
copied from `compare.md`.

## Agreement

Input: the QT3 test suite, the same one `tools/qt3run` uses for the conformance numbers. A test case is selected
when

- its dependencies pass the filter of `tools/qt3run` (it is for XPath 2.0 or later, 3.0 or later, or 3.1, and
  needs no feature outside the scope of goxpath3go), and
- every candidate can be given the same input: no environment, or one with at most one source document, which
  is the context item; no parameters, collations, static base URI, decimal formats, resources, collections or
  schemas, and
- its expected result uses only assertions that can be checked the same way for every candidate: `assert-true`,
  `assert-false`, `assert-empty`, `assert-count`, `assert-string-value`, `assert-eq`, `assert-deep-eq`,
  `assert-type`, `error`, combined with `all-of`, `any-of` and `not`.

The header of `compare-agreement.tsv` counts the cases that each rule leaves out.

Checking is the same for every candidate, goxpath3go included, so its number here is produced by this method
and differs from the conformance number of `tools/qt3run`, which builds the full environment of every case.
`assert-true`, `assert-false`, `assert-empty`, `assert-count` and `assert-string-value` read the result.
`assert-eq X`, `assert-deep-eq X` and `assert-type T` are evaluated by the candidate itself, as `(E) eq (X)`,
`deep-equal((E), (X))` and `(E) instance of T` for the expression `E` of the test. For `error`, any error of
compilation or evaluation counts; the error code is not compared, which favours every candidate equally.

Every case of a candidate runs in a worker process with a time limit of 10 seconds for one evaluation and a
heap limit of 4 GiB. The outcome is `pass`, `fail` (a value that does not satisfy the assertions), `error` (an
error where a value is expected), `panic` (recovered), `timeout` or `crash` (the worker did not survive).

What the selection means for the numbers:

- No candidate is given a static base URI, a document URI or a resolver of documents and text resources, so the
  few selected cases that need one fail for every candidate.
- speedata/goxpath cannot be given an absent context item; for cases without a source it gets the document node
  of `<empty/>`.
- The outcome of a few cases of speedata/goxpath changes from one run to the next: they compare maps with
  `deep-equal` (for example `fn-parse-json-008` and `fn-parse-json-009`), and which of them pass differs between
  runs of the same versions. Its count therefore moves by about one (17 167 on 2026-12-15, 17 168 on
  2026-12-16). The other candidates gave the same outcome for every case in both runs.
- goxpath3go was developed against this suite, so its score is in part by construction. The other libraries
  publish their own QT3 results, measured with their own runners.

## Speed

One generated document (a catalog of 5000 items, about 0.9 MB, built by `benchDocument` in
`tools/compare/speed.go`) and 17 expressions that are valid XPath 2.0, listed in `compare.md`. Measured: reading
the document, compiling an expression, evaluating each expression on the document already read.

Each operation is calibrated to batches of about 40 ms and timed in 20 runs; the runs go round all operations
in turn, so that a disturbance spreads over all of them. The result is the median time of one operation; the
minimum and the memory allocated by one operation are in the file. An evaluation time counts only when the
candidate returns the same result as goxpath3go (column `result`). The README gives the geometric mean over the
expressions on which every candidate gave the same result.

Known sources of noise: the machine is a laptop (Apple M4, 4 performance and 6 efficiency cores) that also runs
other work; the Go scheduler chooses the cores; thermal state is not controlled. Differences below about 10%
between two libraries should not be read as a ranking. The file says what the power source was only when the
log entry in docs/test-log.md records it.

## Size

For every candidate the same small program (`tools/compare/size/<name>`: read a file, evaluate one expression,
print the result) is built with `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`. The number is the size of
the binary minus the size of `size/baseline`, which reads the same file without XML or XPath. The file also
lists the modules outside the standard library that the program links besides the candidate's own module.

## What a failure is

In the table, "passed" counts `pass` only. `error`, `fail`, `panic`, `timeout` and `crash` are all failures of
the case; panics, timeouts and crashes are also shown on their own, because for a library that evaluates
untrusted expressions they matter more than a wrong result.

## Repeating a measurement

When a candidate publishes a new version, or goxpath3go changes, the version in `tools/compare/go.mod` is
changed and the tool is run again; numbers are never edited by hand. Each run is recorded in docs/test-log.md.
