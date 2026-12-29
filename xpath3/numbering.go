package xpath3

import (
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Numbering: fn:format-integer (F&O 3.1, 4.6) and the presentation modifiers in fn:format-dateTime (9.8.4).
//
// Word and ordinal sequences exist for English and Polish (numbering_pl.go); another language gets English,
// and a request we do not support gets decimal numbers, as the recommendation provides (this is not an error).

func pictureErr(msg string) *Error { return xerr("FODF1310", msg) }

// numToken is a recognized format token.
type numToken struct {
	// kind: 'd' a digit pattern, 'a' and 'A' letters, 'i' and 'I' Roman numerals, 'w', 'W', 'T' (Ww) words
	kind byte
	// digit pattern: the zero of the digit family, the number of mandatory digits, the grouping separators
	zero      rune
	mandatory int
	// width: the number of digit characters in the pattern (mandatory and #)
	width   int
	seps    []groupSep
	regular bool
	// ordinal: the o modifier
	ordinal bool
	// lang: "pl" or English
	lang string
}

type groupSep struct {
	pos int
	c   rune
}

// digitZero returns the zero of the digit family that r belongs to (category Nd); ok is false when r is not a digit.
func digitZero(r rune) (rune, bool) {
	if !unicode.IsDigit(r) {
		return 0, false
	}
	start := r
	for unicode.IsDigit(start - 1) {
		start--
	}
	return r - (r-start)%10, true
}

func isAlphanumeric(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }

// parseNumToken recognizes the primary format token; an unknown token gives the pattern "1".
func parseNumToken(primary string) (numToken, *Error) {
	hasDigit := false
	for _, r := range primary {
		if unicode.IsDigit(r) {
			hasDigit = true
			break
		}
	}
	if !hasDigit {
		switch primary {
		case "a", "A", "i", "I", "w", "W":
			return numToken{kind: primary[0]}, nil
		case "Ww":
			return numToken{kind: 'T'}, nil
		}
		return numToken{kind: 'd', zero: '0', mandatory: 1, width: 1}, nil
	}
	tok := numToken{kind: 'd'}
	runes := []rune(primary)
	digits := 0 // digits and # characters so far
	prevSep := true
	for _, r := range runes {
		switch z, isDigit := digitZero(r); {
		case isDigit:
			if tok.mandatory > 0 && z != tok.zero {
				return tok, pictureErr("the digits of the picture " + quoteShort(primary) + " are from different families")
			}
			tok.zero = z
			tok.mandatory++
			digits++
			prevSep = false
		case r == '#':
			if tok.mandatory > 0 {
				return tok, pictureErr("in the picture " + quoteShort(primary) + " a # follows a digit")
			}
			digits++
			prevSep = false
		case isAlphanumeric(r):
			return tok, pictureErr("the picture " + quoteShort(primary) + " mixes digits with letters")
		default:
			if prevSep {
				return tok, pictureErr("a grouping separator in the picture " + quoteShort(primary) + " is at the start or next to another")
			}
			tok.seps = append(tok.seps, groupSep{digits, r})
			prevSep = true
		}
	}
	if prevSep {
		return tok, pictureErr("the picture " + quoteShort(primary) + " ends with a grouping separator")
	}
	tok.width = digits
	// positions counted from the right
	for i := range tok.seps {
		tok.seps[i].pos = digits - tok.seps[i].pos
	}
	if n := len(tok.seps); n > 0 {
		g := tok.seps[n-1].pos
		tok.regular = true
		for i, s := range tok.seps {
			if s.c != tok.seps[0].c || s.pos != g*(n-i) {
				tok.regular = false
			}
		}
		// every multiple of G smaller than the number of pattern characters must have a separator
		if tok.regular && g*(n+1) < digits {
			tok.regular = false
		}
	}
	return tok, nil
}

func quoteShort(s string) string {
	if len(s) > 40 {
		s = strings.ToValidUTF8(s[:40], "") + "…"
	}
	return `"` + s + `"`
}

// splitPicture splits the picture of fn:format-integer into the primary token and the modifier, and checks it.
func splitPicture(picture string) (primary string, ordinal bool, err *Error) {
	primary, modifier := picture, ""
	if i := strings.LastIndexByte(picture, ';'); i >= 0 {
		primary, modifier = picture[:i], picture[i+1:]
	}
	if primary == "" {
		return "", false, pictureErr("the picture has no primary format token")
	}
	// ^([co](\(.+\))?)?[at]?$
	m := modifier
	if m != "" && (m[0] == 'c' || m[0] == 'o') {
		ordinal = m[0] == 'o'
		m = m[1:]
		if strings.HasPrefix(m, "(") {
			end := strings.LastIndexByte(m, ')')
			if end < 2 {
				return "", false, pictureErr("the format modifier " + quoteShort(modifier) + " is not valid")
			}
			m = m[end+1:]
		}
	}
	if m != "" && m != "a" && m != "t" {
		return "", false, pictureErr("the format modifier " + quoteShort(modifier) + " is not valid")
	}
	return primary, ordinal, nil
}

// formatIntegerPicture: fn:format-integer.
func formatIntegerPicture(v *big.Int, picture, lang string) (string, *Error) {
	primary, ordinal, err := splitPicture(picture)
	if err != nil {
		return "", err
	}
	tok, err := parseNumToken(primary)
	if err != nil {
		return "", err
	}
	tok.ordinal = ordinal
	tok.lang = lang
	if v.Sign() < 0 {
		return "-" + tok.format(new(big.Int).Neg(v)), nil
	}
	return tok.format(v), nil
}

// format writes a non-negative number.
func (t numToken) format(v *big.Int) string {
	switch t.kind {
	case 'a', 'A':
		if s, ok := alphabetic(v, t.kind == 'A'); ok {
			return s
		}
	case 'i', 'I':
		if s, ok := roman(v); ok {
			if t.kind == 'i' {
				s = strings.ToLower(s)
			}
			return s
		}
	case 'w', 'W', 'T':
		words := englishWords
		if t.lang == "pl" {
			words = polishWords
		}
		if s, ok := words(v, t.ordinal); ok {
			switch t.kind {
			case 'W':
				s = strings.ToUpper(s)
			case 'T':
				s = titleCase(s)
			}
			return s
		}
	}
	zero, mandatory := t.zero, t.mandatory
	if t.kind != 'd' {
		zero, mandatory = '0', 1
	}
	s := v.String()
	if len(s) < mandatory {
		s = strings.Repeat("0", mandatory-len(s)) + s
	}
	n := len(s)
	var b strings.Builder
	for i := 0; i < n; i++ {
		if pos := n - i; i > 0 && t.kind == 'd' {
			if c, ok := t.separatorAt(pos); ok {
				b.WriteRune(c)
			}
		}
		b.WriteRune(zero + rune(s[i]-'0'))
	}
	switch {
	case !t.ordinal:
	case t.lang == "pl":
		b.WriteByte('.')
	default:
		b.WriteString(englishOrdinalSuffix(s))
	}
	return b.String()
}

// separatorAt: the separator standing before the digit that has pos digits to its right (including itself).
func (t numToken) separatorAt(pos int) (rune, bool) {
	if len(t.seps) == 0 {
		return 0, false
	}
	if t.regular {
		g := t.seps[len(t.seps)-1].pos
		return t.seps[0].c, pos%g == 0
	}
	for _, s := range t.seps {
		if s.pos == pos {
			return s.c, true
		}
	}
	return 0, false
}

func alphabetic(v *big.Int, upper bool) (string, bool) {
	if v.Sign() <= 0 || !v.IsInt64() {
		return "", false
	}
	n := v.Int64()
	base := byte('a')
	if upper {
		base = 'A'
	}
	var buf []byte
	for n > 0 {
		n--
		buf = append(buf, base+byte(n%26))
		n /= 26
	}
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf), true
}

