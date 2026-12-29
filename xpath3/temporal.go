package xpath3

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
)

// Dates, times and durations (XML Schema 1.1 part 2, 3.3.6–3.3.14; F&O 3.1, chapters 8 and 9).
//
// We count instants and durations in microseconds in int64: a range of about ±292 000 years, a precision of six
// digits of a second's fraction (the recommendation requires at least three). Further digits are truncated. A year
// outside the range ±maxYear gives FODT0001, a duration outside the range FODT0002.

const (
	microsPerSecond = int64(1_000_000)
	microsPerMinute = 60 * microsPerSecond
	microsPerHour   = 60 * microsPerMinute
	microsPerDay    = 24 * microsPerHour
	maxYear         = 250_000
)

// duration is a duration: months and microseconds, with a common sign.
type duration struct {
	months, micros int64
}

// dateTime is a value of any of the eight date and time types; the type of the value says which fields count.
type dateTime struct {
	year                             int64
	month, day, hour, minute, second int8
	micro                            int32
	// tz: the time zone offset in minutes; hasTZ when the lexical form had a time zone
	tz    int16
	hasTZ bool
}

func (a Atomic) duration() *duration { return a.x.(*duration) }
func (a Atomic) dateTime() *dateTime { return a.x.(*dateTime) }

func durationValue(t Type, d duration) Atomic { return Atomic{typ: t, x: &d} }
func dateTimeValue(t Type, d dateTime) Atomic { return Atomic{typ: t, x: &d} }

func dateOverflow() *Error {
	return xerr("FODT0001", "the date or time is outside the supported range")
}
func durationOverflow() *Error {
	return xerr("FODT0002", "the duration is outside the supported range")
}

