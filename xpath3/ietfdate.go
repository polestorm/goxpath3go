package xpath3

import "strings"

// fn:parse-ietf-date (F&O 3.1, 9.9.1).

var (
	ietfDays   = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday", "mon", "tue", "wed", "thu", "fri", "sat", "sun"}
	ietfMonths = []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
	ietfZones  = []struct {
		name   string
		offset int16
	}{{"utc", 0}, {"ut", 0}, {"gmt", 0}, {"est", -300}, {"edt", -240}, {"cst", -360}, {"cdt", -300}, {"mst", -420},
		{"mdt", -360}, {"pst", -480}, {"pdt", -420}}
)

// ietfScanner reads the input converted to lower case.
type ietfScanner struct {
	s string
	i int
}

func (p *ietfScanner) space() bool {
	start := p.i
	for p.i < len(p.s) && isXMLSpace(p.s[p.i]) {
		p.i++
	}
	return p.i > start
}

func (p *ietfScanner) word(w string) bool {
	if strings.HasPrefix(p.s[p.i:], w) {
		p.i += len(w)
		return true
	}
	return false
}

// number reads from min to max digits.
func (p *ietfScanner) number(min, max int) (int, int, bool) {
	v, n := 0, 0
	for n < max && p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
		v = v*10 + int(p.s[p.i]-'0')
		p.i++
		n++
	}
	return v, n, n >= min
}

func (p *ietfScanner) dsep() bool {
	spaced := p.space()
	if p.word("-") {
		p.space()
		return true
	}
	return spaced
}

func (p *ietfScanner) monthName(d *dateTime) bool {
	for i, m := range ietfMonths {
		if p.word(m) {
			d.month = int8(i + 1)
			return true
		}
	}
	return false
}

func (p *ietfScanner) year(d *dateTime) bool {
	v, n, _ := p.number(2, 4)
	if n != 2 && n != 4 {
		return false
	}
	if n == 2 {
		v += 1900
	}
	d.year = int64(v)
	return true
}

func (p *ietfScanner) zoneName(d *dateTime) bool {
	for _, z := range ietfZones {
		if p.word(z.name) {
			d.tz = z.offset
			return true
		}
	}
	return false
}

// time: hours ":" minutes (":" seconds)? (S? timezone)?
func (p *ietfScanner) time(d *dateTime) bool {
	h, _, ok := p.number(1, 2)
	if !ok || !p.word(":") {
		return false
	}
	m, _, ok := p.number(2, 2)
	if !ok {
		return false
	}
	sec := 0
	if p.word(":") {
		if sec, _, ok = p.number(2, 2); !ok {
			return false
		}
		if p.word(".") {
			digits := 0
			for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
				if digits < 6 {
					d.micro = d.micro*10 + int32(p.s[p.i]-'0')
				}
				digits++
				p.i++
			}
			if digits == 0 {
				return false
			}
			for ; digits < 6; digits++ {
				d.micro *= 10
			}
		}
	}
	if h > 24 || m > 59 || sec > 59 || h == 24 && (m != 0 || sec != 0 || d.micro != 0) {
		return false
	}
	d.hour, d.minute, d.second = int8(h), int8(m), int8(sec)
	// the timezone is optional: when it is not there after a space, the space belongs to what follows
	save := p.i
	p.space()
	switch {
	case p.zoneName(d):
	case p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-'):
		neg := p.s[p.i] == '-'
		p.i++
		v, n, ok := p.number(1, 4)
		if !ok {
			return false
		}
		hours, minutes := v, 0
		switch {
		case p.word(":"):
			if n > 2 {
				return false
			}
			// the minutes after the colon are optional
			if mm, mn, _ := p.number(0, 2); mn == 2 {
				minutes = mm
			} else if mn != 0 {
				return false
			}
		case n > 2:
			hours, minutes = v/100, v%100
		}
		if hours > 14 || minutes > 59 || hours == 14 && minutes != 0 {
			return false
		}
		d.tz = int16(hours*60 + minutes)
		if neg {
			d.tz = -d.tz
		}
		// (S? "(" S? tzname S? ")")?
		back := p.i
		p.space()
		if p.word("(") {
			p.space()
			var ignored dateTime
			if !p.zoneName(&ignored) {
				return false
			}
			p.space()
			if !p.word(")") {
				return false
			}
		} else {
			p.i = back
		}
	default:
		p.i = save
	}
	return true
}

func parseIETFDate(in string) (dateTime, bool) {
	p := &ietfScanner{s: strings.ToLower(in)}
	d := dateTime{hasTZ: true}
	p.space()
	for _, name := range ietfDays {
		if p.word(name) {
			p.word(",")
			if !p.space() {
				return d, false
			}
			break
		}
	}
	var day int
	var ok bool
	if p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
		// datespec S time
		if day, _, ok = p.number(1, 2); !ok || !p.dsep() || !p.monthName(&d) || !p.dsep() || !p.year(&d) || !p.space() || !p.time(&d) {
			return d, false
		}
	} else {
		// asctime: monthname dsep daynum S time S year
		if !p.monthName(&d) || !p.dsep() {
			return d, false
		}
		if day, _, ok = p.number(1, 2); !ok || !p.space() || !p.time(&d) || !p.space() || !p.year(&d) {
			return d, false
		}
	}
	p.space()
	if p.i != len(p.s) || day < 1 || day > int(daysInMonth(d.year, d.month)) {
		return d, false
	}
	d.day = int8(day)
	if d.hour == 24 {
		// 24:00:00 is the start of the next day
		d.hour = 0
		next, err := fromLocal(d.local()+86_400_000_000, &d)
		if err != nil {
			return d, false
		}
		d = next
	}
	return d, true
}

func init() {
	fn("parse-ietf-date", "xs:string?", "xs:dateTime?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		if len(a[0]) == 0 {
			return nil, nil
		}
		d, ok := parseIETFDate(str(a[0]))
		if !ok {
			return nil, xerr("FORG0010", "the string is not a date and time in the IETF format")
		}
		return Sequence{dateTimeValue(TypeDateTime, d)}, nil
	})
}