func roman(v *big.Int) (string, bool) {
	if v.Sign() <= 0 || !v.IsInt64() || v.Int64() > 9999 {
		return "", false
	}
	n := int(v.Int64())
	values := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	signs := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	var b strings.Builder
	for i, val := range values {
		for n >= val {
			b.WriteString(signs[i])
			n -= val
		}
	}
	return b.String(), true
}

var (
	englishOnes = []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten",
		"eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
	englishTens   = []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
	englishScales = []string{"", "thousand", "million", "billion", "trillion", "quadrillion", "quintillion",
		"sextillion", "septillion", "octillion", "nonillion", "decillion"}
	englishOrdinals = map[string]string{"one": "first", "two": "second", "three": "third", "five": "fifth",
		"eight": "eighth", "nine": "ninth", "twelve": "twelfth"}
)

// englishWords writes a number in English words (with "and" after hundreds, as in the recommendation's example).
func englishWords(v *big.Int, ordinal bool) (string, bool) {
	digits := v.String()
	if len(digits) > 3*len(englishScales) {
		return "", false
	}
	var words string
	if v.Sign() == 0 {
		words = "zero"
	} else {
		for len(digits)%3 != 0 {
			digits = "0" + digits
		}
		groups := len(digits) / 3
		var parts []string
		for g := 0; g < groups; g++ {
			n := int(digits[3*g]-'0')*100 + int(digits[3*g+1]-'0')*10 + int(digits[3*g+2]-'0')
			if n == 0 {
				continue
			}
			var p []string
			if h := n / 100; h > 0 {
				p = append(p, englishOnes[h]+" hundred")
			}
			if r := n % 100; r > 0 {
				small := englishOnes[min(r, 19)]
				if r >= 20 {
					small = englishTens[r/10]
					if r%10 != 0 {
						small += "-" + englishOnes[r%10]
					}
				}
				// "and" after hundreds, and in the last group also after thousands (one thousand and one)
				if len(p) > 0 || g == groups-1 && len(parts) > 0 {
					p = append(p, "and")
				}
				p = append(p, small)
			}
			if scale := englishScales[groups-1-g]; scale != "" {
				p = append(p, scale)
			}
			parts = append(parts, strings.Join(p, " "))
		}
		words = strings.Join(parts, " ")
	}
	if !ordinal {
		return words, true
	}
	// an ordinal numeral: the last word changes
	cut := strings.LastIndexAny(words, " -") + 1
	last := words[cut:]
	switch o, ok := englishOrdinals[last]; {
	case ok:
		last = o
	case strings.HasSuffix(last, "y"):
		last = last[:len(last)-1] + "ieth"
	default:
		last += "th"
	}
	return words[:cut] + last, true
}

