package xpath3

import (
	"encoding/base64"
	"encoding/hex"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/polestorm/goxmlgo/xmlchars"
)

// Item is an item of the data model: a *Node, an Atomic, a *Map, an *Array or a *Function.
type Item interface {
	isItem()
}

// Sequence is a value of XPath 3.1: an ordered sequence of items. A sequence is never nested, and a single
// item is the same as a sequence of that item.
type Sequence []Item

func (*Node) isItem()  {}
func (Atomic) isItem() {}

// Name is an expanded name: a namespace name and a local name.
type Name struct {
	// Space is the namespace name; empty for a name in no namespace.
	Space string
	// Local is the local part.
	Local string
}

// qname to wartość xs:QName albo xs:NOTATION: nazwa rozszerzona z prefiksem, który nie bierze udziału
// w porównaniu.
type qname struct {
	space, local, prefix string
}

// Atomic is an atomic value: a value of one of the built-in atomic types. The zero Atomic is not a value.
// Atomic values are made by the constructors (String, Integer, Double, …), by Cast and by expressions; they
// never change.
type Atomic struct {
	typ Type
	// s: napisy, xs:untypedAtomic, xs:anyURI; surowe bajty typów binarnych
	s string
	// f: xs:double i xs:float (float trzymany jako float64 o wartości float32)
	f float64
	// i: xs:boolean (0, 1); liczba całkowita albo współczynnik xs:decimal, gdy big == nil
	i int64
	// big: liczba całkowita albo współczynnik xs:decimal poza zakresem int64
	big *big.Int
	// scale: liczba cyfr po przecinku xs:decimal
	scale int32
	// x: *qname, wartości dat i czasów trwania
	x any
}

// Type returns the type of the value.
func (a Atomic) Type() Type { return a.typ }

// String returns an xs:string.
func String(s string) Atomic { return Atomic{typ: TypeString, s: s} }

// UntypedAtomic returns an xs:untypedAtomic.
func UntypedAtomic(s string) Atomic { return Atomic{typ: TypeUntypedAtomic, s: s} }

// Boolean returns an xs:boolean.
func Boolean(b bool) Atomic {
	if b {
		return Atomic{typ: TypeBoolean, i: 1}
	}
	return Atomic{typ: TypeBoolean}
}

// Integer returns an xs:integer.
func Integer(i int64) Atomic { return Atomic{typ: TypeInteger, i: i} }

// Double returns an xs:double.
func Double(f float64) Atomic { return Atomic{typ: TypeDouble, f: f} }

// Float returns an xs:float.
func Float(f float32) Atomic { return Atomic{typ: TypeFloat, f: float64(f)} }

// QName returns an xs:QName with the given namespace name, local name and prefix.
func QName(space, local, prefix string) Atomic {
	return Atomic{typ: TypeQName, x: &qname{space, local, prefix}}
}

func bigInteger(b *big.Int) Atomic {
	if b.IsInt64() {
		return Atomic{typ: TypeInteger, i: b.Int64()}
	}
	return Atomic{typ: TypeInteger, big: b}
}

func decimalValue(d dec) Atomic {
	if d.c.IsInt64() {
		return Atomic{typ: TypeDecimal, i: d.c.Int64(), scale: d.scale}
	}
	return Atomic{typ: TypeDecimal, big: d.c, scale: d.scale}
}

// dec zwraca wartość xs:decimal albo xs:integer jako liczbę dziesiętną.
func (a Atomic) dec() dec {
	if a.big != nil {
		return dec{a.big, a.scale}
	}
	return dec{big.NewInt(a.i), a.scale}
}

func (a Atomic) bigInt() *big.Int {
	if a.big != nil {
		return a.big
	}
	return big.NewInt(a.i)
}

func (a Atomic) qname() *qname { return a.x.(*qname) }

// Bool returns the value of an xs:boolean; false for other types.
func (a Atomic) Bool() bool { return a.typ == TypeBoolean && a.i != 0 }

// Int64 returns the value of an xs:integer (or of a type derived from it) that fits in an int64.
func (a Atomic) Int64() (int64, bool) {
	if !a.typ.isInteger() || a.big != nil {
		return 0, false
	}
	return a.i, true
}

