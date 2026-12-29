package xpath3

import "strconv"

// The regular expression engine is chosen at compile time (ADR 0004, ADR 0006):
//
//   - by default (since ADR 0010) our own engine github.com/polestorm/goregexgo (regex_goregexgo.go): with back-
//     references, and its work is charged to the step limit of the evaluation;
//   - with the build tag stdregexp, regexp from Go behind the internal/xregex layer (regex_re2.go): without
//     back-references and without a limit on the work of matching (FindAll can be quadratic in the string, ADR 0010).
//
// Each variant provides compileRegex and the constant regexEngine; the binary links only the chosen one.

// compiledRegex is a compiled expression. Matching gets the evaluation, to deduct its work from the
// step limit of the evaluation; it can fail (the step limit of the evaluation or a limit of the engine), and the error is then an error of this
// package, never the answer "does not match".
type compiledRegex interface {
	// MatchString says whether some substring of s matches the expression.
	MatchString(c *evalCtx, s string) (bool, error)
	// FindAll returns the successive non-overlapping matches in s: pairs of byte indexes of the whole match
	// and of the groups (−1 when a group did not take part).
	FindAll(c *evalCtx, s string) ([][]int, error)
	// MatchesEmpty says whether the expression matches the empty string (FORX0003).
	MatchesEmpty() (bool, error)
	// Groups returns the number of capturing groups.
	Groups() int
	// Parent returns the number of the group in which group n directly lies (from 1); 0 when in none.
	Parent(n int) int
}

func badRegexFlags(flags string) error {
	return xerr("FORX0001", "the flags "+strconv.Quote(flags)+" of a regular expression are not valid")
}

func badRegex(message string) error {
	return xerr("FORX0002", "invalid regular expression: "+message)
}
