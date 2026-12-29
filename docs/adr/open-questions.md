# Open questions — goxpath3go

Written down 2026-12-14 when the directory was set up (goxsltgo session). Each one is for the owner to decide; we add
the answer with a date and move the decision to an ADR.

1. **First consumer**: goxslt3go (then full XPath 3.1 before the release) or XSD 1.1 assertions in goxsdgo (then
   an earlier release with a subset: data model, types, basic functions, regular expressions)?
   *(2026-12-14, the owner: "Zgoda" ("Agreed") to goxslt3go; room for a type annotation in the node model for
   goxsdgo. ADR 0001 point 1. Closed.)*
2. **Module name**: `goxpath3go` (XPath 3.1, covers 2.0 and 3.0) — as the directory was set up; is it
   confirmed?
   *(2026-12-14, the owner: "Zgoda (xpath3)" ("Agreed (xpath3)"): module `github.com/polestorm/goxpath3go`, package
   `xpath3`. ADR 0001 point 2. Closed.)*
3. **Tree**: an own XDM tree (like `goxpathgo`) or the tree from `goxmlgo` with an overlay? Decision after reviewing
   the goxmlgo API; it affects speed and how goxslt3go builds result trees.
   *(2026-12-14, the owner: "Zgoda" ("Agreed") to an own read-only XDM tree with `Parse`, `Builder`, `FromTree`.
   ADR 0001 point 3. Closed.)*
4. **Optional features**: which of the optional features of XPath 3.1 and F&O 3.1 do we take at the start
   (higher-order functions, UCA collation, `fn:transform` — proposal: without `fn:transform` and without UCA at the
   start)?
   *(2026-12-14, the owner: "Zgoda" ("Agreed"): higher-order functions yes; no static typing, UCA, `fn:transform`
   and `fn:load-xquery-module`. ADR 0001 point 4. Closed; details of UCA and of the `namespace` axis in points 9 and
   10 below.)*
5. **Oracle**: Saxon HE as a black box (needs Java on the Mac and in CI) — consent to install it? Alternative:
   only the expected results from QT3.
   *(2026-12-14, the owner: "Zgoda" ("Agreed") to start with the QT3 expected results; Saxon HE only in stage 5,
   with separate consent to install Java. ADR 0001 point 7. Closed.)*
6. **License of the QT3 tests**: check and record in NOTICE, as in goxsltgo for xslt30-test.
   *(2026-12-14: the suite's `guide/running.html`: "The QT3 test suite is made available under the terms of the W3C
   Licenses described at: http://www.w3.org/Consortium/Legal/2008/04-testsuite-copyright". Recorded in `NOTICE`;
   we do not keep the suite in the repository, only the manifest. Closed.)*
7. **Error codes**: W3C codes (`XPTY0004` etc.) as fixed library codes — proposal in `docs/brief.md`.
   *(2026-12-14: proposal in ADR 0001 point 10; ADR 0001 accepted. Closed.)*