// Float64 returns the value of a numeric type as a float64, rounded when it has no exact float64; NaN for
// other types.
func (a Atomic) Float64() float64 {
	switch a.typ.primitive() {
	case TypeDouble, TypeFloat:
		return a.f
	case TypeDecimal:
		if a.big == nil && a.scale == 0 {
			return float64(a.i)
		}
		return a.dec().float64()
	}
	return math.NaN()
}

// String returns the value cast to xs:string (F&O 19.1): the canonical representation of the value.
func (a Atomic) String() string {
	switch a.typ.primitive() {
	case TypeString, TypeUntypedAtomic, TypeAnyURI:
		return a.s
	case TypeBoolean:
		if a.i != 0 {
			return "true"
		}
		return "false"
	case TypeDecimal:
		if a.scale == 0 {
			if a.big != nil {
				return a.big.String()
			}
			return strconv.FormatInt(a.i, 10)
		}
		return a.dec().String()
	case TypeDouble:
		return formatDouble(a.f, 64)
	case TypeFloat:
		return formatDouble(a.f, 32)
	case TypeQName, TypeNOTATION:
		q := a.qname()
		if q.prefix != "" {
			return q.prefix + ":" + q.local
		}
		return q.local
	case TypeHexBinary:
		return strings.ToUpper(hex.EncodeToString([]byte(a.s)))
	case TypeBase64Binary:
		return base64.StdEncoding.EncodeToString([]byte(a.s))
	}
	if s, ok := a.x.(interface{ String() string }); ok {
		return s.String()
	}
	return ""
}

// formatDouble zapisuje xs:double (bits 64) albo xs:float (bits 32) według F&O 19.1.2.3.
func formatDouble(f float64, bits int) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "INF"
	case math.IsInf(f, -1):
		return "-INF"
	case f == 0:
		if math.Signbit(f) {
			return "-0"
		}
		return "0"
	}
	if abs := math.Abs(f); abs >= 1e-6 && abs < 1e6 {
		return strconv.FormatFloat(f, 'f', -1, bits)
	}
	s := strconv.FormatFloat(f, 'E', -1, bits) // d.dddE±xx
	mant, exp, _ := strings.Cut(s, "E")
	if !strings.Contains(mant, ".") {
		mant += ".0"
	}
	sign := ""
	if exp[0] == '-' {
		sign = "-"
	}
	exp = strings.TrimLeft(exp[1:], "0")
	if exp == "" {
		exp = "0"
	}
	return mant + "E" + sign + exp
}

// isXMLSpace: biały znak XML.
func isXMLSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

// collapse usuwa białe znaki z brzegów i zwija wewnętrzne ciągi do jednej spacji (whiteSpace=collapse).
func collapse(s string) string {
	// szybka ścieżka: nic do zmiany
	clean := true
	for i := 0; i < len(s); i++ {
		if isXMLSpace(s[i]) && (s[i] != ' ' || i == 0 || i == len(s)-1 || s[i-1] == ' ') {
			clean = false
			break
		}
	}
	if clean {
		return s
	}
	var b strings.Builder
	space := false
	for i := 0; i < len(s); i++ {
		if isXMLSpace(s[i]) {
			space = true
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		space = false
		b.WriteByte(s[i])
	}
	return b.String()
}

// parseDouble czyta zapis leksykalny xs:double i xs:float (XSD 1.1: także "+INF").
func parseDouble(s string, bits int) (float64, bool) {
	switch s {
	case "INF", "+INF":
		return math.Inf(1), true
	case "-INF":
		return math.Inf(-1), true
	case "NaN":
		return math.NaN(), true
	}
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := 0
	for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		digits++
	}
	if i < len(s) && s[i] == '.' {
		for i++; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
			digits++
		}
	}
	if digits == 0 {
		return 0, false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		start := i
		for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		}
		if i == start {
			return 0, false
		}
	}
	if i != len(s) {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, bits)
	if err != nil && !math.IsInf(f, 0) && f != 0 {
		return 0, false
	}
	return f, true
}

