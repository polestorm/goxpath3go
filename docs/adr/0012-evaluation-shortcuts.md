# ADR 0012: simple evaluation shortcuts (`//`, `[last()]`, constant expressions at compile time, comparisons without sequences)

Status: **accepted** 2026-12-20 (stage 9 of the roadmap, the owner's instruction "zgoda na te kroki" ("agreed to
these steps") of 2026-12-18 and "kontynuuj" ("continue") of 2026-12-20; details left to the implementer, as in
ADR 0008 and 0011).

## Context

goxpath3go is an interpreter that walks the expression tree, without an optimizer. The comparison of 2026-12-17
(`docs/testing.md`) showed three places where it loses for no reason arising from the recommendation: `//name`
(about 9 times slower than knroy/go-xml), `[last()]` (about 4 times slower than speedata/goxpath) and constant
expressions (computed anew at every evaluation, e.g. `$value le 10 * 1000` in an XSD 1.1 assertion). The roadmap
(stage 9) lists a faster `//` and constant folding.

## Decision

1. **`E//T[P]` is `E/descendant::T[P]`** when the step after `//` is a step on the `child` axis and no predicate
   can depend on position: the value of the predicate is certainly not a number (comparison, `and`/`or`,
   `instance of`, axis step, path ending in an axis step, function returning `xs:boolean`) and the predicate does
   not call `position()` or `last()` for its own focus. Justification of the equivalence: recommendation 3.3.5
   defines `//` through `descendant-or-self::node()/`; every descendant of a node is a child of exactly one node of
   `descendant-or-self`, and a non-positional predicate gives the same result for a node regardless of the parent it
   was selected from. The analysis is conservative: an unknown kind of expression is treated as positional (XP-014,
   `xpath3/rewrite.go`).
2. **`[last()]` selects the last item** of the sequence without evaluating the predicate for each item, as a
   numeric constant `[n]` already did (XP-015, `filter` in `xpath3/eval.go`).
3. **Constant expressions are folded by the parser** (XP-016, `xpath3/fold.go`): arithmetic operator, comparison,
   `and`, `or`, `||`, cast, `xs:…` constructor, `if` with a constant condition and selected F&O functions, when
   every argument is a single number, string or boolean. Rules:
   - the result replaces the expression only when it is one such value or the empty sequence; dates, times
     and durations are not folded, because their comparisons depend on the default timezone from `EvalOptions.Now`;
   - an error during folding (e.g. `1 div 0`) leaves the expression unchanged, so the evaluation raises it, and
     only when it reaches it (an `if` branch, the right-hand side of `and`);
   - the constant remembers the longest string that the evaluation without folding would have checked against the
     `MaxStringLength` limit, and checks it at every evaluation, so this limit gives the same result with folding
     and without;
   - the result is a separate `constExpr` node, not a literal, so rules that require a literal in the source (cast
     to `xs:QName` in XPath 2.0) see the expression as written; in the XSD 1.1 type alternative subset
     (`LanguageXSDTypeAlternative`) there is no folding, because the subset check looks at the syntax;
   - functions without arguments that read the focus (`string()`, `number()`) are not folded; the only ones folded
     without arguments are `true()` and `false()`.
4. **The step and memory limits do not count work that the shortcuts skip or perform at compile time.** The number
   of steps and the memory estimate of the same expression may therefore be smaller than before this change; they
   are still deterministic. Work at compile time is bounded separately (65 536 steps, sequence 16, string 64 KiB
   per folding) and grows linearly with the length of the expression, which is bounded by `MaxExprDepth` and by the
   caller.
5. **General comparison, `and` and `or` give a boolean without a sequence** (XP-017, added 2026-12-27 after
   "kontynuuj, przyspiesz sumę zbiorów `|`" ("continue, speed up the union `|`")): the predicate and the condition
   (`filter`, `evalBool`) ask for it directly, a single node without a type annotation is an operand of the
   comparison without building a sequence of its values, and `@name` without a predicate takes the attribute
   directly from the context node. The measurement showed that `|` itself is cheap: the time of
   `/catalog/item[@kind = 'k1'] | /catalog/item[@kind = 'k2']` went into six memory allocations per item in the
   predicate. Unlike item 4, this shortcut **counts steps and memory exactly like the ordinary path** (the same
   calls of `step`, `checkLen`, `chargeMem` as the axis step and `evalAtomized`), because it skips nothing, it only
   does not build intermediate values.

## Verification

The tests compare the result and the error code with the result without the rewrite: for `//` the full form
`/descendant-or-self::node()/child::`, which the parser does not rewrite (45 expressions, including positional
predicates on nested elements), for `[last()]` the form `[position() = last()]`, for constants the same
compilation with folding turned off (49 expressions, string limit at five values), for comparisons the same
form with operands through `data(…)` and the predicate through `if` (22 expressions, including attributes with a
type annotation and errors), and the smallest `MaxSteps` and `MaxMemory` of 17 expressions, equal to those measured
on `6dd9ce1`. QT3 in both modes unchanged. Measurements: `docs/testing.md`, `docs/test-log.md`.

## Rejected

- **A general optimizer** (rewriting the tree in a separate pass, static type analysis): a large effort
  and the risk of a wrong equivalence, for a result that the three local rewrites already give.
- **Folding ranges and sequences** (`1 to 3`, `(1, 2)`): the result may be large, and its cost would bypass the
  sequence and memory limits of the evaluation.
- **Folding dates and times**: the result of a comparison depends on the default timezone, which only the
  evaluation provides.
