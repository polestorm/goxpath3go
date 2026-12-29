# ADR 0002: package API and limits

Status: **accepted** by the owner 2026-12-14 (stage 1). Describes what is in the code; the shape can be changed in
the API before v0.1.0 without compatibility costs, because there is no release yet.

## Context

ADR 0001 settled the scope, the own XDM tree, the W3C error codes and limits as part of the contract. Stage 1 had to
give this a shape in Go. The first consumer is goxslt3go, so the API has to be enough for an XSLT 3.0 processor (many
expressions per stylesheet, variables, own context), and at the same time be convenient for someone who wants to
evaluate a single expression.

## Decision

1. **Two steps: `Compile` and `Evaluate`.** `Compile(src, CompileOptions)` gives an immutable `*Expr`; everything
   the recommendation calls the static context is in `CompileOptions` (namespaces, default element namespace,
   variable names, base URI, the `namespace` axis, the nesting limit). `(*Expr).Evaluate(ctx, item,
   EvalOptions)` evaluates the expression; the dynamic context is in `EvalOptions` (variable values, position and
   size, document source, limits). One `*Expr` can be evaluated from many goroutines.
2. **Names resolved at compile time.** Prefixes, functions (name and arity) and variables are bound in
   `Compile`: static errors (`XPST…`) do not wait for evaluation, and evaluation does not look anything up by name.
   That is why external variables have to be listed in `CompileOptions.Variables`.
3. **Values.** `Sequence` is `[]Item`; `Item` is `*Node`, `Atomic`, `*Map`, `*Array` or `*Function`
   (a closed interface). `Atomic` is one struct for all atomic types: the type, and the value in the field that
   fits the type (`int64` with a switch to `*big.Int`, `xs:decimal` as an integer with a scale, `float64`,
   string). One struct instead of an interface with a type for each XSD type: fewer allocations and simpler
   comparisons at the cost of a larger sequence item (to be measured in stage 5).
4. **Types without a schema.** `Type` enumerates the built-in XML Schema types; an element node has `xs:untyped`, an
   attribute `xs:untypedAtomic`. There are no user types (ADR 0001).
5. **Errors.** Every error is an `*Error` with a W3C code or `xpath3-*` (`docs/errors.md`). Exceeding an
   implementation limit has its own code `xpath3-limit-*`, not `XPDY0130` or `FOAR0002`, so that the caller can tell
   "the expression is wrong" from "the expression is too expensive". Exception: the number of digits of `xs:integer`
   and `xs:decimal` (4096 digits) raises the W3C codes `FOAR0002` and `FOCA0003`, because the F&O recommendation
   provides them exactly for this case.
6. **Limits** (provisional values to be measured in stage 5; zero and a negative value mean the default, a limit
   cannot be switched off):

   | Limit | Option | Default | Code |
   |---|---|---|---|
   | expression nesting | `CompileOptions.MaxDepth` | 256 | `xpath3-limit-expr-depth` |
   | evaluation steps | `EvalOptions.MaxSteps` | 20 000 000 | `xpath3-limit-steps` |
   | sequence length | `EvalOptions.MaxSequence` | 1 000 000 | `xpath3-limit-sequence` |
   | length of a string being built | `EvalOptions.MaxStringLength` | 16 MiB | `xpath3-limit-string` |
   | call nesting | `EvalOptions.MaxCallDepth` | 512 | `xpath3-limit-call-depth` |
   | document nodes | `ParseOptions.MaxNodes`, `BuildOptions.MaxNodes` | 2 000 000 | `xpath3-limit-nodes` |
   | element nesting | `ParseOptions.MaxDepth`, `BuildOptions.MaxDepth` | 512 | `xpath3-limit-tree-depth` |

   Cancellation and the deadline of `context.Context` are checked together with the step limit, at most every 4096
   steps.
7. **No input and output.** `fn:doc` asks `EvalOptions.Doc`; without it no document is available. There are no
   collections, environment variables or `unparsed-text` from files. The package does not import `os`, `net`,
   `reflect`, `unsafe`.
8. **The `namespace` axis as an option** (`open-questions.md` point 10, confirmed by the owner 2026-12-14): `NamespaceAxisDefault`
   today means "supported"; `NamespaceAxisOff` gives `XPST0010`. A future change of the default will not break
   a caller that set `NamespaceAxisOn`.
9. **Collations.** Codepoints, `html-ascii-case-insensitive`, and the UCA family is substituted (the owner
   2026-12-14: "wybierz wersję najwygodniejszą" ("choose the most convenient version")): without `strength` or with
   tertiary strength, by codepoints; `fallback=no` gives `FOCH0002`. The session's choice, accepted by the owner
   2026-12-14 ("OK, nie mam zdania" ("OK, I have no opinion")): strength `primary`/`secondary` is a case-insensitive
   comparison (`strings.ToLower`), because that is what the QT3 test cases expect for `compare`, `contains`,
   `starts-with`, `ends-with`, `substring-before`/`-after` and `deep-equal` (not counted separately); diacritics are
   still distinguished, so this is an approximation, not UCA.
10. **Reproducibility.** A map remembers the order in which keys were added, `random-number-generator` depends only
    on the seed, `current-dateTime` (stage 2) will get the time from the caller. The same expression on the same data
    gives the same result, also in the order of `map:keys`.

## What is not in the API yet (to be decided before v0.1.0)

- **Functions of the caller** (`CompileOptions.Functions`): goxslt3go will need them (`current()`, `key()`,
  stylesheet functions). The code `xpath3-function` is reserved. *Done 2026-12-29: ADR 0013.*
- **Creating `*Function` and `*Map` from Go** beyond `NewArray`: today the caller cannot build a map. *Done
  2026-12-29: ADR 0013.*
- **Lazy sequences**: `1 to 10000000` takes memory at once, so the sequence limit rejects expressions that a lazy
  engine would evaluate cheaply (7 QT3 test cases in `known.tsv` with the reason `limit`). Consider a range as a
  lazy value, if a measurement in stage 5 shows it is worth it.
- **XPath 1.0 compatibility mode** (`open-questions.md` point 11): a static flag, to be done with goxslt3go.

## What was checked and what was not

- **Checked (2026-12-14):** package tests with `-race`; QT3 through `tools/qt3run` (13 589 test cases pass,
  7 385 do not, of which 7 232 are dates, regular expressions, formatting, JSON and other functions of stages 2–4;
  list in `testdata/qt3/known.tsv`); short runs of three fuzzers (`docs/test-log.md`).
- **Not checked:** the default limit values do not come from a measurement; nobody measured speed or memory;
  the API has not been used by any consumer yet; facts from the recommendation gathered by a subagent in stage 0
  (18 digits of division, collation URIs, the list of optional features) are confirmed indirectly by the QT3 tests,
  not by re-reading.
