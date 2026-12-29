# ADR 0005: JSON, text resources, `parse-xml`, Unicode normalization and serialization

Status: **accepted** by the owner 2026-12-14 (stage 4), with a remark on point 11: reading external entities
in `parse-xml` can be introduced as an option switched on by the caller (not done yet, `docs/roadmap.md`).
The owner told us to add the `html` and `xhtml` methods (point 17) here, before stage 5.

## Context

Stage 4 adds functions that read or write text in a foreign format: JSON (F&O 3.1, 17.4–17.5), text resources
(14.6.5–14.6.7), `parse-xml` and `parse-xml-fragment` (14.7.1–14.7.2), `normalize-unicode` (5.4.6),
`collation-key` (5.3.8) and `serialize` (14.7.3 with the Serialization 3.1 recommendation). In several places the
recommendations leave a choice to the implementation, in several the normative text and the QT3 suite diverge.

## Decisions

### JSON

1. **Own JSON reader** (RFC 7159) in `xpath3/json.go`, one for `parse-json`, `json-doc` and `json-to-xml`:
   it reads once and passes events to a builder of maps and arrays or to a tree builder. We do not use the
   `encoding/json` package: it does not keep the lexical form of numbers or the order of keys and has no `escape`
   and `fallback` options.
2. **The `liberal` option** allows nothing beyond RFC 7159 (the extent of deviations is implementation-defined):
   input that does not match the grammar is always `FOJS0001`.
3. **Option values** go through the function argument conversion rules: a wrong type (`map{"liberal":"yes"}`) is
   `XPTY0004`, and a value outside the allowed ones (`duplicates`) is `FOJS0005`. That is what QT3 expects; F&O 1.5
   does not say it explicitly.
4. **`escape` in `parse-json` defaults to `false`.** The options table in the recommendation gives `true`, but the
   examples in the same chapter and QT3 require `false`.
5. **The `fallback` function** gets the escape in the form it had in the input (`\uDEAD` or `\udead`),
   and for a character written directly an escape with upper-case letters.
6. **Nesting** of arrays and objects is limited to 512 levels (`xpath3-limit-tree-depth`), the same as the
   depth of an XML tree.
7. **`xml-to-json` precedes the slash `/` with a backslash in both forms of a string.** The rule for a string without
   escapes does not list it, but the recommendation's change list (bug 29665) and QT3 do. The `indent` option does not
   change the result (the recommendation allows adding whitespace, it does not require it).

### Text resources

8. **`EvalOptions.Text`** returns the octets of a resource with an absolute URI together with what is known about them
   from outside (`TextResource`: `Data`, `Encoding`, `MediaType`). The package itself does not open files or
   connections: without this function every resource is unavailable (`FOUT1170`).
9. **Encodings**: UTF-8, UTF-16 (with a byte order mark; without one big-endian; plus UTF-16LE
   and UTF-16BE), ISO-8859-1 and US-ASCII. The order of determination as in F&O 14.6.5: external information, for XML
   media types the XML declaration, the function argument, the byte order mark, UTF-8. Another encoding is `FOUT1190`.
10. **One read per evaluation**: the result (text or error) for a given URI and encoding is remembered, so
    `unparsed-text-available` and a later `unparsed-text` agree with each other. A limit or a cancellation is not
    an "unavailable" answer: `unparsed-text-available` lets them through.

### `parse-xml` and `parse-xml-fragment`

11. **The goxmlgo reader with its default limits**: XML 1.0, no validation, **no external entities**.
    A document that refers to an external entity gives `FODC0006`. This is a difference from one QT3 test case
    (`parse-xml-010`), deliberate: security is the first priority.
12. The encoding from the XML declaration has no meaning (the input is a string); before reading we replace it with
    `utf-8`.
13. `parse-xml-fragment` strips the text declaration (checked against the `TextDecl` production) and reads the rest
    as the content of a single element that is not in the tree. Text directly under the root stays.
