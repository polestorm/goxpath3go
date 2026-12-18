// Package xpath3 evaluates XPath 3.1 expressions over XML documents read by goxmlgo.
//
// The package is written from the W3C recommendations: XPath 3.1, the XQuery and XPath Data Model 3.1 and
// XPath and XQuery Functions and Operators 3.1. It has its own read-only tree of the data model, atomic
// values of the built-in types of XML Schema (xs:integer and xs:decimal of any precision), sequences, maps,
// arrays and function items, a parser of the whole XPath 3.1 grammar and an interpreter with the function
// library.
//
// An expression is compiled once, in a static context (CompileOptions), and evaluated any number of times,
// from any number of goroutines, each time with a context item and a dynamic context (EvalOptions):
//
//	doc, err := xpath3.Parse(r, xpath3.ParseOptions{})
//	expr, err := xpath3.Compile(`sum(//item/@price ! xs:decimal(.))`, xpath3.CompileOptions{})
//	result, err := expr.Evaluate(ctx, doc.Root(), xpath3.EvalOptions{})
//
// The result is a Sequence of items: *Node, Atomic, *Map, *Array or *Function.
//
// # Errors
//
// Every error is an *Error. An error that the recommendations define has its W3C code ("XPST0003",
// "XPTY0004", "FOAR0001"); a condition the recommendations leave to the implementation has one of the Code
// constants of this package ("xpath3-limit-steps"). The codes never change their meaning.
//
// # Safety
//
// The package opens no files and no connections: fn:doc gets its documents from EvalOptions.Doc, and
// without it no document is available. An expression and a document are untrusted input: the nesting of an
// expression, the work of an evaluation, the length of a sequence and of a string, the depth of function
// calls and the size of a document are limited, and the context given to Evaluate cancels an evaluation.
// The default limits bound the time of an evaluation, not its memory: a caller that evaluates expressions
// from an untrusted source should lower EvalOptions.MaxSteps, MaxSequence and MaxStringLength and set
// MaxMemory, for example to 1,000,000 steps, 10,000 items, 1 MiB and 64 MiB for assertions of a schema.
//
// # XPath 2.0 and XML Schema 1.1
//
// XML Schema 1.1 uses XPath 2.0 in assertions and in the tests of type alternatives. CompileOptions.Language
// selects XPath 2.0 (LanguageXPath20) or the subset required for type alternatives
// (LanguageXSDTypeAlternative). BuildOptions.ElementRoot makes the tree that those expressions are evaluated
// on, with the validated element as its root, and Builder.SetElementType and Builder.SetAttributeType give
// nodes the types and typed values that validation determined. The variable $value of an assertion is an
// ordinary variable (CompileOptions.Variables), the xpathDefaultNamespace goes to
// CompileOptions.DefaultElementNamespace, and Expr.EvaluateBool gives the truth value of the result.
// The Builder adds exactly what it is given: whether comments, processing instructions and xsi: attributes
// belong in the tree is the validator's decision (XML Schema 1.1 leaves comments and processing instructions
// out unless the user asks for them). IsLimit tells an exceeded limit from an error of the expression.
//
// # What is not there
//
// The package validates nothing and reads no schema: a node is untyped unless the caller gives it a type
// (NodeType), an expression can name only the built-in types, and the other schema-aware features of
// XPath 3.1 are out of scope.
// fn:serialize has the output methods xml, xhtml, html, text, json and adaptive. The package opens no file and no
// connection: documents come from EvalOptions.Doc, text resources (fn:unparsed-text, fn:json-doc) from
// EvalOptions.Text, and fn:parse-xml reads no external entity.
// Regular expressions are matched in linear time by Go's regexp package, so a back-reference is an error
// (CodeRegexBackReference). Dates and times have microsecond precision and years from -250000 to 250000; the
// formatting functions know English and Polish, the calendars AD and ISO, and no timezone database.
// The Unicode Collation Algorithm is not implemented: a UCA collation falls back to codepoint order unless
// it says fallback=no.
package xpath3
