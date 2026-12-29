package xpath3

import (
	"context"
	"math"
)

// Constant folding (XP-016). The parser computes at compile time an operator, a cast, a conditional expression
// and a call of selected functions when every argument is already a constant: a single number, a string or a
// boolean. The result replaces the expression only when it is one such value or the empty sequence. Values of
// other types stay, because their comparisons and operations may depend on the default time zone from
// EvalOptions.Now. An error in folding leaves the expression unchanged: only the evaluation reports it, and only
// when it reaches it (e.g. an `else` branch). The step and memory limits do not count work done at compile time.
// The string length limit works as without folding: the constant remembers the longest string that the
// evaluation would check on the way (strLimit), and checks it at every evaluation.

// constExpr is the result of folding. It is not a literalExpr: rules that require a literal in the source (a cast to
// xs:QName in XPath 2.0, the subset of XSD 1.1 type alternatives) see it as an expression.
type constExpr struct {
	v Sequence
	// strLimit: the length of the longest string that the evaluation without folding checks against MaxStringLength
	strLimit int
}

func (e *constExpr) eval(c *evalCtx) (Sequence, error) {
	if e.strLimit > 0 {
		if err := c.checkString(e.strLimit); err != nil {
			return nil, err
		}
	}
	return e.v, nil
}

// foldFunctions: functions from the fn namespace computed at compile time when they have arguments (without
// arguments some of them read the context item); true and false have no arguments.
var foldFunctions = map[string]bool{
	"not": true, "boolean": true, "abs": true, "ceiling": true, "floor": true, "round": true,
	"round-half-to-even": true, "string-length": true, "upper-case": true, "lower-case": true, "substring": true,
	"concat": true, "contains": true, "starts-with": true, "ends-with": true, "normalize-space": true,
	"string": true, "number": true, "translate": true, "substring-before": true, "substring-after": true,
}

// fold returns the expression e folded to a constant, or e unchanged.
func (p *parser) fold(e expr) expr {
	if !p.folding {
		return e
	}
	switch x := e.(type) {
	case *ifExpr:
		v, ok := constValue(x.cond)
		if !ok {
			return e
		}
		b, xe := ebv(v)
		if xe != nil {
			return e
		}
		if b {
			return x.then
		}
		return x.els
	case *arithExpr:
		if !constOperands(x.l, x.r) {
			return e
		}
	case *unaryExpr:
		if !constOperands(x.e) {
			return e
		}
	case *valueCmp:
		if !constOperands(x.l, x.r) {
			return e
		}
	case *generalCmp:
		if !constOperands(x.l, x.r) {
			return e
		}
	case *logicExpr:
		if !constOperands(x.l, x.r) {
			return e
		}
	case *concatExpr:
		if !constOperands(x.l, x.r) {
			return e
		}
	case *castExpr:
		if !constOperands(x.e) || !foldType(x.typ) {
			return e
		}
	case *callExpr:
		name := x.f.name
		if name.Space == NamespaceXS {
			// a constructor function: a cast of the argument
			if len(x.args) != 1 || !constOperands(x.args...) || x.f.ret.kind != ikAtomic || !foldType(x.f.ret.atomic) {
				return e
			}
			break
		}
		if name.Space != NamespaceFn {
			return e
		}
		if len(x.args) == 0 {
			if name.Local != "true" && name.Local != "false" {
				return e
			}
		} else if !foldFunctions[name.Local] || !constOperands(x.args...) {
			return e
		}
	default:
		return e
	}
	const maxString = 1 << 16
	v, err := e.eval(foldContext(maxString))
	if err != nil || !foldable(v) {
		return e
	}
	k := &constExpr{v: v, strLimit: operandStrLimit(e)}
	if len(v) == 1 {
		if n := len(v[0].(Atomic).s); n > k.strLimit && v[0].(Atomic).typ.primitive() == TypeString {
			// whether the evaluation checks the result length against the limit: the same evaluation, limit one byte shorter
			if _, err := e.eval(foldContext(n - 1)); isCode(err, CodeLimitString) {
				k.strLimit = n
			}
		}
	}
	return k
}

// operandStrLimit: the largest strLimit of the constants that are direct arguments of e (folding goes bottom up,
// so deeper constants are already counted in them).
func operandStrLimit(e expr) int {
	var ops []expr
	switch x := e.(type) {
	case *arithExpr:
		ops = []expr{x.l, x.r}
	case *unaryExpr:
		ops = []expr{x.e}
	case *valueCmp:
		ops = []expr{x.l, x.r}
	case *generalCmp:
		ops = []expr{x.l, x.r}
	case *logicExpr:
		ops = []expr{x.l, x.r}
	case *concatExpr:
		ops = []expr{x.l, x.r}
	case *castExpr:
		ops = []expr{x.e}
	case *callExpr:
		ops = x.args
	}
	n := 0
	for _, o := range ops {
		if k, ok := o.(*constExpr); ok {
			n = max(n, k.strLimit)
		}
	}
	return n
}

// foldContext: the evaluation context at compile time, without a context item, with small limits.
func foldContext(maxString int) *evalCtx {
	d := &dynamic{
		counters: &counters{
			maxSteps:     1 << 16,
			nextCheck:    4096,
			maxSequence:  16,
			maxString:    maxString,
			maxCallDepth: 16,
			maxMemory:    math.MaxInt64,
		},
		ctx: context.Background(),
	}
	return &evalCtx{d: d}
}

// constValue: the value of an expression known at compile time (a literal or a constant), if it is foldable.
func constValue(e expr) (Sequence, bool) {
	var v Sequence
	switch x := e.(type) {
	case *literalExpr:
		v = x.v
	case *constExpr:
		v = x.v
	default:
		return nil, false
	}
	return v, foldable(v)
}

func constOperands(es ...expr) bool {
	for _, e := range es {
		if _, ok := constValue(e); !ok {
			return false
		}
	}
	return true
}

// foldable: the empty sequence or one number, string or boolean.
func foldable(v Sequence) bool {
	switch len(v) {
	case 0:
		return true
	case 1:
		a, ok := v[0].(Atomic)
		return ok && foldType(a.typ)
	}
	return false
}

func foldType(t Type) bool {
	p := t.primitive()
	return t.isNumeric() || p == TypeString || p == TypeBoolean
}

func isCode(err error, c string) bool {
	x, ok := err.(*Error)
	return ok && x.Code == c
}
