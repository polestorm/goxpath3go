# ADR 0013: functions of the caller, values from Go and a shared evaluation budget

Status: **accepted** 2026-12-29 (drafted on the owner's instruction "tak" of 2026-12-29; accepted by their "Tak" to
the question "Czy przyjmujesz ADR 0013 w tej postaci?", that is with the names from points 1–6 and with the error
`CodeUsage` for limits given next to a budget; code 2026-12-29). Question 3 (release together with stage 9 or
separately): together, as v0.3.0 (2026-12-29). Extends ADR 0002 (section "What is not in the API yet"). The change only adds API: nothing from
v0.2.0 changes meaning, so goxsdgo will not notice it. Translated from Polish on 2026-12-29 (owner's rule of that
day: all text in go*go repositories in English); the content did not change.

## Context

goxslt3go (ADR 0002 of that project, accepted 2026-12-28, points 7–9) needs three things from goxpath3go:

1. **functions of the caller**: `xsl:function` and the XSLT functions (`current()`, `key()`, `document()` and the
   rest). An expression must compile before the body of the function exists, because stylesheet functions call
   each other. A function must work in an ordinary call, in `name#arity`, in `function-lookup` and in a partial
   application. The Go implementation must get the `context.Context`, the focus and the state of one
   transformation, because different goroutines evaluate one `Expr` at once;
2. **one budget per transformation**: steps, memory and call depth counted together for all expressions, nested
   ones included (an expression calls a stylesheet function, which evaluates another expression). Today every
   `Evaluate` counts from zero, so a stylesheet could escape the limit by splitting the work among many
   expressions;
3. **maps and functions made from Go**: `xsl:map`, `xsl:map-entry`, sort keys, functions passed as values. Today
   the package exports only `NewArray`.

In addition goxslt3go asked (2026-12-27) for the sequence type as a value of its own (`as="element()*"`). To start
with it works around this with the expressions `$v instance of T` and `function($x as T) { $x }($v)` (their ADR
0002 point 9).

Inside the package all of this exists already: library functions are a `builtin` with a signature (`seqType`), the
call of a function item (`callItem`) converts the arguments and counts the depth, and the limits live in one
`dynamic` object per evaluation. Only the way in from outside is missing.

## Decision

1. **The sequence type as a value:**

       func ParseSequenceType(src string, opts CompileOptions) (*SequenceType, error)
       func (t *SequenceType) String() string
       func (t *SequenceType) Matches(v Sequence) bool            // instance of
       func (t *SequenceType) Convert(v Sequence) (Sequence, error) // function conversion rules, XPath 3.1 3.1.5.2

   Names in `src` are resolved by `opts.Namespaces` (and `DefaultElementNamespace` for names of elements and
   types). `Convert` gives the error XPTY0004 (or the cast error of an `xs:untypedAtomic` value), as for a function
   argument. A function in the sequence is coerced by 3.1.5.3, as it is for arguments today. `nil` as a
   `*SequenceType` in the signatures below means `item()*`.

2. **A function of the caller** in the static context:

       type HostFunction struct {
           Name   Name            // with a namespace; not fn, xs, math, map, array or err
           Params []*SequenceType // the number of arguments is len(Params)
           Result *SequenceType
           Focus  bool            // depends on the focus (e.g. key#2 of XSLT): name#arity keeps the focus
           Call   func(call *Call, args []Sequence) (Sequence, error)
       }
       // CompileOptions.Functions []HostFunction

   - A function is looked up by name and number of arguments, after the library functions: in a call, in
     `name#arity`, in a partial application and in `function-lookup`. Two functions with the same name and number
     of arguments, or a name in a reserved namespace (`fn`, `xs`, `math`, `map`, `array`, `err`), are the error
     `CodeUsage` from `Compile`. Otherwise an expression with an unknown function gives XPST0017 as today.
   - Arguments before the call and the result after it are converted to the types of the signature (XPTY0004 on
     a mismatch), like library functions.
   - `Call` is a field and not an implementation given separately, because a Go closure solves mutual recursion:
     goxslt3go builds the signatures of all functions, compiles the bodies with the same
     `CompileOptions.Functions`, and `Call` reaches the body compiled later through a pointer set after
     compilation.
   - `Call` must be safe for many goroutines at once. The state of one transformation does not live in the
     closure; it comes from the evaluation: `EvalOptions.State any`, read by `call.State()`.
   - An error from `Call`: an `*Error` passes unchanged (goxslt3go will report its own XSLT code in it, with the
     namespace `NamespaceErrors`); any other error gets the code `CodeFunction` (reserved since v0.1.0) with the
     original error in `Err`.

