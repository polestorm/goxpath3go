package xpath3

import (
	"context"
	"math"
)

// Zwijanie wyrażeń stałych (XP-016). Parser liczy przy kompilacji operator, rzutowanie, wyrażenie warunkowe
// i wywołanie wybranych funkcji, gdy każdy argument jest już stałą: pojedynczą liczbą, napisem albo wartością
// logiczną. Wynik zastępuje wyrażenie tylko wtedy, gdy jest jedną taką wartością albo pustą sekwencją. Wartości
// innych typów zostają, bo ich porównania i działania mogą zależeć od strefy domyślnej z EvalOptions.Now. Błąd
// przy zwijaniu zostawia wyrażenie bez zmian: zgłosi go dopiero obliczenie, i tylko wtedy, gdy do niego dojdzie
// (np. gałąź `else`). Limity kroków i pamięci nie liczą pracy wykonanej przy kompilacji. Limit długości napisu
// działa jak bez zwijania: stała pamięta najdłuższy napis, który obliczenie sprawdziłoby po drodze (strLimit),
// i sprawdza go przy każdym obliczeniu.

// constExpr to wynik zwijania. Nie jest literalExpr: reguły, które wymagają literału w źródle (rzutowanie na
// xs:QName w XPath 2.0, podzbiór alternatyw typów XSD 1.1), widzą go jak wyrażenie.
type constExpr struct {
	v Sequence
	// strLimit: długość najdłuższego napisu, który obliczenie bez zwijania sprawdza limitem MaxStringLength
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

// foldFunctions: funkcje z przestrzeni fn liczone przy kompilacji, gdy mają argumenty (bez argumentów część
// z nich czyta element kontekstu); true i false nie mają argumentów.
var foldFunctions = map[string]bool{
	"not": true, "boolean": true, "abs": true, "ceiling": true, "floor": true, "round": true,
	"round-half-to-even": true, "string-length": true, "upper-case": true, "lower-case": true, "substring": true,
	"concat": true, "contains": true, "starts-with": true, "ends-with": true, "normalize-space": true,
	"string": true, "number": true, "translate": true, "substring-before": true, "substring-after": true,
}

// fold zwraca wyrażenie e zwinięte do stałej albo e bez zmian.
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
			// funkcja konstruktora: rzutowanie argumentu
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
			// czy obliczenie sprawdza limitem długość wyniku: to samo obliczenie z limitem o bajt krótszym
			if _, err := e.eval(foldContext(n - 1)); isCode(err, CodeLimitString) {
				k.strLimit = n
			}
		}
	}
	return k
}

// operandStrLimit: największy strLimit stałych, które są bezpośrednimi argumentami e (zwijanie idzie od dołu,
// więc głębsze stałe są już w nich policzone).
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

// foldContext: kontekst obliczenia przy kompilacji, bez elementu kontekstu, z małymi limitami.
func foldContext(maxString int) *evalCtx {
	d := &dynamic{
		ctx:          context.Background(),
		maxSteps:     1 << 16,
		nextCheck:    4096,
		maxSequence:  16,
		maxString:    maxString,
		maxCallDepth: 16,
		maxMemory:    math.MaxInt64,
		opts:         &EvalOptions{},
	}
	return &evalCtx{d: d}
}

// constValue: wartość wyrażenia znana przy kompilacji (literał albo stała), jeśli jest zwijalna.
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

// foldable: pusta sekwencja albo jedna liczba, napis lub wartość logiczna.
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
