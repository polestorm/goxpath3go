package xpath3

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// fn:format-number (F&O 3.1, 4.7).

// DecimalFormat is a decimal format of the static context (F&O 3.1, section 4.7.1). A zero field means the
// default, which the comment of the field gives.
type DecimalFormat struct {
	// DecimalSeparator separates the integer part from the fractional part; default ".".
	DecimalSeparator rune
	// GroupingSeparator separates groups of digits; default ",".
	GroupingSeparator rune
	// ExponentSeparator separates the mantissa from the exponent; default "e".
	ExponentSeparator rune
	// MinusSign marks a negative number; default "-".
	MinusSign rune
	// Percent is the percent sign; default "%".
	Percent rune
	// PerMille is the per-mille sign; default U+2030.
	PerMille rune
	// ZeroDigit is the digit zero of the digits to use; default "0".
	ZeroDigit rune
	// Digit stands for an optional digit in the picture; default "#".
	Digit rune
	// PatternSeparator separates the picture for positive numbers from the one for negative numbers;
	// default ";".
	PatternSeparator rune
	// Infinity is the text of an infinite number; default "Infinity".
	Infinity string
	// NaN is the text of the value that is not a number; default "NaN".
	NaN string
}

// withDefaults uzupełnia pola zerowe i sprawdza format (F&O 4.7.1).
func (f DecimalFormat) withDefaults() (*DecimalFormat, *Error) {
	def := func(r *rune, d rune) {
		if *r == 0 {
			*r = d
		}
	}
	def(&f.DecimalSeparator, '.')
	def(&f.GroupingSeparator, ',')
	def(&f.ExponentSeparator, 'e')
	def(&f.MinusSign, '-')
	def(&f.Percent, '%')
	def(&f.PerMille, '‰')
	def(&f.ZeroDigit, '0')
	def(&f.Digit, '#')
	def(&f.PatternSeparator, ';')
	if f.Infinity == "" {
		f.Infinity = "Infinity"
	}
	if f.NaN == "" {
		f.NaN = "NaN"
	}
	if z, ok := digitZero(f.ZeroDigit); !ok || z != f.ZeroDigit {
		return nil, ownErr(CodeUsage, "the zero digit of a decimal format is not a digit zero")
	}
	chars := []rune{f.DecimalSeparator, f.GroupingSeparator, f.ExponentSeparator, f.Percent, f.PerMille, f.Digit,
		f.PatternSeparator}
	for i, c := range chars {
		if c >= f.ZeroDigit && c <= f.ZeroDigit+9 {
			return nil, ownErr(CodeUsage, "a character of a decimal format is one of its digits")
		}
		for _, other := range chars[:i] {
			if c == other {
				return nil, ownErr(CodeUsage, "two properties of a decimal format have the same character "+strconv.QuoteRune(c))
			}
		}
	}
	return &f, nil
}

// decimalFormats przygotowuje formaty z opcji kompilacji; format bez nazwy jest zawsze.
func decimalFormats(in map[Name]DecimalFormat) (map[Name]*DecimalFormat, *Error) {
	out := make(map[Name]*DecimalFormat, len(in)+1)
	for name, f := range in {
		ready, err := f.withDefaults()
		if err != nil {
			return nil, err
		}
		out[name] = ready
	}
	if out[Name{}] == nil {
		out[Name{}], _ = DecimalFormat{}.withDefaults()
	}
	return out, nil
}

func numberPictureErr(msg string) *Error { return xerr("FODF1310", msg) }

// subPicture to zmienne z analizy jednego podobrazu (F&O 4.7.4).
type subPicture struct {
	prefix, suffix   string
	intGroups        []int
	regular          bool
	minInt           int
	scaling          int
	fracGroups       []int
	minFrac, maxFrac int
	minExp           int
	percent, mille   bool
	hasDecimalSep    bool
}

func (f *DecimalFormat) isDigit(r rune) bool { return r >= f.ZeroDigit && r <= f.ZeroDigit+9 }

