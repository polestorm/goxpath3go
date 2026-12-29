# ADR 0010: goregexgo as the default regular expression engine

Status: **accepted** 2026-12-17 (the owner's instruction "Rób 1..4" ("Do 1..4"), including item 4: changing the
default engine). Changes ADR 0006 item 2 (default `regexp`) and item 6 (`known.tsv` now describes the goregexgo
variant).

## Context

ADR 0006 kept Go's `regexp` as the default engine until goregexgo had a release and a fuzzing campaign; it deferred
changing the default (opt-out instead of opt-in) to a separate decision. Both conditions are met: goregexgo
released v0.1.0 (2026-12-15) and v0.2.0 (2026-12-16), each after a fuzzing campaign in its own repository.

Before the change we checked a pattern that according to the goregexgo session can be quadratic in `FindAll`
(`a.*b|a`) on a string of only `a` (`tokenize`, `replace`, `analyze-string`; 2026-12-17, Apple M4, `go test` with
a trial test, removed after the measurement):

| Engine | 10 000 characters | 100 000 characters |
|---|---|---|
| Go's `regexp` (default in v0.1.0) | 0.43–0.45 s, result | 78 s, result; the evaluation is interrupted neither by `MaxSteps` nor by the context |
| goregexgo v0.2.0 | 0.46 s, `xpath3-limit-steps` | 0.46 s, `xpath3-limit-steps` |
| goregexgo `dd5ee30` (v0.3.0 candidate, goregexgo ADR 0010 and 0011) | 3–5 ms, result | 16–27 ms, result |

`regexp` finds each match in linear time, but starts successive matches from successive positions, so the whole
`FindAll` can be quadratic; the `regexp` variant charges steps only for the length of the string, and cannot
interrupt the matching itself. Such an expression from an untrusted source can therefore occupy the processor for
hours (1 MiB string), which contradicts the package's promise that the limits bound the time of an evaluation.

## Decisions

1. **The default engine is goregexgo.** The files `regex_goregexgo.go` and `regex_goregexgo_test.go` have
   `//go:build !stdregexp`, and `regex_re2.go` and `regex_re2_test.go` `//go:build stdregexp`. The `goregexgo`
   tag no longer changes anything.
2. **Go's `regexp` stays as an opt-out** under the `stdregexp` tag: for those who want the standard library and
   trust the expressions and strings. The documentation says plainly that in this variant the matching work has
   no limit and there are no backreferences.
3. **The release with the new default waits for goregexgo v0.3.0**, which removes the quadratic `FindAll`
   (goregexgo ADR 0011). On v0.2.0 such an expression ends with a limit error instead of a result: that is safe,
   but worse than a result. After v0.3.0 is released: `go.mod` on v0.3.0, a regression test with the pattern
   `a.*b|a` on 100 000 characters (result within the default limit), a fuzzing campaign of both variants, then
   the release.
4. **Tests and CI.** `known.tsv` and `known-xpath20.tsv` describe the default variant (goregexgo); CI also runs
   the tests with the `stdregexp` tag. QT3 results of the `stdregexp` variant are recorded in `docs/results/`.
5. **Dependency.** goregexgo is now compiled in the default build. ADR 0001 ("the only dependency: goxmlgo")
   already allowed goregexgo in `go.mod` (ADR 0006 item 3); now it is a dependency in the binary too. Both are from
   the same family and have clean provenance.

## Consequences

- QT3 in the default variant (2026-12-17, working tree on `3114505` with this change, goregexgo v0.2.0):
  21 662 / 46 / 10 113 (was 21 636 / 72 / 10 113); XPath 2.0 mode: 15 187 / 11 / 16 623 (was
  15 172 / 26 / 16 623). The `stdregexp` variant unchanged compared with the old default. Raw results:
  `docs/results/qt3-run-2026-12-17*.tsv`.
- Backreferences work without a build tag.
- Speed on ordinary expressions: goregexgo v0.2.0 against `regexp` from −35% to +11% (`docs/testing.md`,
  2026-12-16); program size 17 kB smaller. The numbers in the README comparison table are repeated at the release.
- The `stdregexp` variant keeps the gap described above; we do not fix it (`regexp` cannot be interrupted), we
  only describe it.

## Change 2026-12-17: goregexgo v0.3.0

goregexgo released v0.3.0 (signed tag on `6979134`, library code from `dd5ee30`, 4 × 24 core hours of fuzzing
in its repository). The module's `go.mod` as well as `tools/qt3run` and `tools/compare` require v0.3.0. The test
`TestRegexFindAllLinear` (pattern `a.*b|a` on 100 000 characters in `tokenize`, `replace` and `analyze-string`)
passes within the default limit; on v0.2.0 it ended with `xpath3-limit-steps`. Linear `FindAll` covers strings up
to 1 MiB; longer ones take the old path, and such a pattern may end on them with `xpath3-limit-steps` (safe, but
without a result). QT3 unchanged: 21 662 / 46 / 10 113, XPath 2.0 mode 15 187 / 11 / 16 623.
