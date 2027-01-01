   The identifiers are as written in the declaration: the caller resolves the system identifier against the base
   URI of the document (XSLT 3.0, 20.4.1 wants an absolute URI). A `Builder` gets them from the caller; the first
   declaration of a name counts, as in a DTD.

   *Correction, 2026-12-30, while writing the code:* goxmlgo v0.6.0 answers `Reader.UnparsedEntityURI` only for a
   name given to it and cannot list the unparsed entities of a document, and `Parse` cannot keep the reader (it
   holds its buffers and the input). So `Parse` does not fill them yet: that waits for a method of goxmlgo that
   lists them (request to the goxmlgo session through the owner, 2026-12-30), after which `Parse` and
   `ReadDocument` take them and `go.mod` requires the new goxmlgo tag. The draft above said wrongly that no
   goxmlgo change was needed.

# ADR 0014: XSLT functions in fn, parentless nodes, the default collation, unparsed entities and budget charges

Status: **accepted** 2026-12-30 (drafted on the owner's instruction "zrób" of 2026-12-30, after the list of needs
that goxslt3go sent on 2026-12-30 following its first run of the W3C XSLT 3.0 suite on v0.3.0; accepted by the
owner's "przyjmuję ADR 0014 z Twoimi propozycjami" (I accept ADR 0014 with your proposals) of 2026-12-30, that is
with the answers given under each question below). Extends ADR 0013.
Like ADR 0013 the change only adds API, except point 7, which turns one error of ADR 0013 into a valid call; nothing
else from v0.3.0 changes meaning.

## Context

goxslt3go works today around seven gaps (its message of 2026-12-30; `goxslt3go/docs/w3c-differences.md`):

1. **XSLT functions are in the `fn` namespace** (`current`, `key`, `document`, `unparsed-entity-uri`,
   `system-property`, `regex-group`, `current-group` and others), but ADR 0013 reserves `fn` for the library, so
   goxslt3go rewrites names in the text of each expression;
2. **trees whose root is an attribute, a text node, a comment, a processing instruction or a namespace node**
   (XSLT `xsl:attribute`, `xsl:text`, `xsl:comment`… in a variable without `as` content, or in a function result):
   today it hides them under an invented element;
3. **a text node of length zero** (XDM 3.1, 6.7.1 allows one without a parent; `construct-node-034`): `Builder.Text`
   drops it;
4. **the default collation** of the static context (`[xsl:]default-collation`; 21 cases, e.g. `collations-*`,
   `choose-1204`, `choose-0107`): goxpath3go always uses the codepoint collation;
5. **unparsed entities** of a document (`unparsed-entity-uri`, `unparsed-entity-public-id`; 11 cases): `Parse` does
   not keep them, although goxmlgo v0.6.0 has `Reader.UnparsedEntityURI`;
6. **document-uri apart from the base URI** (`accessor-007`): `BuildOptions.URI` gives both, so a temporary tree that
   has a base URI also gets a `document-uri`;
7. **charging work of its own to a `Budget`** (XSLT instructions outside XPath, such as `xsl:for-each` over a large
   sequence or building result trees): today `Budget` can only be read. In addition goxsdgo (ADR 0017 of that
   project, 2026-12-30) wanted one budget per document together with a limit per assertion, which ADR 0013 point 4
   forbids (`CodeUsage`), so it now makes a budget per evaluation and adds the steps up itself.

## Decision

1. **Functions of the caller in `fn`.** `HostFunction.Name` may be in the `fn` namespace when the library has no
   function with that name and number of arguments in the chosen `Language`. Replacing a library function stays the
   error `CodeUsage`, and so does any name in `xs`, `math`, `map`, `array` or `err`. A call without a prefix
   (`current()`) finds such a function like a library one, and `HasFunction` reports it. Everything else of ADR 0013
   point 2 applies unchanged.

2. **Parentless nodes:**

       func NewNode(kind Kind, name Name, value string, opts BuildOptions) (*Node, error)

   makes one node of the kind `KindAttribute`, `KindText`, `KindComment`, `KindProcInst` or `KindNamespace`, which
   is the root of its own tree: `Parent` is nil, `Root` is the node itself, `/` from it is XPDY0050 (as with
   `BuildOptions.ElementRoot`). `name` is the name of an attribute (its `Local` may carry a prefix, `p:local`, for
   an attribute in a namespace), the target of a processing instruction (local part only, not `xml`) or the prefix
   of a namespace node (local part; empty for the default namespace); for a text node and a comment it must be
   zero. A namespace node with a prefix needs a URI. A wrong kind or name is `CodeBuild`; the value is otherwise
   taken as given, as `Builder` takes it (the caller checks the XSLT rules, such as `--` in a comment). `opts`
   gives `URI`, `BaseURI`, `Sequence` and `MaxText`. Elements and documents still come from `Builder`.
   `Builder.Copy` of such a node into a tree copies it as it copies the same kind today. Two parentless namespace
   nodes are the same node (`Same`) only when they are one value (code 2026-12-30).

