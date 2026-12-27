package xpath3

import (
	"math"
	"math/bits"
)

// Szybkie ścieżki xs:decimal na int64. Wartość c × 10^-scale z |c| < 2^63 liczymy bez big.Int, gdy wynik też się
// mieści; w przeciwnym razie zostaje rachunek na dec. Wynik ma tę samą postać co z dec.norm (bez końcowych zer
// części ułamkowej, zero ze skalą 0), więc obie drogi dają tę samą wartość Atomic.

// pow10i64[n] = 10^n.
var pow10i64 = func() [19]int64 {
	var t [19]int64
	t[0] = 1
	for i := 1; i < len(t); i++ {
		t[i] = t[i-1] * 10
	}
	return t
}()

// parseSmallDec czyta zapis leksykalny xs:decimal o najwyżej 18 cyfrach. fast jest false dla zapisu dłuższego
// i dla niepoprawnego; ten drugi rozpoznaje potem parseDec.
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

// normSmall usuwa końcowe zera części ułamkowej.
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

// alignSmall sprowadza a i b do wspólnej skali; ok jest false, gdy któraś wartość wyszłaby poza int64.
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

// mulPow10 mnoży v przez 10^n, gdy wynik mieści się w int64.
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

// compareSmallDecimals porównuje dwie wartości bez big.Int; ok jest false, gdy trzeba dec.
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

// smallDecimal wykonuje +, - albo * na wartościach xs:decimal (albo xs:decimal z xs:integer) bez big.Int.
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
