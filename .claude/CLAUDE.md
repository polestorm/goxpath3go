# goxpath3go — instructions for Claude Code

Project: **XPath 3.1 in pure Go** (the XDM 3.1 data model, parser, interpreter, the F&O 3.1 function library) on
the reader and tree of `goxmlgo`. Working short name: *xpath3.

Directory created 2026-12-14 in the goxsltgo session by decision of the owner: "utwórz osobny folder pod goxpath3go i zapisz
informacje przydatne do zaplanowania i ruszenia z projektem; w osobnej sesji będę go w wolnej chwili procedował;
kiedy zostanie wykonany i przetestowany, przejdziemy do goxslt3go" ("create a separate folder for goxpath3go and
write down information useful for planning and starting the project; I will work on it in a separate session when I
have time; when it is done and tested, we will move on to goxslt3go"). Agreed earlier that day (conversation
in goxsltgo): XSLT 2.0/3.0 does **not** extend goxsltgo (it stays a 1.0 processor) and there is **no** separate *xslt2;
the order is goxpath3go first, then `../goxslt3go` (XSLT 3.0).

**State (2027-01-02):** released **v0.4.1** (signed tag; v0.4.0 of 2027-01-01, v0.3.0 of 2026-12-30, v0.2.0 of 2026-12-18, v0.1.0 of 2026-12-16), stages 1–8 and 11 done (`docs/roadmap.md`). XSD 1.1 support (ADR 0007: `CompileOptions.Language`,
`BuildOptions.ElementRoot`, `SetElementType`, `SetAttributeType`, `EvaluateBool`, `IsLimit`) has been checked by a trial
in goxsdgo, which is its consumer; decision of the owner of 2026-12-15: one package with options, without a separate
XPath 2.0 package. The regular expression engine has two variants: since 2026-12-17 goregexgo is the default, and Go's `regexp` is behind the build tag
`stdregexp` (ADR 0010 changes ADR 0006; in v0.1.0 it was the other way round); `go.mod` requires goregexgo v0.3.0 (since 2026-12-17,
linear `FindAll`). Stage 9 of the roadmap in progress: `MaxMemory` done 2026-12-18 (ADR 0011, no limit by default), faster `//` done 2026-12-18 (XP-014), `[last()]` and constant folding 2026-12-20 (XP-015, XP-016, ADR 0012), `xs:decimal` on int64 and comparisons without a sequence (XP-017) 2026-12-27; released in v0.3.0. Stage 10: the API for goxslt3go (functions of the caller, `SequenceType`, `Budget`, `NewMap`, `NewFunction`; ADR 0013) done 2026-12-29, released in v0.3.0 together with stage 9. Stage 11 (2026-12-30): six fixes from the W3C XSLT suite of goxslt3go (`272487d`) and ADR 0014 (XSLT functions in `fn`, `NewNode`, `DefaultCollation`, unparsed entities, `BaseURI`, `Budget.Charge`) and ADR 0015 (a limit on the links of chains, after a stack overflow reported by goxslt3go), released in v0.4.0 on 2027-01-01; v0.4.1 of 2027-01-02 fixes an HTML5 serialization regression (`output-0603b`) and adds `Document.BaseURI`. Unparsed entities from `Parse` and white space in DTD element content wait for goxmlgo (request through the owner). Public repository; module
`github.com/polestorm/goxpath3go`, package `xpath3`; commit and push at the owner's request. Release fuzzing campaigns
and measurements: `docs/test-log.md`. All questions in `docs/adr/open-questions.md` are closed; postponed until after v0.1.0:
external entities in `parse-xml` (item 15), `MaxMemory` (item 17), `gounicodego` (item 12, ADR 0009). Not settled:
`tools/compare/go.mod` has `go 1.26.11` (helium requires it), without a decision of the owner; the entry in the projects table of
`polestorm/README.md` (another repository).

The QT3 suite lies outside git: `go -C tools/qt3fetch run . fetch -root ../../testdata/qt3`. Before finishing work
on the code: `go test ./xpath3` and
`go -C tools/qt3run run . -root ../../testdata/qt3 -known ../../testdata/qt3/known.tsv -check` (and the same with `-xpath20 -known ../../testdata/qt3/known-xpath20.tsv` for the XPath 2.0 mode); after a change that
fixes or breaks test cases, `-update` instead of `-check`, and the new numbers go to `docs/test-log.md`
and `docs/results/` (entries are appended). `known.tsv` is written only by the tool.

Questions to the owner: `docs/adr/open-questions.md` (item 13 regular
expressions and Unicode: first the versions from Go, our own `goregexgo` and `gounicodego` alongside, selection at compile time). The starting
plan from the goxsltgo session: `docs/brief.md` (historical).

## How we work

- **the shared rules of the go*go family** are in the global `~/.claude/CLAUDE.md` and are not repeated here (directory layout,
  README, ROADIE, Go 1.26, signed tags, clean provenance, fuzzing outside the owner's Mac through `fuzzboard`,
  test log, comparisons with competitors);
- the owner's priorities for the XML stack: safety, speed, independence (own code), validatability;
  size last;
- test first, then code; commit and push only at the owner's request;
- **standards over implementations**: when the oracle departs from the W3C recommendation, we follow the recommendation and record
  the difference in an ADR (as ADR 0003 in goxsltgo and goxpathgo);
- **clean provenance**: we write from the W3C recommendations (list in `docs/provenance.md`); other people's implementations of XPath 2.0/3.x
  and XQuery we **do not read** (list in `docs/provenance.md`; also the `drivers/` and `tools/` directories of the QT3 suite); they may be
  run as a black box (oracle);
- the code of `../goxmlgo`, `../goxpathgo` and `../goxsltgo` may be read (our own), but we do not edit it from here: requests go to their
  sessions.

## Deviations from the shared rules

None (so far).
