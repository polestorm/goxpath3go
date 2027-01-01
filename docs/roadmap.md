# Plan — goxpath3go

State 2026-12-14: stages 1–4 done (ADR 0002–0005 accepted). QT3: 21 636 test cases
pass, 72 do not (list with causes: `testdata/qt3/known.tsv`), 10 113 skipped as out of scope
(`docs/results/qt3-run-2026-12-14-stage4-html.tsv`). Scope and readiness criteria of v0.1.0: ADR 0001.

| Stage | Scope | State |
|---|---|---|
| 0 | **Skeleton**: ADR 0001, `docs/provenance.md`, `requirements/`, `LICENSE`, `NOTICE`, `go.mod`, CI; `tools/qt3fetch` with a manifest and counting of test cases | done 2026-12-14 (ADR 0001 accepted); `git init` 2026-12-14 |
| 1 | **Model, types, parser, evaluation**: XDM tree (`Parse`, `Builder`, `FromTree`); atomic types with casting, including `xs:decimal` and `xs:integer` of arbitrary precision; lexer and parser of the whole XPath 3.1 grammar (also inline functions, maps and arrays, which evaluation reports as unsupported until stage 4); evaluation of paths, sequences, comparisons, `for`/`let`/`some`/`every`/`if`, `instance of`/`cast`/`castable`/`treat`; string, numeric, boolean, sequence, node and context functions; limits and error codes; ADR 0002 (API and limits); `tools/qt3run` with `known.tsv` and `-check`; fuzzers of the parser, of evaluation and of model building | **done 2026-12-14**, together with the part of stage 4 that came along: evaluation of inline functions, partial application, `!`, `=>`, `?`, the `map:*`, `array:*`, higher-order and `math:*` functions |
| 2 | **Dates and formatting**: dates, times, durations, timezones and their arithmetic; `format-integer`, `format-number`, `format-date`/`format-dateTime`/`format-time` (`en`, `pl`) | **done 2026-12-14** (ADR 0003 accepted), together with `parse-ietf-date` and decimal formats in `CompileOptions` |
| 3 | **Regular expressions**: `matches`, `replace`, `tokenize`, `analyze-string` | **done 2026-12-14** on Go's `regexp` behind the layer `internal/xregex` (ADR 0004 accepted), without back-references; our own `goregexgo` and `gounicodego`, developed alongside and selected at compile time (`docs/adr/open-questions.md` item 13), not started yet |
| 4 | **JSON, serialization and the rest of the functions** (maps, arrays and higher-order functions done in stage 1): `normalize-unicode`, `collation-key`, `parse-xml`, `parse-xml-fragment`, `unparsed-text*` through the caller; `parse-json`, `json-doc`, `json-to-xml`, `xml-to-json`; `fn:serialize` (`xml`, `json`, `adaptive`); a `parse-json` fuzzer | **done 2026-12-14** (ADR 0005 accepted): JSON, text resources through `EvalOptions.Text`, `parse-xml` without external entities, our own Unicode normalization (`internal/xnorm`), `serialize` with the methods `xml`, `text`, `json`, `adaptive`; fuzzer `FuzzJSON`. Methods `html` and `xhtml` added 2026-12-14 (decision of the owner, `docs/adr/open-questions.md` item 14); external entities in `parse-xml` as an option: item 15 |
| 5 | **Comparison and release**: `tools/compare` (candidates in Go: `speedata/goxpath`, `knroy/go-xml`; Saxon HE with consent for Java), `docs/methodology.md`, raw results, README with the table; measurement of the limits (ADR); release fuzzing campaign through `fuzzboard submit`, `docs/test-log.md`; v0.1.0 with a signed tag | **done 2026-12-16**: comparison (repeated on `9533ff7`), measurement of the limits (ADR 0008), fuzzing campaigns on `4640663` (M5 Pro) and `1defa11` (pgx1) without errors, v0.1.0 with a signed tag |
| 6 | **XPath 2.0 for XSD 1.1, part 1** (ADR 0007): `CompileOptions.Language` (`XPath20`, the type alternative subset of XSD 1.1 §3.12.6), the list of F&O 2.0 functions, an element as the root of the tree, QT3 test cases only for `XP20` | **done 2026-12-15**: QT3 in the 2.0 mode 15 172 / 26 / 16 623 (`testdata/qt3/known-xpath20.tsv`) |
| 7 | **Typed nodes** (ADR 0007): type annotation and typed value from the caller, `$value`, atomization, `fn:data`, `fn:nilled`, tests `element(*, T)`; measurement of the cost of one evaluation; v0.2.0 | **code done 2026-12-15** (`SetElementType`, `SetAttributeType`, `NodeType`); what remains is measuring the cost of an evaluation on a typed tree and agreeing the API with the goxsdgo session |
| 8 | **v0.2.0**: goregexgo as the default engine (ADR 0010), `EvalOptions.EmptyDefaultCollection` for XSD 1.1 (API-011, request of goxsdgo); goregexgo v0.3.0 with linear `FindAll`, regression test `a.*b\|a`, fuzzing campaign of both variants, repeated comparison (size and time after the engine change), release | **done 2026-12-18**: engine change, option and goregexgo v0.3.0 (`8c275d5`); fuzzing campaigns without errors (pgx1 and P16, `docs/test-log.md`), comparison on `8c275d5`, v0.2.0 with a signed tag |
| 9 | **After v0.2.0** (review of 2026-12-16, ordered by usefulness and effort): `MaxMemory` (memory limit, `open-questions.md` item 17); faster `//name` steps (today about 10 times slower than knroy/go-xml) and constant folding; further languages in `format-date` and `format-integer`, when needed; `gounicodego` with UCA and full case mapping (a separate project, ADR 0009) | **in progress 2026-12-18**: `MaxMemory` done (ADR 0011, not released); faster `//` done (XP-014: `E//T[P]` without a positional predicate is one step of the `descendant` axis; `//name` 1.81 ms → 0.15 ms); 2026-12-20 the `[last()]` shortcut (XP-015) and constant folding (XP-016, ADR 0012); 2026-12-27 `xs:decimal` on int64 without `math/big` (2.37 ms → 1.41 ms in the comparison) and comparisons without a result sequence (XP-017; `|` 1.72 ms → 0.71 ms); what remains of the stage is languages in `format-date`/`format-integer` and `gounicodego`, when needed |
| 10 | **Together with goxslt3go**: functions of the caller, the sequence type as a value, a shared evaluation budget, maps and functions from Go (ADR 0013, request of goxslt3go of 2026-12-27); the XPath 1.0 compatibility mode, `fn:transform` as a hook for the caller | ADR 0013 accepted and done 2026-12-29 (XP-018 to XP-021), released in v0.3.0 2026-12-30 together with stage 9; XPath 1.0 mode and `fn:transform` after goxslt3go |
| 11 | **After the first W3C XSLT run of goxslt3go** (2026-12-30): six conformance fixes (`272487d`); XSLT functions in `fn`, parentless nodes and empty text nodes, the default collation, unparsed entities, the base URI apart from the document URI, `Budget.Charge` and limits of one evaluation inside a budget (ADR 0014); release v0.4.0 | **done, released in v0.4.0 2027-01-01**: fixes in `272487d`; ADR 0014 accepted and done (XP-022 to XP-027), except unparsed entities from `Parse` and white space in DTD element content, which wait for goxmlgo; the limit on chains (ADR 0015, SAFE-014) added 2026-12-31 after a report of goxslt3go |

