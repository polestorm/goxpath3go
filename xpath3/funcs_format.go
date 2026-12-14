package xpath3

import (
	"math/big"
	"strconv"
	"strings"
	"unicode"
)

// fn:format-dateTime, fn:format-date, fn:format-time (F&O 3.1, 9.8).
//
// Wybory zostawione implementacji: języki angielski i polski (inny dostaje angielski z przedrostkiem „[Language: en]”),
// kalendarze AD (domyślny) i ISO (inny dostaje AD z przedrostkiem „[Calendar: AD]”), miejsce jest pomijane,
// nazwy stref tylko dla kilku przesunięć, reszta jako +01:01.

func dateFormatErr(msg string) *Error { return xerr("FOFD1340", msg) }

var (
	monthNames = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September",
		"October", "November", "December"}
	dayNames = []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	// calendarNames: oznaczenia kalendarzy z F&O 9.8.4.8
	calendarNames = map[string]bool{"AD": true, "AH": true, "AME": true, "AM": true, "AP": true, "AS": true,
		"BE": true, "CB": true, "CE": true, "CL": true, "CS": true, "EE": true, "FE": true, "ISO": true, "JE": true,
		"KE": true, "KY": true, "ME": true, "MS": true, "NS": true, "OS": true, "RS": true, "SE": true, "SH": true,
		"SS": true, "TE": true, "VE": true, "VS": true}
	// zoneNames: nazwy stref dla [ZN], gdy nie ma miejsca (przesunięcie w minutach)
	zoneNames = map[int16]string{-600: "HST", -540: "AKST", -480: "PST", -420: "MST", -360: "CST", -300: "EST",
		0: "GMT", 60: "CET", 120: "EET", 330: "IST"}
)

// marker to jeden znacznik zmiennej obrazu, [Y0001] albo [MNn,3-3].
type marker struct {
	spec   byte
	first  string
	second byte
	// minW, maxW: szerokość; 0 znaczy brak (albo *)
	minW, maxW int
	hasWidth   bool
}

func parseMarker(body string) (marker, *Error) {
	var clean []rune
	for _, r := range body {
		if !unicode.IsSpace(r) {
			clean = append(clean, r)
		}
	}
	if len(clean) == 0 {
		return marker{}, dateFormatErr("an empty variable marker in the picture")
	}
	if clean[0] > unicode.MaxASCII || !strings.ContainsRune("YMDdFWwHhPmsfZzCE", clean[0]) {
		return marker{}, dateFormatErr("unknown component specifier " + strconv.Quote(string(clean[0])) + " in the picture")
	}
	m := marker{spec: byte(clean[0])}
	rest := string(clean[1:])
	if i := strings.LastIndexByte(rest, ','); i >= 0 {
		width := rest[i+1:]
		rest = rest[:i]
		m.hasWidth = true
		lo, hi, ranged := strings.Cut(width, "-")
		bound := func(s string) (int, bool) {
			if s == "*" {
				return 0, true
			}
			n, err := strconv.Atoi(s)
			return n, err == nil && n >= 1 && n < 1<<16 && s[0] != '+'
		}
		var ok1, ok2 bool
		m.minW, ok1 = bound(lo)
		ok2 = true
		if ranged {
			m.maxW, ok2 = bound(hi)
		}
		if !ok1 || !ok2 || m.maxW != 0 && m.maxW < m.minW {
			return marker{}, dateFormatErr("the width modifier " + strconv.Quote(width) + " is not valid")
		}
	}
	m.first = rest
	if r := []rune(rest); len(r) > 1 {
		if last := r[len(r)-1]; last == 'a' || last == 't' || last == 'c' || last == 'o' {
			m.first, m.second = string(r[:len(r)-1]), byte(last)
		}
	}
	return m, nil
}

// dateFormatter trzyma to, co wspólne dla jednego wywołania funkcji.
type dateFormatter struct {
	typ Type
	d   *dateTime
	iso bool
	// lang: "pl" albo angielski
	lang string
	// withDay: obraz ma składnik D, więc polska nazwa miesiąca stoi w dopełniaczu (14 grudnia)
	withDay bool
}

func (f *dateFormatter) weekday() int { // 1 = poniedziałek
	return int(floorDiv(daysFromCivil(f.d.year, f.d.month, f.d.day)+3, 7)*-7 + daysFromCivil(f.d.year, f.d.month, f.d.day) + 3 + 1)
}

// thursday: dzień (liczba dni od epoki) czwartku tygodnia, w którym leży data.
func (f *dateFormatter) thursday() int64 {
	return daysFromCivil(f.d.year, f.d.month, f.d.day) - int64(f.weekday()) + 4
}

