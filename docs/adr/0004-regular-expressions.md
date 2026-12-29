# ADR 0004: regular expressions

Status: **accepted** by the owner 2026-12-14 (stage 3). Carries out the direction from
`open-questions.md` point 13 (decision of the owner of 2026-12-14): first the Go engine behind an internal layer, the
own `goregexgo` developed alongside and chosen at compile time.

## Context

F&O 3.1, 5.6 defines `matches`, `replace`, `tokenize` and `analyze-string` on the XML Schema regular expression syntax
with extensions: the anchors `^` and `$`, reluctant quantifiers, capturing groups and `(?:)`, back-references, the
flags `s`, `m`, `i`, `x`, `q`. Go's `regexp` package has a different syntax (RE2), different character classes and no
back-references, but it matches in linear time, which is the first priority of this stack (security).

## Decision

1. **Internal layer `internal/xregex`.** The `xpath3` package does not import `regexp`; it knows only
   `xregex.Compile(pattern, flags)` and a result with the methods `MatchString`, `FindAll`, `Groups`, `Parent`,
   `MatchesEmpty`. The own engine (`goregexgo`) will come in as a second implementation of the same interface, chosen
   by a build tag; until then there is no tag, because there is nothing to choose between.
2. **Translation to RE2 with explicit character sets.** An own parser checks the XPath syntax (`FORX0002`) and
   computes each class as a set of ranges: class subtraction, complements with respect to XML characters, `\d`, `\w`,
   `\s`, `\i`, `\c`, Unicode categories and blocks, and with the `i` flag the case variants. Only classes with
   ranges, groups, quantifiers and anchors reach RE2, so the meaning of classes does not depend on RE2. The parser
   and the range sets are carried over from goxsdgo (`internal/regex`), extended with what XSD does not have
   (`docs/provenance.md`).
3. **No back-references.** An expression with `\1` is checked (a reference to a group that does not exist or is still
   open is `FORX0002`), and a valid one gives the own error `xpath3-regex-back-reference`. This is a difference from
   the recommendation and 23 QT3 test cases; the own engine will remove it.
4. **Limits.** A quantifier above 1000 is expanded into segments, provided the expression after expansion fits in
   1 MiB of text and about a million RE2 program instructions, and the repeated fragment does not contain a capturing
   group (copies would change the group numbering). Otherwise the error `xpath3-limit-regex`. Group nesting: 1000.
   Compilation and matching add steps to `MaxSteps`; one evaluation remembers up to 256 compiled expressions.
5. **Unicode.** Categories from Go's `unicode` package (the Unicode version depends on the Go version; today
   15.0.0), `Cn` and `C` computed on our own. Blocks from `Blocks.txt` of the same Unicode version
   (`internal/xregex/tables.go`, generator `gentables.go`, checksums in the header; a test keeps the version in line
   with Go) plus three names from the XML Schema table that newer Unicode does not have (`Greek`,
   `CombiningMarksforSymbols`, `PrivateUse`). An unknown block is `FORX0002` (F&O 5.6.1.5). `\i` and `\c` according to
   XML 1.0 Fifth Edition (the `goxmlgo/xmlchars` tables).
6. **The `i` flag.** The variants of a character are the characters in its simple case folding orbit
   (`unicode.SimpleFold`). The recommendation defines the variants through `fn:lower-case` and `fn:upper-case`; the
   difference may concern characters whose case change gives more than one character. Not checked beyond the QT3
   tests.
7. **A hyphen in a character class** is a character at the start and at the end of a class and after a range or
   after a class from an escape (`[0-9-.]`), as in XSD 1.1 and in QT3. goxsdgo (XSD 1.0) rejects the last case.
8. **`analyze-string`** returns an `fn:analyze-string-result` element whose parent is a document node (the Builder
   creates documents); the recommendation speaks of an element and does not specify the parent. Groups are nested
   according to the parentheses of the expression; a group whose captured fragment lies outside its enclosing group
   gets no element.

## Known differences from the recommendation

- back-references (point 3);
- multi-line mode: the recommendation does not allow `^` or `$` to match after a newline that ends the string;
  RE2 matches there as on any other line (QT3 `fn-matches-26`). Without lookahead this cannot be written in RE2;
- very large quantifiers (`a{2147483647}`) give `xpath3-limit-regex` instead of a result (2 QT3 test cases).

## What was checked and what was not

2026-12-14, working tree after commit `1c86f63`: unit tests of `internal/xregex` and `xpath3/regex_test.go`;
QT3 (`docs/test-log.md`): in the test sets `fn/matches`, `fn/matches.re`, `fn/replace`, `fn/tokenize`,
`fn/analyze-string`, 1 317 of the 1 343 test cases run pass, the remaining 26 are the differences listed above.
The time and memory of compiling large expressions were not measured; the limits from point 4 are carried over from
goxsdgo, where they came about after a fuzzer finding (KI-15).