// englishOrdinalSuffix: st, nd, rd, th for the decimal form.
func englishOrdinalSuffix(digits string) string {
	n := len(digits)
	if n >= 2 && digits[n-2] == '1' {
		return "th"
	}
	switch digits[n-1] {
	case '1':
		return "st"
	case '2':
		return "nd"
	case '3':
		return "rd"
	}
	return "th"
}

// titleCase: a capital first letter of every word except "and".
func titleCase(s string) string {
	var b strings.Builder
	start := true
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if start && !strings.HasPrefix(s[i:], "and ") {
			r = unicode.ToUpper(r)
		}
		b.WriteRune(r)
		start = r == ' ' || r == '-'
		i += size
	}
	return b.String()
}

func init() {
	formatInteger := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return seqStr(""), nil
		}
		lang := "en"
		if len(a) > 2 && len(a[2]) > 0 {
			lang, _ = languageOf(str(a[2]))
		}
		out, err := formatIntegerPicture(a[0][0].(Atomic).bigInt(), str(a[1]), lang)
		if err != nil {
			return nil, err
		}
		return seqStr(out), nil
	}
	fn("format-integer", "xs:integer?, xs:string", "xs:string", formatInteger)
	fn("format-integer", "xs:integer?, xs:string, xs:string?", "xs:string", formatInteger)
}
