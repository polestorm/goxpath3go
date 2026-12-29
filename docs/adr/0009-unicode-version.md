# ADR 0009: Unicode and XSD version

Status: **accepted** by the owner 2026-12-15 ("przyjmuję rekomendacje" ("I accept the recommendations"), answer
passed on by the XSLT session; `open-questions.md` items 12 and 18).

## Decision

1. **The package's own tables** (normalization in `internal/xnorm`, blocks in `internal/xregex`) are pinned to the
   Unicode version of the Go given in `go.mod` (Go 1.26: Unicode 15.0.0). The tests `TestTablesVersion` and
   `TestBlocksVersion` guard this version, and only note a different version in the Go in use.
2. **Character categories and case** come from Go's `unicode` package, so with a newer Go they are from a newer
   Unicode (Go "stable" as of 2026-12-15: 17.0.0). The result of an expression that depends on them may differ
   between Go versions.
3. **Full determinism will come from a separate library `gounicodego`**, selected at build time like goregexgo
   (opt-in, item 13 of the open questions). It is created after v0.1.0 and does not block the release.
4. **Built-in types follow XSD 1.1.**

When the Go version in `go.mod` is raised, the tables are regenerated (`gentables.go`) and the version in the tests
is changed.