14. A document built during an evaluation (`parse-xml`, `parse-xml-fragment`, `json-to-xml`) has the base URI
    from the static context and has no `document-uri`.

### Unicode normalization and the collation key

15. **Own normalization** in `internal/xnorm` (Go's standard library does not have it, and we do not add
    dependencies): the UAX #15 algorithm, tables generated from `UnicodeData.txt` and `DerivedNormalizationProps.txt`
    of the Unicode version that Go's `unicode` package has (today 15.0.0; a test keeps the versions in line). Checked
    with the conformance test file `NormalizationTest.txt` of the same version (in `testdata`, compressed). Forms NFC,
    NFD, NFKC, NFKD; there is no `FULLY-NORMALIZED` (`FOCH0003`). This is the first own piece of Unicode; it will move
    to `gounicodego` when that repository is created (`open-questions.md` point 13).
16. **`collation-key`** returns the collation key as `xs:base64Binary` of the UTF-8 bytes (their order is codepoint
    order). There is still no UCA collation (ADR 0001, point 4).

### Serialization

17. **The `xml`, `text`, `json` and `adaptive` methods**, and since 2026-12-14 (after the owner's decision,
    `open-questions.md` point 14) also **`html` and `xhtml`**. Choices in the places left to the implementation:
    - `html-version` defaults to 5.0 in both methods; the supported versions are 1.0–5.0 (others: `SESU0013`);
      in the `html` method without `html-version` the HTML version is given by `version`;
    - `basefont`, `frame` and `isindex` are empty also in HTML5;
    - of the character entities we use only `&nbsp;`; other characters outside the encoding go as a numeric
      reference;
    - `include-content-type` and `escape-uri-attributes` default to `yes`, the content type in the `meta` element
      is `media-type` (default `text/html`), and the encoding is the value of `encoding`;
    - indentation: as in the `xml` method, but not in an element that has among its children an element that occurs
      in text (`a`, `b`, `span`…), and not in `pre`, `script`, `style`, `textarea`, `title`.
18. **No encoding phase**: the result is a string. The `encoding` parameter goes into the XML declaration and decides
    which characters are written as a character reference (XML) or an escape (JSON): UTF-8 and UTF-16 hold everything,
    US-ASCII and ISO-8859-1 their own ranges; another encoding is `SESU0007`. `byte-order-mark`, `media-type`,
    `escape-uri-attributes`, `include-content-type` and `html-version` are checked and otherwise have no effect.
19. **Parameters from the** `output:serialization-parameters` **element** have the same defaults as parameters
    from a map (the recommendation leaves them to the implementation), including `omit-xml-declaration=yes`.
20. **Indentation** (`indent`): two spaces per level, only in elements that have element children and no text
    other than whitespace; not in the scope of `xml:space="preserve"` nor in elements from `suppress-indentation`.
21. `SEPM0004` (doctype or `standalone` for a result that is not a document) is raised, not repaired.
22. Numbers in JSON have the `xs:string` form of their value (`1000`, `2.5`, `1.0E21`); map keys go
    in the order of the map entries, that is, reproducibly.

## Known differences from QT3

- `parse-xml-010`: external entity (point 11);
- `collation-key-009l`: requires real UCA (point 16).

## What was checked and what was not

2026-12-14, working tree after commit `c325490`: unit tests (`xpath3/stage4_test.go`,
`internal/xnorm`), the Unicode 15.0.0 normalization conformance file in full, QT3 (`docs/test-log.md`). The time and
memory of the JSON reader and the serializer were not measured; the `xml` method with version 1.1 was not checked
beyond character references and prefix undeclaration.

## Addendum 2026-12-15: external entities in `parse-xml`

Decision of the owner (`open-questions.md` point 15, passed on by the XSLT session): the option comes after v0.1.0.
By default `FODC0006` stays. Shape: a function of the caller giving the octets of the entity with a given URI, like
`EvalOptions.Text`; this needs such a capability in the goxmlgo reader (a request to its session, when the time comes).