3. **The call context** (`*Call`, valid only while `Call` runs):

       func (c *Call) Context() context.Context
       func (c *Call) Item() Item       // nil without a focus; always nil when Focus is false
       func (c *Call) Position() int
       func (c *Call) Size() int
       func (c *Call) State() any       // the EvalOptions.State of the evaluation
       func (c *Call) Evaluate(e *Expr, item Item, opts EvalOptions) (Sequence, error)
       func (c *Call) Invoke(f Item, args []Sequence) (Sequence, error)

   `Evaluate` and `Invoke` count in the budget of the current evaluation (point 4) and start from its call depth,
   with the same `Now`, `Doc`, `Text` and `State`, unless `opts` gives them. A function without `Focus` sees no
   focus, like the body of a stylesheet function in XSLT 3.0 (there the focus is absent). goxslt3go will make
   `current()` from `State`.

4. **A shared budget:**

       func NewBudget(opts EvalOptions) *Budget // takes MaxSteps, MaxMemory, MaxCallDepth, MaxSequence, MaxStringLength
       func (b *Budget) Steps() int
       func (b *Budget) Memory() int64
       // EvalOptions.Budget *Budget

   An evaluation with a `Budget` adds its steps and memory estimate to the budget instead of its own counter, and
   its call depth continues from the state of the budget. Limits given in both places (in `EvalOptions` and in the
   budget) are the error `CodeUsage`, so that there is no doubt which one applies. A budget is not safe for many
   goroutines at once: one transformation is one goroutine (goxslt3go, ADR 0002 point 7). Without a `Budget` the
   behaviour is as today.

5. **Values from Go:**

       type MapEntry struct { Key Atomic; Value Sequence }
       func NewMap(entries []MapEntry) (*Map, error)                  // the same key twice: CodeUsage
       func (m *Map) Put(k Atomic, v Sequence) *Map                    // a new map, like map:put
       func NewFunction(name Name, params []*SequenceType, result *SequenceType,
           call func(call *Call, args []Sequence) (Sequence, error)) *Function
       func (f *Function) Invoke(ctx context.Context, args []Sequence, opts EvalOptions) (Sequence, error)

   - Keys are compared as in `map:merge` (op:same-key). A repeated key in `NewMap` is the error `CodeUsage`;
     goxslt3go checks it itself through `Get` if it wants to report XTDE3365.
   - `NewFunction` with a zero `Name` gives an anonymous function. A function from Go sees no focus (like the
     function item of an inline expression).
   - `(*Function).Invoke` calls any function item outside an evaluation (with a `Budget` in `opts` it counts in the
     shared budget); inside `Call`, `Call.Invoke` does this.

6. **Helpers:** `HasFunction(name Name, arity int, opts CompileOptions) bool` reports whether a call would compile
   (a library function in the given language version, a type constructor or a function from `opts.Functions`).
   It is useful for `function-available` of XSLT.

7. **Unchanged:** goxslt3go parses XSLT patterns itself (their ADR 0002 point 10); we do not expose the syntax tree
   (it changes with the shortcuts of ADR 0012). The XPath 1.0 compatibility mode stays postponed
   (`open-questions.md` point 11).

## Order and checks

Tests first (requirements XP-018 to XP-021 in `requirements/xpath.md`): a function of the caller in each of the four
places of use, conversion of arguments and result, compile errors, focus and `State` from two goroutines at once
(`-race`), mutual recursion through closures, the budget (the sum of the steps of two evaluations equals the steps
of one that does both; the depth limit through nested `Call.Evaluate`), maps and functions from Go compared with the
same values built by an expression. `FuzzEvaluate` gets one function of the caller and a map from Go in its context.
Then the release of v0.3.0 by the usual path (a fuzzing campaign through fuzzboard, a full comparison on the release
commit, a signed tag after the owner's approval). The goxslt3go session is told after the release.

## Rejected

- **Implementations in `EvalOptions`, signatures in `CompileOptions`**: two lists that must agree, and an error
  only at evaluation when an implementation is missing. `EvalOptions.State` gives the same (state per evaluation)
  without this flaw.
- **Signatures as text** (`Params []string`): an error in a type would show at every compilation of an expression,
  not once; `*SequenceType` is needed anyway (point 1).
- **A budget safe for many goroutines**: the cost of atomic operations at every step, and the user does not need
  it. It can be added later without changing the API.
- **Exposing the syntax tree or the parser** for XSLT patterns: it would freeze the internal form, which the
  evaluation shortcuts change.

## Questions for the owner

1. Names: `HostFunction`, `Call`, `Budget`, `SequenceType`, `NewMap`, `NewFunction`, `Invoke` — do they fit?
   *Accepted 2026-12-29.*
2. Limits given both in `EvalOptions` and in `Budget`: an error (proposed) or precedence of the budget? *An error,
   accepted 2026-12-29.*
3. Release this as v0.3.0 together with the speedups of stage 9, or separately? *Together: the owner's "tak" of
   2026-12-29 to preparing v0.3.0 with the new API and the speedups of stage 9.*
