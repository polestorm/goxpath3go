package xpath3

import (
	"math"
	"math/big"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
)

// The fast paths of xs:decimal on int64 (FO-002) must give the same as the computation on big.Int: the same value, the same
// type, the same scale after removing trailing zeros, the same error.

// decLexicals: edge and random forms, invalid ones too.
func decLexicals(r *rand.Rand) []string {
	out := []string{
		"0", "-0", "+0", "0.0", "-0.000", "00012.3400", ".5", "-.5", "+.5", "5.", "-5.", ".", "+", "-", "", "1.2.3",
		"1e3", "12a", "--1", "+-1", "1 ", "123456789012345678", "999999999999999999", "-999999999999999999",
		"9999999999999999999", "99999999999999999.9", "0.000000000000000001", "0.0000000000000000001",
		"9223372036854775807", "-9223372036854775808", "9223372036854775808", "922337203685477580.7",
		"1000000000000000000", "100000000000000000.0", "12.30", "90", "90.00", "-0.10",
	}
	for range 3000 {
		var b strings.Builder
		if r.IntN(3) == 0 {
			b.WriteByte("+-"[r.IntN(2)])
		}
		n := r.IntN(22)
		dot := r.IntN(n + 2)
		for i := range n {
			if i == dot {
				b.WriteByte('.')
			}
			if r.IntN(4) == 0 {
				b.WriteByte('0')
			} else {
				b.WriteByte(byte('0' + r.IntN(10)))
			}
		}
		out = append(out, b.String())
	}
	return out
}

func slowDecimal(s string) (Atomic, bool) {
	d, ok := parseDec(s)
	if !ok {
		return Atomic{}, false
	}
	return decimalValue(d), true
}

func sameAtomic(a, b Atomic) bool {
	if a.typ != b.typ || a.scale != b.scale {
		return false
	}
	if (a.big == nil) != (b.big == nil) {
		return false
	}
	if a.big != nil {
		return a.big.Cmp(b.big) == 0
	}
	return a.i == b.i
}

// REQ: FO-002
func TestSmallDecimalParse(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, s := range decLexicals(r) {
		want, wok := slowDecimal(s)
		c, scale, fast := parseSmallDec(s)
		if fast {
			if !wok {
				t.Errorf("%q: fast path accepts what parseDec refuses", s)
				continue
			}
			got := Atomic{typ: TypeDecimal, i: c, scale: scale}
			if !sameAtomic(got, want) {
				t.Errorf("%q: fast %v scale %d, want %v scale %d", s, got.i, got.scale, want.i, want.scale)
			}
		}
		// through a cast, as in xs:decimal(price); the cast trims whitespace at the ends
		want, wok = slowDecimal(strings.Trim(s, " \t\r\n"))
		got, err := castAtomic(String(s), TypeDecimal, nil)
		if (err == nil) != wok || wok && !sameAtomic(got, want) {
			t.Errorf("%q cast as xs:decimal: %v %v, want %v %v", s, got, err, want, wok)
		}
	}
}

func decOperands(r *rand.Rand) []Atomic {
	var out []Atomic
	for _, s := range decLexicals(r) {
		if a, ok := slowDecimal(s); ok {
			out = append(out, a)
		}
	}
	for _, i := range []int64{0, 1, -1, 9, 10, math.MaxInt64, math.MinInt64, math.MaxInt64 / 10, math.MinInt64 / 10,
		1 << 62, -(1 << 62), 3037000499, 3037000500, 999999999999999999} {
		out = append(out, Integer(i))
		for _, sc := range []int32{1, 2, 9, 18} {
			if i%10 != 0 {
				out = append(out, Atomic{typ: TypeDecimal, i: i, scale: sc})
			}
		}
	}
	return out
}

// slowArithmetic: the operation through dec (big.Int), as before the fast paths.
func slowArithmetic(op byte, a, b Atomic) Atomic {
	x, y := a.dec(), b.dec()
	var z dec
	switch op {
	case '+':
		z = x.add(y)
	case '-':
		z = x.sub(y)
	case '*':
		z = x.mul(y)
	}
	return decimalValue(z)
}

