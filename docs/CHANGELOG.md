# Changelog

Release tags are signed (SSH key; GitHub shows them as verified) from v0.1.0, the first release.

## v0.4.1 (2027-01-02)

API:

- `Document.BaseURI` returns the base URI of the document node: `BuildOptions.BaseURI` or `ParseOptions.BaseURI`
  when given, otherwise the URI (docs/adr/0014, point 6).

Fixes:

- `serialize` with the `html` method and HTML version 5: a prefixed SVG or MathML element loses its prefix and the
  declaration of it (Serialization 3.1, 7.1), and since v0.4.0 a descendant attribute with that prefix was written
  without any declaration in scope, so the output was not namespace-well-formed; the descendant that uses the prefix
  now declares it (W3C XSLT case `output-0603b`, reported by goxslt3go).

## v0.4.0 (2027-01-01)

API for goxslt3go after its first run of the W3C XSLT 3.0 suite (docs/adr/0014-xslt-static-context-and-parentless-nodes.md):

- `HostFunction` may be in the `fn` namespace when the library of the chosen language has no function with that
  name and number of arguments (the XSLT functions `current`, `key`, `document`…); replacing a library function is
  still `CodeUsage`.
- `NewNode` makes a parentless attribute, text node (also an empty one), comment, processing instruction or
  namespace node, the root of a tree of its own.
- `CompileOptions.DefaultCollation`: string comparisons, `fn:default-collation` and the functions called without a
  collation argument use it; an unsupported collation is `FOCH0002` from `Compile`.
- `Document.UnparsedEntity` and `Builder.SetUnparsedEntity`; `Parse` does not fill them yet (it needs goxmlgo to list
  the entities).
- `BuildOptions.BaseURI` and `ParseOptions.BaseURI`: a base URI apart from the document URI.
- `Budget.Charge` adds steps and memory of the caller; limits in `EvalOptions` next to a `Budget`, or in
  `Call.Evaluate`, now apply to that one evaluation inside the budget instead of being `CodeUsage` (ADR 0013,
  question 2, changed by ADR 0014).
- Two parentless namespace nodes with the same prefix are no longer the same node for `Same`.

Fixes found by the W3C XSLT 3.0 suite in goxslt3go (2026-12-30), each checked against the Recommendation:

- A general comparison of `xs:untypedAtomic` with `xs:QName` resolves the prefix with the statically known
  namespaces (F&O 3.1, 19.2) instead of raising `FONS0004` (xslt30-test `choose-0106`). The XPath 2.0 mode is
  unchanged.
- Subtypes of element and attribute tests follow XPath 3.1, 2.5.6.2, rules 13–18: `element(e)` is no longer a
  subtype of `element(e, xs:anyType)` or `element(*, xs:untyped)`, the `?` of `element(n, T?)` is kept, and
  `element(n, T)` without `?` no longer matches a nilled element (`higher-order-functions-034`).
- `serialize`: a `doctype-system` or `doctype-public` with a quotation mark is written between apostrophes
  (`output-0311`); a CDATA section is closed before a character that the encoding lacks, which is written as a
  character reference (`output-0115b`–`e`); character maps do not apply to URI attributes that are %-escaped
  (`character-map-009`); in HTML5 an SVG or MathML element with a prefix is written without it, with a default
  namespace declaration (`output-0602a`, `-b`, `output-0603a`); the xhtml method writes an empty void element as
  `<br />` with a space also for `html-version` 5 (allowed there, required before 5; `output-0134`); the adaptive
  method writes the XML declaration before every node it gives to the XML method when `omit-xml-declaration` is
  `no` (Serialization 3.1, 10.1.6; `output-0721`).

Safety:

- A long chain of operators (`a|a|…`, `/a/a/…`, `1!1!…`, `"a"||"a"||…` with a million or more links) made a tree
  so deep that evaluating it overflowed the stack and ended the process (reported by goxslt3go). One expression
  now has at most `MaxExprLinks` (100 000) links of chains: binary operators, path steps, predicates, calls and
  lookups after an expression, arrows, and clauses of `for`, `let`, `some`, `every`; more is
  `xpath3-limit-expr-depth` from `Compile` (docs/adr/0015-limit-on-chains.md). The worst chain under the limit
  needs about 128 MB of the 1 GB stack of a goroutine.

Speed:

- `Float64` of an `xs:decimal` with at most 2^53 in the coefficient and at most 22 fraction digits divides two exact
  float64 values instead of parsing the decimal string; the result is the same (reported by goxslt3go).
- The default collation costs nothing when it is the codepoint one: string comparisons are as fast as in v0.3.0
  (docs/test-log.md, 2026-12-30).

## v0.3.0 (2026-12-30)

