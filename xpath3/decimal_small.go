package xpath3

import (
	"math"
	"math/bits"
)

// Fast paths of xs:decimal on int64. A value c × 10^-scale with |c| < 2^63 is computed without big.Int when the result
// also fits; otherwise the computation on dec remains. The result has the same form as from dec.norm (no trailing zeros
// in the fractional part, zero with scale 0), so both paths give the same Atomic value.

// pow10i64[n] = 10^n.
var pow10i64 = func() [19]int64 {
	var t [19]int64
	t[0] = 1
	for i := 1; i < len(t); i++ {
		t[i] = t[i-1] * 10
	}
	return t
}()

// pow10f[n] = 10^n, exact in float64 up to n = 22.
var pow10f = [23]float64{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16,
	1e17, 1e18, 1e19, 1e20, 1e21, 1e22}

// smallDecFloat gives c × 10^-scale as a float64 without the decimal string when that is exact to compute: with
// |c| ≤ 2^53 and scale ≤ 22 both c and 10^scale are exact in float64 and one IEEE division rounds correctly to the
// nearest, as ParseFloat of the decimal form does. ok is false otherwise.
func smallDecFloat(c int64, scale int32) (float64, bool) {
	if scale == 0 {
		return float64(c), true
	}
	if scale < 0 || scale > 22 || c > 1<<53 || c < -(1<<53) {
		return 0, false
	}
	return float64(c) / pow10f[scale], true
}

// parseSmallDec reads the lexical form of an xs:decimal with at most 18 digits. fast is false for a longer form
// and for an invalid one; parseDec then recognizes the latter.
func parseSmallDec(s string) (c int64, scale int32, fast bool) {
	t := s
	neg := false
	if t != "" && (t[0] == '+' || t[0] == '-') {
		neg = t[0] == '-'
		t = t[1:]
	}
	digits, dot := 0, -1
	for i := 0; i < len(t); i++ {
		switch ch := t[i]; {
		case ch >= '0' && ch <= '9':
			digits++
			if digits > 18 {
				return 0, 0, false
			}
			c = c*10 + int64(ch-'0')
			if dot >= 0 {
				scale++
			}
		case ch == '.' && dot < 0:
			dot = i
		default:
			return 0, 0, false
		}
	}
	if digits == 0 {
		return 0, 0, false
	}
	c, scale = normSmall(c, scale)
	if neg {
		c = -c
	}
	return c, scale, true
}

// normSmall removes the trailing zeros of the fractional part.
func normSmall(c int64, scale int32) (int64, int32) {
	if c == 0 {
		return 0, 0
	}
	for scale > 0 && c%10 == 0 {
		c /= 10
		scale--
	}
	return c, scale
}

// alignSmall brings a and b to a common scale; ok is false when either value would go outside int64.
func alignSmall(a, b Atomic) (x, y int64, scale int32, ok bool) {
	x, y, scale = a.i, b.i, a.scale
	switch {
	case a.scale < b.scale:
		x, ok = mulPow10(a.i, b.scale-a.scale)
		scale = b.scale
	case b.scale < a.scale:
		y, ok = mulPow10(b.i, a.scale-b.scale)
	default:
		ok = true
	}
	return x, y, scale, ok
}

// mulPow10 multiplies v by 10^n when the result fits in int64.
func mulPow10(v int64, n int32) (int64, bool) {
	if n >= int32(len(pow10i64)) {
		return 0, v == 0
	}
	p := pow10i64[n]
	if v > math.MaxInt64/p || v < math.MinInt64/p {
		return 0, false
	}
	return v * p, true
}

// compareSmallDecimals compares two values without big.Int; ok is false when dec is needed.
func compareSmallDecimals(a, b Atomic) (int, bool) {
	if a.big != nil || b.big != nil {
		return 0, false
	}
	x, y, _, ok := alignSmall(a, b)
	if !ok {
		return 0, false
	}
	switch {
	case x < y:
		return -1, true
	case x > y:
		return 1, true
	}
	return 0, true
}

// smallDecimal performs +, - or * on xs:decimal values (or xs:decimal with xs:integer) without big.Int.
func smallDecimal(op byte, a, b Atomic) (Atomic, bool) {
	if a.big != nil || b.big != nil {
		return Atomic{}, false
	}
	var c int64
	var scale int32
	switch op {
	case '+', '-':
		x, y, s, ok := alignSmall(a, b)
		if !ok {
			return Atomic{}, false
		}
		if op == '+' {
			c = x + y
			if (c > x) != (y > 0) {
				return Atomic{}, false
			}
		} else {
			c = x - y
			if (c < x) != (y > 0) {
				return Atomic{}, false
			}
		}
		scale = s
	case '*':
		scale = a.scale + b.scale
		if a.i == 0 || b.i == 0 {
			break
		}
		hi, lo := bits.Mul64(abs64(a.i), abs64(b.i))
		if hi != 0 || lo > math.MaxInt64 {
			return Atomic{}, false
		}
		c = int64(lo)
		if (a.i < 0) != (b.i < 0) {
			c = -c
		}
	default:
		return Atomic{}, false
	}
	c, scale = normSmall(c, scale)
	return Atomic{typ: TypeDecimal, i: c, scale: scale}, true
}