8. **Regular expressions: an own engine here, a shared library of the family (`goregexgo`), or translation to
   `regexp`?** The owner, 2026-12-14: "do tego jeszcze wrócimy, bo należy sprawdzić, czy już jakiegoś nie mamy
   swojego w innych projektach go*go, [i] zastanowić się, czy nie jest to biblioteka, która mogłaby być
   agnostyczna do pozostałych (goregexgo)" ("we will come back to this, because we need to check whether we already
   have one of our own in other go*go projects, [and] consider whether this is not a library that could be agnostic
   of the others (goregexgo)").

   **Survey (2026-12-14, the `go*go` directories searched):**
   - the only regular expression code in the family is `goxsdgo/internal/regex` (about 730 lines plus Unicode tables
     and range sets, ADR 0005 in goxsdgo). **It is not an engine**: it translates an XSD 1.0 expression (part 2,
     appendix F) into RE2 syntax and matches with the standard library's `regexp` package, always on the whole
     string. Its own parts are: a parser of the XSD flavour, character classes computed as range sets (class
     subtraction, `\i`, `\c`, Unicode categories and blocks), size limits after expanding quantifiers;
   - the other projects (gomermaidgo, gopdfgo, gosettingsgo, goauthgo, gopeekgo, goxmlgo) use plain
     `regexp` for their own fixed patterns; they have no matching of their own.

   **What F&O 3.1 requires beyond what goxsdgo has** (from memory, to be confirmed in F&O 5.6.1): the flags `s`, `m`,
   `i`, `x`, `q`; the anchors `^` and `$`; reluctant quantifiers (`*?`); capturing and non-capturing groups
   (`(?:…)`); **back-references in the pattern** (`\1`); matching anywhere in the string and successive
   matches (`replace`, `tokenize`, `analyze-string`). `regexp` (RE2) can do everything except back-references; it
   does not have back-references and never will.

   **Options to decide:**
   - (a) **`goregexgo`: a separate library of the family** with XSD 1.0/1.1 and XPath/F&O flavours, own matching
     (a linear-time automaton for patterns without back-references, bounded backtracking with a step limit for
     patterns with back-references), with no dependency on XML beyond the name character tables. Consumers:
     goxpath3go, goxslt3go (`xsl:analyze-string`), goxsdgo (instead of `internal/regex`, a separate decision there).
     In line with the priority "independence (own code)"; cost: another repository with the family skeleton, its own
     fuzzing and a comparison with `regexp`;
   - (b) **translation to `regexp` as in goxsdgo**, and own matching only for patterns with back-references. The
     least code and linear time for free; two paths with different behaviour in details
     (e.g. case according to F&O versus `(?i)` in RE2 — to be checked) and a dependency on the standard library's
     behaviour across Go versions;
   - (c) **an engine inside goxpath3go** (`internal/regex`), moved out to `goregexgo` only when a second consumer
     appears.

   To settle before the decision: whether `goregexgo` should also support other flavours (e.g. RE2 or ECMAScript
   syntax for gohighlightgo), because that changes the scope from "XSD and XPath" to a general library. Stages 1, 2
   and 4 do not depend on this decision.
   *(2026-12-14, the owner asks: "regex w go nie ma zabezpieczeń, które by nam się przydały? Czy jesteśmy w stanie
   napisać uniwersalną i wydajną bibliotekę regex spełniającą nasze kryteria?" ("doesn't regex in Go have safeguards
   that would be useful to us? Are we able to write a universal and efficient regex library that meets our
   criteria?") The session's answer: `regexp` has a linear-time guarantee, it lacks features (back-references, XSD
   syntax, quantifiers above 1000, program size control, a Unicode version independent of Go). An own library is
   feasible: an automaton simulated in parallel (linear time, groups) for patterns without back-references,
   backtracking with a step budget for the others; speed at the level of `regexp` is realistic, the level of RE2
   needs a lazy deterministic automaton and literal filters; XSD and XPath flavours at the start, Perl/ECMAScript is a
   separate scope; validation: differential tests and fuzzing against `regexp`, QT3 tests, the XSD test suite. The
   session's recommendation: option (a), a separate repository from the start.)*
   *(2026-12-15, the owner: "przyjmuję rekomendacje" ("I accept the recommendations"), answer passed on by the XSLT
   session: settled by point 13 and ADR 0006. The default engine stays `regexp` at least until v0.1.0; the default
   changes only after a fuzzing campaign of goregexgo. Closed.)*
9. **UCA collation without UCA**: F&O 5.3.3 requires recognizing URIs of the `http://www.w3.org/2013/collation/UCA`
   family; with `fallback=yes` (the default) another collation may be used. What do we substitute at the start: the
   codepoint collation? In QT3: 17 `simple-uca-fallback` test cases, 31 `advanced-uca-fallback`.
   *(2026-12-14, the owner: "wybierz wersję najwygodniejszą" ("choose the most convenient version"). Decision: we
   recognize the UCA family URIs; when substitution is allowed (`fallback=yes`, the default), the codepoint collation
   applies; with `fallback=no` the error `FOCH0002`. The `advanced-uca-fallback` test cases are out of scope,
   `simple-uca-fallback` to be checked by a run. Closed.)*
10. **The `namespace` axis**: deprecated since XPath 2.0 and not mandatory; do we have it (36 QT3 test cases; the
    XSLT 3.0 requirement to be checked)?
    *(2026-12-14, the owner: propose a solution, consider an option: opt-out today, opt-in later, "i czy w ogóle
    jest to potrzebne" ("and whether it is needed at all"). The session's proposal: the axis is cheap (namespace
    nodes on demand, carried over from goxpathgo) and goxslt3go needs it (`namespace::*` when copying declarations;
    the XSLT 3.0 requirement to be confirmed in the recommendation). `CompileOptions.NamespaceAxis` with three values:
    default, on, off; today default means on, the documentation announces the reversal; goxslt3go sets "on"
    explicitly; off gives `XPST0010` at compile time. **Waiting for the owner's confirmation**; stage 1 carried out
    the proposal: `CompileOptions.NamespaceAxis`, test `TestNamespaceAxisOption`, requirement XP-011, ADR 0002
    point 8. **Confirmed by the owner 2026-12-14; closed.**)*
