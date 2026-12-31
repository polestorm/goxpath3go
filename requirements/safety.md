# Requirements: safety and resources

Status: przyjęte

Source: ADR 0001, item 10; ADR 0002. Accepted 2026-12-14 (stage 1). The default values of the limits are temporary
(`docs/adr/open-questions.md`): the time and memory budget will be set by a measurement in stage 5.

| Id | Requirement |
|---|---|
| SAFE-001 | The nesting of an expression (parentheses, predicates, arguments, constructors, sequence types) is limited by `CompileOptions.MaxDepth`; exceeding it gives `xpath3-limit-expr-depth`, not a stack overflow. |
| SAFE-002 | The work of one evaluation is counted in steps and limited by `EvalOptions.MaxSteps` (`xpath3-limit-steps`); cancellation or a deadline of the context stops the evaluation within a short time (`xpath3-canceled`, `errors.Is` sees the context error). |
| SAFE-003 | The length of a sequence is limited by `EvalOptions.MaxSequence` (`xpath3-limit-sequence`), the length of a string being built by `EvalOptions.MaxStringLength` (`xpath3-limit-string`), the nesting of function calls by `EvalOptions.MaxCallDepth` (`xpath3-limit-call-depth`); the number of digits of `xs:integer` and `xs:decimal` is limited (W3C codes `FOAR0002` and `FOCA0003`). |
| SAFE-004 | A document has a limit on the number of nodes (`xpath3-limit-nodes`) and on element nesting (`xpath3-limit-tree-depth`) in `Parse`, `ReadDocument`, `FromTree` and `Builder`; `Parse` applies the limits of the goxmlgo reader. A limit cannot be switched off: zero and a negative value mean the default value. |
| SAFE-005 | The library does not open files or connections: it does not import the system input and output packages, network packages, `reflect` or `unsafe`. |
| SAFE-006 | An expression does not reach beyond what the caller gave: `fn:doc` gets documents only from `EvalOptions.Doc` (the same URI is the same node within one evaluation), there are no collections and no environment variables. |
| SAFE-007 | Fuzzers `FuzzCompile`, `FuzzEvaluate` and `FuzzParseDocument`: any input ends with a result or an `*Error` with a code, without a panic and within the limits; evaluation is repeatable. |
| SAFE-008 | Matching a regular expression is linear in the length of the string (an engine without backtracking); an expression too large after expanding the quantifiers gives `xpath3-limit-regex`, and the results of `replace` and `tokenize` are subject to the string and sequence limits (ADR 0004). |
| SAFE-009 | The stage 4 functions do not open files or connections: text resources come only from `EvalOptions.Text`, and `parse-xml` does not read external entities (`FODC0006`); the JSON reader and the serializer are subject to the step, string and nesting limits. |
| SAFE-010 | In the default variant (goregexgo, ADR 0010; not with the build tag `stdregexp`) the work of matching a regular expression is counted against `EvalOptions.MaxSteps`; exceeding it gives `xpath3-limit-steps` (and the engine's state limit `xpath3-limit-regex`), never the answer "does not match" (ADR 0006). |
| SAFE-011 | An evaluation step covers text: every 8 bytes of a string that the expression reads or builds (arguments and result of a function, comparisons, `\|\|`, atomization of nodes) count as a step, so repeated work on a long string ends with `xpath3-limit-steps` (ADR 0008). |
| SAFE-012 | `BuildOptions.MaxText` limits the total length of text and attribute values given to the builder (code `xpath3-limit-text`); no limit by default. |
| SAFE-013 | `EvalOptions.MaxMemory` limits the memory estimate of the values created in an evaluation (sequences, strings, maps, arrays, documents from `parse-xml` and `json-to-xml`; code `xpath3-limit-memory`, ADR 0011); no limit by default; the estimate is a sum, not the state of the heap, so the same threshold gives the same result. |
| SAFE-014 | One expression has at most `MaxExprLinks` (100 000) links of chains: binary operators, path steps, predicates, calls and lookups after an expression, arrows, and the second and later clauses of `for`, `let`, `some` and `every`; exceeding it is `xpath3-limit-expr-depth` from `Compile`. Parentheses do not multiply it; a sequence and an argument list are flat and do not count. A chain just under the limit compiles and evaluates without overflowing the stack (ADR 0015). |
