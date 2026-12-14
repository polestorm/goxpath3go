# Changelog

## Unreleased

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