11. **XPath 1.0 compatibility mode** (`xpath-1.0-compatibility`, 5 QT3 test cases): decision together with goxslt3go
    (stylesheets with `version="1.0"`).
    *(2026-12-14, the owner: if the compatibility mode were expensive, consider plugging in goxpathgo. The session's
    answer: the compatibility mode is a static context flag that changes a few rules in this engine (the first item
    of a sequence, arithmetic on `xs:double`, comparisons), while the expression still uses 3.1 functions and
    sequences, so goxpathgo cannot replace it; estimate a few hundred lines, without a measurement. Decision
    postponed to goxslt3go; stylesheets entirely in 1.0 are handled by goxsltgo.)*
    *(2026-12-15, the owner: "przyjmuję rekomendacje" ("I accept the recommendations"), answer passed on by the XSLT
    session: postponed to goxslt3go, the only consumer of this mode; before v0.1.0 there is nothing to do here.
    Closed in this project.)*
12. **Unicode and XSD version**: Unicode tables from Go's standard library (the version depends on the Go version) or
    our own, pinned (determinism across Go versions)? Types according to XSD 1.0 or 1.1 (F&O: implementation-
    dependent; proposal 1.1)?
    *(2026-12-14, the owner: "Nie mam zdania, choć jeśli nasze własne zapewnią determinizm, to może warto własne;
    czy to powinna być osobna biblioteka (…) np. gounicodego? Do omówienia za i przeciw" ("I have no opinion, though
    if our own ensure determinism, then maybe our own are worth it; should it be a separate library (…) e.g.
    gounicodego? Pros and cons to be discussed"). Pros: a result independent of the Go version; the standard library
    has no Unicode blocks, no normalization (NFC/NFD/NFKC/NFKD, needed by `fn:normalize-unicode`; it exists only in
    `golang.org/x/text`, that is, a foreign dependency) and no full case mappings; Unicode publishes conformance test
    files. Cons: another repository, refreshing the tables at every Unicode release, duplicating the categories of
    the standard library. Consumers: goxsdgo (has its own generated tables in `internal/regex`), goxpath3go,
    goxslt3go, possibly goregexgo, probably gomdgo (not checked). The session's leaning: a separate `gounicodego`,
    without blocking stage 1, which uses Go's `unicode` package behind an internal layer. XSD 1.0 or 1.1 types:
    stage 1 adopts 1.1.)*
    *(2026-12-15, the owner: "przyjmuję rekomendacje" ("I accept the recommendations"), answer passed on by the XSLT
    session: a separate `gounicodego`, chosen at compile time (opt-in), after v0.1.0, without blocking the release;
    types according to XSD 1.1. ADR 0009. Closed.)*
13. **Own `goregexgo` and `gounicodego` next to the Go versions** (decision of the owner of 2026-12-14, on points 8
    and 12): "Możemy dla uproszczenia początkowego rozwoju zastosować wbudowane w Go wersje i jednocześnie rozwijać
    własne *unicode i *regex (na razie jako opt-in, później jako opt-out); i dać możliwość podczas kompilacji
    zdecydowania, czy konsumentowi zależy na determinizmie, czy zmniejszeniu zależności od innych bibliotek" ("To
    simplify initial development we can use the versions built into Go and at the same time develop our own *unicode
    and *regex (opt-in for now, opt-out later); and give the option at compile time to decide whether the consumer
    cares about determinism or about fewer dependencies on other libraries"). Consequences:
    - stage 3 starts on Go's `regexp` through translation of the XSD/XPath syntax (model: `goxsdgo/internal/regex`,
      carried over deliberately), and takes the character tables from the `unicode` package; both behind a narrow
      internal layer;
    - choice of the variant at compile time: build tags (`-tags`); a binary links only the chosen variant, but
      `go.mod` lists both modules once they exist (a deviation from "the only dependency: goxmlgo", to be recorded in
      an ADR);
    - in the `regexp` variant a pattern with a back-reference gives the error `xpath3-unsupported` (RE2 does not have
      them); the QT3 test cases that need them go into `known.tsv` with that reason;
    - `goregexgo` and `gounicodego` are separate repositories of the family; when to set them up and with what scope,
      to be settled with the owner (separate sessions). **To be recorded in an ADR when stage 3 starts.**