- `EvalOptions.MaxMemory` limits an estimate of the memory of the values an evaluation creates (sequences,
  strings, maps, arrays, documents built by `parse-xml`, `json-to-xml` and `analyze-string`); exceeding it is
  `CodeLimitMemory` (`xpath3-limit-memory`). The estimate comes from the sizes of the values, not from the heap,
  so the same limit gives the same result on every run; it adds up every value created. No limit by default;
  64 MiB is the suggestion for expressions from an untrusted source (docs/adr/0011-memory-limit.md).
- `E//T[P]` is evaluated as one step of the descendant axis when no predicate can depend on the position
  (the result is the same as for `E/descendant-or-self::node()/child::T[P]`): `//name` on the comparison
  document takes 0.15 ms instead of 1.81 ms (docs/testing.md).
- `[last()]` takes the last item without evaluating the predicate for every item (`item[last()]` on 1000 items:
  71 µs → 8.7 µs).
- Constant expressions (arithmetic, comparisons, `and`, `or`, `||`, casts, constructors, `if` with a constant
  condition and some F&O functions on single numbers, strings and booleans) are evaluated once by `Compile`,
  with the same result and the same error as before; an error is left to the evaluation that reaches it, and
  `MaxStringLength` gives the same result as without folding. The steps and the memory estimate of an evaluation
  no longer count this work (docs/adr/0012-evaluation-shortcuts.md).
- `xs:decimal` values whose digits fit in 64 bits are cast from strings, compared, added, subtracted and
  multiplied without `math/big`; atomizing one node no longer copies its value. `xs:decimal(price) gt 90` on
  the comparison document: 2.37 ms → 1.41 ms (docs/testing.md).
- General comparisons, `and` and `or` in a predicate or a condition no longer build a sequence for their boolean
  result, and `@name` as an operand of a general comparison takes the attribute directly from the context node;
  steps and the memory estimate are counted as before. `/catalog/item[@kind = 'k1'] | /catalog/item[@kind = 'k2']`
  on the comparison document: 1.72 ms → 0.71 ms, `/catalog/item[@id = '2500']` 0.80 ms → 0.32 ms (docs/testing.md).
- Functions of the caller (docs/adr/0013-host-functions-and-values.md): `CompileOptions.Functions` declares
  `HostFunction`s with their parameter and result types; an expression calls them like functions of the library,
  also through `name#arity`, partial application and `function-lookup`. `Call` gives the function its focus (when
  it asks for it), the context, `EvalOptions.State` of the evaluation, and nested evaluation (`Call.Evaluate`) and
  calls (`Call.Invoke`) within the same limits. `HasFunction` says whether a call would compile.
- `ParseSequenceType` compiles a sequence type with `Matches` (`instance of`) and `Convert` (the function
  conversion rules).
- `NewBudget` and `EvalOptions.Budget` make several evaluations count steps, memory and call depth together;
  limits given next to a budget are `CodeUsage`.
- `NewMap`, `Map.Put`, `NewFunction` and `Function.Invoke` build maps and functions from Go and call functions
  from Go.

## v0.2.0 (2026-12-18)

Library code as of commit `8c275d5`, on goxmlgo v0.6.0 and goregexgo v0.3.0. Before the release: fuzzing of the
release code, 24 core hours for each of the four fuzzers of `xpath3` on linux/arm64, and of the `stdregexp` variant
on linux/amd64, no failure (docs/test-log.md); the comparison with the other libraries repeated on `8c275d5`
(docs/results/compare.md: 19 840 cases agree, was 19 815).

- goregexgo is the default regular expression engine (docs/adr/0010): back-references work without a build
  tag, and the work of matching counts against `EvalOptions.MaxSteps`. Go's `regexp`, the default up to v0.1.0,
  is selected by the build tag `stdregexp`; the tag `goregexgo` no longer changes anything. QT3: 21 662 pass
  (was 21 636), in the XPath 2.0 mode 15 187 (was 15 172). With `regexp`, `fn:tokenize`, `fn:replace` and
  `fn:analyze-string` can take time quadratic in the length of the string, and no limit stops them.