func isNCName(s string) bool {
	for i, r := range s {
		if r == ':' || (i == 0 && !xmlchars.IsNameStart5(r)) || (i > 0 && !xmlchars.IsNameChar5(r)) {
			return false
		}
	}
	return s != ""
}

func isName(s string) bool {
	for i, r := range s {
		if (i == 0 && !xmlchars.IsNameStart5(r)) || (i > 0 && !xmlchars.IsNameChar5(r)) {
			return false
		}
	}
	return s != ""
}

func isNMTOKEN(s string) bool {
	for _, r := range s {
		if !xmlchars.IsNameChar5(r) {
			return false
		}
	}
	return s != ""
}

// isLanguage: [a-zA-Z]{1,8}(-[a-zA-Z0-9]{1,8})*
func isLanguage(s string) bool {
	for n, part := range strings.Split(s, "-") {
		if len(part) < 1 || len(part) > 8 {
			return false
		}
		for i := 0; i < len(part); i++ {
			c := part[i]
			letter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
			if !letter && (n == 0 || c < '0' || c > '9') {
				return false
			}
		}
	}
	return true
}

var (
	maxUint64 = new(big.Int).SetUint64(math.MaxUint64)
)

// integerInRange sprawdza zakres typu pochodnego od xs:integer.
func integerInRange(a Atomic, t Type) bool {
	if a.big != nil {
		switch t {
		case TypeInteger:
			return true
		case TypeNonPositiveInteger, TypeNegativeInteger:
			return a.big.Sign() < 0
		case TypeNonNegativeInteger, TypePositiveInteger:
			return a.big.Sign() > 0
		case TypeUnsignedLong:
			return a.big.Sign() > 0 && a.big.Cmp(maxUint64) <= 0
		}
		return false
	}
	i := a.i
	switch t {
	case TypeInteger, TypeLong:
		return true
	case TypeNonPositiveInteger:
		return i <= 0
	case TypeNegativeInteger:
		return i < 0
	case TypeInt:
		return i >= math.MinInt32 && i <= math.MaxInt32
	case TypeShort:
		return i >= math.MinInt16 && i <= math.MaxInt16
	case TypeByte:
		return i >= math.MinInt8 && i <= math.MaxInt8
	case TypeNonNegativeInteger, TypeUnsignedLong:
		return i >= 0
	case TypeUnsignedInt:
		return i >= 0 && i <= math.MaxUint32
	case TypeUnsignedShort:
		return i >= 0 && i <= math.MaxUint16
	case TypeUnsignedByte:
		return i >= 0 && i <= math.MaxUint8
	case TypePositiveInteger:
		return i > 0
	}
	return false
}

func castErr(a Atomic, t Type) *Error {
	s := a.String()
	if len(s) > 64 {
		s = s[:64] + "…"
	}
	return xerr("FORG0001", "cannot cast "+a.typ.String()+" "+strconv.Quote(s)+" to "+t.String())
}

func castNotAllowed(from, to Type) *Error {
	return xerr("XPTY0004", "casting from "+from.String()+" to "+to.String()+" is not allowed")
}

// nsLookup rozwiązuje prefiks przy rzutowaniu napisu na xs:QName; nil, gdy nie ma kontekstu statycznego.
type nsLookup func(prefix string) (string, bool)

// Cast casts the value to the type t (XPath 3.1, section 3.14.2; F&O 3.1, section 19). Casting a string to
// xs:QName needs the namespaces of the prefixes: use an expression for that.
func (a Atomic) Cast(t Type) (Atomic, error) {
	v, err := castAtomic(a, t, nil)
	if err != nil {
		return Atomic{}, err
	}
	return v, nil
}

