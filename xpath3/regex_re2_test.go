//go:build stdregexp

package xpath3

// The variant on regexp from Go: no back-references, large counters hit the size limit (ADR 0004).
var engineRegexRows = []row{
	{`matches("aa", "(a)\1")`, `error ` + CodeRegexBackReference},
	{`matches("a", "(a{1000}){1000}")`, `error ` + CodeLimitRegex},
}

// engineLimitCase: an expression that exceeds the engine's limit.
const engineLimitCase = `matches("a", "((((a{10}){10}){10}){10}){10}")`

// engineLimitCode: the error code for engineLimitCase.
const engineLimitCode = CodeLimitRegex
