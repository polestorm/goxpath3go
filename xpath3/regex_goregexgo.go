//go:build goregexgo

package xpath3

import (
	"errors"

	"github.com/polestorm/goregexgo/regex"
)

// regexEngine nazywa wariant silnika wyrażeń regularnych w tej binarce.
const regexEngine = "goregexgo"

// engineStepsPerStep: tyle kroków silnika odpowiada jednemu krokowi obliczenia. Dopasowanie dostaje jako
// budżet to, co zostało z EvalOptions.MaxSteps, i odlicza od niego wykonaną pracę, więc długie dopasowanie
// kończy się błędem xpath3-limit-steps tak jak każda inna długa praca. Liczba kroków silnika zależy tylko od
// wyrażenia i napisu, więc wynik nie zależy od maszyny. Zmierzone 2026-12-14 na Macu właściciela: silnik robi
// 17–34 mln kroków na sekundę na ścieżce z licznikami, więc domyślne 20 mln kroków obliczenia to najwyżej
// ok. 5 s dopasowań (ADR 0006).
const engineStepsPerStep = 4

type ownRegex struct{ re *regex.Regexp }

// regexFailure tłumaczy błąd dopasowania: limit pracy silnika to limit tego pakietu, reszta to jego defekt.
func regexFailure(err error) error {
	var e *regex.Error
	if errors.As(err, &e) && e.Code == regex.CodeBudget {
		return ownErr(CodeLimitRegex, "matching the regular expression needs more work than the engine allows: "+e.Message)
	}
	return ownErr(CodeInternal, "the regular expression engine failed: "+err.Error())
}

// budget: kroki silnika, na które pozwala reszta limitu obliczenia.
func (c *evalCtx) regexBudget() int64 {
	return int64(max(c.d.maxSteps-c.d.steps, 0)+1) * engineStepsPerStep
}

// charge odlicza pracę silnika od limitu obliczenia i tłumaczy jego błąd: gdy skończył się limit obliczenia,
// błędem jest xpath3-limit-steps, inaczej limit samego silnika (stany na jednej pozycji).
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

// compileRegex kompiluje wyrażenie XPath z flagami.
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
				// too-large i too-deep to limity silnika, nie błędy gramatyki, ale QT3 (cbcl-matches-004)
				// oczekuje dla licznika ponad limit FORX0002
				return nil, badRegex(e.Message)
			}
		}
		return nil, regexFailure(err)
	}
	return ownRegex{re}, nil
}