// REQ: FO-002
func TestSmallDecimalArithmetic(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	ops := decOperands(r)
	n := 0
	for range 200000 {
		a, b := ops[r.IntN(len(ops))], ops[r.IntN(len(ops))]
		if a.typ == TypeInteger && b.typ == TypeInteger {
			continue
		}
		n++
		if got, want := compareDecimals(a, b), a.dec().cmp(b.dec()); got != want {
			t.Fatalf("compare %s %s: %d, want %d", a, b, got, want)
		}
		for _, op := range []byte{'+', '-', '*'} {
			got, err := arithmetic(op, a, b, 0)
			if err != nil {
				t.Fatalf("%s %c %s: %v", a, op, b, err)
			}
			if want := slowArithmetic(op, a, b); !sameAtomic(got, want) {
				t.Fatalf("%s %c %s = %s (scale %d), want %s (scale %d)", a, op, b, got, got.scale, want, want.scale)
			}
		}
	}
	if n < 100000 {
		t.Fatalf("only %d decimal pairs", n)
	}
}

// REQ: FO-002
func TestSmallDecimalExpressions(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{`xs:decimal("12.30") gt 12.3`, `false`},
		{`xs:decimal("12.30") eq 12.3`, `true`},
		{`string(sum(("1.10", "2.20", "3.30") ! xs:decimal(.)))`, `"6.6"`},
		{`string(xs:decimal("999999999999999999") + 1)`, `"1000000000000000000"`},
		{`string(xs:decimal("9223372036854775807") + 1)`, `"9223372036854775808"`},
		{`string(xs:decimal("0.5") * 2)`, `"1"`},
		{`(xs:decimal("0.5") * 2) instance of xs:integer`, `false`},
		{`string(xs:decimal("-0.0"))`, `"0"`},
		{`0.1 + 0.2 eq 0.3`, `true`},
		{`string(922337203685477580.7 * 10)`, `"9223372036854775807"`},
		{`string(922337203685477580.7 * 100)`, `"92233720368547758070"`},
		{`string(-922337203685477580.8 * 10)`, `"-9223372036854775808"`},
	} {
		got, err := evalFold(t, tc.src, false, EvalOptions{})
		if err != nil || got != tc.want {
			t.Errorf("%s = %s %v, want %s", tc.src, got, err, tc.want)
		}
	}
}

// TestSmallDecimalFloat: Float64 of an xs:decimal without the decimal string is the same as ParseFloat of the
// canonical form, near the limits of the fast path and beyond them.
// REQ: FO-002
func TestSmallDecimalFloat(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 14))
	check := func(c int64, scale int32) {
		t.Helper()
		d := dec{big.NewInt(c), scale}
		want, _ := strconv.ParseFloat(d.String(), 64)
		if got := d.float64(); got != want {
			t.Fatalf("%s: got %v, want %v", d.String(), got, want)
		}
		if f, ok := smallDecFloat(c, scale); ok && f != want {
			t.Fatalf("smallDecFloat(%d, %d) = %v, want %v", c, scale, f, want)
		}
	}
	edges := []int64{0, 1, -1, 7, 1<<53 - 1, 1 << 53, 1<<53 + 1, -(1 << 53), math.MaxInt64, math.MinInt64 + 1}
	for _, c := range edges {
		for s := int32(0); s <= 25; s++ {
			check(c, s)
		}
	}
	for range 200000 {
		c := r.Int64N(1<<54) - 1<<53
		if r.IntN(2) == 0 {
			c = r.Int64N(1000000) - 500000
		}
		check(c, int32(r.IntN(24)))
	}
	// the same through an expression
	for _, tc := range [][2]string{{"xs:double(0.1) eq 0.1e0", "true"}, {"xs:double(-123.4567) eq -123.4567e0", "true"},
		{"0.3 eq 0.3e0", "true"}, {"xs:float(0.1) eq xs:float(0.1e0)", "true"}} {
		got, err := evalFold(t, tc[0], false, EvalOptions{})
		if err != nil || got != tc[1] {
			t.Errorf("%s = %s %v, want %s", tc[0], got, err, tc[1])
		}
	}
}