// castAtomic rzutuje wartość atomową na typ atomowy t.
func castAtomic(a Atomic, t Type, ns nsLookup) (Atomic, *Error) {
	if !t.atomic() || t == TypeAnyAtomic || t == TypeNOTATION {
		return Atomic{}, xerr("XPST0080", "cannot cast to "+t.String())
	}
	if a.typ == t {
		return a, nil
	}
	sp, tp := a.typ.primitive(), t.primitive()
	// z napisu i xs:untypedAtomic: zapis leksykalny typu docelowego
	if sp == TypeString || sp == TypeUntypedAtomic {
		if tp == TypeString || tp == TypeUntypedAtomic {
			return stringAs(a.s, t, a)
		}
		return parseLexical(a.s, t, a, ns)
	}
	if a.typ.DerivesFrom(t) {
		// w górę hierarchii: ta sama wartość z typem podstawowym
		a.typ = t
		return a, nil
	}
	var v Atomic
	switch tp {
	case TypeString, TypeUntypedAtomic:
		return stringAs(a.String(), t, a)
	case TypeAnyURI:
		return Atomic{}, castNotAllowed(a.typ, t)
	case TypeBoolean:
		switch sp {
		case TypeDouble, TypeFloat:
			v = Boolean(a.f != 0 && !math.IsNaN(a.f))
		case TypeDecimal:
			v = Boolean(a.big != nil || a.i != 0)
		default:
			return Atomic{}, castNotAllowed(a.typ, t)
		}
	case TypeDouble, TypeFloat:
		var f float64
		switch sp {
		case TypeDouble, TypeFloat, TypeDecimal:
			f = a.Float64()
		case TypeBoolean:
			f = float64(a.i)
		default:
			return Atomic{}, castNotAllowed(a.typ, t)
		}
		if tp == TypeFloat {
			f = float64(float32(f))
		}
		v = Atomic{typ: tp, f: f}
	case TypeDecimal:
		switch sp {
		case TypeDouble, TypeFloat:
			if math.IsNaN(a.f) || math.IsInf(a.f, 0) {
				return Atomic{}, xerr("FOCA0002", "cannot cast "+a.String()+" to "+t.String())
			}
			d := decFromFloat(a.f)
			if t.isInteger() {
				v = bigInteger(d.trunc())
			} else {
				v = decimalValue(d)
			}
		case TypeDecimal:
			if t.isInteger() {
				v = bigInteger(a.dec().trunc())
			} else {
				v = a
				v.typ = TypeDecimal
			}
		case TypeBoolean:
			v = Integer(a.i)
			if !t.isInteger() {
				v.typ = TypeDecimal
			}
		default:
			return Atomic{}, castNotAllowed(a.typ, t)
		}
		if v.big != nil && v.big.BitLen() > maxDigits*4 {
			return Atomic{}, xerr("FOCA0003", "the value is too large for "+t.String())
		}
		if t.isInteger() {
			if !integerInRange(v, t) {
				return Atomic{}, castErr(a, t)
			}
		}
	case TypeHexBinary, TypeBase64Binary:
		if sp != TypeHexBinary && sp != TypeBase64Binary {
			return Atomic{}, castNotAllowed(a.typ, t)
		}
		v = Atomic{typ: tp, s: a.s}
	case TypeQName:
		if sp != TypeQName && sp != TypeNOTATION {
			return Atomic{}, castNotAllowed(a.typ, t)
		}
		v = Atomic{typ: TypeQName, x: a.x}
	default:
		return castTemporal(a, t)
	}
	v.typ = t
	return v, nil
}

// stringAs robi wartość typu napisowego t (xs:string i pochodne, xs:untypedAtomic) z tekstu s.
func stringAs(s string, t Type, from Atomic) (Atomic, *Error) {
	ok := true
	switch t {
	case TypeString, TypeUntypedAtomic:
	case TypeNormalizedString:
		s = strings.Map(func(r rune) rune {
			if r == '\t' || r == '\n' || r == '\r' {
				return ' '
			}
			return r
		}, s)
	default:
		s = collapse(s)
		switch t {
		case TypeLanguage:
			ok = isLanguage(s)
		case TypeNMTOKEN:
			ok = isNMTOKEN(s)
		case TypeName:
			ok = isName(s)
		case TypeNCName, TypeID, TypeIDREF, TypeENTITY:
			ok = isNCName(s)
		}
	}
	if !ok {
		return Atomic{}, castErr(from, t)
	}
	return Atomic{typ: t, s: s}, nil
}

