//go:build !stdregexp

package xpath3

import (
	"errors"

	"github.com/polestorm/goregexgo/regex"
)

// regexEngine names the variant of the regular expression engine in this binary.
const regexEngine = "goregexgo"

// engineStepsPerStep: this many engine steps correspond to one step of the evaluation. Matching gets as its
// budget what remains of EvalOptions.MaxSteps and deducts the work done from it, so a long match
// ends with the error xpath3-limit-steps like any other long work. The number of engine steps depends only on
// the expression and the string, so the result does not depend on the machine. Measured 2026-12-14 on the owner's Mac: the default 20 million steps
// of evaluation are in the worst measured cases 1.4–2.8 s of matching (ADR 0006).
const engineStepsPerStep = 4

type ownRegex struct{ re *regex.Regexp }

// regexFailure translates a matching error: a limit of the engine's work is a limit of this package, the rest is its defect.
func regexFailure(err error) error {
	var e *regex.Error
	if errors.As(err, &e) && e.Code == regex.CodeBudget {
		return ownErr(CodeLimitRegex, "matching the regular expression needs more work than the engine allows: "+e.Message)
	}
	return ownErr(CodeInternal, "the regular expression engine failed: "+err.Error())
}

// budget: the engine steps that the rest of the evaluation's limit allows.
func (c *evalCtx) regexBudget() int64 {
	return int64(max(c.d.maxSteps-c.d.steps, 0)+1) * engineStepsPerStep
}

// charge deducts the engine's work from the limit of the evaluation and translates its error: when the limit of the evaluation ran out,
// the error is xpath3-limit-steps, otherwise a limit of the engine itself (states at one position).
func (c *evalCtx) regexCharge(steps int64, err error) error {
	if serr := c.step(int(steps / engineStepsPerStep)); serr != nil {
		return serr
	}
	if err != nil {
		return regexFailure(err)
	}
	return nil
}

func (r ownRegex) MatchString(c *evalCtx, s string) (bool, error) {
	ok, steps, err := r.re.MatchStringSteps(s, c.regexBudget())
	if err := c.regexCharge(steps, err); err != nil {
		return false, err
	}
	return ok, nil
}

func (r ownRegex) FindAll(c *evalCtx, s string) ([][]int, error) {
	m, steps, err := r.re.FindAllSteps(s, c.regexBudget())
	if err := c.regexCharge(steps, err); err != nil {
		return nil, err
	}
	return m, nil
}

func (r ownRegex) MatchesEmpty() (bool, error) {
	ok, err := r.re.MatchesEmpty()
	if err != nil {
		return false, regexFailure(err)
	}
	return ok, nil
}

func (r ownRegex) Groups() int      { return r.re.Groups() }
func (r ownRegex) Parent(n int) int { return r.re.Parent(n) }

// compileRegex compiles an XPath expression with flags.
func compileRegex(pattern, flags string) (compiledRegex, error) {
	f, ok := regex.ParseFlags(flags)
	if !ok {
		return nil, badRegexFlags(flags)
	}
	re, err := regex.CompileXPath(pattern, f)
	if err != nil {
		var e *regex.Error
		if errors.As(err, &e) {
			switch e.Code {
			case regex.CodeSyntax, regex.CodeTooLarge, regex.CodeTooDeep:
				// too-large and too-deep are limits of the engine, not grammar errors, but QT3 (cbcl-matches-004)
				// expects FORX0002 for a counter above the limit
				return nil, badRegex(e.Message)
			}
		}
		return nil, regexFailure(err)
	}
	return ownRegex{re}, nil
}
