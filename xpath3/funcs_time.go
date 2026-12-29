package xpath3

// Functions of dates, times and durations (F&O 3.1, chapters 8 and 9).

func optDateTime(a Sequence) (*dateTime, bool) {
	if len(a) == 0 {
		return nil, false
	}
	return a[0].(Atomic).dateTime(), true
}

// timezoneArg reads a timezone from an xs:dayTimeDuration: whole minutes from -PT14H to PT14H (FODT0003).
func timezoneArg(a Atomic) (int16, *Error) {
	us := a.duration().micros
	if us%microsPerMinute != 0 || us < -14*microsPerHour || us > 14*microsPerHour {
		return 0, xerr("FODT0003", "the timezone "+a.String()+" is not a whole number of minutes between -PT14H and PT14H")
	}
	return int16(us / microsPerMinute), nil
}

func timezoneDuration(tz int16) Atomic {
	return durationValue(TypeDayTimeDuration, duration{micros: int64(tz) * microsPerMinute})
}

func init() {
	// Components of durations (8.3).
	durPart := func(local, ret string, f func(d *duration) Atomic) {
		fn(local, "xs:duration?", ret, func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
			if len(a[0]) == 0 {
				return nil, nil
			}
			return Sequence{f(a[0][0].(Atomic).duration())}, nil
		})
	}
	durPart("years-from-duration", "xs:integer?", func(d *duration) Atomic { return Integer(d.months / 12) })
	durPart("months-from-duration", "xs:integer?", func(d *duration) Atomic { return Integer(d.months % 12) })
	durPart("days-from-duration", "xs:integer?", func(d *duration) Atomic { return Integer(d.micros / microsPerDay) })
	durPart("hours-from-duration", "xs:integer?", func(d *duration) Atomic { return Integer(d.micros % microsPerDay / microsPerHour) })
	durPart("minutes-from-duration", "xs:integer?", func(d *duration) Atomic { return Integer(d.micros % microsPerHour / microsPerMinute) })
	durPart("seconds-from-duration", "xs:decimal?", func(d *duration) Atomic { return decimalValue(microsDec(d.micros % microsPerMinute)) })

	// Components of dates and times (9.5).
	part := func(local, arg, ret string, f func(d *dateTime) Sequence) {
		fn(local, arg+"?", ret, func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
			d, ok := optDateTime(a[0])
			if !ok {
				return nil, nil
			}
			return f(d), nil
		})
	}
	year := func(d *dateTime) Sequence { return Sequence{Integer(d.year)} }
	month := func(d *dateTime) Sequence { return seqInt(int(d.month)) }
	day := func(d *dateTime) Sequence { return seqInt(int(d.day)) }
	hours := func(d *dateTime) Sequence { return seqInt(int(d.hour)) }
	minutes := func(d *dateTime) Sequence { return seqInt(int(d.minute)) }
	seconds := func(d *dateTime) Sequence {
		return Sequence{decimalValue(microsDec(int64(d.second)*microsPerSecond + int64(d.micro)))}
	}
	timezone := func(d *dateTime) Sequence {
		if !d.hasTZ {
			return nil
		}
		return Sequence{timezoneDuration(d.tz)}
	}
	part("year-from-dateTime", "xs:dateTime", "xs:integer?", year)
	part("month-from-dateTime", "xs:dateTime", "xs:integer?", month)
	part("day-from-dateTime", "xs:dateTime", "xs:integer?", day)
	part("hours-from-dateTime", "xs:dateTime", "xs:integer?", hours)
	part("minutes-from-dateTime", "xs:dateTime", "xs:integer?", minutes)
	part("seconds-from-dateTime", "xs:dateTime", "xs:decimal?", seconds)
	part("timezone-from-dateTime", "xs:dateTime", "xs:dayTimeDuration?", timezone)
	part("year-from-date", "xs:date", "xs:integer?", year)
	part("month-from-date", "xs:date", "xs:integer?", month)
	part("day-from-date", "xs:date", "xs:integer?", day)
	part("timezone-from-date", "xs:date", "xs:dayTimeDuration?", timezone)
	part("hours-from-time", "xs:time", "xs:integer?", hours)
	part("minutes-from-time", "xs:time", "xs:integer?", minutes)
	part("seconds-from-time", "xs:time", "xs:decimal?", seconds)
	part("timezone-from-time", "xs:time", "xs:dayTimeDuration?", timezone)

	// fn:dateTime (9.3.1).
	fn("dateTime", "xs:date?, xs:time?", "xs:dateTime?", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		date, ok1 := optDateTime(a[0])
		tm, ok2 := optDateTime(a[1])
		if !ok1 || !ok2 {
			return nil, nil
		}
		out := *date
		out.hour, out.minute, out.second, out.micro = tm.hour, tm.minute, tm.second, tm.micro
		switch {
		case date.hasTZ && tm.hasTZ && date.tz != tm.tz:
			return nil, xerr("FORG0008", "fn:dateTime: the date and the time have different timezones")
		case tm.hasTZ:
			out.tz, out.hasTZ = tm.tz, true
		}
		return Sequence{dateTimeValue(TypeDateTime, out)}, nil
	})

	// Timezone adjustment (9.6).
	adjust := func(local string, typ Type) {
		impl := func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
			d, ok := optDateTime(a[0])
			if !ok {
				return nil, nil
			}
			target, remove := int16(c.d.tz), false
			if len(a) > 1 {
				if len(a[1]) == 0 {
					remove = true
				} else {
					tz, err := timezoneArg(a[1][0].(Atomic))
					if err != nil {
						return nil, err
					}
					target = tz
				}
			}
			out := *d
			switch {
			case remove:
				out.tz, out.hasTZ = 0, false
			case !d.hasTZ:
				out.tz, out.hasTZ = target, true
			default:
				// the same instant in the new timezone
				shifted, err := fromLocal(d.local()+int64(target-d.tz)*microsPerMinute, d)
				if err != nil {
					return nil, err
				}
				shifted.tz = target
				switch typ {
				case TypeDate:
					shifted.hour, shifted.minute, shifted.second, shifted.micro = 0, 0, 0, 0
				case TypeTime:
					shifted.year, shifted.month, shifted.day = 1972, 12, 31
				}
				out = shifted
			}
			return Sequence{dateTimeValue(typ, out)}, nil
		}
		name := typ.String()
		fn(local, name+"?", name+"?", impl)
		fn(local, name+"?, xs:dayTimeDuration?", name+"?", impl)
	}
	adjust("adjust-dateTime-to-timezone", TypeDateTime)
	adjust("adjust-date-to-timezone", TypeDate)
	adjust("adjust-time-to-timezone", TypeTime)

	// Context (15.3–15.6): one instant for the whole evaluation.
	fn("current-dateTime", "", "xs:dateTimeStamp", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return Sequence{dateTimeValue(TypeDateTimeStamp, c.d.currentDateTime())}, nil
	})
	fn("current-date", "", "xs:date", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		d := c.d.currentDateTime()
		d.hour, d.minute, d.second, d.micro = 0, 0, 0, 0
		return Sequence{dateTimeValue(TypeDate, d)}, nil
	})
	fn("current-time", "", "xs:time", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		d := c.d.currentDateTime()
		d.year, d.month, d.day = 1972, 12, 31
		return Sequence{dateTimeValue(TypeTime, d)}, nil
	})
	fn("implicit-timezone", "", "xs:dayTimeDuration", func(c *evalCtx, s *staticCtx, a []Sequence) (Sequence, error) {
		return Sequence{timezoneDuration(int16(c.d.tz))}, nil
	})
}