- `go.mod` requires goregexgo v0.3.0: `fn:tokenize`, `fn:replace` and `fn:analyze-string` find all matches in
  linear time on strings up to 1 MiB, also for patterns such as `a.*b|a` (100 000 characters: 16–27 ms; with
  v0.2.0 the limit of steps, with Go's `regexp` 78 s). Longer strings can still end with `xpath3-limit-steps`.
- `BenchmarkRegex` compares the two regular expression engines (docs/testing.md).
- `EvalOptions.EmptyDefaultCollection`: `fn:collection()` and `fn:uri-collection()` without a URI return the
  empty sequence, as XML Schema 1.1 requires for assertions and type alternatives (part 1, 3.13.4.1).

## v0.1.0 (2026-12-16)

The first release. Library code as of commit `1defa11`; the entries below record how it was built, stage by
stage. Before the release (2026-12-16): fuzzing of the release code, 24 core hours for each of the six fuzzers on
linux/arm64, no failure (docs/test-log.md); the comparison with the other libraries repeated on the release
commit (docs/results/compare.md).

Stage 1 (2026-12-14): the data model (`Parse`, `ReadDocument`, `FromTree`, `Builder`), atomic values and casts
except dates and durations, the parser of the XPath 3.1 grammar, the interpreter (paths, sequences, comparisons,
FLWOR-like expressions, types, maps, arrays, inline and higher-order functions) and the function library without
dates, regular expressions, formatting, JSON and serialization. Limits, cancellation, W3C error codes.
`tools/qt3fetch` and `tools/qt3run` for the QT3 test suite.

Stage 2 (2026-12-14): dates, times, durations and timezones with their comparisons and arithmetic, the date and
time functions, `parse-ietf-date`, `format-integer`, `format-number` (with `CompileOptions.DecimalFormats`),
`format-date`, `format-dateTime` and `format-time` in English and Polish. `EvalOptions.Now` gives the current
time and the implicit timezone. The constant `CodeUnsupported` is gone: nothing reports it any more.

Stage 3 (2026-12-14): regular expressions (`matches`, `replace`, `tokenize`, `analyze-string`) with the XPath
syntax translated to Go's `regexp` in `internal/xregex`: linear-time matching, no back-references
(`CodeRegexBackReference`), a size limit (`CodeLimitRegex`).

Stage 4 (2026-12-14): JSON (`parse-json`, `json-doc`, `json-to-xml`, `xml-to-json`), text resources
(`unparsed-text`, `unparsed-text-lines`, `unparsed-text-available`) through the new `EvalOptions.Text` and
`TextResource`, `parse-xml` and `parse-xml-fragment`, `normalize-unicode` with its own normalization tables
(`internal/xnorm`, Unicode 15.0.0), `collation-key`, and `serialize` with the output methods `xml`, `text`, `json`
and `adaptive` (`NamespaceOutput`). Added after it, the same day: the output methods `html` and `xhtml`.

Regular expressions (2026-12-14): the engine is chosen when the package is built. The default is unchanged
(`regexp` of Go); the build tag `goregexgo` selects the engine of `github.com/polestorm/goregexgo`, which has
back-references. That module is not published yet, so the variant builds only in a Go workspace next to a copy
of it. New code `xpath3-internal` (`CodeInternal`).

XPath 2.0 and XML Schema 1.1 (2026-12-15, ADR 0007), all opt-in, nothing changes for a caller that does not
use them:

- `CompileOptions.Language`: `LanguageXPath20` compiles the expression as XPath 2.0 (later syntax is `XPST0003`,
  functions outside the function library of 2010 are `XPST0017`, and the places where XPath 2.0 gives another
  result are followed: names reserved only later, casts to `xs:QName`, the signatures of `string-join` and
  `error`); `LanguageXSDTypeAlternative` accepts only the subset that XML Schema 1.1 requires for the test of a
  type alternative, anything else is the new code `xpath3-subset` (`CodeSubset`).
- `BuildOptions.ElementRoot`: a tree whose root is an element without a parent, as XML Schema 1.1 evaluates
  assertions and type alternatives.
- Typed nodes: `Builder.SetElementType`, `Builder.SetAttributeType`, `NodeType`, `ValueKind`,
  `Node.TypeAnnotation`, `Node.TypedValue`, `Node.Nilled`; the types `TypeAnyType`, `TypeAnySimpleType` and
  `TypeUntyped` are exported. Atomization, `fn:data`, `fn:nilled` and the tests `element(*, T)` and
  `attribute(*, T)` use what the caller gives.
- For a validator (asked for by goxsdgo): `EffectiveBoolean`, `Expr.EvaluateBool`, `IsLimit`,
  `BuildOptions.MaxText` with the new code `xpath3-limit-text`; an attribute given the type `xs:ID`, `xs:IDREF`
  or `xs:IDREFS` gets the is-id or is-idrefs property; `TypeNMTOKENS`, `TypeIDREFS` and `TypeENTITIES` are
  exported; a nilled element must have the kind `ValueTyped` and an empty value.
- `tools/qt3run -xpath20` runs the test cases for XPath 2.0 in that mode.

Comparison (2026-12-15): `tools/compare` measures agreement on the QT3 test suite, speed and size against
speedata/goxpath, knroy/go-xml and lestrrat-go/helium; docs/methodology.md, docs/results/compare.md.
Benchmarks of compilation and evaluation (`xpath3/bench_test.go`), docs/conformance.md.

Limits (2026-12-15, ADR 0008): a step of `EvalOptions.MaxSteps` now also covers text, one step for every
8 bytes of a string that the evaluation reads or builds; before, a string function cost one step whatever the
length of its argument, so the step limit did not bound the time of work on long strings. A regular expression
match costs a step for every 4 bytes of input, a call of a function item 4 steps.

2026-12-15: goregexgo is public, and `go.mod` requires its v0.1.0, so the variant
builds with `go build -tags goregexgo` alone and `go mod vendor` works. The default build does not compile it.
