# goxpath3go — starting plan (historical)

> Historical document: the starting plan written before the project began. It is not updated; the current state
> is in `.claude/CLAUDE.md`, `docs/roadmap.md` and `docs/adr/`.

Written 2026-12-14 in the goxsltgo session, so that a separate session could plan and start the project without
repeating what had been agreed. Numbers and assessments without measurement are marked as estimates; what was not
checked in the specification is marked "to be checked".

## Why

1. **Foundation of goxslt3go** (`../goxslt3go`): XSLT 3.0 stands on XPath 3.x and XDM. Without this module there
   is no XSLT 2.0/3.0.
2. **XSD 1.1 validation** in `goxsdgo`: assertions (`xs:assert`) and type alternatives use XPath 2.0 (in practice
   a subset). A possible first consumer, before goxslt3go exists.
3. **Schematron**: rules with the XSLT 2.0/3.0 query binding (to be checked: the validation artefacts of EN 16931
   e-invoices and Peppol BIS); they require goxslt3go, but the expressions are XPath 2.0+.
4. In the family: queries on typed documents (dates, decimal numbers), regular expressions, JSON.

Competition in Go (to be confirmed in the comparison): `knroy/go-xml` (XSLT 2.0/3.0, so also XPath 2/3),
`speedata/goxpath` (XPath 2.0/3.1, according to its README), in other languages Saxon (Java/.NET/C/JS), BaseX,
eXist-db, `elementpath` (Python), `fontoxpath` (JavaScript).

## Scope (proposal for ADR 0001)

- **XPath 3.1** (W3C Recommendation of 2017-03-21) with the **XDM 3.1** model and the **F&O 3.1** functions;
  XPath 2.0 and 3.0 as subsets (2.0 expressions work in 3.1; the backward compatibility differences to be reviewed
  in the specification).
- Types: the built-in XML Schema types needed by XPath (`xs:string`, `xs:boolean`, `xs:decimal`, `xs:integer`
  and derived types, `xs:double`, `xs:float`, dates and times, durations, `xs:QName`, `xs:anyURI`, binary types,
  `xs:untypedAtomic`), without validation against a schema (a processor without schema support, *non-schema-aware*).
- Maps, arrays, higher-order functions (to be checked which of them are mandatory in XPath 3.1 and which belong to
  the optional features), `parse-json`, `json-to-xml`, `xml-to-json`.
- Regular expressions in the XSD flavour with the F&O extensions (flags, groups, backreferences in `fn:replace` and
  in the pattern): **an engine of our own**, because Go's `regexp` (RE2) has no backreferences and a different
  syntax of classes. It must have time guarantees (a step limit or an algorithm without exponential backtracking)
  — this is a security matter.
- Arbitrary-precision `xs:decimal` (the minimum according to the specification to be checked; goxsltgo has its own
  decimal arithmetic for `format-number` in `xslt/decimal.go` — may be read, it is our code).
- Collations: the mandatory Unicode codepoint collation; UCA (`http://www.w3.org/2013/collation/UCA`) optional,
  for later.
- Formatting: `format-integer`, `format-number`, `format-date`/`format-dateTime`/`format-time` (pictures,
  languages: at least `en`, in the family also `pl`).
- Serialization 3.1 for `fn:serialize` (methods `xml`, `json`, `adaptive` in a scope to be decided).
- **Out of scope at the start**: schema support (types from XSD), static typing (an optional feature), XQuery,
  `fn:transform` and `fn:load-xquery-module`, network and file access other than through a resolver given by the
  caller.

## Specifications (sources that may be read)

- XML Path Language (XPath) 3.1, W3C Recommendation 2017-03-21
- XQuery and XPath Data Model 3.1
- XPath and XQuery Functions and Operators 3.1 (F&O)
- XSLT and XQuery Serialization 3.1
- XML Schema 1.1 Part 2: Datatypes (atomic types, lexical forms, the regular expression flavour)
- for backward compatibility: XPath 2.0 (Second Edition) and 3.0, and their F&O
- errata of all of the above

## Tests and oracle

