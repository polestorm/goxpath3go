# 0001 Scope, data model and readiness criteria

Status: **accepted** · 2026-12-14 (decision of the owner of 2026-12-14: "przyjmuję ADR 0001, możesz zacząć etap 1"
("I accept ADR 0001, you can start stage 1"); earlier that day, points 1–5: "Ad.1. Zgoda, Ad.2. Zgoda (xpath3),
Ad.3. Zgoda, Ad.4. Zgoda, Ad.5. Zgoda" ("Re 1. Agreed, Re 2. Agreed (xpath3), Re 3. Agreed, Re 4. Agreed, Re 5.
Agreed")).

## Context

Decision of the owner of 2026-12-14 (goxsltgo session): XSLT 2.0/3.0 does not extend goxsltgo; the order is goxpath3go
(XPath 3.1), then goxslt3go (XSLT 3.0). Starting plan: `docs/brief.md`. The owner's priorities for the XML stack:
security, speed, independence (own code), verifiability; size last.

XPath 3.1 is not an extension of XPath 1.0: a value is a sequence of typed items, and comparisons and conversions
follow different rules. That is why goxpath3go does not import goxpathgo and does not share a data model with it
(goxpathgo remains the XPath 1.0 library for goxsltgo and goxadesgo).

## Decision

1. **First consumer: goxslt3go.** v0.1.0 is full XPath 3.1 in the scope of point 5. XSD 1.1 assertions in goxsdgo are
   a possible second consumer: they need nodes with types from a schema, which there is none of at the start. The
   node model keeps room for a type annotation and a typed value supplied by the caller, so that goxsdgo can provide
   them later without an API change.
2. **Module `github.com/polestorm/goxpath3go`, package `xpath3`** (`github.com/polestorm/goxpath3go/xpath3`), pure
   Go, no cgo. The only dependency: `goxmlgo` (the `xmlreader` reader, the `xmltree` tree only in `FromTree`, the
   `xmlchars` tables).
3. **Own XDM tree, read-only.** The `goxmlgo/xmltree` tree is for lossless editing and writing (separate pieces of
   text and CDATA, attributes without a node and a parent, no document order numbering), so it is a different
   model from XDM. Three ways to build, as in goxpathgo (ADR 0001 and 0002 there):
   - `Parse` directly from `xmlreader` tokens, without an intermediate tree;
   - `Builder` node by node (temporary and result trees of goxslt3go);
   - `FromTree(*xmltree.Document)` with a reference to the source node.

   Once built, a document does not change and can be read from many goroutines. A node has the XDM 3.1 properties:
   kind, name, string value, typed value (`xs:untypedAtomic` for nodes without a type), type annotation
   (`xs:untyped`, `xs:untypedAtomic`), `base-uri`, `document-uri`, in-scope namespaces, `is-id`,
   `is-idrefs`. We read code from goxpathgo and carry it over deliberately (entry in `docs/provenance.md`); we do not
   import it.
4. **Optional features and implementation-dependent parts:**

   | Feature | At the start | Notes |
   |---|---|---|
   | higher-order functions (inline functions, partial application, `fn:for-each`, `fn:filter`, `fn:fold-left`, `fn:sort`…) | **yes** | goxslt3go needs them; 1947 QT3 test cases |
   | maps and arrays | **yes** | part of the 3.1 language, not an optional feature |
   | static typing | no | the only optional feature listed in the XPath 3.1 conformance chapter |
   | schema support (`schemaImport`, `schemaValidation`) | no | a processor without schemas; room for types from the caller (point 1) |
   | UCA collation | no | URIs of the `http://www.w3.org/2013/collation/UCA` family must be recognized (F&O 5.3.3); with `fallback=yes` another collation may be used, with `fallback=no` we raise an error. The substitute to be decided in stage 1 |
   | codepoint collation and `html-ascii-case-insensitive` | **yes** | both mandatory (F&O 5.3.2 and 5.3.4) |
   | `fn:transform`, `fn:load-xquery-module` | no | the first may come from goxslt3go through a function of the caller |
   | `namespace` axis | to be decided in stage 1 | deprecated since XPath 2.0, "need not be supported by a host language"; 36 QT3 test cases; XSLT 3.0 requires it (to be checked) |
   | XPath 1.0 compatibility mode | to be decided together with goxslt3go | 5 QT3 test cases |
   | network and file access | no | `fn:doc`, `fn:collection`, `fn:unparsed-text`, `fn:json-doc` only through a resolver of the caller |

5. **Scope**: XPath 3.1 (W3C Recommendation 2017-03-21), XDM 3.1, F&O 3.1, Serialization 3.1 to the extent of
   `fn:serialize`; XPath 2.0 and 3.0 as subsets. Built-in atomic types (XML Schema 1.1 part 2), `xs:decimal`
   with arbitrary precision (the specification requires at least 18 digits for `xs:integer` and `xs:decimal`), dates,
   times and durations with timezones, formatting (`format-integer`, `format-number`, `format-date`, `format-dateTime`,
   `format-time`; languages `en` and `pl`), JSON (`parse-json`, `json-to-xml`, `xml-to-json`, `json-doc`), regular
   expressions (point 6). Out of scope: XQuery, types from a schema, static typing.
6. **Regular expressions: decision postponed** (the owner, 2026-12-14: "do tego jeszcze wrócimy" ("we will come back
   to this")): first check whether the family already has its own engine, and consider a separate library independent
   of XPath (`goregexgo`). State of the survey and the options: `open-questions.md`, point 8. Whatever the option, a
   security requirement applies: bounded matching time (an algorithm without exponential backtracking, or a step
   limit).
7. **Oracle: QT3 expected results.** The W3C `w3c/qt3tests` suite carries assertions (`assert-eq`, `assert-deep-eq`,
   `error`…), so conformance does not need someone else's implementation. Saxon HE as a black box only in stage 5
   (speed comparison, disputed test cases); it needs separate consent to install Java (the owner's Mac does not have
   it, checked 2026-12-14).
8. **The QT3 suite through a manifest.** `tools/qt3fetch` downloads the suite from a pinned commit
   (`201a6e466940cdfc727f4babfedcde5332b9f578`, 2026-05-14) into `testdata/qt3/suite/` (outside git); the repository
   holds only `testdata/qt3/manifest.tsv` (1412 files, 34 682 785 bytes, SHA-256 of each). We skip `drivers/`
   and `tools/` (code of other implementations and for them, which we do not read), `viewer/`, `releases/`,
   `xqueryx.zip`. License: the suite's `guide/running.html` refers to the W3C license for test suites
   (http://www.w3.org/Consortium/Legal/2008/04-testsuite-copyright); recorded in `NOTICE`.

   **Measure** (`tools/qt3fetch count`, raw result `docs/results/qt3-count-2026-12-14.tsv`):

   | | Test cases |
   |---|---|
   | all in the suite (428 test sets) | 31 821 |
   | applying to XPath 3.1 according to the `spec` dependency | 22 493 |
   | of those, without features out of scope (point 4) | 22 084 |

   The number comes from the dependency metadata, not from a run. `tools/qt3run` (stage 1) may correct it: some
   test cases without a `spec` dependency may be written only in XQuery (to be checked, especially the 964 in `app/`),
   and the dependencies `language`, `calendar`, `unicode-version`, `xsd-version` and similar are settled per group of
   functions. Every test case that we do not pass or do not run goes into `testdata/qt3/known.tsv` with a reason;
   `qt3run -check` is a regression test.
9. **Standards over implementations.** When a QT3 expected result or Saxon departs from the recommendation, we follow
   the recommendation and record the difference in an ADR with a test.
10. **Errors.** Every error is an `*xpath3.Error` with a `Code` field. For errors defined by the W3C, the code is
    the local name in the `http://www.w3.org/2005/xqt-errors` namespace (`XPST0003`, `XPTY0004`, `FOAR0001`…),
    because that is exactly what the QT3 tests check and what `xsl:try`/`xsl:catch` in goxslt3go will need. Own
    `xpath3-*` codes only for limits, cancellation, the API and document building. Messages in English, outside the
    contract. Catalogue in `docs/errors.md`.
11. **Security, limits on by default**, each with a code `xpath3-limit-*`: expression nesting, evaluation steps,
    sequence length, string length, map and array size, function call depth (recursion through higher-order
    functions), regular expression work, number of digits of `xs:decimal` and `xs:integer`, document nodes and
    depth, the limits of the goxmlgo reader. A limit can be raised, it cannot be switched off. `context.Context`
    interrupts an evaluation. Values from the resource budget as in goxpathgo ADR 0004 (a separate ADR here after the
    first measurements). The module does not open files or the network.
12. **Stages**: `docs/roadmap.md`. Fuzzers are written together with the code they check; campaigns through
    `fuzzboard submit`.

## Readiness criteria for v0.1.0

| Criterion | ROADIE |
|-----------|--------|
| `qt3run -check` passes: every QT3 test case for XPath 3.1 in scope gives the expected result or has an entry in `known.tsv` with a reason; numbers in `docs/conformance.md` | R, D |
| suite downloaded by a tool from a manifest (pinned commit, SHA-256), license in `NOTICE` | R, O |
| limits from point 11 with tests of malicious expressions, patterns and documents | E |
| fuzzing of the parser, evaluation, regular expressions, `parse-json` and model building away from the owner's Mac, entry in `docs/test-log.md` | R |
| zero cgo, dependency only on goxmlgo, import test; no input and output beyond the resolver | I |
| the result does not depend on map order, time or system settings beyond the values given in the dynamic context (current date, timezone, language) | D |
| README with a comparison table against other XPath 2.0+/3.1 implementations, methodology and raw results | O |
| public API documentation in English, `Example` examples | O, A |
| compilation and evaluation benchmarks with dated results in `docs/testing.md` | E |

## What was checked and what was not

- Checked in this session (2026-12-14): the `goxmlgo/xmltree` API (`go doc`), the QT3 numbers (tool in the
  repository), the QT3 license (`guide/running.html` in the suite), no Java on the Mac.
- Read from the recommendation by a subagent (quotes, without reading the whole myself): the XPath 3.1 conformance
  chapter lists only static typing as optional; minimum 18 digits (XPath 3.1 §3.1.1); the obligation to recognize
  collation URIs from F&O 5.3.2–5.3.4. **To be confirmed by own reading when writing the stage 1 requirements.**
- Not checked: the requirements of XSLT 3.0 for the `namespace` axis; the minimum ranges of years and fractional
  seconds (F&O 9.1.1); the extent of serialization that `fn:serialize` needs.

## Consequences

- goxslt3go waits for v0.1.0 of this module.
- The data model is written for the fourth time in the family (goxmlgo, goxpathgo, the view in goxadesgo, here); that
  is the price of separating XPath 1.0 from 3.1.
- Stage 3 (regular expressions) will not start before the decision in point 6; stages 1, 2 and 4 do not depend on it.
