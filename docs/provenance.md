# Provenance

We write the code of goxpath3go from the W3C recommendations and other public sources. We do not read or copy
other people's implementations of XPath 2.0/3.x and XQuery; they may be run as a black box, and their README and
API documentation may be read (for comparisons).

## Sources we write from

- W3C, *XML Path Language (XPath) 3.1*, Recommendation 21 March 2017.
- W3C, *XQuery and XPath Data Model 3.1*, Recommendation 21 March 2017.
- W3C, *XPath and XQuery Functions and Operators 3.1*, Recommendation 21 March 2017.
- W3C, *XSLT and XQuery Serialization 3.1*, Recommendation 21 March 2017.
- W3C, *XML Schema Definition Language (XSD) 1.1 Part 2: Datatypes* (atomic types, lexical representation, the
  regular expression flavour).
- For backward compatibility: *XPath 2.0 (Second Edition)*, *XPath 3.0* and their F&O.
- Errata of the above.
- RFC 7159 and RFC 8259 (JSON), the Unicode Standard and its data tables (UCD), Unicode Standard Annex #15
  (*Unicode Normalization Forms*): the normalization algorithm in `internal/xnorm`.
- W3C, *XML 1.0*, *Namespaces in XML* — through `goxmlgo` (`xmlreader`, `xmltree`, `xmlchars`).

## Tests written by others

- The **QT3** suite (`https://github.com/w3c/qt3tests`): test cases with expected results. These are test data,
  not an implementation. They are fetched by `tools/qt3fetch` from a pinned commit; the repository holds only the
  manifest (`testdata/qt3/manifest.tsv`). **We do not fetch or read the suite's `drivers/` and `tools/`
  directories**: they contain driver code for other people's implementations (Saxon, BaseX) and tools for them.

## Implementations we do not read

Saxon (all editions, including SaxonJS and SaxonC), BaseX, eXist-db, Altova, `elementpath` (Python), `fontoxpath`,
`xpath2.js` (JavaScript), Zorba, MXQuery, Xerces (XPath 2 in XSD 1.1 assertions), libxml2, and in Go: `knroy/go-xml`,
`speedata/goxpath`, `speedata/goxml`, `antchfx/xpath`, `ChrisTrenkamp/goxpath`, `santhosh-tekuri/xpath`,
`lestrrat-go/helium`, `go-nokogiri`, `jbowtie/gokogiri` and similar. For regular expressions, also the engines with
the XSD or XPath flavour in these projects. The Go standard library is a public source that we use as a
dependency; we do not rewrite its code.

## Code from the family (our own)

May be read and carried over deliberately; each carry-over gets a row in the table below (source file with commit,
file here, what changed).

- `goxpathgo`: the approach to the lexer, parser, limits, error codes, building a document from a stream.
- `goxsltgo`: the decimal arithmetic of `format-number` (`xslt/decimal.go`), the pattern of the W3C suite tools
  (`tools/w3cfetch`, `tools/w3crun`).
- `goxsdgo`: lexical representation of types (`internal/datatypes`), translation of XSD regular expressions
  (`internal/regex`).

| Source file | File here | What changed |
|---|---|---|
| goxsltgo `tools/w3cfetch/main.go` (state as of 2026-12-14) | `tools/qt3fetch/main.go` | pattern of the manifest and of the `update`/`fetch`/`verify` commands; fetching as one archive of the commit instead of file by file; selection of files by excluding directories; new `count` command |
| goxpathgo `xpath/node.go`, `xpath/build.go` (commit `aed83cc`) | `xpath3/node.go`, `xpath3/build.go` | package `xpath3`; `KindRoot` → `KindDocument`; a node-set is `[]*Node`; no `BuildOptions.Opaque` (XSLT 1.0 result tree fragment); new attribute properties is-id and is-idrefs (`IsID`, `IsIDREFS`), normalization of the `xml:id` value |
| goxpathgo `xpath/node_test.go`, `xpath/build_test.go`, `xpath/project_test.go` (commit `aed83cc`) | `xpath3/model_node_test.go`, `xpath3/model_build_test.go`, `xpath3/project_test.go`, helpers in `xpath3/helpers_test.go` | expressions in the tests evaluated by the XPath 3.1 engine; requirements `MOD-00n` → `XDM-00n`; codes `xpath-*` → `xpath3-*`; no test of XSLT patterns |
| goxsltgo `tools/w3crun` (pattern, state as of 2026-12-14) | `tools/qt3run/main.go` | only the layout: result per test case, `known.tsv`, `-check`; code written anew for the QT3 catalog and assertions |
| goxsdgo `internal/regex/regex.go`, `rangeset.go`, `gentables.go` (commit `a0a1d09`) | `internal/xregex/xregex.go`, `rangeset.go`, `gentables.go` | package `xregex`; the expression is not anchored; added anchors `^` and `$`, lazy quantifiers, capturing groups and `(?:)`, checking of backreferences, flags `s`, `m`, `i`, `x`, `q` and case variants; `\i` and `\c` only according to XML 1.0 Fifth Edition; a hyphen after a range is a character; blocks from the current Unicode version instead of 3.1 (generator written anew); messages in English |
| goxpathgo `tools/compare` (commit `aed83cc`): `speed.go`, `size.go`, `summary.go`, `main.go`, layout of `candidates.go` | `tools/compare` | the method of measuring speed and size and the layout of the result files carried over; conformance counted on the QT3 suite instead of the oracle corpus; candidate drivers written anew from `go doc` and the README (the candidates' code was not read); written by a subagent of this session 2026-12-15 |
