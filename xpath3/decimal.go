package xpath3

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// maxDigits ogranicza liczbę cyfr xs:integer i xs:decimal (rekomendacja wymaga co najmniej 18). Wartość
// tymczasowa do ADR o limitach: większy wynik daje FOAR0002, większy zapis FOCA0003 albo FOCA0006.
const maxDigits = 4096

// divisionDigits to liczba cyfr po przecinku, do której liczymy iloraz xs:decimal, gdy nie jest skończony
// (F&O 4.2: zależne od implementacji, co najmniej 18).
const divisionDigits = 18

// dec to liczba dziesiętna: c × 10^-scale, scale ≥ 0. Wartości dec nie zmieniamy po utworzeniu.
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

// norm usuwa końcowe zera części ułamkowej.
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

// div dzieli z dokładnością divisionDigits cyfr po przecinku (albo większą, gdy argumenty mają dłuższą część
// ułamkową), zaokrąglając ostatnią cyfrę do najbliższej (połówka do parzystej). Dzielnik nie może być zerem.
func (d dec) div(e dec) dec {
	s := max(divisionDigits, d.scale, e.scale)
	// d/e = (d.c × 10^(s + 3 + e.scale - d.scale)) / e.c × 10^-(s+3): trzy cyfry zapasu do zaokrąglenia
	num := new(big.Int).Mul(d.c, pow10(s+3+e.scale-d.scale))
	var rem big.Int
	num.QuoRem(num, e.c, &rem)
	if rem.Sign() != 0 && new(big.Int).Rem(num, bigTen).Sign() == 0 {
		// niezerowa reszta poniżej cyfr zapasu nie może zniknąć: psułaby rozstrzyganie połówki
		if num.Sign() < 0 || num.Sign() == 0 && (d.c.Sign() < 0) != (e.c.Sign() < 0) {
			num.Sub(num, bigOne)
		} else {
			num.Add(num, bigOne)
		}
	}
	return dec{num, s + 3}.round(s, roundHalfEven).norm()
}

// idiv to część całkowita ilorazu (obcięcie w stronę zera).
func (d dec) idiv(e dec) *big.Int {
	s := max(d.scale, e.scale)
	return new(big.Int).Quo(d.rescaled(s), e.rescaled(s))
}

// mod to reszta ze znakiem dzielnej (F&O 4.2.6).
func (d dec) mod(e dec) dec {
	s := max(d.scale, e.scale)
	return dec{new(big.Int).Rem(d.rescaled(s), e.rescaled(s)), s}.norm()
}

// trunc zwraca część całkowitą (w stronę zera).
func (d dec) trunc() *big.Int {
	if d.scale == 0 {
		return d.c
	}
	return new(big.Int).Quo(d.c, pow10(d.scale))
}

// Tryby zaokrąglania.
const (
	roundFloor    = iota // w stronę -∞
	roundCeiling         // w stronę +∞
	roundHalfUp          // połówka w stronę +∞ (fn:round)
	roundHalfEven        // połówka do parzystej (fn:round-half-to-even)
)

// round zaokrągla do prec cyfr po przecinku; prec ujemne zaokrągla do dziesiątek, setek itd.
func (d dec) round(prec int32, mode int) dec {
	if prec >= d.scale {
		return d
	}
	if int64(d.scale)-int64(prec) > maxDigits*2 {
		return dec{bigZero, 0}
	}
	div := pow10(d.scale - prec)
	var q, r big.Int
	q.QuoRem(d.c, div, &r) // obcięcie w stronę zera, r ma znak d
	if r.Sign() != 0 {
		neg := d.c.Sign() < 0
		twice := new(big.Int).Abs(&r)
		twice.Lsh(twice, 1)
		half := twice.Cmp(div) // -1 poniżej połowy, 0 połowa, 1 powyżej
		up := false            // czy zwiększyć wartość bezwzględną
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

// String daje zapis kanoniczny xs:decimal: bez wykładnika, bez końcowych zer, bez kropki dla liczby całkowitej.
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
	if d.scale == 0 && d.c.IsInt64() {
		return float64(d.c.Int64())
	}
	// zapis dziesiętny i ParseFloat dają poprawne zaokrąglenie do najbliższej
	f, _ := strconv.ParseFloat(d.String(), 64)
	return f
}

// parseDec czyta zapis leksykalny xs:decimal (bez wykładnika); s jest już bez białych znaków na brzegach.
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

// decFromFloat zamienia skończoną liczbę zmiennoprzecinkową na dokładnie tę samą wartość dziesiętną.
func decFromFloat(f float64) dec {
	if f == math.Trunc(f) && math.Abs(f) < 1<<62 {
		return decFromInt(int64(f))
	}
	// f = mant × 2^exp dokładnie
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
