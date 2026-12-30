package xpath3

import (
	"math"
	"math/big"
	"math/bits"
	"strings"
)

// numericRank: 1 xs:integer, 2 xs:decimal, 3 xs:float, 4 xs:double; 0 when the type is not numeric.
func numericRank(t Type) int {
	switch t.primitive() {
	case TypeDouble:
		return 4
	case TypeFloat:
		return 3
	case TypeDecimal:
		if t.isInteger() {
			return 1
		}
		return 2
	}
	return 0
}

func cmpResult(op, c int) bool {
	switch op {
	case opEq:
		return c == 0
	case opNe:
		return c != 0
	case opLt:
		return c < 0
	case opLe:
		return c <= 0
	case opGt:
		return c > 0
	}
	return c >= 0
}

func cmpFloat(op int, a, b float64) bool {
	switch op {
	case opEq:
		return a == b
	case opNe:
		return a != b
	case opLt:
		return a < b
	case opLe:
		return a <= b
	case opGt:
		return a > b
	}
	return a >= b
}

// compareNumbers returns -1, 0, 1 for integers and decimals.
func compareDecimals(a, b Atomic) int {
	if a.big == nil && b.big == nil && a.scale == 0 && b.scale == 0 {
		switch {
		case a.i < b.i:
			return -1
		case a.i > b.i:
			return 1
		}
		return 0
	}
	if r, ok := compareSmallDecimals(a, b); ok {
		return r
	}
	return a.dec().cmp(b.dec())
}

func notComparable(a, b Atomic) *Error {
	return xerr("XPTY0004", "cannot compare "+a.typ.String()+" with "+b.typ.String())
}

// compareAtomic performs a value comparison (XPath 3.1, 3.7.1) for values in which xs:untypedAtomic
// has already been converted.
func compareAtomic(op int, a, b Atomic, tz int) (bool, *Error) {
	ra, rb := numericRank(a.typ), numericRank(b.typ)
	if ra != 0 || rb != 0 {
		if ra == 0 || rb == 0 {
			return false, notComparable(a, b)
		}
		if ra <= 2 && rb <= 2 {
			return cmpResult(op, compareDecimals(a, b)), nil
		}
		fa, fb := a.Float64(), b.Float64()
		if max(ra, rb) == 3 {
			fa, fb = float64(float32(fa)), float64(float32(fb))
		}
		return cmpFloat(op, fa, fb), nil
	}
	pa, pb := a.typ.primitive(), b.typ.primitive()
	switch pa {
	case TypeString, TypeAnyURI:
		if pb != TypeString && pb != TypeAnyURI {
			return false, notComparable(a, b)
		}
		return cmpResult(op, strings.Compare(a.s, b.s)), nil
	case TypeBoolean:
		if pb != TypeBoolean {
			return false, notComparable(a, b)
		}
		return cmpResult(op, int(a.i-b.i)), nil
	case TypeQName, TypeNOTATION:
		if pb != pa || op != opEq && op != opNe {
			return false, notComparable(a, b)
		}
		qa, qb := a.qname(), b.qname()
		return (qa.space == qb.space && qa.local == qb.local) == (op == opEq), nil
	case TypeHexBinary, TypeBase64Binary:
		if pb != pa {
			return false, notComparable(a, b)
		}
		return cmpResult(op, strings.Compare(a.s, b.s)), nil
	}
	if isTemporal(pa) && isTemporal(pb) {
		return compareTemporal(op, a, b, tz)
	}
	return false, notComparable(a, b)
}

// compareCollated is compareAtomic with a collation for two strings (or xs:anyURI values); coll nil is the codepoint
// collation, which compareAtomic uses.
func compareCollated(op int, a, b Atomic, tz int, coll *collator) (bool, *Error) {
	if coll != nil {
		pa, pb := a.typ.primitive(), b.typ.primitive()
		if (pa == TypeString || pa == TypeAnyURI) && (pb == TypeString || pb == TypeAnyURI) {
			return cmpResult(op, coll.compare(a.s, b.s)), nil
		}
	}
	return compareAtomic(op, a, b, tz)
}

// generalCompare performs a general comparison of one pair (XPath 3.1, 3.7.2).
func generalCompare(op int, a, b Atomic, tz int, ns nsLookup, coll *collator) (bool, *Error) {
	ua, ub := a.typ == TypeUntypedAtomic, b.typ == TypeUntypedAtomic
	var err *Error
	switch {
	case ua && ub:
		a.typ, b.typ = TypeString, TypeString
	case ua:
		a, err = castUntypedLike(a, b, ns)
	case ub:
		b, err = castUntypedLike(b, a, ns)
	}
	if err != nil {
		return false, err
	}
	if coll == nil {
		// the codepoint collation without the extra call: compareCollated is not inlined
		return compareAtomic(op, a, b, tz)
	}
	return compareCollated(op, a, b, tz, coll)
}

// castUntypedLike casts an xs:untypedAtomic to the type of the other operand of a general comparison.
func castUntypedLike(u, other Atomic, ns nsLookup) (Atomic, *Error) {
	t := other.typ
	switch {
	case t.isNumeric():
		t = TypeDouble
	case t.DerivesFrom(TypeDayTimeDuration):
		t = TypeDayTimeDuration
	case t.DerivesFrom(TypeYearMonthDuration):
		t = TypeYearMonthDuration
	case t.primitive() == TypeString || t.primitive() == TypeAnyURI:
		u.typ = TypeString
		return u, nil
	default:
		t = t.primitive()
	}
	return castAtomic(u, t, ns)
}

