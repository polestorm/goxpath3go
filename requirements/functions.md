# Requirements: functions and operators

Status: przyjęte

Source: XPath and XQuery Functions and Operators 3.1, W3C recommendation of 21 March 2017. Accepted 2026-12-14
(stage 1). Numbers in parentheses are chapters of the recommendation. Dates, durations and formatting
(chapters 8–9, 4.6–4.7; `FO-011`…`FO-015`) were added in stage 2; regular expressions (5.6; `FO-016`) in stage 3; JSON, text resources, `parse-xml`, normalization
and serialization (`FO-017`…`FO-021`) in stage 4.

| Id | Requirement |
|---|---|
| FO-001 | Accessors, errors and tracing (2–3): `node-name`, `nilled`, `string`, `data`, `base-uri`, `document-uri`, `error`, `trace`. |
| FO-002 | Numbers (4.2–4.5, 4.8): operators, `abs`, `ceiling`, `floor`, `round`, `round-half-to-even`, `number`, the `math:*` functions. |
| FO-003 | Strings (5.2–5.5): `codepoints-to-string`, `string-to-codepoints`, `compare`, `codepoint-equal`, `concat`, `string-join`, `substring`, `string-length`, `normalize-space`, `upper-case`, `lower-case`, `translate`, `contains`, `starts-with`, `ends-with`, `substring-before`, `substring-after`, `contains-token`, `tokenize#1`; collations: codepoint, `html-ascii-case-insensitive`, the UCA family replaced by codepoints (`fallback=no` gives `FOCH0002`). |
| FO-004 | URIs, booleans and names (6, 7, 10): `resolve-uri`, `encode-for-uri`, `iri-to-uri`, `escape-html-uri`, `true`, `false`, `boolean`, `not`, `QName`, `resolve-QName`, the component functions of `xs:QName`, `namespace-uri-for-prefix`, `in-scope-prefixes`. |
| FO-005 | Nodes (13): `name`, `local-name`, `namespace-uri`, `lang`, `root`, `path`, `has-children`, `innermost`, `outermost`. |
| FO-006 | Sequences (14.1–14.4): `empty`, `exists`, `head`, `tail`, `insert-before`, `remove`, `reverse`, `subsequence`, `unordered`, `distinct-values`, `index-of`, `deep-equal`, `zero-or-one`, `one-or-more`, `exactly-one`, `count`, `avg`, `max`, `min`, `sum`. |
| FO-007 | Identifiers and documents (14.5–14.6): `id`, `element-with-id`, `idref`, `generate-id`, `doc`, `doc-available` (through `EvalOptions.Doc`), `collection` and `uri-collection` (without collections: `FODC0002`; an empty default on request, API-011), `environment-variable` (without variables), `random-number-generator` (repeatable). |
| FO-008 | Context (15): `position`, `last`, `static-base-uri`, `default-collation`, `default-language`. |
| FO-009 | Higher-order functions (16): `function-lookup`, `function-name`, `function-arity`, `for-each`, `filter`, `fold-left`, `fold-right`, `for-each-pair`, `sort`, `apply`. |
| FO-010 | Maps and arrays (17.1, 17.3): all `map:*` and `array:*` functions; a map keeps the order in which keys were added, so the result is repeatable. |
| FO-011 | Comparisons and arithmetic of dates and durations (8.2–8.4, 9.4, 9.7): comparison of instants with the implicit timezone, equality and ordering of durations, difference of dates, date ± duration, duration × and ÷ number, quotient of durations; `min`, `max`, `sum`, `avg`, `distinct-values`, `deep-equal` on these types; `FODT0001`, `FODT0002`, `FOCA0005`. |
| FO-012 | Date functions (8.3, 9.3, 9.5–9.6, 9.9, 15.1): components of durations, dates and times, `dateTime`, `adjust-*-to-timezone` (`FODT0003`), `current-dateTime`, `current-date`, `current-time`, `implicit-timezone`, `parse-ietf-date` (`FORG0010`). |
| FO-013 | `format-integer` (4.6): a digit pattern of any digit family with grouping separators, letters, Roman numerals, words and ordinals in English and in Polish; an invalid picture gives `FODF1310`. |
| FO-014 | `format-number` (4.7): a picture with a part for negative numbers, grouping, percent and per-mille, exponent, rounding half to even; decimal formats from the static context by name (`FODF1280`); an invalid picture gives `FODF1310`. |
| FO-015 | `format-date`, `format-dateTime`, `format-time` (9.8): all picture components, presentation and width modifiers, timezones (numeric, military, by name), languages `en` and `pl`, calendars `AD` and `ISO`; `FOFD1340` for an invalid picture, `FOFD1350` for a component the value does not have. |
| FO-016 | Regular expressions (5.6): `matches`, `replace`, `tokenize`, `analyze-string` with the XML Schema syntax and the XPath extensions (anchors, reluctant quantifiers, capturing groups and `(?:)`), the flags `s`, `m`, `i`, `x`, `q`, Unicode categories and blocks; `FORX0001`…`FORX0004`. Back-references give `xpath3-regex-back-reference` (ADR 0004). |
| FO-017 | JSON (17.4–17.5): `parse-json`, `json-doc`, `json-to-xml`, `xml-to-json` with the options `liberal`, `duplicates`, `escape`, `fallback`, `validate`, `indent`; `FOJS0001`…`FOJS0007`; nesting up to 512 levels (ADR 0005). |
| FO-018 | Text resources (14.6.5–14.6.7): `unparsed-text`, `unparsed-text-lines`, `unparsed-text-available` with the encodings UTF-8, UTF-16, ISO-8859-1 and US-ASCII; `FOUT1170`, `FOUT1190`, `FOUT1200`; the same resource is read once within one evaluation. |
| FO-019 | `parse-xml` and `parse-xml-fragment` (14.7.1–14.7.2): a document with the base URI from the static context and without `document-uri`; a fragment with a text declaration and text under the root; `FODC0006`. |
| FO-020 | `normalize-unicode` (5.4.6) in the forms NFC, NFD, NFKC, NFKD (`FOCH0003` for others) and `collation-key` (5.3.8). |
| FO-021 | `serialize` (14.7.3, Serialization 3.1): the methods `xml`, `text`, `json`, `adaptive`; parameters from a map and from an `output:serialization-parameters` element; sequence normalization, XML declaration, doctype, CDATA sections, indentation, character maps, Unicode normalization, prefix undeclaration; errors `SENR0001`, `SEPM*`, `SERE*`, `SESU*` (ADR 0005). |
| FO-022 | `serialize` with the methods `html` and `xhtml` (Serialization 3.1, chapters 6 and 7): empty elements, boolean attributes, `script` and `style` without escaping, XML islands, prefix normalization and `<!DOCTYPE html>` for HTML5, a `meta` element with the content type, escaping in URI attributes, indentation outside elements in text; `SERE0014`, `SERE0015`, `SESU0013`. |
