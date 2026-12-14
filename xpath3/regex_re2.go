//go:build !goregexgo

package xpath3

import "github.com/polestorm/goxpath3go/internal/xregex"

// regexEngine nazywa wariant silnika wyrażeń regularnych w tej binarce.
const regexEngine = "re2"

type re2Regex struct{ re *xregex.Regexp }

// Dopasowanie jest liniowe względem napisu; jego koszt nalicza wywołujący (regexArgs).
func (r re2Regex) MatchString(_ *evalCtx, s string) (bool, error) { return r.re.MatchString(s), nil }
func (r re2Regex) FindAll(_ *evalCtx, s string) ([][]int, error)  { return r.re.FindAll(s), nil }
func (r re2Regex) MatchesEmpty() (bool, error)                    { return r.re.MatchesEmpty(), nil }
func (r re2Regex) Groups() int                                    { return r.re.Groups() }
func (r re2Regex) Parent(n int) int                               { return r.re.Parent(n) }

// compileRegex kompiluje wyrażenie XPath z flagami.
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