func (f *DecimalFormat) analyze(pic []rune) (*subPicture, *Error) {
	active := func(r rune) bool {
		return r == f.DecimalSeparator || r == f.GroupingSeparator || r == f.Digit || f.isDigit(r)
	}
	first, last := -1, -1
	for i, r := range pic {
		if active(r) {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		return nil, numberPictureErr("the picture has no digit")
	}
	sp := &subPicture{prefix: string(pic[:first]), suffix: string(pic[last+1:])}
	signs := 0
	for _, r := range pic {
		switch r {
		case f.Percent:
			sp.percent = true
			signs++
		case f.PerMille:
			sp.mille = true
			signs++
		}
	}
	if signs > 1 {
		return nil, numberPictureErr("the picture has more than one percent or per-mille sign")
	}
	region := pic[first : last+1]
	mantissa := region
	for i, r := range region {
		if r == f.ExponentSeparator {
			mantissa = region[:i]
			exp := region[i+1:]
			for _, e := range exp {
				if !f.isDigit(e) {
					return nil, numberPictureErr("the exponent of the picture may hold only digits")
				}
			}
			sp.minExp = len(exp)
			break
		}
		if !active(r) {
			return nil, numberPictureErr("the picture has the character " + strconv.QuoteRune(r) + " between its digits")
		}
	}
	if sp.minExp > 0 && signs > 0 {
		return nil, numberPictureErr("the picture has both an exponent and a percent or per-mille sign")
	}
	intPart, fracPart := mantissa, []rune(nil)
	for i, r := range mantissa {
		if r == f.DecimalSeparator {
			if sp.hasDecimalSep {
				return nil, numberPictureErr("the picture has more than one decimal separator")
			}
			sp.hasDecimalSep = true
			intPart, fracPart = mantissa[:i], mantissa[i+1:]
		}
	}
	places, optional := 0, 0
	for i, r := range mantissa {
		switch {
		case r == f.GroupingSeparator:
			if i > 0 && (mantissa[i-1] == f.GroupingSeparator || mantissa[i-1] == f.DecimalSeparator) ||
				i+1 < len(mantissa) && mantissa[i+1] == f.DecimalSeparator ||
				!sp.hasDecimalSep && i == len(mantissa)-1 {
				return nil, numberPictureErr("a grouping separator of the picture is in a wrong place")
			}
		case r != f.DecimalSeparator:
			places++
		}
	}
	if places == 0 {
		return nil, numberPictureErr("the picture has no digit")
	}
	// część całkowita: pozycje separatorów liczone od prawej
	total := 0
	for _, r := range intPart {
		if r != f.GroupingSeparator {
			total++
		}
	}
	seen := 0
	for _, r := range intPart {
		switch {
		case r == f.GroupingSeparator:
			sp.intGroups = append(sp.intGroups, total-seen)
		case r == f.Digit:
			if sp.minInt > 0 {
				return nil, numberPictureErr("the integer part of the picture has an optional digit after a digit")
			}
			optional++
			seen++
		default:
			sp.minInt++
			seen++
		}
	}
	if n := len(sp.intGroups); n > 0 {
		g := sp.intGroups[n-1]
		sp.regular = g > 0
		for i, pos := range sp.intGroups {
			if g == 0 || pos != g*(n-i) {
				sp.regular = false
			}
		}
		if sp.regular && g*(n+1) < total {
			sp.regular = false
		}
	}
	sp.scaling = sp.minInt
	seen = 0
	for _, r := range fracPart {
		switch {
		case r == f.GroupingSeparator:
			sp.fracGroups = append(sp.fracGroups, seen)
		case r == f.Digit:
			sp.maxFrac++
			seen++
		default:
			if sp.maxFrac > sp.minFrac {
				return nil, numberPictureErr("the fractional part of the picture has a digit after an optional digit")
			}
			sp.minFrac++
			sp.maxFrac++
			seen++
		}
	}
	if sp.minInt == 0 && sp.maxFrac == 0 {
		if sp.minExp > 0 {
			sp.minFrac, sp.maxFrac = 1, 1
		} else {
			sp.minInt = 1
		}
	}
	if sp.minExp > 0 && sp.minInt == 0 && optional > 0 {
		sp.minInt = 1
	}
	if sp.minInt == 0 && sp.minFrac == 0 {
		sp.minFrac = 1
	}
	return sp, nil
}

// scale10 mnoży liczbę dziesiętną przez 10^k.
func (d dec) scale10(k int) dec {
	s := int64(d.scale) - int64(k)
	if s >= 0 {
		return dec{d.c, int32(s)}
	}
	return dec{new(big.Int).Mul(d.c, new(big.Int).Exp(bigTen, big.NewInt(-s), nil)), 0}
}

// formatNumber: fn:format-number dla wartości liczbowej a (NaN, gdy empty).
func (f *DecimalFormat) formatNumber(a Atomic, empty bool, picture string) (string, *Error) {
	pics := [][]rune{nil}
	for _, r := range picture {
		if r == f.PatternSeparator {
			pics = append(pics, nil)
			continue
		}
		pics[len(pics)-1] = append(pics[len(pics)-1], r)
	}
	if len(pics) > 2 {
		return "", numberPictureErr("the picture has more than one pattern separator")
	}
	positive, err := f.analyze(pics[0])
	if err != nil {
		return "", err
	}
	var negative *subPicture
	if len(pics) == 2 {
		if negative, err = f.analyze(pics[1]); err != nil {
			return "", err
		}
	} else {
		n := *positive
		n.prefix = string(f.MinusSign) + n.prefix
		negative = &n
	}
	floating := !empty && (a.typ.primitive() == TypeDouble || a.typ.primitive() == TypeFloat)
	if empty || floating && math.IsNaN(a.f) {
		return f.NaN, nil
	}
	sp := positive
	var d dec
	if floating {
		if math.Signbit(a.f) {
			sp = negative
		}
		// mnożenie w typie liczby: przepełnienie daje nieskończoność
		v := a.f
		switch {
		case sp.percent:
			v *= 100
		case sp.mille:
			v *= 1000
		}
		if a.typ.primitive() == TypeFloat {
			v = float64(float32(v))
		}
		if math.IsInf(v, 0) {
			return sp.prefix + f.Infinity + sp.suffix, nil
		}
		// najkrótszy zapis, który wraca do tej samej liczby
		bits := 64
		if a.typ.primitive() == TypeFloat {
			bits = 32
		}
		d, _ = parseDec(strconv.FormatFloat(math.Abs(v), 'f', -1, bits))
	} else {
		d = a.dec()
		if d.sign() < 0 {
			sp = negative
		}
		d = d.abs()
		switch {
		case sp.percent:
			d = d.scale10(2)
		case sp.mille:
			d = d.scale10(3)
		}
	}
	exponent := 0
	if sp.minExp > 0 && d.sign() != 0 {
		// liczba cyfr przed przecinkiem (ujemna albo zero dla ułamków)
		magnitude := len(d.c.String()) - int(d.scale)
		exponent = magnitude - sp.scaling
		d = d.scale10(-exponent)
	}
	d = d.round(int32(sp.maxFrac), roundHalfEven).norm()
	digits := d.c.String()
	if d.sign() == 0 {
		digits = ""
	}
	scale := int(d.scale)
	for len(digits) < scale {
		digits = "0" + digits
	}
	intDigits, fracDigits := digits[:len(digits)-scale], digits[len(digits)-scale:]
	if len(intDigits) < sp.minInt {
		intDigits = strings.Repeat("0", sp.minInt-len(intDigits)) + intDigits
	}
	if len(fracDigits) < sp.minFrac {
		fracDigits += strings.Repeat("0", sp.minFrac-len(fracDigits))
	}
	var b strings.Builder
	b.WriteString(sp.prefix)
	digit := func(c byte) { b.WriteRune(f.ZeroDigit + rune(c-'0')) }
	g := 0
	if sp.regular {
		g = sp.intGroups[len(sp.intGroups)-1]
	}
	for i := 0; i < len(intDigits); i++ {
		digit(intDigits[i])
		// po tej cyfrze zostaje rest cyfr części całkowitej
		if rest := len(intDigits) - 1 - i; rest > 0 {
			switch {
			case g > 0:
				if rest%g == 0 {
					b.WriteRune(f.GroupingSeparator)
				}
			default:
				for _, pos := range sp.intGroups {
					if pos == rest {
						b.WriteRune(f.GroupingSeparator)
					}
				}
			}
		}
	}
	// Separator znika, gdy nie ma cyfr po nim. Litera rekomendacji usuwa go także wtedy, gdy obraz go nie ma;
	// to dotyczy tylko obrazu w rodzaju #e0, gdzie cyfry po przecinku dodaje sama analiza, i dawałoby "02e0"
	// dla 0.2, więc separator zostaje (tak też QT3 po zgłoszeniu W3C 28845).
	if fracDigits != "" {
		b.WriteRune(f.DecimalSeparator)
	}
	for i := 0; i < len(fracDigits); i++ {
		if i > 0 {
			for _, pos := range sp.fracGroups {
				if pos == i {
					b.WriteRune(f.GroupingSeparator)
				}
			}
		}
		digit(fracDigits[i])
	}
	if sp.minExp > 0 {
		b.WriteRune(f.ExponentSeparator)
		if exponent < 0 {
			b.WriteRune(f.MinusSign)
			exponent = -exponent
		}
		e := strconv.Itoa(exponent)
		for len(e) < sp.minExp {
			e = "0" + e
		}
		for i := 0; i < len(e); i++ {
			digit(e[i])
		}
	}
	b.WriteString(sp.suffix)
	return b.String(), nil
}

// formatByName znajduje format dziesiętny po nazwie z trzeciego argumentu.
func (s *staticCtx) formatByName(name string) (*DecimalFormat, *Error) {
	name = strings.Trim(name, " \t\n\r")
	bad := func() *Error {
		return xerr("FODF1280", "there is no decimal format named "+strconv.Quote(name))
	}
	var key Name
	switch {
	case strings.HasPrefix(name, "Q{"):
		end := strings.IndexByte(name, '}')
		if end < 0 {
			return nil, bad()
		}
		key = Name{Space: collapse(name[2:end]), Local: name[end+1:]}
	case strings.Contains(name, ":"):
		prefix, local, _ := strings.Cut(name, ":")
		uri, ok := "", false
		if isNCName(prefix) && s.ns != nil {
			uri, ok = s.ns(prefix)
		}
		if !ok {
			return nil, bad()
		}
		key = Name{Space: uri, Local: local}
	default:
		key = Name{Local: name}
	}
	f := s.formats[key]
	if f == nil || !isNCName(key.Local) {
		return nil, bad()
	}
	return f, nil
}

func init() {
	formatNumber := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		f := s.formats[Name{}]
		if len(a) > 2 && len(a[2]) > 0 {
			var err *Error
			if f, err = s.formatByName(str(a[2])); err != nil {
				return nil, err
			}
		}
		var v Atomic
		if len(a[0]) > 0 {
			v = a[0][0].(Atomic)
		}
		out, err := f.formatNumber(v, len(a[0]) == 0, str(a[1]))
		if err != nil {
			return nil, err
		}
		if err := c.checkString(len(out)); err != nil {
			return nil, err
		}
		return seqStr(out), nil
	}
	fn("format-number", "xs:numeric?, xs:string", "xs:string", formatNumber)
	fn("format-number", "xs:numeric?, xs:string, xs:string?", "xs:string", formatNumber)
}