14. **The `html` and `xhtml` serialization methods** (2026-12-14, stage 4, ADR 0005 point 17): `fn:serialize` has
    the methods `xml`, `text`, `json` and `adaptive`; `html` and `xhtml` give `SEPM0016` for now. Add them here
    before the release (ADR 0001 point 5 speaks of serialization "to the extent of `fn:serialize`", and goxslt3go
    will need them for `xsl:output`), or leave them for goxslt3go? Proposal: here, at the start of stage 5, because it
    is the same function.
    *(2026-12-14, the owner: "zgoda" ("agreed"): we add them here, before stage 5. Closed.)*
15. **External entities in `parse-xml` as an option** (2026-12-14, the owner when accepting ADR 0005: "parse-xml
    czytające [encje] zewnętrzne można by wprowadzić jako opt-in" ("parse-xml reading external [entities] could be
    introduced as opt-in")). By default the error `FODC0006` stays. The shape to settle: a function of the caller
    that gives the octets of the entity with a given URI (like `EvalOptions.Text`), which also needs such a
    capability in the goxmlgo reader (a request to its session).
    *(2026-12-15, the owner: "przyjmuję rekomendacje" ("I accept the recommendations"), answer passed on by the XSLT
    session: after v0.1.0, in the shape described above; by default `FODC0006` stays. ADR 0005, addendum at the end.
    Closed.)*
16. **Dependency on goregexgo** (2026-12-14, ADR 0006 point 3): the engine variant behind the `goregexgo` tag builds
    today only in a Go workspace with a copy of `../goregexgo`; `go.mod` does not list it. Leave it like this until
    the first goregexgo tag (proposal), or add a `require` with a pseudo-version now?
    **Settled 2026-12-15:** the owner agreed that the entry in `go.mod` stays.
    **State 2026-12-15:** goregexgo released v0.1.0 and `go.mod` requires that tag (ADR 0006 point 3, "Change
    2026-12-15"); without the `require`, neither `go mod vendor` nor `fuzzboard submit` worked.
17. **Memory budget of one evaluation** (2026-12-15, ADR 0008 point 4): with the default values the time is
    bounded to about 1.5 s, but the heap reaches 0.3 GB for a sequence of a million numbers and 0.9 GB for `map:merge`
    of a million maps. Options: (a) keep the default values and document lower ones for untrusted expressions (the
    current state, proposal); (b) lower the default `MaxSequence` (e.g. to 100 000; 7 QT3 test cases already fail
    today because of the limit of a million, there would be more); (c) add a counter of total memory (`MaxMemory`),
    which requires accounting at every allocation of sequences, maps and strings; (d) shrink the atomic value (today
    about 72 bytes plus the interface), which lowers memory several times, but is a large change of the model.
    *(2026-12-15, the owner: "przyjmuję rekomendacje" ("I accept the recommendations"), answer passed on by the XSLT
    session: option (a) for v0.1.0; option (c) `MaxMemory` to be considered after v0.1.0, because security is the
    family's first priority. ADR 0008 point 4. Closed.)*
    *(2026-12-18: option (c) done in stage 9, ADR 0011: `EvalOptions.MaxMemory`, no limit by default.)*
18. **Unicode version with a newer Go** (2026-12-15): after the repository went public, CI ran for the first time and
    showed that Go "stable" has Unicode 17.0.0, while our tables (normalization in `internal/xnorm`, blocks in
    `internal/xregex`) are from 15.0.0, like Go 1.26. The version tests required equality and failed. Changed by
    Claude: the tables are pinned to the Unicode version of Go 1.26 (the version from `go.mod`), and the test only
    records the difference. Consequence: normalization and blocks do not depend on the Go version, but character
    categories (`\p{L}`, case) come from the `unicode` package and with a newer Go are from a newer Unicode. To
    decide: (a) leave it like this, (b) move entirely to own tables (`gounicodego`, point 13), so that the result
    does not depend on the Go version.
    *(2026-12-15, the owner: "przyjmuję rekomendacje" ("I accept the recommendations"), answer passed on by the XSLT
    session: option (a); full determinism will come with `gounicodego` (point 12). ADR 0009. Closed.)*