Out of scope (review of 2026-12-16): external entities in `parse-xml` (only on an explicit need, XXE risk),
lazy sequences, the schema-aware feature, `fn:load-xquery-module`, the static typing feature.

The order is a dependency except for stage 3: stages 2 and 4 can be done before it. Every stage ends with a
`qt3run -check` run on its test groups with an entry in `docs/test-log.md`.

## Measure of conformance

The QT3 suite (`w3c/qt3tests` at commit `201a6e4`), counted 2026-12-14 by `tools/qt3fetch count`
(`docs/results/qt3-count-2026-12-14.tsv`): 31 821 test cases, of which 22 493 concern XPath 3.1, and 22 084 of those
do not require features out of scope. Distribution by directories of the suite (test cases without out-of-scope features):

| Directory | Test cases | Stage |
|---|---|---|
| `prod` (language constructs) | 7 056 | 1 and 4 |
| `fn` (functions) | 9 633 | 1–4 by function group |
| `op` (operators) | 3 568 | 1 and 2 |
| `app` (applications) | 964 | to be checked how many are written in XPath |
| `map`, `array` | 219, 183 | 4 |
| `misc`, `math`, `xs` | 172, 149, 140 | 1–4 |

The numbers come from the metadata, not from a run; `tools/qt3run` will make them real (ADR 0001 item 8).

## State after stage 1 (2026-12-14)

`tools/qt3run` on the whole suite (`go -C tools/qt3run run . -root ../../testdata/qt3 -known
../../testdata/qt3/known.tsv -check`), result per test set in `docs/results/qt3-run-2026-12-14.tsv`:

| Directory | Pass | Fail | Skipped |
|---|---|---|---|
| `prod` | 5 081 | 1 911 | 5 215 |
| `fn` | 5 397 | 3 776 | 1 962 |
| `op` | 2 018 | 1 527 | 821 |
| `app` | 273 | 137 | 1 747 |
| `map`, `array` | 208, 171 | 9, 8 | 3, 30 |
| `misc`, `math`, `xs` | 162, 149, 130 | 10, 0, 7 | 699, 0, 27 |
| `ser` | 0 | 0 | 343 |
| **total** | **13 589** | **7 385** | **10 847** |

Causes of the 7 385 failures according to `known.tsv`: 3 433 are dates and durations (stage 2), 3 799 are missing
functions (regular expressions 1 420, `format-*` 363, date and timezone functions, JSON, `serialize`, `normalize-unicode`,
`unparsed-text`: stages 2–4), 7 are the sequence length limit, 146 are a wrong result. Of these 146, as many as 141 are
`function-lookup` tests for functions that do not exist yet; the remaining 5 are our own gaps: UCA collation (3 test cases
of `compare`), full case mapping (`upper-case` for a ligature) and one `idiv` test case whose assertion
requires `fn:matches`.

