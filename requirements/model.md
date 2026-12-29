# Requirements: data model

Status: przyjęte

Source: XQuery and XPath Data Model 3.1; ADR 0001, item 3. `XDM-001`…`XDM-007` moved from goxpathgo
(`MOD-001`…`MOD-007`) together with the code and tests. Accepted 2026-12-14 (stage 1).

| Id | Requirement |
|---|---|
| XDM-001 | `Parse` and `ReadDocument` build the model directly from the tokens of `goxmlgo/xmlreader`, without an intermediate tree; the document order number is assigned when a node is appended. The result equals the model built by `FromTree` from the same document. A reader error is wrapped in `xpath3-document` and available through `errors.As`. |
| XDM-002 | `Builder` builds a document node by node, only appending at the end: text in pieces becomes one node, empty text creates no node, an attribute with the same name replaces the previous one, an attribute and a namespace declaration after children or outside an element give `xpath3-build` without breaking the build; `Copy` copies a node from another document together with the in-scope namespaces. |
| XDM-003 | `FromTree` builds the model from a `goxmlgo/xmltree` tree; every node leads to its source node (`Node.Source`). |
| XDM-004 | A node has unexported fields; methods returning slices give copies. A finished document can be read from many goroutines. |
| XDM-005 | `Before`, `Same` and `SortUnique` implement document order, also for namespace nodes created on demand; nodes of different documents are ordered by `Sequence`, and when equal by the order in which the documents were created. |
| XDM-006 | `LookupNamespace` and `InScopeNamespaces` give the in-scope namespaces of an element; `*Node` is a `NamespaceResolver` for compiling expressions written in the document. |
| XDM-007 | Identifiers for `fn:id` and `ElementByID`: attributes of type ID from the DTD, `xml:id` and the names from `ParseOptions.IDAttributes`; on a repetition the first element wins. |
| XDM-008 | Atomic values (`Atomic`) of the built-in XML Schema types other than dates and durations (stage 2): canonical form (`String`), casting (`Cast`) according to the F&O 19.1 table, type hierarchy (`Type.DerivesFrom`); a node without a schema has the typed value `xs:untypedAtomic`. |
| XDM-009 | Values of dates, times and durations (stage 2, ADR 0003): `xs:dateTime`, `xs:dateTimeStamp`, `xs:date`, `xs:time`, the `xs:g*` types, `xs:duration`, `xs:yearMonthDuration`, `xs:dayTimeDuration`; the lexical form of XSD 1.1 (year `0000`, `24:00:00`), canonical form, casts according to the F&O 19.1 table; microsecond precision, years from −250 000 to 250 000 (`FODT0001`). |
| XDM-010 | `BuildOptions.ElementRoot` gives a tree without a document node: the root is the only top-level element, without a parent; `/` in it is the error `XPDY0050`, axes do not go beyond the element (XSD 1.1 part 1 §3.12.4 and §3.13.4.1, ADR 0007). |
| XDM-011 | The caller can give an element and an attribute a type annotation and a typed value (`Builder.SetElementType`, `SetAttributeType`, `NodeType`): atomization, `fn:data`, `fn:nilled` and the tests `element(*, T)`, `attribute(*, T)` use them; an element with element-only content gives `FOTY0012` on atomization; a tree without types behaves as before (ADR 0007). |
