# ADR 0007: XPath 2.0 mode and typed nodes for XSD 1.1

Status: **accepted** 2026-12-15 as to direction and order (decision of the owner: "Zgoda, rób 1, 2, 3. Zrób też
przegląd, konsumentów za bardzo nie ma poza obecnym *xsd lub ew. *xml" ("Agreed, do 1, 2, 3. Also do a review;
there are hardly any consumers apart from the current *xsd or possibly *xml")). The API shape in items 4–6 is
Claude's design, to be agreed with the goxsdgo session during implementation; changes to it are appended here.

## Context

goxsdgo is to get XSD 1.1. Two of its constructs use XPath 2.0: `xs:alternative` (conditional type assignment)
and `xs:assert`, as well as the `assertion` facet. The goxsdgo session asked on 2026-12-15 whether goxpath3go would
support this. Options considered: (a) extend this package, (b) make a separate XPath 2.0 package out of it, (c) a
separate "extended XPath 3" package. The owner chose (a) in the form of options that change nothing when unused.

## What the recommendations say (own reading 2026-12-15)

XSD 1.1 Part 1 (REC 2012-04-05):

- **§3.12.4, type alternatives.** The tree is a copy of the element and its attributes (inherited ones too),
  **without children and without a parent**, built from the base infoset properties, so the nodes are **untyped**;
  the root is the element, not a document node. A dynamic error or a type error gives the result "false".
- **§3.12.6, required subset.** A processor must accept expressions from the `Test` grammar (`or`, `and`,
  parentheses, `fn:not(…)`, general comparisons `= != < <= > >=` between an attribute or a literal, optionally with
  `cast as` to a built-in type or in a constructor of a built-in type). It may support more ("may but are not
  required"). The function signatures must include `fn:not` and the constructors of built-in types; the rest is
  implementation-defined.
- **§3.13.4.1, assertions.** The element is validated without assertions, and an XDM tree is built from the
  partial PSVI: the root is the **element**, it contains attributes and descendants **with types from validation**;
  nothing outside the element is present. The variable `$value`: when the type has simple content, it is the value
  in the XDM representation with the **nearest built-in types**; otherwise the empty sequence. The result goes
  through `fn:boolean`; a dynamic error or a type error means the assertion is not satisfied.
- **§3.13.4.2, dynamic context.** Position and size 1, no available documents and collections, current date and
  timezone constant during one evaluation.
- **§3.13.6.2, static context.** XPath 1.0 compatibility mode off, static typing off, default element and type
  namespace from `xpathDefaultNamespace`, default function namespace `fn`, **in-scope types are only the built-in
  types**, codepoint collation. Assertions require the functions in the `fn` namespace and the constructors of
  built-in types (§3.13.6.1).
- XSD 1.1 Part 2 §4.3.13 (the `assertion` facet, as read by a subagent): no context item, only `$value`.

Differences of XPath 2.0 from 3.1 according to the recommendations themselves:

- XPath 3.1, appendix H.2: reserved function names (`function`, `namespace-node`, `switch`) and
  `instance of element(*, U)` for a union type U (irrelevant here: the in-scope types are only built-in ones);
- F&O 3.0, appendix F.2: in regular expressions without the `m` flag, the dot in 3.0 does not match `#xD` (in 2.0
  it did); otherwise clarifications;
- F&O 3.1, appendix G: a stricter result type of `min` and `max`, behaviour without a base URI.

The rest of the difference is what 2.0 **does not have**: syntax (`||`, `!`, `=>`, `?`, `let`, inline functions,
`f#1`, dynamic calls, maps, arrays, `Q{…}`, `namespace-node()` tests and function type tests) and the functions
added in 3.0 and 3.1.

## Decision

1. **One package, options.** No separate XPath 2.0 package and no copy of the interpreter. Whoever does not set the
   new options gets the existing behaviour; the test for this: the QT3 suite gives the same numbers.
2. **Order.** (1) stage 5 and v0.1.0 as XPath 3.1 without types from a schema; (2) stage 6: XPath 2.0 mode, the
   subset for type alternatives, the element as the root of the tree; (3) stage 7: typed nodes and `$value` for
   assertions; then a measurement of the cost of one evaluation. Stages 6 and 7 come out as v0.2.0.
3. **We do not introduce user-defined types.** An expression in XSD 1.1 cannot name a type from the schema (the
   in-scope types are the built-in types), and `$value` by definition has the nearest built-in types. The caller
   therefore gives the typed value of a node as a sequence of values of built-in types, and the annotation as a
   built-in type. This is Claude's interpretation: a value of a user-defined type and one of its nearest built-in
   type are indistinguishable in such an expression. Should a schema-aware XSLT processor become a consumer (user
   types in scope), a type description from the caller will be needed; `Type` then stays a built-in type, and the
   description is added alongside.
4. **Language version** (stage 6): `CompileOptions.Language` with the values `XPath31` (zero, default), `XPath20`
   and `XPath20TypeAlternative` (the required subset from §3.12.6). In `XPath20`, syntax and functions outside 2.0
   give a static error (`XPST0003`, `XPST0017`); the types `xs:dateTimeStamp`, `xs:yearMonthDuration` and the other
   XSD 1.1 built-ins stay, because XSD 1.1 requires their constructors. The dot in regular expressions: to be
   decided during implementation whether 2.0 mode reproduces the old behaviour; if not, the difference goes here.
5. **Element as root** (stage 6): a tree without a document node, needed by both constructs (today `Builder`
   always creates a document node). Shape to be decided: a `BuildOptions` option or a separate way to end the build.
6. **Node types** (stage 7): `Builder` gets a call that gives the current element or the last attribute a type
   annotation and a typed value (or an "element-only content" marker, for which atomization is the error
   `FOTY0012`, and `nilled`); `Node` gets accessors for the annotation and the typed value. Annotations live
   outside the node structure (in the document), so that a tree without types does not grow. What changes:
   atomization, `fn:data`, `fn:nilled`, the tests `element(*, T)` and `attribute(*, T)`.

## State after stage 6 (2026-12-15)

Done: `CompileOptions.Language` (`LanguageXPath31`, `LanguageXPath20`, `LanguageXSDTypeAlternative`), the error
code `xpath3-subset`, the table of F&O 2.0 functions taken from the signatures of the recommendation of 14 December
2010 (111 names), `qt3run -xpath20`, the element as the root of the tree (`BuildOptions.ElementRoot`, test
`TestElementRoot`).

**Stage 7 (2026-12-15):** node types from the caller: `Builder.SetElementType`, `Builder.SetAttributeType`
(attribute given by name, because `Attribute` can replace an earlier one), `NodeType` with the kind of value
(`ValueUntyped`, `ValueTyped`, `ValueAbsent`) and `Nilled`, accessors `Node.TypeAnnotation`, `TypedValue`, `Nilled`;
exported `TypeAnyType`, `TypeAnySimpleType`, `TypeUntyped`. The entries live in a map of the document, and the node
has only a bit in `flags`, so a tree without types does not grow. Tests: `TestTypedNodes`, `TestTypedNodeRefusals`,
example `ExampleBuilder_SetAttributeType`. `Builder.Copy` does not copy types. Not done: a measurement of the cost
of one assertion evaluation after this change compared with a tree without types (the benchmarks measure a tree
without types), a cheap evaluation path, a check on the XSD 1.1 test suite (belongs to goxsdgo).

The QT3 suite in 2.0 mode (test cases `XP20` and `XP20+`, `docs/results/qt3-run-2026-12-15-xpath20.tsv`, list
`testdata/qt3/known-xpath20.tsv`): **15 172 pass, 26 fail, 16 623 skipped**. The run showed differences of 2.0
from 3.1 that the appendices of the recommendations do not list; they are implemented and have the test
`TestXPath20Differences`:

- the names `function`, `namespace-node`, `switch`, `map`, `array` are not reserved in 2.0, so `function()`
  is a call of a nonexistent function (`XPST0017`), not a syntax error;
- a string or `xs:untypedAtomic` casts to `xs:QName` only when the operand is a string literal
  (`XPTY0004`, and `castable` gives false); this also applies to the constructor `xs:QName(…)`;
- `fn:string-join` accepts `xs:string*` (in 3.0 `xs:anyAtomicType*`), `fn:error` with one argument requires
  `xs:QName` (in 3.0 `xs:QName?`); these are the only changed signatures among the 2.0 functions (signatures of F&O
  of 2010 and F&O 3.1 compared with a script; `fn:collection` skipped, because the library provides no collections).

Known differences of 2.0 mode that we do not implement:

- the dot in a regular expression does not match `#xD` (3.0 behaviour); in 2.0 it did;
- converting `xs:untypedAtomic` to `xs:QName` in a function argument raises `XPTY0117` (the code from 3.0) instead
  of `XPTY0004` (2 QT3 test cases); in XSD 1.1 every dynamic error means "false" anyway;
- the result type of `min`/`max` and the other F&O 3.x clarifications are as in 3.1.

Of the 26 failures: 20 are the same regular expressions and sequence limits as in 3.1 mode, 2 are the code
`XPTY0117`, 2 are test cases marked in the suite as `XP20+` even though they use `generate-id` and `let` (which 2.0
does not have), 2 are shared with 3.1 mode (`matches` in multi-line mode, full case mapping).

## Review of the public API (2026-12-15, commit `2e9d20c`)

Question: can items 4–6 be added after v0.1.0 without breaking the API.

| Place | State | Conclusion |
|---|---|---|
| `CompileOptions`, `EvalOptions`, `BuildOptions` | structs with the zero value as default | new fields are backward compatible |
| `Type` (`uint8`, built-in types; order outside the contract) | no user types | sufficient (item 3); the non-atomic types (`xs:untyped`, `xs:anyType`) are unexported today and must be exported in stage 7 |
| `Atomic` (opaque struct) | built-in type | no change |
| `Node` (concrete type, unexported fields) | no annotation | new methods are backward compatible |
| `Builder` | always a document node | a new option or method, backward compatible |
| `Document.Root()` | returns the document node | with the element as root it will return the element: the documentation must be widened before v0.1.0, or a separate type added; stage 6 decides |
| `Item` (sealed interface) | five kinds | no change |
| variables (`CompileOptions.Variables`, `EvalOptions.Variables`) | any `Sequence` | `$value` already works today |
| dynamic context | `Doc`, `Text` equal to `nil` mean no resources; `Now` | consistent with §3.13.4.2 without changes |

Conclusion: none of the planned changes requires breaking the API released as v0.1.0. The only place worth
clarifying before the release is the description of `Document.Root()`. Since apart from goxsdgo and possibly goxmlgo
there are no consumers (the owner, 2026-12-15), a possible incompatible fix in v0.2.0 is acceptable, but not planned.

## What was not checked

- Speed: there are no benchmarks, the cost of one evaluation of `@a lt @b` and the number of allocations are
  unknown (stage 5).
- QT3 test cases marked only `XP20`: the runner skips them today; stage 6 will run them in `XPath20` mode.
- The list of F&O 2.0 functions (the 2010 recommendation): to be taken from it in stage 6.
- The `assertion` facet in Part 2 by own reading (known from a subagent's reading).

## Trial with the validator (2026-12-15, result from the goxsdgo session)

The goxsdgo session wired in commit `1defa11` in a working copy outside its repository (goxsdgo `bb91169`, W3C XSD
suite `7bc3365c`, Apple M4) and sent the result; I did not repeat the numbers myself. XSD 1.1 test cases passing
before and after the trial: only `xs:assert` 3 → 181 of 184, the `assertion` facet 0 → 80 of 83, only
`xs:alternative` 13 → 62 of 69, alternative with `xs:error` 0 → 9 of 9, combinations 0 → 16 of 16. According to
them, none of the remaining failures comes from XPath. Measurement on a synthetic document (100 000 elements,
8.3 MB, median of 7 runs): validation without 1.1 constructs 256 ms, with `xs:alternative` 335 ms (tree building
27 ms, evaluation 25 ms), with `xs:assert` 585 ms (building 95 ms, evaluation 92 ms). Conclusions for this package:

- the API shape is sufficient: unions and lists, `EvaluateBool` and `IsLimit` needed no workarounds;
- `DefaultElementNamespace` is less well checked: expressions with `##targetNamespace`, `##local` and an explicit
  URI compile in one test case (complex002), which fails for another reason, so it does not confirm the result;
- a cheap path for alternatives is not urgent (at most about 27 ms per 100 000 elements) and is postponed;
- two pitfalls added to the documentation of `BuildOptions.ElementRoot`: the root must get all in-scope
  namespaces, and the evaluated element stays untyped (§3.13.4.1);
- a future node interface must allow the same element to be an untyped root once and a typed descendant another
  time;
- the module bumps goxmlgo at the consumer from v0.5.0 to v0.6.0.