Skipped: 9 328 test cases are not for XPath 3.1 (XQuery), the rest require features out of scope or an environment
that the runner does not assemble yet (number format 583, text resources 146, schema 142, collections 101).

## State after stage 2 (2026-12-14)

The same command, working tree after commit `76897d4`, result per test set in
`docs/results/qt3-run-2026-12-14-stage2.tsv`:

| Directory | Pass | Fail | Skipped |
|---|---|---|---|
| `prod` | 6 942 | 50 | 5 215 |
| `fn` | 7 272 | 1 938 | 1 925 |
| `op` | 3 540 | 5 | 821 |
| `app` | 852 | 106 | 1 199 |
| `map`, `array` | 217, 173 | 0, 6 | 3, 30 |
| `misc`, `math`, `xs` | 165, 149, 137 | 7, 0, 0 | 699, 0, 27 |
| `ser` | 0 | 0 | 343 |
| **total** | **19 447** | **2 112** | **10 262** |

Causes of the 2 112 failures according to `known.tsv`: 2 020 are missing functions (regular expressions 1 456: `tokenize` 767,
`matches` 524, `replace` 130, `analyze-string` 35; JSON 282; `serialize` 91; `unparsed-text*` 81;
`normalize-unicode` 46; `parse-xml*` 45; `collation-key` 18; `transform` 1), 7 are limits, 85 are a wrong result. Of these
85: 55 are `function-lookup` tests for functions that do not exist yet, 24 are UCA collation (3 in `fn/compare`, 21
examples of the recommendation in `app/fo-spec-examples`, which the runner runs since stage 2), 4 are deliberate date differences
(ADR 0003), 1 is full case mapping and 1 is the `idiv` test case whose assertion requires `fn:matches`.

Skipped went down by 585: the runner now assembles environments with a decimal format and runs the
`format-integer` test cases for numbering sequences that the package supports.

## State after stage 3 (2026-12-14)

The same command, working tree after commit `1c86f63`, result per test set in
`docs/results/qt3-run-2026-12-14-stage3.tsv`:

| Directory | Pass | Fail | Skipped |
|---|---|---|---|
| `prod` | 6 970 | 22 | 5 215 |
| `fn` | 8 609 | 601 | 1 925 |
| `op` | 3 541 | 4 | 821 |
| `app` | 923 | 35 | 1 199 |
| `map`, `array` | 217, 177 | 0, 2 | 3, 30 |
| `misc`, `math`, `xs` | 171, 149, 137 | 1, 0, 0 | 699, 0, 27 |
| `ser` | 0 | 0 | 343 |
| **total** | **20 894** | **665** | **10 262** |

Causes of the 665 failures according to `known.tsv`: 564 are missing stage 4 functions (JSON 282, `serialize` 91,
`unparsed-text*` 81, `normalize-unicode` 46, `parse-xml*` 45, `collation-key` 18, `transform` 1), 9 are limits
(including 2 very large regular expression quantifiers), 92 are a wrong result: 39 `function-lookup` tests for functions
that do not exist yet, 24 UCA collation, 23 back-references in regular expressions and 1 multi-line mode
(ADR 0004), 4 date differences (ADR 0003), 1 full case mapping.

## State after stage 4 (2026-12-14)

The same command, working tree after commit `c325490`, result per test set in
`docs/results/qt3-run-2026-12-14-stage4.tsv`:

| Directory | Pass | Fail | Skipped |
|---|---|---|---|
| `prod` | 6 992 | 0 | 5 215 |
| `fn` | 9 304 | 49 | 1 782 |
| `op` | 3 541 | 4 | 821 |
| `app` | 941 | 21 | 1 195 |
| `map`, `array` | 219, 179 | 0, 0 | 1, 30 |
| `misc`, `math`, `xs` | 172, 149, 137 | 0, 0, 0 | 699, 0, 27 |
| `ser` | 0 | 0 | 343 |
| **total** | **21 634** | **74** | **10 113** |

Causes of the 74 failures according to `known.tsv`: 26 are regular expressions (23 back-references, 2 very large
quantifiers, 1 multi-line mode; ADR 0004), 25 are UCA collation (21 examples from the recommendation in `app`, 3 `compare`,
1 `collation-key`), 8 are functions out of scope (`transform`, `load-xquery-module`: 6 in `function-lookup`,
2 in `transform`), 7 are sequence limits, 4 are date differences (ADR 0003), 2 are the `html` serialization method, 1 is an
external entity in `parse-xml` (ADR 0005), 1 is full case mapping. The `ser` directory holds serialization tests
written in XQuery, hence skipped.

After adding the methods `html` and `xhtml` (2026-12-14, working tree after commit `e4b82ed`,
`docs/results/qt3-run-2026-12-14-stage4-html.tsv`): 21 636 pass, 72 do not, 10 113 skipped; the 2 test cases
of the `html` method disappear from the list of causes.