// parseLexical czyta zapis leksykalny typu t (innego niż napisowy) z tekstu s; from służy komunikatowi.
func parseLexical(s string, t Type, from Atomic, ns nsLookup) (Atomic, *Error) {
	s = collapse(s)
	var v Atomic
	switch tp := t.primitive(); tp {
	case TypeAnyURI:
		v = Atomic{typ: t, s: s}
	case TypeBoolean:
		switch s {
		case "true", "1":
			v = Boolean(true)
		case "false", "0":
			v = Boolean(false)
		default:
			return Atomic{}, castErr(from, t)
		}
	case TypeDouble, TypeFloat:
		bits := 64
		if tp == TypeFloat {
			bits = 32
		}
		f, ok := parseDouble(s, bits)
		if !ok {
			return Atomic{}, castErr(from, t)
		}
		v = Atomic{typ: t, f: f}
	case TypeDecimal:
		if t.isInteger() {
			if strings.ContainsRune(s, '.') {
				return Atomic{}, castErr(from, t)
			}
			if len(s) < 18 {
				i, err := strconv.ParseInt(s, 10, 64)
				if err != nil || s[0] == '+' && len(s) == 1 {
					return Atomic{}, castErr(from, t)
				}
				v = Integer(i)
			} else {
				d, ok := parseDec(s)
				if !ok {
					if len(s) > maxDigits {
						return Atomic{}, xerr("FOCA0003", "the value is too large for "+t.String())
					}
					return Atomic{}, castErr(from, t)
				}
				v = bigInteger(d.c)
			}
			if !integerInRange(v, t) {
				return Atomic{}, castErr(from, t)
			}
		} else {
			d, ok := parseDec(s)
			if !ok {
				if len(s) > maxDigits {
					return Atomic{}, xerr("FOCA0006", "the value has too many digits for "+t.String())
				}
				return Atomic{}, castErr(from, t)
			}
			v = decimalValue(d)
		}
	case TypeHexBinary:
		b, err := hex.DecodeString(s)
		if err != nil {
			return Atomic{}, castErr(from, t)
		}
		v = Atomic{s: string(b)}
	case TypeBase64Binary:
		b, ok := decodeBase64(s)
		if !ok {
			return Atomic{}, castErr(from, t)
		}
		v = Atomic{s: string(b)}
	case TypeQName:
		prefix, local, found := strings.Cut(s, ":")
		if !found {
			prefix, local = "", prefix
		}
		if !isNCName(local) || (found && !isNCName(prefix)) {
			return Atomic{}, castErr(from, t)
		}
		if ns == nil {
			return Atomic{}, xerr("FONS0004", "no namespace context to cast "+strconv.Quote(s)+" to xs:QName")
		}
		space, ok := ns(prefix)
		if !ok && prefix != "" {
			return Atomic{}, xerr("FONS0004", "prefix "+strconv.Quote(prefix)+" is not bound to a namespace")
		}
		v = Atomic{x: &qname{space, local, prefix}}
	default:
		return parseTemporal(s, t, from)
	}
	v.typ = t
	return v, nil
}

// decodeBase64 czyta zapis xs:base64Binary: białe znaki między znakami są dozwolone, dopełnienie wymagane.
func decodeBase64(s string) ([]byte, bool) {
	if strings.ContainsRune(s, ' ') {
		s = strings.ReplaceAll(s, " ", "")
	}
	if len(s)%4 != 0 {
		return nil, false
	}
	b, err := base64.StdEncoding.Strict().DecodeString(s)
	if err != nil {
		// Strict odrzuca niezerowe bity dopełnienia, których XSD też nie dopuszcza
		return nil, false
	}
	return b, true
}

// castTemporal i parseTemporal: daty, czasy i czasy trwania (etap 2).
func castTemporal(a Atomic, t Type) (Atomic, *Error) {
	if !isTemporal(a.typ.primitive()) || !isTemporal(t.primitive()) {
		return Atomic{}, castNotAllowed(a.typ, t)
	}
	return Atomic{}, ownErr(CodeUnsupported, "dates, times and durations are not supported yet")
}

func parseTemporal(s string, t Type, from Atomic) (Atomic, *Error) {
	return Atomic{}, ownErr(CodeUnsupported, "dates, times and durations are not supported yet ("+t.String()+")")
}

func isTemporal(p Type) bool { return p >= TypeDuration && p <= TypeGMonth }
