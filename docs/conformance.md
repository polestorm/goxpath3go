# Conformance

How goxpath3go does on the [QT3 test suite](https://github.com/w3c/qt3tests) of the W3C. The suite is pinned at
commit `201a6e4` (2026-05-14) and is downloaded, not included: `testdata/qt3/manifest.tsv` lists its files with
checksums.

```
go -C tools/qt3fetch run . fetch -root ../../testdata/qt3
go -C tools/qt3run run . -root ../../testdata/qt3 -known ../../testdata/qt3/known.tsv -check
```

`-check` fails when any test case changes sides, in either direction: a case that passes must not be in
`testdata/qt3/known.tsv`, and a case that fails must be there with a reason. The list is written only by the
tool (`-update`).

## Result

Run of 2026-12-17, working tree after commit `3114505`, default build (regular expressions on
[goregexgo](https://github.com/polestorm/goregexgo) v0.2.0, the default engine since docs/adr/0010), by test set
in [results/qt3-run-2026-12-17.tsv](results/qt3-run-2026-12-17.tsv):

| Directory of the suite | Pass | Fail | Skipped |
|---|---:|---:|---:|
| `prod` (language constructs) | 6 992 | 0 | 5 215 |
| `fn` (functions) | 9 332 | 21 | 1 782 |
| `op` (operators) | 3 541 | 4 | 821 |
| `app` (applications) | 941 | 21 | 1 195 |
| `map` | 219 | 0 | 1 |
| `array` | 179 | 0 | 30 |
| `misc` | 172 | 0 | 699 |
| `math` | 149 | 0 | 0 |
| `xs` | 137 | 0 | 27 |
| `ser` (serialization, written in XQuery) | 0 | 0 | 343 |
| **total** | **21 662** | **46** | **10 113** |

Of the 21 708 test cases that apply, 99.79% pass. In the XPath 2.0 mode (`-xpath20`, known failures in
`testdata/qt3/known-xpath20.tsv`) 15 187 of the 15 198 cases for XPath 2.0 pass
([results/qt3-run-2026-12-17-xpath20.tsv](results/qt3-run-2026-12-17-xpath20.tsv)).

## What is skipped

A test case is skipped when its metadata say that it is not for XPath 3.1 (9 328 cases are for XQuery only,
others only for XPath 2.0 or 3.0 where the result differs), or that it needs a feature this package does not
have: schema import and validation, static typing, the XQuery or XSLT host language, XML 1.1 documents, a
collation or resource that the runner does not provide. The rule is the function `applies` of
`tools/qt3run/main.go`; the runner prints the reason of every skipped case with `-v`.

## What fails

All 46 cases, by cause (`testdata/qt3/known.tsv` has the list):

| Cause | Cases | Where |
|---|---:|---|
| No Unicode Collation Algorithm: a UCA collation falls back to codepoint order | 25 | `app/fo-spec-examples.xml` (21), `fn/compare.xml` (3), `fn/collation-key.xml` (1) |
| Functions that are out of scope: `fn:transform`, `fn:load-xquery-module` | 8 | `fn/function-lookup.xml` (6), `fn/transform.xml` (2) |
| The sequence limit: the test builds a sequence longer than 1 000 000 items, and sequences are not lazy | 7 | `op/to.xml` (4), `fn/count.xml`, `fn/codepoints-to-string.xml`, `fn/environment-variable.xml` |
| Dates: differences recorded in ADR 0003 | 4 | `fn/format-date.xml` |
| External entity in `fn:parse-xml` (never read, ADR 0005) | 1 | `fn/parse-xml.xml` |
| Full case mapping (only `ß` → `SS` is there) | 1 | `fn/upper-case.xml` |

## The variant on Go's `regexp`

Built with `-tags stdregexp`, the regular expressions run on Go's `regexp` (the default engine up to v0.1.0). It
has no back-references, and its work is not limited: `FindAll` can take time quadratic in the length of the string
(docs/adr/0010). Run of 2026-12-17
([results/qt3-run-2026-12-17-stdregexp.tsv](results/qt3-run-2026-12-17-stdregexp.tsv)): 21 636 pass, 72 fail,
10 113 skipped; in the XPath 2.0 mode 15 172 pass and 26 fail
([results/qt3-run-2026-12-17-stdregexp-xpath20.tsv](results/qt3-run-2026-12-17-stdregexp-xpath20.tsv)). The 26
extra failures are regular expressions in `fn/matches.xml` and `fn/matches.re.xml`: back-references (23), very
large counted repetitions (2), multi-line mode at the end of the string (1). No case passes only in this variant.

## History

Every run is in [test-log.md](test-log.md).
