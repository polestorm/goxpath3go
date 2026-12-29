# ADR 0008: limits after measurement, a step covers text

Status: **accepted in the part about time** (stage 5 commissioned by the owner 2026-12-15, the choice of details
left to the implementer, as in goxpathgo ADR 0004); **the part about memory (item 4) accepted** 2026-12-15 (variant
(a) from `open-questions.md` item 17, the owner's answer passed on by the XSLT session). Complements ADR 0002 item 6, whose values were provisional. The limit on total memory (`MaxMemory`) was added by ADR 0011
(2026-12-18).

## Decision

1. **A step covers text.** Every 8 bytes of a string that the evaluation reads or builds counts as one step:
   arguments and result of a library function and of a function item, operands of a value comparison and of a
   general comparison (the shorter of the two strings), the result of `||`, strings produced by atomizing nodes. In
   a sequence longer than 64 items, every 64 items are additionally a step (pays for scanning the sequence). Reason:
   before the change a string function cost one step regardless of the length of the string, so on a 1 MiB string
   a step of `upper-case` took 0.77 ms, and of `encode-for-uri` 0.96 ms; with a string at the length limit (16 MiB)
   and 20 million steps, an evaluation could take arbitrarily long.
2. **Matching a regular expression** costs a step per 4 bytes of the string (it was 16); the measured 310 ns per
   step for `(a|b|c)*d$` on 1 MiB dropped to 50 ns.
3. **Calling a function item** costs 4 steps (it was 1): recursion cost 123 ns per step.
4. **The default values stay** (`MaxSteps` 20 000 000, `MaxSequence` 1 000 000, `MaxStringLength` 16 MiB,
   `MaxCallDepth` 512, `MaxDepth` 256, nodes 2 000 000, tree depth 512). They give **time up to about 1.5 s**
   on the reference hardware, but **memory up to about 0.9 GB**, because a sequence item is an atomic value in an
   interface (about 100 bytes), and the limit applies to one sequence, not to the total. That is more than the
   64 MB budget of goxpathgo, where an item of a node-set is a pointer. A caller who evaluates untrusted expressions
   (an XSD 1.1 validator) should set the limits lower; the recommendation for assertions: `MaxSteps` 1 000 000,
   `MaxSequence` 10 000, `MaxStringLength` 1 MiB. A limit on total memory (`MaxMemory`) is to be considered after
   v0.1.0.

## Measurement

`TestLimitBudget` (`xpath3/budget_test.go`, by hand: `GOXPATH3GO_BUDGET=1 go test -count=1 -run TestLimitBudget
-v ./xpath3`), 2026-12-15, working tree after commit `2e9d20c`, Apple M4 (MacBook Air), Go 1.26, default values
of the limits. 61 expressions chosen so that a step is as expensive as possible or memory as large as possible
(loops, sequences of a million items, arbitrary-precision numbers, string functions on a 1 MiB string, regular
expressions, maps, arrays, JSON, axes on a document of 5000 entries, formatting, recursion). Raw result:
`docs/results/budget-2026-12-15.txt`.

| What | Before the change | After the change |
|---|---|---|
| longest evaluation | 2.46 s (double recursion, step limit) | 1.39 s (`some` over two ranges, step limit) |
| most expensive step with over a million steps | 310 ns (`matches` on 1 MiB), 176 ns (`map:merge`) | 169 ns (`map:merge` of a million maps), 145 ns (`1 div 3` as `xs:decimal`) |
| step of a string function on 1 MiB | up to 0.96 ms | 0.2–9 ns (step limit after about 150 calls) |
| typical step | 10–70 ns | 10–70 ns |
| largest heap | 923 MB (`map:merge` of a million maps) | 874 MB (the same) |
| heap with a sequence of a million numbers | 150–330 MB | 150–330 MB |

The QT3 suite after the change: 21 636 / 72 / 10 113, no difference (no test case hits the step limit because of
it). Test: `TestTextCountsAsSteps` (SAFE-011).

## What the limits do not cover

- **Memory in total.** The sequence and string limits apply to one value; an evaluation can hold several at once
  (item 4). The step limit ends it after about 1.5 s, but peak memory by then reaches hundreds of megabytes.
- **The cost of the document.** The document is given by the caller; `parse-xml` is subject to the node and reader
  limits.
- **Hardware slower than the reference**: time grows proportionally; the caller has `context.Context`.
- **The goregexgo variant**: its engine steps are deducted from `MaxSteps` with a separate conversion factor
  (ADR 0006); the worst measured cases 1.4–2.8 s. The measurement in this ADR concerns the default variant.

## What was not checked

The measurement is a single run on a laptop; the power state was not recorded, and other work of this
session was running in the background, so the numbers are orders of magnitude, not medians. Linux and amd64 were
not measured. The list of expressions is my choice, not a result of fuzzing: a more expensive step may exist.
