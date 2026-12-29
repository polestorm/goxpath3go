# Requirements

Every requirement has an identifier `PREFIX-nnn`. Tests refer to them with the comment `REQ: PREFIX-nnn`;
`TestRequirementsCovered` (`xpath3/project_test.go`) checks coverage both ways: every accepted requirement has a
test, every reference points to an existing requirement.

| Prefix | File | Scope | Status |
|---|---|---|---|
| `XP` | `xpath.md` | XPath 3.1: syntax, evaluation, sequence types | accepted (stage 1) |
| `XDM` | `model.md` | data model: `Parse`, `Builder`, `FromTree`, node properties, atomic types and casting | accepted (stage 1) |
| `FO` | `functions.md` | F&O 3.1 functions and operators, by chapter | stage 1 accepted; stages 2–4 to be written |
| `SAFE` | `safety.md` | limits, cancellation, no input and output | accepted (stage 1) |
| `API` | `api.md` | API, error codes, documentation, dependencies | accepted (stage 1) |

A file has a line `Status: szkic` (draft) or `Status: przyjęte` (accepted); the test reads these two values
literally. The line applies to the tables below it, up to the next such line.
A test is required only for accepted requirements. An identifier, once accepted, does not change its meaning; a
withdrawn requirement stays in the file with a note.

Source of the requirements: ADR 0001 and the W3C recommendations from `docs/provenance.md`; a requirement gives the
chapter number of the recommendation. Unit tests show that a requirement is implemented; the breadth of coverage
of the recommendations is measured by the QT3 suite (`tools/qt3run`, `testdata/qt3/known.tsv`), not by these tables.

Requirements `XDM-001`…`XDM-007` came from goxpathgo (`requirements/model.md` there, `MOD-001`…`MOD-007`, commit
`aed83cc`) together with the model code and its tests; `MOD-008` (XSLT 1.0 result tree fragment) was not moved.