3. **A text node of length zero:** `NewNode(KindText, Name{}, "", opts)` makes one. Inside a `Builder` an empty
   text stays dropped, as XDM requires for text nodes with a parent (and as the XSLT rules of constructing
   content do).

4. **The default collation:**

       // CompileOptions.DefaultCollation string // an absolute URI; empty means the codepoint collation

   It applies wherever F&O 3.1 and XPath 3.1 use the default collation: value and general comparisons of strings,
   `fn:default-collation`, and the functions whose collation argument is omitted (`compare`, `contains`,
   `starts-with`, `ends-with`, `substring-before`, `substring-after`, `index-of`, `distinct-values`, `deep-equal`,
   `min`, `max`, `sort`, `collation-key`, `contains-token`); map keys keep op:same-key, which uses no collation. A
   collation that the package does not support is the error FOCH0002 from `Compile`. Only the collations of FO-003
   exist (codepoint, `html-ascii-case-insensitive`, the UCA family with the fallback of ADR 0003); a real UCA stays
   out (`open-questions.md` point 12). With the default (codepoint) the shortcuts of ADR 0012 and XP-017 keep
   working; another collation takes the general path.

5. **Unparsed entities:**

       func (d *Document) UnparsedEntity(name string) (systemID, publicID string, ok bool)
       func (b *Builder) SetUnparsedEntity(name, systemID, publicID string) error

   `Parse` keeps the unparsed entities that goxmlgo reports (the first declaration of a name counts, as in
   goxmlgo). The identifiers are as written in the declaration: the caller resolves the system identifier against
   the base URI of the document (XSLT 3.0, 20.4.1 wants an absolute URI). A `Builder` gets them from the caller.
   No new dependency: goxmlgo v0.6.0 has what is needed.

6. **document-uri apart from the base URI:**

       // BuildOptions.BaseURI string

   When `BaseURI` is given, `fn:base-uri` of the document node (and of nodes without `xml:base` of their own) gives
   `BaseURI`, and `fn:document-uri` gives `URI`, which may then be empty (no document-uri). Without `BaseURI`
   everything stays as today (`URI` is both). `ParseOptions` gets the same field.
   Addition accepted by the owner 2027-01-01 (request of goxslt3go): `Document.BaseURI()` returns the base URI of the
   document node to Go, next to `Document.URI()`.

7. **Budget charges and limits inside a budget:**

       func (b *Budget) Charge(steps int, memory int64) error

   adds work of the caller: steps and a memory estimate in bytes (zero for none). Exceeding a limit gives the same
   error as in an evaluation (`CodeLimitSteps`, `CodeLimitMemory`; `IsLimit` true), after which the budget stays
   exhausted, as it does after an evaluation. In addition the error `CodeUsage` of ADR 0013 point 4 (limits in
   `EvalOptions` next to a `Budget`) goes away: such limits apply **to that evaluation only**, inside the budget,
   so an evaluation ends at whichever limit comes first. This is what goxsdgo needs (a limit per assertion inside a
   limit per document) and what goxslt3go can use for one expression in a transformation. Call depth stays shared.

8. **Unchanged:** the syntax tree stays private (ADR 0013 point 7); white space in element content of a DTD
   (`id-003`, `id-036`) waits for goxmlgo to report content models, and unparsed entities from `Parse` wait for
   goxmlgo to list them (one request to the goxmlgo session through the owner, 2026-12-30); a real UCA collation, external DTDs and the XPath 1.0 compatibility mode stay out.

## Order and checks

Tests first (requirements XP-022 to XP-027 in `requirements/xpath.md` and `requirements/api.md`), then the code,
point by point, each with its own test: a function in `fn` in the four places of use of ADR 0013 and the refusal to
replace a library function; each kind of parentless node with `root()`, `/`, `name()`, `string()`, `instance of`
and `Builder.Copy`; the default collation in comparisons and in each function of point 4, with the shortcuts on
and off giving the same results; unparsed entities from `Parse` and from `Builder`; `document-uri` and `base-uri`
with and without `BaseURI`; `Charge` at and past each limit and a per-evaluation limit inside a budget. After that
the QT3 suite in both modes (`-check`), the comparison (`tools/compare`) to show that the codepoint path did not get
slower, and a fuzzing campaign for the release. The release would be v0.4.0, together with the six fixes of
commit `272487d`.

## Questions to the owner

1. Points 1–7 as above, or some of them later? *All of them (2026-12-30).*
2. Point 7: drop the error `CodeUsage` for limits next to a budget (they then apply to the one evaluation), or keep
   ADR 0013 as it is and add only `Charge`? *Drop it (2026-12-30); this changes the answer to question 2 of
   ADR 0013.*
3. Point 2: one function `NewNode` for the five kinds, or one function per kind (`NewAttribute`, `NewText`…)? *One
   function `NewNode` (2026-12-30).*
4. Release as v0.4.0 after all points, or the six fixes of `272487d` first as v0.3.1? *One release, v0.4.0
   (2026-12-30).*