func floorDiv(a, b int64) int64 {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

func isLeap(y int64) bool { return y%4 == 0 && (y%100 != 0 || y%400 == 0) }

func daysInMonth(y int64, m int8) int8 {
	switch m {
	case 2:
		if isLeap(y) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}

// daysFromCivil: the number of days since 1970-01-01 in the proleptic Gregorian calendar (year 0 is 1 BC).
func daysFromCivil(y int64, m, d int8) int64 {
	mm := int64(m)
	if mm <= 2 {
		y--
		mm += 12
	}
	era := floorDiv(y, 400)
	yoe := y - era*400
	doy := (153*(mm-3)+2)/5 + int64(d) - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

func civilFromDays(z int64) (y int64, m, d int8) {
	z += 719468
	era := floorDiv(z, 146097)
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y = yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	d = int8(doy - (153*mp+2)/5 + 1)
	if mp < 10 {
		m = int8(mp + 3)
	} else {
		m = int8(mp - 9)
		y++
	}
	return y, m, d
}

// local: microseconds since 1970-01-01T00:00:00 in the local time of the value (without a time zone).
func (d *dateTime) local() int64 {
	return daysFromCivil(d.year, d.month, d.day)*microsPerDay + d.timeOfDay()
}

func (d *dateTime) timeOfDay() int64 {
	return int64(d.hour)*microsPerHour + int64(d.minute)*microsPerMinute + int64(d.second)*microsPerSecond + int64(d.micro)
}

// instant: the instant in UTC; a value without a time zone gets the default time zone implicit (minutes).
func (d *dateTime) instant(implicit int) int64 {
	tz := int64(implicit)
	if d.hasTZ {
		tz = int64(d.tz)
	}
	return d.local() - tz*microsPerMinute
}

// fromLocal makes a value from microseconds of local time, keeping the time zone of the template.
func fromLocal(us int64, like *dateTime) (dateTime, *Error) {
	days := floorDiv(us, microsPerDay)
	rest := us - days*microsPerDay
	y, m, d := civilFromDays(days)
	if y > maxYear || y < -maxYear {
		return dateTime{}, dateOverflow()
	}
	out := dateTime{year: y, month: m, day: d, tz: like.tz, hasTZ: like.hasTZ}
	out.hour = int8(rest / microsPerHour)
	out.minute = int8(rest % microsPerHour / microsPerMinute)
	out.second = int8(rest % microsPerMinute / microsPerSecond)
	out.micro = int32(rest % microsPerSecond)
	return out, nil
}

// Lexical form.

type scanner struct {
	s string
	i int
}

func (p *scanner) eof() bool { return p.i >= len(p.s) }

func (p *scanner) eat(c byte) bool {
	if p.i < len(p.s) && p.s[p.i] == c {
		p.i++
		return true
	}
	return false
}

// digits reads exactly n digits (n > 0) or any positive number of digits (n == 0).
func (p *scanner) digits(n int) (int64, int, bool) {
	start := p.i
	var v int64
	for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' && (n == 0 || p.i-start < n) {
		if v > (math.MaxInt64-9)/10 {
			// a number too long: the rest of the digits is read, and the value stays saturated
			v = math.MaxInt64 / 10
		} else {
			v = v*10 + int64(p.s[p.i]-'0')
		}
		p.i++
	}
	count := p.i - start
	return v, count, count > 0 && (n == 0 || count == n)
}

// fraction reads ".digits" and returns microseconds; it truncates further digits.
func (p *scanner) fraction() (int32, bool) {
	if !p.eat('.') {
		return 0, true
	}
	start := p.i
	var v int32
	for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
		if p.i-start < 6 {
			v = v*10 + int32(p.s[p.i]-'0')
		}
		p.i++
	}
	n := p.i - start
	if n == 0 {
		return 0, false
	}
	for ; n < 6; n++ {
		v *= 10
	}
	return v, true
}

func (p *scanner) timezone(d *dateTime) bool {
	if p.eof() {
		return true
	}
	if p.eat('Z') {
		d.hasTZ = true
		return p.eof()
	}
	sign := int64(1)
	switch {
	case p.eat('+'):
	case p.eat('-'):
		sign = -1
	default:
		return false
	}
	h, _, ok := p.digits(2)
	if !ok || !p.eat(':') {
		return false
	}
	m, _, ok := p.digits(2)
	if !ok || m > 59 || h > 14 || h == 14 && m != 0 {
		return false
	}
	d.tz, d.hasTZ = int16(sign*(h*60+m)), true
	return p.eof()
}

// year reads a year: at least four digits, no leading zeros beyond four, an optional minus.
func (p *scanner) year(d *dateTime) (ok, overflow bool) {
	neg := p.eat('-')
	start := p.i
	v, n, good := p.digits(0)
	if !good || n < 4 || n > 4 && p.s[start] == '0' {
		return false, false
	}
	if n > 9 || v > maxYear {
		return true, true
	}
	if neg {
		v = -v
	}
	d.year = v
	return true, false
}

func (p *scanner) month(d *dateTime) bool {
	v, _, ok := p.digits(2)
	d.month = int8(v)
	return ok && v >= 1 && v <= 12
}

func (p *scanner) day(d *dateTime) bool {
	v, _, ok := p.digits(2)
	d.day = int8(v)
	return ok && v >= 1 && v <= 31
}

// clock reads hh:mm:ss(.s+)?; endOfDay when the lexical form is 24:00:00.
func (p *scanner) clock(d *dateTime) (ok, endOfDay bool) {
	h, _, ok1 := p.digits(2)
	if !ok1 || !p.eat(':') {
		return false, false
	}
	m, _, ok2 := p.digits(2)
	if !ok2 || !p.eat(':') {
		return false, false
	}
	s, _, ok3 := p.digits(2)
	f, ok4 := p.fraction()
	if !ok3 || !ok4 || m > 59 || s > 59 {
		return false, false
	}
	if h == 24 {
		return m == 0 && s == 0 && f == 0, true
	}
	d.hour, d.minute, d.second, d.micro = int8(h), int8(m), int8(s), f
	return h <= 23, false
}

// parseDateTime reads the lexical form of type t (one of the eight primitive date and time types).
func parseDateTime(s string, t Type) (dateTime, bool, *Error) {
	d := dateTime{year: 1972, month: 12, day: 31}
	p := &scanner{s: s}
	bad := func() (dateTime, bool, *Error) { return dateTime{}, false, nil }
	var overflow, endOfDay bool
	ok := true
	switch t {
	case TypeDateTime, TypeDate, TypeGYearMonth, TypeGYear:
		if ok, overflow = p.year(&d); !ok {
			return bad()
		}
		d.month, d.day = 1, 1
		if t != TypeGYear {
			ok = p.eat('-') && p.month(&d)
		}
		if ok && (t == TypeDateTime || t == TypeDate) {
			ok = p.eat('-') && p.day(&d)
		}
		if ok && t == TypeDateTime {
			if ok = p.eat('T'); ok {
				ok, endOfDay = p.clock(&d)
			}
		}
	case TypeTime:
		ok, endOfDay = p.clock(&d)
		endOfDay = false // 24:00:00 is 00:00:00
	case TypeGMonthDay:
		ok = p.eat('-') && p.eat('-') && p.month(&d) && p.eat('-') && p.day(&d)
		// a leap year, so that 29 February is valid
	case TypeGDay:
		ok = p.eat('-') && p.eat('-') && p.eat('-') && p.day(&d)
		d.month = 12
	case TypeGMonth:
		ok = p.eat('-') && p.eat('-') && p.month(&d)
		d.day = 1
	default:
		return bad()
	}
	if !ok || !p.timezone(&d) {
		return bad()
	}
	if overflow {
		return dateTime{}, false, dateOverflow()
	}
	if d.day > daysInMonth(d.year, d.month) {
		return bad()
	}
	if endOfDay {
		next, err := fromLocal(d.local()+microsPerDay, &d)
		if err != nil {
			return dateTime{}, false, err
		}
		d = next
	}
	return d, true, nil
}

// parseDuration reads the lexical form of xs:duration; t narrows it to xs:yearMonthDuration or xs:dayTimeDuration.
func parseDuration(s string, t Type) (duration, bool, *Error) {
	bad := func() (duration, bool, *Error) { return duration{}, false, nil }
	p := &scanner{s: s}
	neg := p.eat('-')
	if !p.eat('P') {
		return bad()
	}
	var months, micros int64
	overflow := false
	add := func(acc *int64, v, unit int64) {
		if v > math.MaxInt64/unit || *acc > math.MaxInt64-v*unit {
			overflow = true
			return
		}
		*acc += v * unit
	}
	// the designators must come in the order Y, M, D, and after T: H, M, S; each at most once
	const dateUnits, timeUnits = "YMD", "HMS"
	units, next := dateUnits, 0
	any, hasYM, hasDT := false, false, false
	for !p.eof() {
		if units == dateUnits && p.eat('T') {
			units, next = timeUnits, 0
			if p.eof() {
				return bad()
			}
			continue
		}
		v, n, ok := p.digits(0)
		if !ok {
			return bad()
		}
		if n > 18 {
			overflow = true
		}
		var frac int32
		hasFrac := p.i < len(p.s) && p.s[p.i] == '.'
		if hasFrac {
			if frac, ok = p.fraction(); !ok {
				return bad()
			}
		}
		if p.eof() {
			return bad()
		}
		k := strings.IndexByte(units[next:], p.s[p.i])
		if k < 0 {
			return bad()
		}
		p.i++
		k += next
		next = k + 1
		if hasFrac && (units != timeUnits || k != 2) {
			return bad()
		}
		switch {
		case units == dateUnits && k == 0:
			add(&months, v, 12)
			hasYM = true
		case units == dateUnits && k == 1:
			add(&months, v, 1)
			hasYM = true
		case units == dateUnits:
			add(&micros, v, microsPerDay)
			hasDT = true
		case k == 0:
			add(&micros, v, microsPerHour)
			hasDT = true
		case k == 1:
			add(&micros, v, microsPerMinute)
			hasDT = true
		default:
			add(&micros, v, microsPerSecond)
			add(&micros, int64(frac), 1)
			hasDT = true
		}
		any = true
	}
	if !any || t.DerivesFrom(TypeYearMonthDuration) && hasDT || t.DerivesFrom(TypeDayTimeDuration) && hasYM {
		return bad()
	}
	if overflow {
		return duration{}, false, durationOverflow()
	}
	if neg {
		months, micros = -months, -micros
	}
	return duration{months, micros}, true, nil
}

func parseTemporal(s string, t Type, from Atomic) (Atomic, *Error) {
	p := t.primitive()
	if p == TypeDuration {
		d, ok, err := parseDuration(s, t)
		if err != nil {
			return Atomic{}, err
		}
		if !ok {
			return Atomic{}, castErr(from, t)
		}
		return durationValue(t, d), nil
	}
	d, ok, err := parseDateTime(s, p)
	if err != nil {
		return Atomic{}, err
	}
	if !ok || t == TypeDateTimeStamp && !d.hasTZ {
		return Atomic{}, castErr(from, t)
	}
	return dateTimeValue(t, d), nil
}

// Canonical form (F&O 19.1.2; the time zone stays as it is in the value).

func writeInt(b *strings.Builder, v int64, width int) {
	s := strconv.FormatInt(v, 10)
	for i := len(s); i < width; i++ {
		b.WriteByte('0')
	}
	b.WriteString(s)
}

func writeSeconds(b *strings.Builder, sec int64, micro int64, width int) {
	writeInt(b, sec, width)
	if micro != 0 {
		f := strconv.FormatInt(micro+microsPerSecond, 10)[1:]
		b.WriteString("." + strings.TrimRight(f, "0"))
	}
}

func writeTimezone(b *strings.Builder, d *dateTime) {
	switch {
	case !d.hasTZ:
	case d.tz == 0:
		b.WriteByte('Z')
	default:
		tz := int64(d.tz)
		if tz < 0 {
			b.WriteByte('-')
			tz = -tz
		} else {
			b.WriteByte('+')
		}
		writeInt(b, tz/60, 2)
		b.WriteByte(':')
		writeInt(b, tz%60, 2)
	}
}

func writeYear(b *strings.Builder, y int64) {
	if y < 0 {
		b.WriteByte('-')
		y = -y
	}
	writeInt(b, y, 4)
}

func (d *duration) format(t Type) string {
	months, micros := d.months, d.micros
	if months == 0 && micros == 0 {
		if t.DerivesFrom(TypeYearMonthDuration) {
			return "P0M"
		}
		return "PT0S"
	}
	var b strings.Builder
	if months < 0 || micros < 0 {
		b.WriteByte('-')
		// the smallest int64 value has no negation; uint64 holds it
	}
	um, uu := abs64(months), abs64(micros)
	b.WriteByte('P')
	if y := um / 12; y != 0 {
		b.WriteString(strconv.FormatUint(y, 10) + "Y")
	}
	if m := um % 12; m != 0 {
		b.WriteString(strconv.FormatUint(m, 10) + "M")
	}
	if days := uu / uint64(microsPerDay); days != 0 {
		b.WriteString(strconv.FormatUint(days, 10) + "D")
	}
	if rest := int64(uu % uint64(microsPerDay)); rest != 0 {
		b.WriteByte('T')
		if h := rest / microsPerHour; h != 0 {
			b.WriteString(strconv.FormatInt(h, 10) + "H")
		}
		if m := rest % microsPerHour / microsPerMinute; m != 0 {
			b.WriteString(strconv.FormatInt(m, 10) + "M")
		}
		if s := rest % microsPerMinute; s != 0 {
			writeSeconds(&b, s/microsPerSecond, s%microsPerSecond, 1)
			b.WriteByte('S')
		}
	}
	return b.String()
}

func temporalString(a Atomic) string {
	p := a.typ.primitive()
	if p == TypeDuration {
		d, ok := a.x.(*duration)
		if !ok {
			return ""
		}
		return d.format(a.typ)
	}
	d, ok := a.x.(*dateTime)
	if !ok {
		return ""
	}
	var b strings.Builder
	clock := func() {
		writeInt(&b, int64(d.hour), 2)
		b.WriteByte(':')
		writeInt(&b, int64(d.minute), 2)
		b.WriteByte(':')
		writeSeconds(&b, int64(d.second), int64(d.micro), 2)
	}
	switch p {
	case TypeDateTime, TypeDate, TypeGYearMonth, TypeGYear:
		writeYear(&b, d.year)
		if p != TypeGYear {
			b.WriteByte('-')
			writeInt(&b, int64(d.month), 2)
		}
		if p == TypeDateTime || p == TypeDate {
			b.WriteByte('-')
			writeInt(&b, int64(d.day), 2)
		}
		if p == TypeDateTime {
			b.WriteByte('T')
			clock()
		}
	case TypeTime:
		clock()
	case TypeGMonthDay:
		b.WriteString("--")
		writeInt(&b, int64(d.month), 2)
		b.WriteByte('-')
		writeInt(&b, int64(d.day), 2)
	case TypeGDay:
		b.WriteString("---")
		writeInt(&b, int64(d.day), 2)
	case TypeGMonth:
		b.WriteString("--")
		writeInt(&b, int64(d.month), 2)
	}
	writeTimezone(&b, d)
	return b.String()
}

// temporalKey: the op:same-key key. Values with a time zone compare by instant; those without one form a group.
func temporalKey(k Atomic) string {
	if k.typ.primitive() == TypeDuration {
		d := k.duration()
		return strconv.FormatInt(d.months, 10) + "/" + strconv.FormatInt(d.micros, 10)
	}
	d := k.dateTime()
	if d.hasTZ {
		return "z" + strconv.FormatInt(d.instant(0), 10)
	}
	return "l" + strconv.FormatInt(d.local(), 10)
}

// Casting between date, time and duration types (F&O 19.1.5 and 19.1.4).
func castTemporal(a Atomic, t Type) (Atomic, *Error) {
	sp, tp := a.typ.primitive(), t.primitive()
	if !isTemporal(sp) || !isTemporal(tp) {
		return Atomic{}, castNotAllowed(a.typ, t)
	}
	if sp == TypeDuration || tp == TypeDuration {
		if sp != tp {
			return Atomic{}, castNotAllowed(a.typ, t)
		}
		d := *a.duration()
		switch {
		case t.DerivesFrom(TypeYearMonthDuration):
			d.micros = 0
		case t.DerivesFrom(TypeDayTimeDuration):
			d.months = 0
		}
		return durationValue(t, d), nil
	}
	d := *a.dateTime()
	switch {
	case sp == tp:
	case sp == TypeDateTime && tp != TypeDateTime:
		// xs:dateTime to any other type: the fields of that type stay
	case sp == TypeDate && tp != TypeTime:
	default:
		return Atomic{}, castNotAllowed(a.typ, t)
	}
	switch tp {
	case TypeDate, TypeGYearMonth, TypeGYear, TypeGMonthDay, TypeGDay, TypeGMonth:
		d.hour, d.minute, d.second, d.micro = 0, 0, 0, 0
	}
	switch tp {
	case TypeTime:
		d.year, d.month, d.day = 1972, 12, 31
	case TypeGYearMonth:
		d.day = 1
	case TypeGYear:
		d.month, d.day = 1, 1
	case TypeGMonthDay:
		d.year = 1972
	case TypeGDay:
		d.year, d.month = 1972, 12
	case TypeGMonth:
		d.year, d.day = 1972, 1
	}
	if t == TypeDateTimeStamp && !d.hasTZ {
		return Atomic{}, castErr(a, t)
	}
	return dateTimeValue(t, d), nil
}

// Comparisons (F&O 8.2, 9.4).
func compareTemporal(op int, a, b Atomic, tz int) (bool, *Error) {
	pa, pb := a.typ.primitive(), b.typ.primitive()
	if pa != pb {
		return false, notComparable(a, b)
	}
	if pa == TypeDuration {
		da, db := a.duration(), b.duration()
		if op == opEq || op == opNe {
			return (da.months == db.months && da.micros == db.micros) == (op == opEq), nil
		}
		switch {
		case a.typ.DerivesFrom(TypeYearMonthDuration) && b.typ.DerivesFrom(TypeYearMonthDuration):
			return cmpResult(op, cmp64(da.months, db.months)), nil
		case a.typ.DerivesFrom(TypeDayTimeDuration) && b.typ.DerivesFrom(TypeDayTimeDuration):
			return cmpResult(op, cmp64(da.micros, db.micros)), nil
		}
		return false, notComparable(a, b)
	}
	switch pa {
	case TypeGYearMonth, TypeGYear, TypeGMonthDay, TypeGDay, TypeGMonth:
		if op != opEq && op != opNe {
			return false, notComparable(a, b)
		}
	}
	return cmpResult(op, cmp64(a.dateTime().instant(tz), b.dateTime().instant(tz))), nil
}

func cmp64(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func addChecked(a, b int64) (int64, bool) {
	c := a + b
	return c, (c > a) == (b > 0)
}

// scaleDuration multiplies a value by a floating-point number and rounds to an integer.
func scaleDuration(v int64, f float64, halfUp bool) (int64, *Error) {
	if math.IsNaN(f) {
		return 0, xerr("FOCA0005", "a duration is multiplied or divided by NaN")
	}
	r := float64(v) * f
	if halfUp {
		r = math.Floor(r + 0.5)
	} else {
		r = math.RoundToEven(r)
	}
	if math.IsInf(r, 0) || math.IsNaN(r) || r >= 9.2e18 || r <= -9.2e18 {
		return 0, durationOverflow()
	}
	return int64(r), nil
}

// microsDec: microseconds as xs:decimal seconds.
func microsDec(us int64) dec { return dec{big.NewInt(us), 6}.norm() }

// temporalArithmetic: operations on dates, times and durations (F&O 8.4, 9.7).
func temporalArithmetic(op byte, a, b Atomic, tz int) (Atomic, *Error) {
	undefined := func() (Atomic, *Error) {
		return Atomic{}, xerr("XPTY0004", "arithmetic on "+a.typ.String()+" and "+b.typ.String()+" is not defined")
	}
	isYM := func(t Type) bool { return t.DerivesFrom(TypeYearMonthDuration) }
	isDT := func(t Type) bool { return t.DerivesFrom(TypeDayTimeDuration) }
	isDur := func(t Type) bool { return isYM(t) || isDT(t) }
	pa, pb := a.typ.primitive(), b.typ.primitive()
	switch {
	case isDur(a.typ) && isDur(b.typ):
		if isYM(a.typ) != isYM(b.typ) {
			return undefined()
		}
		da, db := a.duration(), b.duration()
		typ := TypeDayTimeDuration
		if isYM(a.typ) {
			typ = TypeYearMonthDuration
		}
		switch op {
		case '+', '-':
			m2, u2 := db.months, db.micros
			if op == '-' {
				m2, u2 = -m2, -u2
			}
			m, ok1 := addChecked(da.months, m2)
			u, ok2 := addChecked(da.micros, u2)
			if !ok1 || !ok2 {
				return Atomic{}, durationOverflow()
			}
			return durationValue(typ, duration{m, u}), nil
		case '/':
			if isYM(a.typ) {
				if db.months == 0 {
					return Atomic{}, divByZero()
				}
				return decimalValue(decFromInt(da.months).div(decFromInt(db.months))), nil
			}
			if db.micros == 0 {
				return Atomic{}, divByZero()
			}
			return decimalValue(decFromInt(da.micros).div(decFromInt(db.micros))), nil
		}
		return undefined()
	case isDur(a.typ) && numericRank(b.typ) != 0, numericRank(a.typ) != 0 && isDur(b.typ) && op == '*':
		dur, num := a, b
		if !isDur(a.typ) {
			dur, num = b, a
		}
		f := num.Float64()
		switch op {
		case '*':
		case '/':
			if f == 0 {
				return Atomic{}, durationOverflow()
			}
			if math.IsInf(f, 0) {
				f = 0
			} else {
				f = 1 / f
			}
		default:
			return undefined()
		}
		d := dur.duration()
		if isYM(dur.typ) {
			m, err := scaleDuration(d.months, f, true)
			if op == '/' && err == nil {
				// we compute the division directly, so that a reciprocal does not change the result at a half boundary
				if g := num.Float64(); !math.IsInf(g, 0) {
					m = int64(math.Floor(float64(d.months)/g + 0.5))
				}
			}
			if err != nil {
				return Atomic{}, err
			}
			return durationValue(TypeYearMonthDuration, duration{months: m}), nil
		}
		u, err := scaleDuration(d.micros, f, false)
		if op == '/' && err == nil {
			if g := num.Float64(); !math.IsInf(g, 0) {
				u = int64(math.RoundToEven(float64(d.micros) / g))
			}
		}
		if err != nil {
			return Atomic{}, err
		}
		return durationValue(TypeDayTimeDuration, duration{micros: u}), nil
	case pa == pb && (pa == TypeDateTime || pa == TypeDate || pa == TypeTime) && op == '-':
		da, db := a.dateTime(), b.dateTime()
		diff, ok := addChecked(da.instant(tz), -db.instant(tz))
		if !ok {
			return Atomic{}, durationOverflow()
		}
		return durationValue(TypeDayTimeDuration, duration{micros: diff}), nil
	case (pa == TypeDateTime || pa == TypeDate || pa == TypeTime) && isDur(b.typ) && (op == '+' || op == '-'):
		return addDuration(a, b.duration(), isYM(b.typ), op == '-')
	case isDur(a.typ) && (pb == TypeDateTime || pb == TypeDate || pb == TypeTime) && op == '+':
		return addDuration(b, a.duration(), isYM(a.typ), false)
	}
	return undefined()
}

// addDuration adds a duration to xs:dateTime, xs:date or xs:time (F&O 9.7.5–9.7.13, XSD appendix E).
func addDuration(v Atomic, dur *duration, yearMonth, negate bool) (Atomic, *Error) {
	p := v.typ.primitive()
	d := *v.dateTime()
	months, micros := dur.months, dur.micros
	if negate {
		months, micros = -months, -micros
	}
	typ := p
	if yearMonth {
		if p == TypeTime {
			return Atomic{}, xerr("XPTY0004", "arithmetic on xs:time and xs:yearMonthDuration is not defined")
		}
		total, ok := addChecked(d.year*12+int64(d.month)-1, months)
		if !ok {
			return Atomic{}, dateOverflow()
		}
		d.year = floorDiv(total, 12)
		d.month = int8(total-d.year*12) + 1
		if d.year > maxYear || d.year < -maxYear {
			return Atomic{}, dateOverflow()
		}
		if last := daysInMonth(d.year, d.month); d.day > last {
			d.day = last
		}
		return dateTimeValue(typ, d), nil
	}
	switch p {
	case TypeTime:
		us := (d.timeOfDay() + micros%microsPerDay + microsPerDay) % microsPerDay
		d.hour = int8(us / microsPerHour)
		d.minute = int8(us % microsPerHour / microsPerMinute)
		d.second = int8(us % microsPerMinute / microsPerSecond)
		d.micro = int32(us % microsPerSecond)
		return dateTimeValue(typ, d), nil
	case TypeDate:
		// to a date, the whole days of the duration counted from midnight are added
		us, ok := addChecked(d.local(), micros)
		if !ok {
			return Atomic{}, dateOverflow()
		}
		out, err := fromLocal(floorDiv(us, microsPerDay)*microsPerDay, &d)
		if err != nil {
			return Atomic{}, err
		}
		return dateTimeValue(typ, out), nil
	}
	us, ok := addChecked(d.local(), micros)
	if !ok {
		return Atomic{}, dateOverflow()
	}
	out, err := fromLocal(us, &d)
	if err != nil {
		return Atomic{}, err
	}
	return dateTimeValue(typ, out), nil
}

// fromTime makes an xs:dateTime from a Go time, with the time zone of that time (to minutes).
func fromTime(t time.Time) dateTime {
	_, offset := t.Zone()
	y, m, d := t.Date()
	return dateTime{
		year: int64(y), month: int8(m), day: int8(d),
		hour: int8(t.Hour()), minute: int8(t.Minute()), second: int8(t.Second()), micro: int32(t.Nanosecond() / 1000),
		tz: int16(offset / 60), hasTZ: true,
	}
}

// currentDateTime: the current instant of one evaluation, read once.
func (d *dynamic) currentDateTime() dateTime {
	if d.now.IsZero() {
		d.now = time.Now().UTC()
	}
	return fromTime(d.now)
}
