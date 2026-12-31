# Error codes

Every error returned by the package is an `*xpath3.Error`. `Code` never changes its meaning; `Message` is English
text for people and may change between versions. `Expr` and `Offset` point at the expression and the place in
it, when the error is about an expression; `Err` holds the underlying error (of the XML reader, of the context,
of a function of the caller), which `errors.Is` and `errors.As` find.

## Codes of the W3C recommendations

An error that the recommendations define has the local name of its W3C code as `Code` and
`http://www.w3.org/2005/xqt-errors` (`NamespaceErrors`) as `Space`:

| Codes | Defined in | Examples |
|---|---|---|
| `XPST…` | XPath 3.1, static errors: reported by `Compile` | `XPST0003` syntax, `XPST0008` unknown variable, `XPST0010` namespace axis switched off, `XPST0017` unknown function or wrong number of arguments, `XPST0051` unknown type, `XPST0081` unknown prefix |
| `XPTY…` | XPath 3.1, type errors | `XPTY0004` wrong type, `XPTY0019` a step applied to a value that is not a node, `XPTY0020` the context item of a step is not a node |
| `XPDY…` | XPath 3.1, dynamic errors | `XPDY0002` no context item or no value of a variable, `XPDY0050` `treat as` failed |
| `FO…` | Functions and Operators 3.1 | `FOAR0001` division by zero, `FOAR0002` overflow (also: more digits than the limit of `xs:integer` and `xs:decimal`), `FOCA0003` value too large for `xs:integer`, `FORG0001` invalid value for a cast, `FOCH0002` unsupported collation, `FODC0002` document not available, `FODT0001` date or time out of range, `FODT0002` duration out of range, `FODT0003` invalid timezone, `FOCA0005` NaN as a factor of a duration, `FORG0008` two different timezones in `fn:dateTime`, `FORG0010` invalid IETF date, `FORX0001` invalid flags of a regular expression, `FORX0002` invalid regular expression, `FORX0003` regular expression that matches a zero-length string, `FORX0004` invalid replacement string, `FODF1280` unknown decimal format, `FODF1310` invalid picture of a number, `FOFD1340` invalid picture of a date or unknown calendar, `FOFD1350` a component that the value does not have, `FOER0000` `fn:error` without a code, `FOJS0001` invalid JSON, `FOJS0003` duplicate keys rejected, `FOJS0004` JSON to XML with `validate` and no schema support, `FOJS0005` invalid option, `FOJS0006` invalid XML representation of JSON, `FOJS0007` invalid escape sequence, `FOUT1170` text resource not available, `FOUT1190` its encoding cannot be used, `FOUT1200` its encoding cannot be inferred, `FODC0006` the argument of `fn:parse-xml` is not well-formed (or refers to an external entity, which is never read), `FOCH0003` unsupported normalization form |
| `SE…` | XSLT and XQuery Serialization 3.1, reported by `fn:serialize` | `SENR0001` an attribute, a namespace node or a function cannot be serialized, `SEPM0004` doctype or standalone for a result that is not a document, `SEPM0009`, `SEPM0010` contradictory parameters, `SEPM0016` invalid value of a parameter, `SEPM0017`, `SEPM0018`, `SEPM0019` invalid element of serialization parameters, `SERE0006` character not allowed in the version of XML, `SERE0014` character not allowed in HTML before version 5, `SERE0015` `>` in a processing instruction written as HTML, `SERE0020`–`SERE0023` values that the method `json` cannot write, `SESU0007` unsupported encoding, `SESU0011` unsupported normalization form, `SESU0013` unsupported version |

An error raised by `fn:error` has the code and namespace that the expression gave, and `Value` holds the error
object.

## Codes of this package

Conditions that the recommendations leave to the implementation have these codes, with an empty `Space`:

| Code | Constant | When |
|---|---|---|
| `xpath3-document` | `CodeDocument` | `Parse` or `ReadDocument` could not read the document: it is not well-formed, breaks a namespace constraint, exceeds a limit of the reader, or the source failed; `Err` holds the error of the reader |
| `xpath3-build` | `CodeBuild` | a `Builder` was asked for something that does not give a tree of the data model: an attribute or namespace declaration outside an element or after its children, an unbalanced `EndElement`, a call after `Document` |
| `xpath3-subset` | `CodeSubset` | the expression is XPath 2.0 but outside the subset that `CompileOptions.Language` asks for (`LanguageXSDTypeAlternative`: the tests of type alternatives of XML Schema 1.1) |
| `xpath3-usage` | `CodeUsage` | a call the API does not allow: a declared variable without a value, a value that holds something that is not an item, a context position outside the context size |
| `xpath3-canceled` | `CodeCanceled` | the context passed to `Evaluate` was canceled or its deadline passed; `Err` holds the error of the context |
| `xpath3-function` | `CodeFunction` | a function of the caller (`EvalOptions.Doc`) returned an error that is not an `*Error` and that no W3C code covers; `Err` holds it |
| `xpath3-limit-expr-depth` | `CodeLimitExprDepth` | the expression is nested deeper than `CompileOptions.MaxDepth` (default 256), or has more than `MaxExprLinks` (100 000) links of chains such as `a|b|c` (ADR 0015) |
| `xpath3-limit-steps` | `CodeLimitSteps` | an evaluation took more steps than `EvalOptions.MaxSteps` (default 20 000 000) |
| `xpath3-limit-sequence` | `CodeLimitSequence` | a sequence grew beyond `EvalOptions.MaxSequence` (default 1 000 000 items) |
| `xpath3-limit-memory` | `CodeLimitMemory` | the values the evaluation created take more than `EvalOptions.MaxMemory` (no limit by default; an estimate that adds up every value created, docs/adr/0011-memory-limit.md) |
| `xpath3-limit-string` | `CodeLimitString` | a string built by the expression is longer than `EvalOptions.MaxStringLength` (default 16 MiB) |
| `xpath3-internal` | `CodeInternal` | a defect of the package or of its regular expression engine; it should never be returned |
| `xpath3-limit-regex` | `CodeLimitRegex` | a regular expression is too large for the engine after its quantifiers are expanded (a counted repetition above 1000 that holds a capturing group, or a program above about a million instructions); with the build tag `goregexgo`: matching the expression against the input needs more work than the engine allows |
| `xpath3-regex-back-reference` | `CodeRegexBackReference` | a valid regular expression uses a back-reference (`\1`), which the linear-time engine does not support |
| `xpath3-limit-call-depth` | `CodeLimitCallDepth` | function calls are nested deeper than `EvalOptions.MaxCallDepth` (default 512) |
| `xpath3-limit-text` | `CodeLimitText` | the text and attribute values given to a `Builder` are longer than `BuildOptions.MaxText` (no limit by default) |
| `xpath3-limit-nodes` | `CodeLimitNodes` | a document has more nodes than `MaxNodes` (default 2 000 000) |
| `xpath3-limit-tree-depth` | `CodeLimitTreeDepth` | the elements of a document are nested deeper than `MaxDepth` (default 512, the same as the reader used by `Parse`), or JSON read by `parse-json` or a value written by `serialize` is nested deeper than 512 |

The default limits come from a measured budget of time (docs/adr/0008-limits-from-measurement.md); the memory
limit is set by the caller (docs/adr/0011-memory-limit.md).
