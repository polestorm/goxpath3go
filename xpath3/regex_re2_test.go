//go:build !goregexgo

package xpath3

// Wariant na regexp z Go: bez odwołań wstecznych, wielkie liczniki to limit rozmiaru (ADR 0004).
var engineRegexRows = []row{
	{`matches("aa", "(a)\1")`, `error ` + CodeRegexBackReference},
	{`matches("a", "(a{1000}){1000}")`, `error ` + CodeLimitRegex},
}

// engineLimitCase: wyrażenie, które przekracza limit silnika.
const engineLimitCase = `matches("a", "((((a{10}){10}){10}){10}){10}")`

// engineLimitCode: kod błędu dla engineLimitCase.
const engineLimitCode = CodeLimitRegex
