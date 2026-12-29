//go:build stdregexp

package xpath3

import "github.com/polestorm/goxpath3go/internal/xregex"

// regexEngine names the variant of the regular expression engine in this binary.
const regexEngine = "re2"

type re2Regex struct{ re *xregex.Regexp }

// Matching is linear in the string; its cost is charged by the caller (regexArgs).
func (r re2Regex) MatchString(_ *evalCtx, s string) (bool, error) { return r.re.MatchString(s), nil }
func (r re2Regex) FindAll(_ *evalCtx, s string) ([][]int, error)  { return r.re.FindAll(s), nil }
func (r re2Regex) MatchesEmpty() (bool, error)                    { return r.re.MatchesEmpty(), nil }
func (r re2Regex) Groups() int                                    { return r.re.Groups() }
func (r re2Regex) Parent(n int) int                               { return r.re.Parent(n) }

// compileRegex compiles an XPath expression with flags.
func compileRegex(pattern, flags string) (compiledRegex, error) {
	f, ok := xregex.ParseFlags(flags)
	if !ok {
		return nil, badRegexFlags(flags)
	}
	re, err := xregex.Compile(pattern, f)
	if err != nil {
		switch err.Code {
		case xregex.CodeTooLarge:
			return nil, ownErr(CodeLimitRegex, err.Message)
		case xregex.CodeBackReference:
			return nil, ownErr(CodeRegexBackReference, err.Message)
		}
		return nil, badRegex(err.Message)
	}
	return re2Regex{re}, nil
}
