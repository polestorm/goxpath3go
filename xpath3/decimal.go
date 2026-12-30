package xpath3

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// maxDigits bounds the number of digits of xs:integer and xs:decimal (the recommendation requires at least 18).
// A provisional value until the ADR on limits: a larger result gives FOAR0002, a longer form FOCA0003 or FOCA0006.
const maxDigits = 4096

// divisionDigits is the number of digits after the decimal point to which we compute an xs:decimal quotient when
// it is not finite (F&O 4.2: implementation-dependent, at least 18).
const divisionDigits = 18

// dec is a decimal number: c × 10^-scale, scale ≥ 0. We do not change dec values after creation.
type dec struct {
	c     *big.Int
	scale int32
}

var (
	bigZero = big.NewInt(0)
	bigOne  = big.NewInt(1)
	bigTen  = big.NewInt(10)
)

var pow10cache = func() [40]*big.Int {
	var t [40]*big.Int
	t[0] = big.NewInt(1)
	for i := 1; i < len(t); i++ {
		t[i] = new(big.Int).Mul(t[i-1], bigTen)
	}
	return t
}()

func pow10(n int32) *big.Int {
	if int(n) < len(pow10cache) {
		return pow10cache[n]
	}
	return new(big.Int).Exp(bigTen, big.NewInt(int64(n)), nil)
}

func decFromInt(i int64) dec    { return dec{big.NewInt(i), 0} }
func decFromBig(b *big.Int) dec { return dec{b, 0} }
func (d dec) sign() int         { return d.c.Sign() }
func (d dec) isInteger() bool   { return d.scale == 0 }
func (d dec) neg() dec          { return dec{new(big.Int).Neg(d.c), d.scale} }
func (d dec) abs() dec          { return dec{new(big.Int).Abs(d.c), d.scale} }
func (d dec) tooLong() bool     { return d.c.BitLen() > maxDigits*4 }
func (d dec) rescaled(s int32) *big.Int {
	if s == d.scale {
		return d.c
	}
	return new(big.Int).Mul(d.c, pow10(s-d.scale))
}

// norm removes the trailing zeros of the fractional part.
func (d dec) norm() dec {
	if d.scale == 0 {
		return d
	}
	if d.c.Sign() == 0 {
		return dec{bigZero, 0}
	}
	c := d.c
	s := d.scale
	var q, r big.Int
	for s > 0 {
		q.QuoRem(c, bigTen, &r)
		if r.Sign() != 0 {
			break
		}
		c = new(big.Int).Set(&q)
		s--
	}
	return dec{c, s}
}

func (d dec) cmp(e dec) int {
	s := max(d.scale, e.scale)
	return d.rescaled(s).Cmp(e.rescaled(s))
}

func (d dec) add(e dec) dec {
	s := max(d.scale, e.scale)
	return dec{new(big.Int).Add(d.rescaled(s), e.rescaled(s)), s}.norm()
}

func (d dec) sub(e dec) dec {
	s := max(d.scale, e.scale)
	return dec{new(big.Int).Sub(d.rescaled(s), e.rescaled(s)), s}.norm()
}

func (d dec) mul(e dec) dec {
	return dec{new(big.Int).Mul(d.c, e.c), d.scale + e.scale}.norm()
}

// div divides with a precision of divisionDigits digits after the decimal point (or more, when the arguments have a
// longer fractional part), rounding the last digit to the nearest (half to even). The divisor must not be zero.
func (d dec) div(e dec) dec {
	s := max(divisionDigits, d.scale, e.scale)
	// d/e = (d.c × 10^(s + 3 + e.scale - d.scale)) / e.c × 10^-(s+3): three spare digits for rounding
	num := new(big.Int).Mul(d.c, pow10(s+3+e.scale-d.scale))
	var rem big.Int
	num.QuoRem(num, e.c, &rem)
	if rem.Sign() != 0 && new(big.Int).Rem(num, bigTen).Sign() == 0 {
		// a non-zero remainder below the spare digits must not vanish: it would break the tie-breaking of a half
		if num.Sign() < 0 || num.Sign() == 0 && (d.c.Sign() < 0) != (e.c.Sign() < 0) {
			num.Sub(num, bigOne)
		} else {
			num.Add(num, bigOne)
		}
	}
	return dec{num, s + 3}.round(s, roundHalfEven).norm()
}

// idiv is the integer part of the quotient (truncation toward zero).
func (d dec) idiv(e dec) *big.Int {
	s := max(d.scale, e.scale)
	return new(big.Int).Quo(d.rescaled(s), e.rescaled(s))
}

