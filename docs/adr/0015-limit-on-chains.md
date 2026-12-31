# ADR 0015: a limit on the links of chains in one expression

Status: **accepted** 2026-12-31 by the owner, with the limit of 100 000 (a safety defect found while v0.4.0
was being prepared; the value of the limit proposed by the implementer, as in ADR 0008).

## Context

goxslt3go reported on 2026-12-31 that `"a" + strings.Repeat("|a", 5000000)` compiles and then ends the whole
process in `Evaluate` with `fatal error: stack overflow`, which `recover` cannot catch; the same with `/a`, `!1`
and `||1`. A stylesheet with such a `select` attribute of about 10 MB kills the processor. `CompileOptions.MaxDepth`
(SAFE-001, default 256) limits the nesting in the source, but a left-associative chain is flat in the source and
makes a tree as deep as it is long; evaluation recurses down that tree.

## Decision

1. **`MaxExprLinks` = 100 000** (exported constant) counts, for the whole expression, every link of a chain: a
   binary operator (`or`, `and`, `||`, `+`, `-`, `*`, `div`, `idiv`, `mod`, `|`, `union`, `intersect`, `except`,
   `!`), a `/` or `//` between path steps, a predicate, dynamic call or lookup after an expression, an arrow `=>`,
   and the second and later clauses of `for`, `let`, `some` and `every` (each makes a nested node). Exceeding it
   is `CodeLimitExprDepth` from `Compile`, the code that already means "the tree is too deep".
2. **The whole expression, not one chain**: parentheses cannot multiply the limit (a group of 100 000 links
   repeated 100 000 times would otherwise make a tree of 10^10 levels from a source within any nesting limit).
   The nesting of `MaxDepth` adds at most 256 levels on top.
3. **Flat lists do not count**: the items of a sequence `(a, b, …)`, the arguments of a call, the entries of a
   map constructor and the predicates of one axis step are kept in a slice and evaluated in a loop.
4. **Not an option**: the limit protects the process, not the caller's policy; it is far above what a written
   expression uses, and a smaller one comes from `MaxDepth` and the length of the source the caller accepts.

## Measurement (2026-12-31, Apple M4, go1.27.5)

A chain of 99 999 links of each of the 19 kinds of `TestLongChains`, compiled and evaluated with
`runtime/debug.SetMaxStack` lowered step by step: compiling needs less than 8 MB of stack for every kind;
evaluating needs at most 128 MB (`+` and `*` on `position()`, about 1.3 kB per link), 64 MB for `|`, paths and
lookups, and 32 MB or less for the rest. Go's default maximum stack of a goroutine is 1 GB, so the worst chain
uses about an eighth of it; a caller that evaluates deep inside its own recursion keeps the rest.

## Consequences

- An expression with more than 100 000 chained operators, steps or clauses no longer compiles; before, from
  about 1 million (`|`) the process could die.
- goxslt3go applies the same limit of 100 000 to its patterns.
- SAFE-014; `xpath3/chain_test.go`.
