# Requirements: XPath 3.1

Status: przyjęte

Source: XML Path Language (XPath) 3.1, W3C recommendation of 21 March 2017; ADR 0001. Accepted 2026-12-14 (stage 1).
Numbers in parentheses are chapters of the recommendation.

| Id | Requirement |
|---|---|
| XP-001 | Numeric and string literals (3.1.1) and arithmetic (3.5): `+ - * div idiv mod`, unary minus, numeric type promotion, `xs:integer` and `xs:decimal` of arbitrary precision, `xs:decimal` division to 18 digits after the decimal point. |
| XP-002 | Sequences (3.4): comma, the range `to`, `union`/`|`, `intersect`, `except`; the expressions `for`, `let`, `some`, `every`, `if` (3.9–3.12); the operator `!` (3.15) and `||` (3.6). |
| XP-003 | Comparisons (3.7): value (`eq`…), general (`=`…) with casting of `xs:untypedAtomic`, node (`is`, `<<`, `>>`); `and`, `or` (3.8). |
| XP-004 | Types (3.14, 2.5): `instance of`, `cast as`, `castable as`, `treat as`, constructor functions; sequence types with kind tests, function, map and array types. |
| XP-005 | Paths (3.3): thirteen axes, name tests with wildcards and `Q{uri}local`, kind tests, predicates with the position in the direction of the axis, the abbreviations `//`, `..`, `@`; the result in document order without duplicates. |
| XP-006 | Function calls (3.1.5): library functions by name and arity, argument conversion rules (atomization, casting of `xs:untypedAtomic`, promotion), context (`position()`, `last()`, context item). |
| XP-007 | Functions as values (3.1.6–3.1.7, 3.2.2, 3.16): the reference `f#n`, an inline function with a closure, dynamic call, partial application `?`, the operator `=>`, function coercion. |
| XP-008 | Maps and arrays (3.11): the constructors `map { }`, `[ ]`, `array { }`, calling a map and an array like a function, the unary and binary operator `?` with `*`; keys compared by `op:same-key`. |
| XP-009 | External variables: names from `CompileOptions.Variables`, values from `EvalOptions.Variables`; a reference to an unknown variable is the static error `XPST0008`. |
| XP-010 | Errors have W3C codes: static (`XPST0003`, `XPST0008`, `XPST0017`, `XPST0051`, `XPST0081`) at compilation, type (`XPTY0004`, `XPTY0019`, `XPTY0020`) and dynamic (`XPDY0002`, `XPDY0050`, `FO*`) at evaluation. |
| XP-011 | The `namespace` axis is a static option (`CompileOptions.NamespaceAxis`): supported by default; when switched off, an expression with the `namespace` axis or with the test `namespace-node()` without an axis gives `XPST0010`. |
| XP-012 | `CompileOptions.Language` equal to `LanguageXPath20` gives XPath 2.0: syntax added in 3.0 and 3.1 is the error `XPST0003`, a function outside F&O 2.0 (of 2010) the error `XPST0017`; the built-in XSD 1.1 types and their constructors stay (ADR 0007). |
| XP-013 | `LanguageXSDTypeAlternative` accepts only the required XPath subset of XSD 1.1 part 1 §3.12.6; an XPath 2.0 expression outside the subset gives `xpath3-subset`. |
| XP-014 | The abbreviation `E//T[P]` without a positional predicate is evaluated as one step of the `descendant` axis (`E/descendant::T[P]`), with the same result as the full form `E/descendant-or-self::node()/child::T[P]` (3.3.5); a predicate that can yield a number or calls `position()` or `last()` keeps the full form. Stage 9 of the roadmap, 2026-12-18. |
| XP-015 | The predicate `[last()]` (a call of `fn:last` without arguments) selects the last item of the sequence without evaluating the predicate for every item, with the same result as `[position() = last()]`, also on reverse axes (position in the direction of the axis). Stage 9 of the roadmap, 2026-12-20. |
| XP-016 | Constant expressions (arithmetic operators, comparisons, `and`, `or`, `||`, casting, constructors, `if` with a constant condition and selected F&O functions on constant numbers, strings and booleans) are evaluated at compilation, with the same result and error code as without folding; an error leaves the expression to be evaluated; the string length limit works as without folding; values of other types (dates, times) are not folded, because they depend on the implicit timezone. In the subset for XSD 1.1 type alternatives there is no folding. Stage 9 of the roadmap, 2026-12-20. |
| XP-017 | A general comparison, `and` and `or` in a predicate and in a condition are evaluated without building the result sequence, and the operand `@name` of a general comparison takes the attribute directly from the context node; the result, the error code, the number of steps and the memory estimate are as without the shortcut. Stage 9 of the roadmap, 2026-12-27. |
| XP-018 | Functions of the caller (`CompileOptions.Functions`, `HostFunction`): call, `name#arity`, partial application and `function-lookup`; conversion of arguments and result to the types of the signature; the focus only for functions with `Focus`; the state of the evaluation through `Call.State`, safe with many goroutines; an error from outside the package as `CodeFunction`; a name in a library namespace or a repeated one is `CodeUsage`; `HasFunction`. ADR 0013, 2026-12-29. |
| XP-019 | The sequence type as a value (`ParseSequenceType`): `Matches` like `instance of`, `Convert` by the function conversion rules (XPath 3.1, 3.1.5.2). ADR 0013, 2026-12-29. |
| XP-020 | A shared evaluation budget (`Budget`, `EvalOptions.Budget`, `Call.Evaluate`): the steps, memory estimate and call depth of several evaluations, nested ones included, add up and are under one limit; limits given next to a budget are `CodeUsage`. ADR 0013, 2026-12-29. |
| XP-021 | Maps and functions from Go (`NewMap`, `Map.Put`, `NewFunction`, `Function.Invoke`, `Call.Invoke`): values equal to those built by an expression; a repeated key in `NewMap` is `CodeUsage`. ADR 0013, 2026-12-29. |
