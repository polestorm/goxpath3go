# ADR 0006: goregexgo as a regular expression engine variant

**Changed by ADR 0010** (2026-12-17): goregexgo is the default engine, Go's `regexp` is chosen by the
`stdregexp` tag. Below is the state as of 2026-12-15.

Status: **accepted** 2026-12-15 (proposal of 2026-12-14): the owner agreed that goregexgo stays
in `go.mod`, even though consumers (goxsdgo) will see it in the module list. The variant's code is behind a build tag
and without it does not reach the binary (point 3). The default engine stays `regexp` at least until v0.1.0;
the default changes only after a fuzzing campaign of goregexgo (decision of the owner of 2026-12-15 passed on by the
XSLT session, `open-questions.md` point 8). The variant needs goregexgo with the `*Steps` calls
(since commit `b884bdf` of 2026-12-14; last checked `a5f6397`). Since `1fd3de3` an engine step no longer measures
time (transitions read from a table cost as much as computed ones), so the limit is more cautious, never looser.

## Context

Decision of the owner of 2026-12-14 (`open-questions.md` point 13): regular expressions start on Go's `regexp`,
the own engine `goregexgo` is developed alongside, "na razie jako opt-in, później jako opt-out" ("opt-in for now,
opt-out later"), and the choice is made at compile time. ADR 0004 describes the `regexp` variant. The goregexgo
session reported on 2026-12-14 that the engine was ready (commit `c380d13`: the XPath 3.1 flavour, back-references,
the `fn/matches.re.xml` test set passes on the engine alone) and asked for it to be connected.

## Decisions

1. **Two variants behind one layer.** `xpath3/regex_engine.go` defines what the functions need from the
   engine (`compiledRegex`: `MatchString`, `FindAll`, `MatchesEmpty`, `Groups`, `Parent`; a match may
   return an error). `regex_re2.go` (no tag) is the existing `internal/xregex`; `regex_goregexgo.go`
   (build tag `goregexgo`) is `github.com/polestorm/goregexgo/regex`. A binary links one of them.
2. **The `regexp` variant stays the default** until goregexgo has a release and a fuzzing campaign; changing the
   default (opt-out) is a separate decision.
3. **Dependency.** goregexgo is private and without a tag, so `go.mod` does not list it yet: the variant builds
   in a Go workspace (`go.work` with `.`, `tools/qt3run` and `../goregexgo`, outside git, pointed to by
   `GOWORK`). Consequence: the default build and CI do not change, but `go mod tidy` will not pass until the module
   is available, and nobody can build the variant without a copy of goregexgo next to it. **For the owner to
   decide:** whether it stays like this until the first goregexgo tag (proposal), or `go.mod` gets a `require` with a
   pseudo-version right away (then CI needs access to the private repository). After the tag: `require` in `go.mod`
   and `go.sum` in the root directory (a deviation from "the only dependency: goxmlgo", announced in point 13).

   **Change 2026-12-15.** goregexgo is public (still without a tag), and leaving `go.mod` unchanged turned out
   to be untenable: `go mod vendor` (which `fuzzboard submit` uses) and `go mod tidy` read the files of all
   build tags and end with the error "no required module provides package", so a fuzzing campaign could not be
   submitted. `go.mod` now has `require github.com/polestorm/goregexgo` with the pseudo-version of commit
   `ea295c7` (the library code is the same as in the measured `a5f6397`), there is a `go.sum`, the `TestModule` test
   and requirement API-003 allow both dependencies. The workspace `out/go.work` is no longer needed.
   On the same day goregexgo released **v0.1.0** (signed tag on `0bf4257`, library code from `a5f6397`)
   and `go.mod` now requires `v0.1.0`; QT3 in the variant on the tag: 21 662 / 46 / 10 113, the five regular
   expression test sets 1 343 / 0 / 24. Done by Claude without a separate decision of the owner
   (point 16 of the open questions asked about the same); the owner confirmed the entry the same day.
4. **Errors of the goregexgo variant:**
   - a syntax error, an expression too large or too deeply nested: `FORX0002`. The last two are engine limits,
     not grammar errors, but QT3 (`cbcl-matches-004`, a quantifier above 2^31) expects `FORX0002` or a result;
     the `regexp` variant gives `xpath3-limit-regex` for expressions that are too large;
   - back-references work, so `xpath3-regex-back-reference` does not occur;
   - the engine does not know the answer within the work limit (`budget`): `xpath3-limit-steps` when the evaluation
     limit ran out, otherwise `xpath3-limit-regex`; never "does not match";
   - an engine defect (`internal`): a new code `xpath3-internal`.
5. **Matching work is charged to the evaluation step limit.** The engine itself bounds the work of an expression
   without back-references only by the product of the string length and 16 384 states; measured 2026-12-14 on
   goregexgo `c380d13`: `matches` with `(a?){500}a{500}b` on 100 000 characters took 16.4 s in one call (the
   `regexp` variant: 0.9 s), and the evaluation could not interrupt it. After the report goregexgo got calls with a
   step budget (`MatchStringSteps`, `FindAllSteps`), which also return the work done. The variant gives the match
   what is left of `EvalOptions.MaxSteps` (1 evaluation step = 4 engine steps), and subtracts the steps done: a long
   match ends with `xpath3-limit-steps`, the same on every machine. With the default 20 million steps the measured
   worst cases take 1.4–2.8 s (goregexgo `a5f6397`, the owner's Mac; on `a4728be` it was 2.4–4.6 s); the ratio can
   be reduced if that is too much. The engine's limit of states at one position stays and gives `xpath3-limit-regex`.
6. **Tests.** Engine-dependent rows are in `regex_re2_test.go` and `regex_goregexgo_test.go`; the rest of the tests
   is shared. `known.tsv` describes the default variant; the result of the goregexgo variant is recorded separately
   in `docs/results/`.

## Differences between the variants (QT3 `201a6e4`, 2026-12-14)

| | `regexp` (default) | `goregexgo` |
|---|---|---|
| five test sets with regular expressions (`matches`, `matches.re`, `replace`, `tokenize`, `analyze-string`) | 1 317 pass, 26 do not | 1 343 pass, 0 do not |
| whole suite | 21 636 / 72 / 10 113 | 21 662 / 46 / 10 113 |

Exactly 26 test cases differ (23 back-references, 2 huge quantifiers, 1 anchor in multi-line
mode), all in favour of goregexgo; no test case passes only in the default variant
and none hits the work limit.

## What was checked and what was not

Unit tests of both variants, the goregexgo variant also with `-race`; QT3 in both variants; 45 s of `FuzzEvaluate`
in the goregexgo variant (1 547 631 executions, no error). The speed of the variants on ordinary expressions was not
measured and there was no fuzzing campaign of the goregexgo variant.