func (f *dateFormatter) format(picture string) (string, *Error) {
	var b strings.Builder
	f.withDay = strings.Contains(strings.ReplaceAll(picture, "[[", ""), "[D")
	for i := 0; i < len(picture); {
		switch c := picture[i]; {
		case c == '[' && strings.HasPrefix(picture[i:], "[["):
			b.WriteByte('[')
			i += 2
		case c == '[':
			end := strings.IndexByte(picture[i:], ']')
			if end < 0 {
				return "", dateFormatErr("a variable marker in the picture is not closed")
			}
			m, err := parseMarker(picture[i+1 : i+end])
			if err != nil {
				return "", err
			}
			s, err := f.component(m)
			if err != nil {
				return "", err
			}
			b.WriteString(s)
			i += end + 1
		case c == ']':
			if !strings.HasPrefix(picture[i:], "]]") {
				return "", dateFormatErr("a ] in the picture is not doubled")
			}
			b.WriteByte(']')
			i += 2
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String(), nil
}

func hasDigit(s string) bool {
	for _, r := range s {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

func padRight(s string, min int) string {
	for n := len([]rune(s)); n < min; n++ {
		s += " "
	}
	return s
}

func (f *dateFormatter) component(m marker) (string, *Error) {
	p := f.typ.primitive()
	missing := false
	switch m.spec {
	case 'Y', 'M', 'D', 'd', 'F', 'W', 'w', 'E':
		missing = p == TypeTime
	case 'H', 'h', 'P', 'm', 's', 'f':
		missing = p == TypeDate
	}
	if missing {
		return "", xerr("FOFD1350", "the component "+string(m.spec)+" is not available in a value of type "+f.typ.String())
	}
	d := f.d
	var value int64
	var names, short []string
	def := "1"
	switch m.spec {
	case 'Y':
		value = d.year
		if !f.iso && value <= 0 {
			value = 1 - value
		}
		if value < 0 {
			value = -value
		}
	case 'M':
		value, names = int64(d.month), monthNames
		switch {
		case f.lang == "pl" && f.withDay:
			names = polishMonthsGenitive
		case f.lang == "pl":
			names = polishMonths
		}
	case 'D':
		value = int64(d.day)
	case 'd':
		value = daysFromCivil(d.year, d.month, d.day) - daysFromCivil(d.year, 1, 1) + 1
	case 'F':
		value, names, def = int64(f.weekday()), dayNames, "n"
		if f.lang == "pl" {
			names, short = polishDays, polishDaysShort
		}
	case 'W':
		// tydzień ISO: numer czwartku tego tygodnia w jego roku
		th := f.thursday()
		y, _, _ := civilFromDays(th)
		value = (th-daysFromCivil(y, 1, 1))/7 + 1
	case 'w':
		_, _, day := civilFromDays(f.thursday())
		value = int64(day-1)/7 + 1
	case 'H':
		value = int64(d.hour)
	case 'h':
		value = int64(d.hour) % 12
		if value == 0 {
			value = 12
		}
	case 'm':
		value, def = int64(d.minute), "01"
	case 's':
		value, def = int64(d.second), "01"
	case 'f':
		return f.fraction(m)
	case 'Z', 'z':
		return f.timezone(m)
	case 'P':
		name := "Am"
		if d.hour >= 12 {
			name = "Pm"
		}
		return named(name, m), nil
	case 'C':
		if f.iso {
			return named("ISO", m), nil
		}
		return named("AD", m), nil
	case 'E':
		switch {
		case f.iso && d.year < 0:
			return "-", nil
		case f.iso:
			return "", nil
		case d.year <= 0 && f.lang == "pl":
			return named("p.n.e.", m), nil
		case f.lang == "pl":
			return named("n.e.", m), nil
		case d.year <= 0:
			return named("BC", m), nil
		}
		return named("AD", m), nil
	}
	first := m.first
	if first == "" {
		first = def
	}
	if first == "n" || first == "N" || first == "Nn" {
		if names == nil {
			first = "1"
		} else {
			mm := m
			mm.first = first
			if short != nil && mm.maxW != 0 && len([]rune(names[value-1])) > mm.maxW && len([]rune(short[value-1])) <= mm.maxW {
				return named(short[value-1], mm), nil
			}
			return named(names[value-1], mm), nil
		}
	}
	tok, err := parseNumToken(first)
	if err != nil {
		return "", dateFormatErr(err.Message)
	}
	tok.ordinal = m.second == 'o'
	tok.lang = f.lang
	if m.spec == 'Y' {
		n := 0
		switch {
		case m.hasWidth && m.maxW != 0:
			n = m.maxW
		case tok.kind == 'd' && hasDigit(first) && tok.width >= 2:
			n = tok.width
		}
		if n > 0 && n < 18 {
			mod := int64(1)
			for i := 0; i < n; i++ {
				mod *= 10
			}
			value %= mod
		}
	}
	if tok.kind == 'd' && m.hasWidth && m.minW > tok.mandatory {
		tok.mandatory = m.minW
	}
	out := tok.format(big.NewInt(value))
	if tok.kind != 'd' {
		out = padRight(out, m.minW)
	}
	return out, nil
}

// named zapisuje nazwę według modyfikatora n, N albo Nn (domyślnie n) i dopasowuje ją do szerokości.
func named(name string, m marker) string {
	if m.maxW != 0 {
		// skrót: trzy pierwsze litery (Mon, Jan), a przy mniejszej szerokości tyle, ile się mieści
		if r := []rune(name); len(r) > m.maxW {
			name = string(r[:min(m.maxW, 3)])
		}
	}
	switch m.first {
	case "N":
		name = strings.ToUpper(name)
	case "Nn":
		name = titleCase(name)
	default:
		name = strings.ToLower(name)
	}
	return padRight(name, m.minW)
}

// fraction: ułamek sekundy (9.8.4.5), liczony wprost od lewej zamiast przez odwrócenie wzorca.
func (f *dateFormatter) fraction(m marker) (string, *Error) {
	first := m.first
	if first == "" || !hasDigit(first) {
		first = "1"
	}
	// wzorzec od lewej: cyfry obowiązkowe, potem #; separatory po określonej liczbie cyfr
	zero := rune(-1)
	mandatory, optional := 0, 0
	seps := map[int]rune{}
	prevSep := true
	for _, r := range first {
		switch z, isDigit := digitZero(r); {
		case isDigit:
			if optional > 0 || zero >= 0 && z != zero {
				return "", dateFormatErr("the picture of fractional seconds " + quoteShort(first) + " is not valid")
			}
			zero = z
			mandatory++
			prevSep = false
		case r == '#':
			if mandatory == 0 {
				return "", dateFormatErr("the picture of fractional seconds " + quoteShort(first) + " starts with #")
			}
			optional++
			prevSep = false
		case isAlphanumeric(r) || prevSep:
			return "", dateFormatErr("the picture of fractional seconds " + quoteShort(first) + " is not valid")
		default:
			seps[mandatory+optional] = r
			prevSep = true
		}
	}
	if prevSep {
		return "", dateFormatErr("the picture of fractional seconds " + quoteShort(first) + " is not valid")
	}
	const precision = 6
	switch {
	case !m.hasWidth:
		if mandatory == 1 && optional == 0 && len(seps) == 0 {
			optional = precision - 1
		}
	default:
		if m.minW > mandatory {
			grow := m.minW - mandatory
			mandatory = m.minW
			optional = max(0, optional-grow)
		}
		limit := m.maxW
		if limit == 0 {
			limit = max(precision, mandatory)
		}
		if mandatory+optional < limit {
			optional = limit - mandatory
		}
	}
	digits := strconv.Itoa(int(f.d.micro) + 1_000_000)[1:]
	for len(digits) < mandatory+optional {
		digits += "0"
	}
	digits = digits[:mandatory+optional]
	for len(digits) > mandatory && digits[len(digits)-1] == '0' {
		digits = digits[:len(digits)-1]
	}
	var b strings.Builder
	for i := 0; i < len(digits); i++ {
		if c, ok := seps[i]; ok && i > 0 {
			b.WriteRune(c)
		}
		b.WriteRune(zero + rune(digits[i]-'0'))
	}
	return b.String(), nil
}

// timezone: składniki Z i z (9.8.4.6).
func (f *dateFormatter) timezone(m marker) (string, *Error) {
	d := f.d
	first := m.first
	if !d.hasTZ {
		if first == "Z" {
			return "J", nil
		}
		return "", nil
	}
	numeric := func(pattern string) (string, *Error) {
		// rozkład wzorca: cyfry godzin, separator, cyfry minut
		var zero rune = -1
		var sep rune = -1
		hourDigits, minuteDigits := 0, 0
		for _, r := range pattern {
			switch z, isDigit := digitZero(r); {
			case isDigit:
				if zero >= 0 && z != zero {
					return "", dateFormatErr("the digits of the timezone picture " + quoteShort(pattern) + " are from different families")
				}
				zero = z
				if sep >= 0 {
					minuteDigits++
				} else {
					hourDigits++
				}
			case r == '#' || isAlphanumeric(r) || sep >= 0 || hourDigits == 0:
				return "", dateFormatErr("the timezone picture " + quoteShort(pattern) + " is not valid")
			default:
				sep = r
			}
		}
		if hourDigits == 0 || sep >= 0 && minuteDigits == 0 {
			return "", dateFormatErr("the timezone picture " + quoteShort(pattern) + " is not valid")
		}
		tz := int(d.tz)
		if tz == 0 && m.second == 't' {
			return "Z", nil
		}
		sign := "+"
		if tz < 0 {
			sign, tz = "-", -tz
		}
		h, min := tz/60, tz%60
		digits := func(v, width int) string {
			s := strconv.Itoa(v)
			for len(s) < width {
				s = "0" + s
			}
			var b strings.Builder
			for i := 0; i < len(s); i++ {
				b.WriteRune(zero + rune(s[i]-'0'))
			}
			return b.String()
		}
		switch {
		case sep >= 0:
			return sign + digits(h, hourDigits) + string(sep) + digits(min, 2), nil
		case hourDigits >= 3:
			return sign + digits(h*100+min, hourDigits), nil
		case min != 0:
			return sign + digits(h, hourDigits) + ":" + digits(min, 2), nil
		}
		return sign + digits(h, hourDigits), nil
	}
	var out string
	var err *Error
	switch {
	case first == "Z":
		tz := int(d.tz)
		switch {
		case tz%60 != 0 || tz < -720 || tz > 720:
			out, err = numeric("01:01")
		case tz == 0:
			out = "Z"
		case tz > 0:
			// A…M bez J
			letter := 'A' + rune(tz/60-1)
			if letter >= 'J' {
				letter++
			}
			out = string(letter)
		default:
			out = string('N' + rune(-tz/60-1))
		}
		return padRight(out, m.minW), err
	case first == "N" || first == "n" || first == "Nn":
		if name, ok := zoneNames[d.tz]; ok {
			return padRight(name, m.minW), nil
		}
		out, err = numeric("01:01")
	case first == "":
		out, err = numeric("01:01")
	case hasDigit(first):
		out, err = numeric(first)
	default:
		out, err = numeric("01:01")
	}
	if err != nil {
		return "", err
	}
	if m.spec == 'z' {
		out = "GMT" + out
	}
	return padRight(out, m.minW), nil
}

// calendarArg sprawdza argument $calendar; iso, gdy kalendarz ISO; fallback, gdy kalendarza nie obsługujemy.
func calendarArg(s *staticCtx, name string) (iso, fallback bool, err *Error) {
	space, local := "", name
	switch {
	case strings.HasPrefix(name, "Q{"):
		end := strings.IndexByte(name, '}')
		if end < 0 {
			return false, false, dateFormatErr("the calendar " + strconv.Quote(name) + " is not a valid EQName")
		}
		space, local = strings.TrimSpace(name[2:end]), name[end+1:]
	case strings.Contains(name, ":"):
		prefix, l, _ := strings.Cut(name, ":")
		uri, ok := "", false
		if isNCName(prefix) && s != nil && s.ns != nil {
			uri, ok = s.ns(prefix)
		}
		if !ok {
			return false, false, dateFormatErr("the calendar " + strconv.Quote(name) + " is not a valid EQName")
		}
		space, local = uri, l
	}
	if !isNCName(local) {
		return false, false, dateFormatErr("the calendar " + strconv.Quote(name) + " is not a valid EQName")
	}
	if space != "" {
		return false, true, nil
	}
	if !calendarNames[local] {
		return false, false, dateFormatErr("unknown calendar " + strconv.Quote(name))
	}
	switch local {
	case "ISO":
		return true, false, nil
	case "AD", "CE":
		return false, false, nil
	}
	return false, true, nil
}

func init() {
	register := func(local string, typ Type) {
		impl := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
			d, ok := optDateTime(a[0])
			if !ok {
				return nil, nil
			}
			f := &dateFormatter{typ: typ, d: d, lang: "en"}
			prefix := ""
			if len(a) > 2 {
				if len(a[2]) > 0 {
					known := false
					if f.lang, known = languageOf(str(a[2])); !known {
						prefix += "[Language: en]"
					}
				}
				if len(a[3]) > 0 {
					iso, fallback, err := calendarArg(s, str(a[3]))
					if err != nil {
						return nil, err
					}
					f.iso = iso
					if fallback {
						prefix += "[Calendar: AD]"
					}
				}
			}
			out, err := f.format(str(a[1]))
			if err != nil {
				return nil, err
			}
			if err := c.checkString(len(out)); err != nil {
				return nil, err
			}
			return seqStr(prefix + out), nil
		}
		name := typ.String()
		fn(local, name+"?, xs:string", "xs:string?", impl)
		fn(local, name+"?, xs:string, xs:string?, xs:string?, xs:string?", "xs:string?", impl)
	}
	register("format-dateTime", TypeDateTime)
	register("format-date", TypeDate)
	register("format-time", TypeTime)
}
