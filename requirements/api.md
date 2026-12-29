# Requirements: API and errors

Status: przyjęte

Source: ADR 0001, item 9; ADR 0002. Accepted 2026-12-14 (stage 1).

| Id | Requirement |
|---|---|
| API-001 | Every accepted requirement has a test (`TestRequirementsCovered`). |
| API-002 | Errors of the library are `*Error`: a W3C code or a fixed code `xpath3-*` from `docs/errors.md`; a test checks that every `Code*` constant is in the catalogue and the other way round. Messages in English are not part of the contract. |
| API-003 | The module builds with `CGO_ENABLED=0`; the dependencies are `goxmlgo` and `goregexgo` (the default regular expression engine since ADR 0010; the build tag `stdregexp` selects Go's `regexp`); `go.mod` has `go 1.26`. |
| API-004 | Every exported identifier has a doc comment in English; the main way of use has an `Example`. |
| API-006 | A compiled expression can be evaluated concurrently. |
| API-007 | `EvalOptions.Now` gives the current instant and the implicit timezone; within one evaluation `current-dateTime()` has one value; without `Now` the implicit timezone is UTC (ADR 0003). |
| API-008 | `CompileOptions.DecimalFormats` gives the decimal formats for `format-number`; the unnamed format is always present; an invalid format is `xpath3-usage` at `Compile`. |
| API-009 | `EvalOptions.Text` gives text resources (`TextResource`: octets, encoding and media type known from outside); without it no resource is available. |
| API-010 | `IsLimit(err)` recognises the package's limit errors (not context cancellation); `EffectiveBoolean` and `Expr.EvaluateBool` give the effective boolean value of the result (FORG0006 when there is none). |
| API-011 | `EvalOptions.EmptyDefaultCollection` gives the empty sequence from `collection()` and `uri-collection()` without an argument or with `()`, as XSD 1.1 requires (part 1, 3.13.4.1, items 9–10); a collection with a URI stays `FODC0002`. Request of the goxsdgo session of 2026-12-16 (test case CTA/cta0022). |
