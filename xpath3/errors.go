package xpath3

import (
	"errors"
	"strconv"
)

// NamespaceErrors is the namespace of the error codes that the W3C recommendations define (err:XPTY0004).
const NamespaceErrors = "http://www.w3.org/2005/xqt-errors"

// Error codes of this package. An error that the W3C recommendations define has the local name of its W3C
// code as Code ("XPST0003", "XPTY0004", "FOAR0001", …) and NamespaceErrors as Space; the codes below are for
// conditions the recommendations leave to the implementation. A code never changes its meaning; the
// catalogue is docs/errors.md.
const (
	// CodeDocument: Parse or ReadDocument could not read the document; Err holds the error of the reader.
	CodeDocument = "xpath3-document"
	// CodeBuild: a Builder was asked for something that does not give a tree of the data model, such as an
	// attribute after the children of its element.
	CodeBuild = "xpath3-build"
	// CodeSubset: the expression is outside the subset of the language that CompileOptions.Language asks
	// for (LanguageXSDTypeAlternative).
	CodeSubset = "xpath3-subset"
	// CodeUsage: a call that the API does not allow, such as a value of a Go type that is not an item.
	CodeUsage = "xpath3-usage"
	// CodeCanceled: the context passed to Evaluate was canceled or its deadline passed; Err holds the error
	// of the context.
	CodeCanceled = "xpath3-canceled"
	// CodeFunction: a function of the caller returned an error that is not an *Error; Err holds it.
	CodeFunction = "xpath3-function"
	// CodeLimitExprDepth: the expression is nested deeper than CompileOptions.MaxDepth, or has more than
	// MaxExprLinks links of chains.
	CodeLimitExprDepth = "xpath3-limit-expr-depth"
	// CodeLimitSteps: an evaluation took more steps than EvalOptions.MaxSteps.
	CodeLimitSteps = "xpath3-limit-steps"
	// CodeLimitSequence: a sequence grew beyond EvalOptions.MaxSequence.
	CodeLimitSequence = "xpath3-limit-sequence"
	// CodeLimitRegex: a regular expression is too large for the engine, or matching it
	// against the input needs more work than the engine allows.
	CodeLimitRegex = "xpath3-limit-regex"
	// CodeInternal: a defect of the package or of its regular expression engine. It should never be returned.
	CodeInternal = "xpath3-internal"
	// CodeRegexBackReference: a valid regular expression uses a back-reference, which the linear-time engine
	// does not support.
	CodeRegexBackReference = "xpath3-regex-back-reference"
	// CodeLimitMemory: the values that an evaluation created take more memory than EvalOptions.MaxMemory,
	// as the package estimates it.
	CodeLimitMemory = "xpath3-limit-memory"
	// CodeLimitString: a string built by the expression is longer than EvalOptions.MaxStringLength.
	CodeLimitString = "xpath3-limit-string"
	// CodeLimitCallDepth: function calls are nested deeper than EvalOptions.MaxCallDepth.
	CodeLimitCallDepth = "xpath3-limit-call-depth"
	// CodeLimitNodes: a document has more nodes than MaxNodes.
	CodeLimitNodes = "xpath3-limit-nodes"
	// CodeLimitText: the text nodes and attribute values of a document built by a Builder are together
	// longer than BuildOptions.MaxText.
	CodeLimitText = "xpath3-limit-text"
	// CodeLimitTreeDepth: the elements of a document are nested deeper than MaxDepth, or JSON read by
	// fn:parse-json or a value written by fn:serialize is nested deeper than DefaultMaxTreeDepth.
	CodeLimitTreeDepth = "xpath3-limit-tree-depth"
)

// Error is every error this package returns.
type Error struct {
	// Code is the local name of a W3C error code, or one of the Code constants.
	Code string
	// Space is the namespace of the error code: NamespaceErrors for the W3C codes, the namespace given to
	// fn:error for an error raised by the expression, empty for the Code constants of this package.
	Space string
	// Expr is the whole expression the error is about; empty for errors about a document.
	Expr string
	// Offset is the place in Expr, in bytes from 0; -1 when it is not known or there is no expression.
	Offset int
	// Message describes the error in English; it may change between versions.
	Message string
	// Value is the error object given to fn:error as its third argument; nil otherwise.
	Value Sequence
	// Err is the underlying error, if any: of the XML reader (CodeDocument), of the context (CodeCanceled),
	// or of a function of the caller (CodeFunction).
	Err error
}

// Unwrap returns the underlying error, so errors.Is and errors.As see it.
func (e *Error) Unwrap() error { return e.Err }

// Error returns the code, the message and, when known, the expression with the offset.
func (e *Error) Error() string {
	s := e.Code + ": " + e.Message
	if e.Expr != "" {
		s += " in " + strconv.Quote(e.Expr)
		if e.Offset >= 0 {
			s += " at offset " + strconv.Itoa(e.Offset)
		}
	}
	return s
}

// xerr makes an error with a W3C code.
func xerr(code, msg string) *Error {
	return &Error{Code: code, Space: NamespaceErrors, Offset: -1, Message: msg}
}

// ownErr makes an error with a code of the package itself.
func ownErr(code, msg string) *Error {
	return &Error{Code: code, Offset: -1, Message: msg}
}

func buildErr(code, msg string) *Error { return ownErr(code, msg) }

// IsLimit reports whether err is, or wraps, an Error for a limit of this package (one of the CodeLimit
// constants): the expression, the evaluation or the document was too large, which says nothing about whether
// the expression is right or what its result would be. A canceled context is not a limit (CodeCanceled).
func IsLimit(err error) bool {
	var e *Error
	if !errors.As(err, &e) || e.Space != "" {
		return false
	}
	switch e.Code {
	case CodeLimitExprDepth, CodeLimitSteps, CodeLimitSequence, CodeLimitRegex, CodeLimitString, CodeLimitMemory,
		CodeLimitCallDepth, CodeLimitNodes, CodeLimitText, CodeLimitTreeDepth:
		return true
	}
	return false
}