// mod is the remainder with the sign of the dividend (F&O 4.2.6).
func (d dec) mod(e dec) dec {
	s := max(d.scale, e.scale)
	return dec{new(big.Int).Rem(d.rescaled(s), e.rescaled(s)), s}.norm()
}

// trunc returns the integer part (toward zero).
func (d dec) trunc() *big.Int {
	if d.scale == 0 {
		return d.c
	}
	return new(big.Int).Quo(d.c, pow10(d.scale))
}

// Rounding modes.
const (
	roundFloor    = iota // toward -∞
	roundCeiling         // toward +∞
	roundHalfUp          // half toward +∞ (fn:round)
	roundHalfEven        // half to even (fn:round-half-to-even)
)

// round rounds to prec digits after the decimal point; a negative prec rounds to tens, hundreds etc.
func (d dec) round(prec int32, mode int) dec {
	if prec >= d.scale {
		return d
	}
	if int64(d.scale)-int64(prec) > maxDigits*2 {
		return dec{bigZero, 0}
	}
	div := pow10(d.scale - prec)
	var q, r big.Int
	q.QuoRem(d.c, div, &r) // truncation toward zero, r has the sign of d
	if r.Sign() != 0 {
		neg := d.c.Sign() < 0
		twice := new(big.Int).Abs(&r)
		twice.Lsh(twice, 1)
		half := twice.Cmp(div) // -1 below half, 0 half, 1 above
		up := false            // whether to increase the absolute value
		switch mode {
		case roundFloor:
			up = neg
		case roundCeiling:
			up = !neg
		case roundHalfUp:
			up = half > 0 || (half == 0 && !neg)
		case roundHalfEven:
			up = half > 0 || (half == 0 && q.Bit(0) == 1)
		}
		if up {
			if neg {
				q.Sub(&q, bigOne)
			} else {
				q.Add(&q, bigOne)
			}
		}
	}
	if prec < 0 {
		return dec{q.Mul(&q, pow10(-prec)), 0}
	}
	return dec{&q, prec}.norm()
}

// String gives the canonical form of xs:decimal: no exponent, no trailing zeros, no point for an integer.
func (d dec) String() string {
	d = d.norm()
	if d.scale == 0 {
		return d.c.String()
	}
	s := new(big.Int).Abs(d.c).String()
	n := int(d.scale)
	if len(s) <= n {
		s = strings.Repeat("0", n-len(s)+1) + s
	}
	s = s[:len(s)-n] + "." + s[len(s)-n:]
	if d.c.Sign() < 0 {
		return "-" + s
	}
	return s
}

func (d dec) float64() float64 {
	if d.c.IsInt64() {
		if f, ok := smallDecFloat(d.c.Int64(), d.scale); ok {
			return f
		}
	}
	// the decimal form and ParseFloat give correct rounding to the nearest
	f, _ := strconv.ParseFloat(d.String(), 64)
	return f
}

// parseDec reads the lexical form of xs:decimal (without an exponent); s already has no whitespace at the edges.
func parseDec(s string) (dec, bool) {
	t := s
	if t != "" && (t[0] == '+' || t[0] == '-') {
		t = t[1:]
	}
	if t == "" || len(t) > maxDigits+1 {
		return dec{}, false
	}
	dot := -1
	digits := 0
	for i := 0; i < len(t); i++ {
		switch c := t[i]; {
		case c >= '0' && c <= '9':
			digits++
		case c == '.' && dot < 0:
			dot = i
		default:
			return dec{}, false
		}
	}
	if digits == 0 {
		return dec{}, false
	}
	scale := 0
	if dot >= 0 {
		scale = len(t) - dot - 1
		t = t[:dot] + t[dot+1:]
	}
	c, ok := new(big.Int).SetString(t, 10)
	if !ok {
		return dec{}, false
	}
	if s[0] == '-' {
		c.Neg(c)
	}
	return dec{c, int32(scale)}.norm(), true
}

// decFromFloat converts a finite floating-point number to exactly the same decimal value.
func decFromFloat(f float64) dec {
	if f == math.Trunc(f) && math.Abs(f) < 1<<62 {
		return decFromInt(int64(f))
	}
	// f = mant × 2^exp exactly
	mant, exp := math.Frexp(f)
	m := int64(mant * (1 << 53))
	exp -= 53
	c := big.NewInt(m)
	if exp >= 0 {
		return dec{c.Lsh(c, uint(exp)), 0}
	}
	// m / 2^-exp = m × 5^-exp / 10^-exp
	five := new(big.Int).Exp(big.NewInt(5), big.NewInt(int64(-exp)), nil)
	return dec{c.Mul(c, five), int32(-exp)}.norm()
}
