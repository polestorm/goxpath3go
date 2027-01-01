# goxpath3go

XPath 3.1 in pure Go: the data model (XDM 3.1), a parser of the whole XPath 3.1 grammar, an interpreter and the
function library (Functions and Operators 3.1), written from the W3C recommendations on top of the XML reader of
[goxmlgo](https://github.com/polestorm/goxmlgo). No cgo; the dependencies are goxmlgo and [goregexgo](https://github.com/polestorm/goregexgo), the regular expression engine of the same family. The build tag `stdregexp` uses Go's `regexp` instead, without back-references and without a limit on the work of matching.

| XPath 3.1 library in pure Go | W3C test cases passed¹ | Panics, timeouts¹ | Evaluation² | Reading the document² | Added to a program³ |
|---|---:|---:|---:|---:|---:|
| **goxpath3go** | 🥈 19 840 of 19 872 | 🥇 0 | 🥇 350 µs | 🥉 7.49 ms | 🥇 2047 kB |
| [knroy/go-xml](https://github.com/knroy/go-xml) | 🥇 19 843 | 🥇 0 | 🥉 982 µs | 🥈 5.37 ms | 🥉 4494 kB |
| [lestrrat-go/helium](https://github.com/lestrrat-go/helium) | 🥉 19 835 | 🥇 0 | 1.46 ms | 🥇 3.86 ms | 10 768 kB |
| [speedata/goxpath](https://github.com/speedata/goxpath) | 17 169 | 🥇 0 | 🥈 788 µs | 14.8 ms | 🥈 3871 kB |

Measured 2026-12-30 on an Apple M4 with Go 1.27.5, goxpath3go at commit `908de1b`;
versions, settings and commands are in [docs/methodology.md](docs/methodology.md), all results in
[docs/results/compare.md](docs/results/compare.md).

¹ The cases of the [QT3 test suite](https://github.com/w3c/qt3tests) of the W3C that every library can be given
the same way (19 872 of 31 821), each checked by the same rules. goxpath3go was developed against this suite and
is second: 15 of its 32 failures fail for every library (most because the comparison gives no library a base
URI), and the rest are its own limits and features it does not have (`docs/results/compare-agreement-failures.tsv`).
² Median of 20 runs on a generated document of 5000 items (0.9 MB). Evaluation is the geometric mean over 17
XPath 2.0 expressions; every library gave the same result for each. The mean hides differences:
knroy/go-xml is faster on `count(distinct-values(...))` (0.55 ms against 0.60 ms) and on `/catalog/item/name`
(0.29 ms against 0.32 ms), and goxpath3go is the fastest on `//`, `[2500]`, `[last()]`, `following::` steps and on
predicates that compare an attribute. Differences below about 10% are noise.
³ Size of a small program built with `-trimpath -ldflags="-s -w"`, minus the same program without XML.

**v0.4.0** (2027-01-01). The API may still change before v1.0.0; changes are listed in
[docs/CHANGELOG.md](docs/CHANGELOG.md).

## Why goxpath3go

- **XPath 3.1, not 1.0.** Sequences, typed atomic values, `for`/`let`/quantified expressions, maps, arrays,
  inline functions, higher-order functions, `!`, `=>`, `?`. For XPath 1.0 there is
  [goxpathgo](https://github.com/polestorm/goxpathgo), which is smaller and faster for what it does.
- **Exact numbers.** `xs:integer` and `xs:decimal` have arbitrary precision; `0.1 + 0.2 eq 0.3` is true.
- **Untrusted input.** An expression and a document are limited in nesting, work, sequence length, string length
  and call depth; a `context.Context` cancels an evaluation; the package opens no files and no connections
  (`fn:doc` gets its documents from the caller).
- **W3C error codes.** Every error is an `*xpath3.Error` with the code of the recommendation (`XPST0003`,
  `XPTY0004`, `FOAR0001`) or a fixed code of the package (`xpath3-limit-steps`): docs/errors.md.
- **Deterministic.** Maps keep the order in which keys were added; the same expression on the same data gives
  the same result.
- **Measured against the W3C test suite**, with the list of every failing case in the repository.
- **Functions of the caller.** A host language adds its own functions with their types, shares one budget of
  limits among many evaluations, and builds maps and functions from Go (docs/adr/0013). This is what an XSLT 3.0
  processor needs.
- **XPath 2.0 for XML Schema 1.1.** An option compiles an expression as XPath 2.0, or as the subset that
  XML Schema 1.1 requires for type alternatives; a tree can have an element as its root, and a validator can
  give nodes the types and typed values it determined. This is what `xs:assert` and `xs:alternative` need.

## Contents

- `xpath3/`: the package.
- `tools/qt3fetch/`: downloads the QT3 test suite at a pinned commit and verifies it against the manifest.
- `tools/qt3run/`: runs the suite and compares the outcome with the list of known failures.
- `tools/compare/`: the comparison with other libraries (agreement, speed, size).
- `requirements/`: the requirements, each with a test.
- `docs/`: decisions (`adr/`), roadmap, error codes, provenance, test log, results.

## Usage

```go
doc, err := xpath3.Parse(r, xpath3.ParseOptions{})
if err != nil { /* *xpath3.Error with Code "xpath3-document" */ }

expr, err := xpath3.Compile(
    `sum(for $i in //item return xs:decimal($i/@p:net) * xs:integer($i/@qty))`,
    xpath3.CompileOptions{Namespaces: xpath3.Namespaces{"p": "urn:price"}})
if err != nil { /* static error, e.g. XPST0003 */ }

result, err := expr.Evaluate(ctx, doc.Root(), xpath3.EvalOptions{})
// result is a Sequence of items: *Node, Atomic, *Map, *Array or *Function
```

A compiled expression never changes and can be evaluated from any number of goroutines. Functions of the caller
go into `CompileOptions.Functions`, and the state of one evaluation into `EvalOptions.State`. More examples
(also a host function and a shared `Budget`): `xpath3/example_test.go`.

## Status

All planned stages are done (2027-01-01, v0.4.0):

| Part | State |
|---|---|
| Data model, atomic types, casts | done |
| Parser of the whole XPath 3.1 grammar | done |
| Paths, sequences, comparisons, `for`/`let`/`some`/`every`/`if`, types, maps, arrays, functions as values | done |
| String, numeric, boolean, sequence, node, context, higher-order, `map:`, `array:` and `math:` functions | done |
| Dates, times, durations and their arithmetic; `format-number`, `format-integer`, `format-date`, `format-dateTime`, `format-time` (English and Polish), `parse-ietf-date` | done |
| Regular expressions (`matches`, `replace`, `tokenize`, `analyze-string`) on goregexgo, with back-references; the work of matching counts against the limit of steps | done (the default engine since v0.2.0, docs/adr/0010); Go's `regexp` under the build tag `stdregexp` |
| JSON (`parse-json`, `json-doc`, `json-to-xml`, `xml-to-json`), `unparsed-text`, `parse-xml`, `normalize-unicode`, `collation-key` | done |
| `fn:serialize` | done: the methods `xml`, `xhtml`, `html`, `text`, `json` and `adaptive` |
| XPath 2.0 mode, the subset for type alternatives, element as the root of a tree, typed nodes given by the caller | done; tried with the XML Schema 1.1 validator of goxsdgo (docs/adr/0007) |
| Comparison with other libraries, benchmarks, measured limits | done |
| Fuzzing campaign | done: 24 core hours per fuzzer on the code of the release, no failure |
| Functions of the caller, sequence types, a shared budget of limits, maps and functions from Go (for XSLT 3.0) | done (docs/adr/0013) |
| The static context of XSLT 3.0: its functions in `fn`, parentless nodes, the default collation, the base URI apart from the document URI, `Budget.Charge` | done (docs/adr/0014); unparsed entities from `Parse` wait for goxmlgo |
| A limit on the links of chains in one expression, so a long flat chain of operators cannot overflow the stack | done (docs/adr/0015) |
| Release | v0.4.0, 2027-01-01 |

What the package does **not** do:

- no schema awareness of its own: the package reads no schema and validates nothing. A node is untyped unless
  the caller gives it a type, an expression can name only built-in types, and there is no `schema-element()`;
- no static typing feature;
- dates have microsecond precision and years from −250 000 to 250 000; the formatting functions know the
  calendars `AD` and `ISO` and have no timezone database, so `$place` is ignored;
- built with the tag `stdregexp`, regular expressions run on Go's `regexp`: no back-references (`(a)\1` is an
  error), in multi-line mode `^` and `$` also match after a newline that ends the string, and finding all matches
  can take time quadratic in the length of the string, which no limit stops (docs/adr/0010);
- `fn:parse-xml` never reads an external entity (a document that refers to one is an error), and text resources
  come only from the function the caller gives in `EvalOptions.Text`: the package opens no file and no
  connection;
- no Unicode Collation Algorithm: a UCA collation falls back to codepoint order (or to a case-insensitive
  comparison for the strengths `primary` and `secondary`), unless the collation says `fallback=no`;
- case mapping uses the simple mappings of Go's `unicode` package, plus `ß` → `SS`;
- sequences are not lazy: `1 to 100000000` is refused by the sequence limit instead of being streamed;
- it is an interpreter that walks a tree, with only four simple shortcuts (`//` as a descendant step, `[last()]`,
  constant expressions folded at compile time, comparisons without a sequence; docs/adr/0012): there is no
  general optimizer, every evaluation allocates (about 250 ns and 11 allocations for `@a lt @b`), and
  `distinct-values` is about 25% slower than in the fastest library measured;
- the default limits bound the time of an evaluation (about 1.5 s at worst on the reference machine) but not
  its memory: a sequence of a million numbers takes about 0.3 GB. For expressions from an untrusted source,
  lower `MaxSteps`, `MaxSequence` and `MaxStringLength` and set `MaxMemory`, for example to 1,000,000 steps,
  10,000 items, 1 MiB and 64 MiB (docs/adr/0008, docs/adr/0011). `MaxMemory` limits an estimate that adds up
  every value created, so an expression that copies a large map many times reaches it early;
- in the XPath 2.0 mode a few results follow XPath 3.1 where the two differ in detail (docs/adr/0007 has the
  list).

Fuzzing (2027-01-01): the four fuzzers of `xpath3`, 24 core hours each (96 in all) on the library code of
v0.4.0 (`c5e586c`), on linux/arm64, 9.5 billion executions, no failure; the runs took 9 h 36 min of wall clock.
The variant on Go's `regexp` differs only in `regex_re2.go`, whose code has not changed since v0.2.0, when that
variant had 24 core hours for `FuzzCompile` and `FuzzEvaluate` on linux/amd64. The fuzzers of `internal/xnorm` and
`internal/xregex` test code unchanged since v0.1.0, whose campaigns (24 core hours each on linux/arm64 and on
darwin/arm64) still apply. Details:
[docs/test-log.md](docs/test-log.md).

## The test corpus

The [QT3 test suite](https://github.com/w3c/qt3tests) of the W3C, pinned at commit `201a6e4` (2026-05-14). The
suite is not in the repository; `testdata/qt3/manifest.tsv` lists its 1412 files with checksums:

```
go -C tools/qt3fetch run . fetch -root ../../testdata/qt3
go -C tools/qt3run run . -root ../../testdata/qt3 -known ../../testdata/qt3/known.tsv -check
```

Result of 2026-12-17: of the 21 708 test cases that apply to XPath 3.1 without schemas, **21 662 pass (99.79%)**
and 46 fail; 10 113 are skipped (XQuery only, or a feature out of scope). Every failing case is in
`testdata/qt3/known.tsv` with a reason, and `-check` fails when a case changes sides, in either direction. With
the build tag `stdregexp` 21 636 pass (Go's `regexp` has no back-references). In the XPath 2.0 mode (`-xpath20`)
15 187 of the 15 198 cases for XPath 2.0 pass. The causes of every failure, by group: [docs/conformance.md](docs/conformance.md).

The comparison at the top uses a part of the same suite, chosen and checked as docs/methodology.md describes;
that is why its number for goxpath3go differs from this one.

## How the comparison was measured

With `tools/compare`, on public input only: the QT3 test suite at a pinned commit for agreement, a generated
document for speed, a small program for size. The candidates are the libraries for Go that evaluate XPath 2.0
or later; their versions are pinned in `tools/compare/go.mod`, and they are run through their public API as
black boxes.

```
go -C tools/qt3fetch run . fetch -root ../../testdata/qt3
go -C tools/compare run . -root ../../testdata/qt3 -out ../../docs/results -runs 20 all
```

The method, the settings of every candidate, what counts as a failure and the known sources of noise are in
[docs/methodology.md](docs/methodology.md); the raw results are `docs/results/compare-*.tsv`.

## Documentation

- docs/conformance.md: results on the W3C test suite and the cause of every failure
- docs/methodology.md: how the comparison is measured
- docs/errors.md: error codes
- docs/roadmap.md: stages and the state of each
- docs/adr/: decisions; 0001 scope and acceptance criteria, 0002 API and limits, 0007 XPath 2.0 and typed nodes
  for XML Schema 1.1, 0008 limits, 0009 the version of Unicode, 0011 the memory limit,
  0012 shortcuts in evaluation, 0013 functions of the caller, values from Go and a shared budget
- docs/provenance.md: sources the code is written from, and implementations that were not read
- docs/test-log.md: test, fuzzing and measurement runs
- docs/CHANGELOG.md
- requirements/: requirements and their tests

## License

Apache License 2.0; see LICENSE and NOTICE. The QT3 test suite belongs to the W3C and is distributed under its
own licences; it is downloaded, not included.