func divByZero() *Error { return xerr("FOAR0001", "division by zero") }

// arithmetic performs an arithmetic operation (XPath 3.1, 3.5).
func arithmetic(op byte, a, b Atomic, tz int) (Atomic, *Error) {
	var err *Error
	if a.typ == TypeUntypedAtomic {
		if a, err = castAtomic(a, TypeDouble, nil); err != nil {
			return Atomic{}, err
		}
	}
	if b.typ == TypeUntypedAtomic {
		if b, err = castAtomic(b, TypeDouble, nil); err != nil {
			return Atomic{}, err
		}
	}
	ra, rb := numericRank(a.typ), numericRank(b.typ)
	if ra == 0 || rb == 0 {
		if isTemporal(a.typ.primitive()) || isTemporal(b.typ.primitive()) {
			return temporalArithmetic(op, a, b, tz)
		}
		return Atomic{}, xerr("XPTY0004", "arithmetic on "+a.typ.String()+" and "+b.typ.String()+" is not defined")
	}
	switch r := max(ra, rb); r {
	case 4, 3:
		fa, fb := a.Float64(), b.Float64()
		if r == 3 {
			fa, fb = float64(float32(fa)), float64(float32(fb))
		}
		var f float64
		switch op {
		case '+':
			f = fa + fb
		case '-':
			f = fa - fb
		case '*':
			f = fa * fb
		case '/':
			f = fa / fb
		case '%':
			f = math.Mod(fa, fb)
		case 'i':
			if fb == 0 {
				return Atomic{}, divByZero()
			}
			if math.IsNaN(fa) || math.IsNaN(fb) || math.IsInf(fa, 0) {
				return Atomic{}, xerr("FOAR0002", "idiv of NaN or infinity")
			}
			q := math.Trunc(fa / fb)
			if math.Abs(q) < 1<<62 {
				return Integer(int64(q)), nil
			}
			return bigInteger(decFromFloat(q).trunc()), nil
		}
		if r == 3 {
			return Atomic{typ: TypeFloat, f: float64(float32(f))}, nil
		}
		return Double(f), nil
	case 1:
		if a.big == nil && b.big == nil {
			if v, ok := smallInteger(op, a.i, b.i); ok {
				return v, nil
			}
		}
		if op != '/' {
			x, y := a.bigInt(), b.bigInt()
			z := new(big.Int)
			switch op {
			case '+':
				z.Add(x, y)
			case '-':
				z.Sub(x, y)
			case '*':
				z.Mul(x, y)
			case 'i', '%':
				if y.Sign() == 0 {
					return Atomic{}, divByZero()
				}
				if op == 'i' {
					z.Quo(x, y)
				} else {
					z.Rem(x, y)
				}
			}
			if z.BitLen() > maxDigits*4 {
				return Atomic{}, xerr("FOAR0002", "the result of integer arithmetic is too large")
			}
			return bigInteger(z), nil
		}
	}
	// xs:decimal; also division of integers
	if v, ok := smallDecimal(op, a, b); ok {
		return v, nil
	}
	x, y := a.dec(), b.dec()
	var z dec
	switch op {
	case '+':
		z = x.add(y)
	case '-':
		z = x.sub(y)
	case '*':
		z = x.mul(y)
	default:
		if y.sign() == 0 {
			return Atomic{}, divByZero()
		}
		switch op {
		case '/':
			z = x.div(y)
		case '%':
			z = x.mod(y)
		case 'i':
			return bigInteger(x.idiv(y)), nil
		}
	}
	if z.tooLong() {
		return Atomic{}, xerr("FOAR0002", "the result of decimal arithmetic is too large")
	}
	return decimalValue(z), nil
}

// smallInteger performs the operation on int64 when the result fits in it.
func smallInteger(op byte, a, b int64) (Atomic, bool) {
	switch op {
	case '+':
		c := a + b
		if (c > a) == (b > 0) {
			return Integer(c), true
		}
	case '-':
		c := a - b
		if (c < a) == (b > 0) {
			return Integer(c), true
		}
	case '*':
		if a == 0 || b == 0 {
			return Integer(0), true
		}
		hi, lo := bits.Mul64(abs64(a), abs64(b))
		if hi == 0 && lo <= math.MaxInt64 {
			if (a < 0) != (b < 0) {
				return Integer(-int64(lo)), true
			}
			return Integer(int64(lo)), true
		}
	case 'i':
		if b != 0 && !(a == math.MinInt64 && b == -1) {
			return Integer(a / b), true
		}
	case '%':
		if b != 0 {
			if b == -1 {
				return Integer(0), true
			}
			return Integer(a % b), true
		}
	case '/':
		if b != 0 && a%b == 0 && !(a == math.MinInt64 && b == -1) {
			return Atomic{typ: TypeDecimal, i: a / b}, true
		}
	}
	return Atomic{}, false
}

func abs64(a int64) uint64 {
	if a < 0 {
		return uint64(-a)
	}
	return uint64(a)
}
