# goxpath3go

XPath 3.1 in pure Go: the data model (XDM 3.1), a parser of the whole XPath 3.1 grammar, an interpreter and the
function library (Functions and Operators 3.1), written from the W3C recommendations on top of the XML reader of
[goxmlgo](https://github.com/polestorm/goxmlgo). No cgo; the only dependency is goxmlgo.

**Not released yet.** The package is being built in stages (docs/roadmap.md); stage 1 of 5 is done. There is no
comparison with other libraries yet: it will be measured and published before the first release (see "How the
comparison was measured").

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

## Contents

- `xpath3/`: the package.
- `tools/qt3fetch/`: downloads the QT3 test suite at a pinned commit and verifies it against the manifest.
- `tools/qt3run/`: runs the suite and compares the outcome with the list of known failures.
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

A compiled expression never changes and can be evaluated from any number of goroutines. More examples:
`xpath3/example_test.go`.

## Status

Stage 4 of 5 (2026-12-14, not released, no tagged version):

| Part | State |
|---|---|
| Data model, atomic types, casts | done |
| Parser of the whole XPath 3.1 grammar | done |
| Paths, sequences, comparisons, `for`/`let`/`some`/`every`/`if`, types, maps, arrays, functions as values | done |
| String, numeric, boolean, sequence, node, context, higher-order, `map:`, `array:` and `math:` functions | done |
| Dates, times, durations and their arithmetic; `format-number`, `format-integer`, `format-date`, `format-dateTime`, `format-time` (English and Polish), `parse-ietf-date` | done |
| Regular expressions (`matches`, `replace`, `tokenize`, `analyze-string`), matched in linear time | done, without back-references |
| JSON (`parse-json`, `json-doc`, `json-to-xml`, `xml-to-json`), `unparsed-text`, `parse-xml`, `normalize-unicode`, `collation-key` | done |
| `fn:serialize` | done for the methods `xml`, `text`, `json` and `adaptive`; not yet `html` and `xhtml` |
| Comparison with other libraries, release | stage 5 |

What the package does **not** do, and will not in the first release:

- no schema awareness: nodes are untyped, there are no user-defined types, no `schema-element()`;
- no static typing feature;
- dates have microsecond precision and years from −250 000 to 250 000; the formatting functions know the
  calendars `AD` and `ISO` and have no timezone database, so `$place` is ignored;
- no back-references in regular expressions (`(a)\1` is an error): the expressions run on Go's `regexp`, which
  matches in linear time and has none; in multi-line mode `^` and `$` also match after a newline that ends the
  string;
- `fn:serialize` has no `html` and `xhtml` output methods yet;
- `fn:parse-xml` never reads an external entity (a document that refers to one is an error), and text resources
  come only from the function the caller gives in `EvalOptions.Text`: the package opens no file and no
  connection;
- no Unicode Collation Algorithm: a UCA collation falls back to codepoint order (or to a case-insensitive
  comparison for the strengths `primary` and `secondary`), unless the collation says `fallback=no`;
- case mapping uses the simple mappings of Go's `unicode` package, plus `ß` → `SS`;
- sequences are not lazy: `1 to 100000000` is refused by the sequence limit instead of being streamed;
- it is an interpreter that walks a tree; nobody has measured its speed yet.

Fuzzing so far: three fuzzers, short local runs only (1.5 minutes in total, no failures); the campaign on the
fuzzing stations comes before the release. Details: docs/test-log.md.

## The test corpus

The [QT3 test suite](https://github.com/w3c/qt3tests) of the W3C, pinned at commit `201a6e4` (2026-05-14). The
suite is not in the repository; `testdata/qt3/manifest.tsv` lists its 1412 files with checksums:

```
go -C tools/qt3fetch run . fetch -root ../../testdata/qt3
go -C tools/qt3run run . -root ../../testdata/qt3 -known ../../testdata/qt3/known.tsv -check
```

Result of 2026-12-14 (docs/results/qt3-run-2026-12-14.tsv, by test set): of 31 821 test cases, **13 589 pass**,
7 385 fail and 10 847 are skipped (9 328 are for XQuery only, the rest need a feature that is out of scope or
an environment the runner does not build yet). Every failing case is in `testdata/qt3/known.tsv` with a reason:
3 433 need dates and durations, 3 799 call a function that is not there yet, 7 hit the sequence limit and 146
give a wrong result (141 of them look up a function that is not there yet). `-check` fails when a case changes
sides, in either direction.

## How the comparison was measured

It was not: there is no comparison yet. Before the first release the package will be compared with the XPath
libraries for Go on public input, with the tool, the method and the raw results in this repository
(docs/roadmap.md, stage 5).

## Documentation

- docs/roadmap.md: stages and the state of each
- docs/adr/: decisions; 0001 scope and acceptance criteria, 0002 API and limits
- docs/errors.md: error codes
- docs/provenance.md: sources the code is written from, and implementations that were not read
- docs/test-log.md: test and fuzzing runs
- docs/CHANGELOG.md
- requirements/: requirements and their tests

## License

Apache License 2.0; see LICENSE and NOTICE. The QT3 test suite belongs to the W3C and is distributed under its
own licences; it is downloaded, not included.