- **QT3 test suite** (`w3c/qt3tests` on GitHub): XPath 3.1 and XQuery 3.1 tests with dependency metadata (language
  version, optional features). We take the test cases that require neither XQuery nor features outside the scope.
  The same layout as `goxsltgo/tools/w3cfetch` and `w3crun`: a manifest with a pinned commit and SHA-256, a fetching
  tool, a file of known differences with the cause of each, `-check` as a regression test. **The licence of the W3C
  tests to be checked and recorded in NOTICE** (in goxsltgo: W3C test suite licenses).
- QT3 has expected results (assertions `assert-eq`, `assert-deep-eq`, `error` etc.), so an external oracle is
  less needed than in goxsltgo; for speed comparisons and disputed cases: **Saxon HE** as a black box
  (Java; installation to be checked, e.g. Homebrew `saxon`), possibly BaseX.
- Fuzzers from the first release (parser, evaluation, regular expressions, `parse-json`), campaigns through
  `fuzzboard submit`.
- Limits as in goxpathgo (ADR 0004 there: time and memory budget per evaluation), more important here, because
  XPath 3.1 has loops (`for`), recursion through higher-order functions and building large sequences.

## Implementations we do not read

Saxon (all editions, including SaxonJS), BaseX, eXist-db, Altova, `elementpath` (Python), `fontoxpath`,
`xpath2.js` (JavaScript), Zorba, MXQuery, Xerces (XPath 2 in XSD 1.1 assertions), libxml2, and in Go: `knroy/go-xml`,
`speedata/goxpath`, `speedata/goxml`, `antchfx/xpath`, `ChrisTrenkamp/goxpath`, `santhosh-tekuri/xpath`,
`lestrrat-go/helium`, `go-nokogiri`, `jbowtie/gokogiri` and similar. Their README and API documentation may be read
(for comparisons), not the code.

## What can be taken from the family (own code)

- `goxmlgo`: reader and tree; check whether its tree model is sufficient for XDM (nodes with type `xs:untyped`,
  `document-uri`, `base-uri`, document order), or whether a tree of our own is needed as in `goxpathgo`.
- `goxpathgo`: the approach to the lexer, parser, compilation of expressions, limits, error codes and tools
  (`tools/oracle`, `tools/compare`), but **not** the data model itself: XPath 1.0 has neither sequences nor types,
  so sharing code would risk changing the 1.0 behaviour (the reason why XSLT 2/3 does not go into goxsltgo).
- `goxsltgo`: decimal arithmetic (`format-number`), the pattern of the W3C suite tools (`tools/w3cfetch`,
  `tools/w3crun`, `testdata/w3c/known.tsv`, `docs/conformance.md`).

## Error codes

XPath 3.1 has its own error codes (`err:XPST0003`, `err:XPTY0004`, `err:FOAR0001` etc., in the namespace
`http://www.w3.org/2005/xqt-errors`). Proposal: a library error carries this code as its fixed code (`Code`),
because a QT3 test checks exactly that; codes of our own only for limits and the API (for an ADR).

## Size estimate (without measurement)

Several times more than goxpathgo: XDM with types, about 200 functions, an own regular expression engine, dates and
durations with timezones, formatting of dates and numbers, JSON, maps and arrays. Proposed stages:

1. Data model and atomic types with casting, a parser of the whole XPath 3.1 grammar, evaluation without
   higher-order functions; string, numeric, boolean and sequence functions; QT3 tests of these groups.
2. Dates, times, durations, timezones; `format-*`; decimal arithmetic.
3. Regular expressions (`matches`, `replace`, `tokenize`, `analyze-string`).
4. Maps, arrays, higher-order functions, JSON, `serialize`.
5. Comparison with the competition, fuzzing, release v0.1.0.

Order to be decided: if the first consumer is to be goxsdgo (XSD 1.1 assertions), an earlier release after
stages 1–3 may be enough.

## First steps of the session

1. Read this note, `.claude/CLAUDE.md` and `docs/adr/open-questions.md`; present to the owner the questions
   from items 1–5 of that file.
2. After the answers: ADR 0001 (scope and readiness criteria, with a ROADIE column as in other repositories),
   `docs/roadmap.md`, `docs/provenance.md` (the list above), `requirements/` with a coverage test, `LICENSE` and
   `NOTICE`.
3. Fetch QT3 with our own tool with a manifest and count the XPath 3.1 test cases without XQuery (number for the
   ADR).
4. `git init` and a repository on GitHub only with the owner's consent.
