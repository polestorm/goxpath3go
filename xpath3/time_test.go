package xpath3

import (
	"context"
	"testing"
	"time"
)

// REQ: XDM-009
func TestTemporalValues(t *testing.T) {
	runRows(t, nil, CompileOptions{}, []row{
		{`xs:dateTime("2026-12-14T10:30:00.5+01:00"), xs:date("2026-12-14Z"), xs:time("24:00:00")`, `dateTime(2026-12-14T10:30:00.5+01:00) date(2026-12-14Z) time(00:00:00)`},
		{`xs:dateTime("2026-12-31T24:00:00"), xs:date("-0044-03-15"), xs:date("0000-01-01")`, `dateTime(2027-01-01T00:00:00) date(-0044-03-15) date(0000-01-01)`},
		{`xs:gYear("2026"), xs:gYearMonth("2026-12"), xs:gMonth("--12"), xs:gMonthDay("--02-29"), xs:gDay("---31+02:00")`, `gYear(2026) gYearMonth(2026-12) gMonth(--12) gMonthDay(--02-29) gDay(---31+02:00)`},
		{`xs:duration("P1Y2M3DT4H5M6.7S"), xs:duration("-P13M"), xs:duration("PT36H"), xs:duration("P0D")`, `duration(P1Y2M3DT4H5M6.7S) duration(-P1Y1M) duration(P1DT12H) duration(PT0S)`},
		{`xs:yearMonthDuration("P14M"), xs:yearMonthDuration("P0Y"), xs:dayTimeDuration("PT90M"), xs:dayTimeDuration("-PT0.001S")`, `yearMonthDuration(P1Y2M) yearMonthDuration(P0M) dayTimeDuration(PT1H30M) dayTimeDuration(-PT0.001S)`},
		{`xs:date("2026-02-29")`, `error FORG0001`},
		{`xs:dateTime("2026-12-14T25:00:00")`, `error FORG0001`},
		{`xs:dateTime("2026-12-14")`, `error FORG0001`},
		{`xs:time("10:30:00+15:00")`, `error FORG0001`},
		{`xs:duration("P1S")`, `error FORG0001`},
		{`xs:duration("P")`, `error FORG0001`},
		{`xs:yearMonthDuration("P1D")`, `error FORG0001`},
		{`xs:dayTimeDuration("P1M")`, `error FORG0001`},
		{`xs:date("999999-01-01")`, `error FODT0001`},
		// casts
		{`xs:date(xs:dateTime("2026-12-14T10:30:00Z")), xs:time(xs:dateTime("2026-12-14T10:30:00Z")), xs:dateTime(xs:date("2026-12-14"))`, `date(2026-12-14Z) time(10:30:00Z) dateTime(2026-12-14T00:00:00)`},
		{`xs:gYear(xs:date("2026-12-14")), xs:gMonthDay(xs:dateTime("2026-12-14T10:30:00")), xs:gYearMonth(xs:date("2026-12-14+01:00"))`, `gYear(2026) gMonthDay(--12-14) gYearMonth(2026-12+01:00)`},
		{`xs:yearMonthDuration(xs:duration("P1Y2M3DT4H")), xs:dayTimeDuration(xs:duration("P1Y2M3DT4H")), xs:duration(xs:dayTimeDuration("PT1H"))`, `yearMonthDuration(P1Y2M) dayTimeDuration(P3DT4H) duration(PT1H)`},
		{`xs:date(xs:time("10:00:00"))`, `error XPTY0004`},
		{`xs:dateTimeStamp("2026-12-14T10:30:00Z"), "2026-12-14T10:30:00" castable as xs:dateTimeStamp`, `dateTimeStamp(2026-12-14T10:30:00Z) false`},
		{`string(xs:dateTime("2026-12-14T10:30:00.120-00:00")), xs:untypedAtomic("P1D") cast as xs:dayTimeDuration`, `"2026-12-14T10:30:00.12Z" dayTimeDuration(P1D)`},
	})
}

// REQ: FO-011
func TestTemporalComparisonAndArithmetic(t *testing.T) {
	runRows(t, nil, CompileOptions{}, []row{
		{`xs:dateTime("2026-12-14T12:00:00+01:00") eq xs:dateTime("2026-12-14T11:00:00Z"), xs:date("2026-12-14") lt xs:date("2026-12-15")`, `true true`},
		{`xs:dateTime("2026-12-14T12:00:00") eq xs:dateTime("2026-12-14T12:00:00Z"), xs:time("23:00:00-01:00") eq xs:time("00:00:00Z"), xs:time("01:00:00+01:00") eq xs:time("00:00:00Z")`, `true false true`},
		{`xs:duration("P1Y") eq xs:duration("P12M"), xs:duration("P1D") eq xs:dayTimeDuration("PT24H"), xs:duration("P1M") eq xs:duration("P30D")`, `true true false`},
		{`xs:yearMonthDuration("P1Y") lt xs:yearMonthDuration("P13M"), xs:dayTimeDuration("PT1H") gt xs:dayTimeDuration("PT59M")`, `true true`},
		{`xs:duration("P1Y") lt xs:duration("P2Y")`, `error XPTY0004`},
		{`xs:gYear("2026") eq xs:gYear("2026"), xs:gMonthDay("--12-14") ne xs:gMonthDay("--12-15")`, `true true`},
		{`xs:gYear("2026") lt xs:gYear("2027")`, `error XPTY0004`},
		{`xs:date("2026-12-14") eq xs:dateTime("2026-12-14T00:00:00")`, `error XPTY0004`},
		{`max((xs:date("2026-01-01"), xs:date("2026-12-14"))), min((xs:dayTimeDuration("PT1H"), xs:dayTimeDuration("PT1M"))), sum((xs:yearMonthDuration("P1Y"), xs:yearMonthDuration("P6M")))`, `date(2026-12-14) dayTimeDuration(PT1M) yearMonthDuration(P1Y6M)`},
		{`avg((xs:dayTimeDuration("PT1H"), xs:dayTimeDuration("PT2H"))), distinct-values((xs:date("2026-12-14Z"), xs:date("2026-12-14+00:00")))`, `dayTimeDuration(PT1H30M) date(2026-12-14Z)`},
		{`deep-equal(xs:dateTime("2026-12-14T12:00:00+01:00"), xs:dateTime("2026-12-14T11:00:00Z")), index-of((xs:date("2026-01-01"), xs:date("2026-12-14")), xs:date("2026-12-14"))`, `true 2`},
		// arithmetic
		{`xs:date("2026-12-14") - xs:date("2026-01-01"), xs:dateTime("2026-12-14T12:00:00Z") - xs:dateTime("2026-12-14T10:30:00+01:00")`, `dayTimeDuration(P347D) dayTimeDuration(PT2H30M)`},
		{`xs:date("2026-01-31") + xs:yearMonthDuration("P1M"), xs:date("2024-02-29") + xs:yearMonthDuration("P1Y"), xs:date("2026-12-14") - xs:dayTimeDuration("P14D")`, `date(2026-02-28) date(2025-02-28) date(2026-11-30)`},
		{`xs:dateTime("2026-12-31T23:30:00Z") + xs:dayTimeDuration("PT45M"), xs:time("23:30:00") + xs:dayTimeDuration("PT1H"), xs:time("10:00:00") - xs:time("09:15:00")`, `dateTime(2027-01-01T00:15:00Z) time(00:30:00) dayTimeDuration(PT45M)`},
		{`xs:yearMonthDuration("P1Y") + xs:yearMonthDuration("P6M"), xs:dayTimeDuration("P1D") - xs:dayTimeDuration("PT1H"), xs:yearMonthDuration("P1Y") * 1.5, xs:dayTimeDuration("PT1H") div 4`, `yearMonthDuration(P1Y6M) dayTimeDuration(PT23H) yearMonthDuration(P1Y6M) dayTimeDuration(PT15M)`},
		{`2 * xs:dayTimeDuration("PT1H"), xs:dayTimeDuration("P1D") div xs:dayTimeDuration("PT6H"), xs:yearMonthDuration("P1Y") div xs:yearMonthDuration("P1M")`, `dayTimeDuration(PT2H) decimal(4) decimal(12)`},
		{`xs:dayTimeDuration("PT1H") * xs:double("NaN")`, `error FOCA0005`},
		{`xs:dayTimeDuration("PT1H") div 0`, `error FODT0002`},
		{`xs:yearMonthDuration("P1Y") div xs:yearMonthDuration("P0M")`, `error FOAR0001`},
		{`xs:date("2026-12-14") + xs:date("2026-12-14")`, `error XPTY0004`},
		{`xs:yearMonthDuration("P1Y") + xs:dayTimeDuration("P1D")`, `error XPTY0004`},
		{`xs:date("250000-12-31") + xs:dayTimeDuration("P1D")`, `error FODT0001`},
		{`xs:yearMonthDuration("P768614336404564650Y") * 2`, `error FODT0002`},
	})
}

// REQ: FO-012
func TestTemporalFunctions(t *testing.T) {
	runRows(t, nil, CompileOptions{}, []row{
		{`years-from-duration(xs:duration("-P14M")), months-from-duration(xs:duration("-P14M")), days-from-duration(xs:duration("P3DT25H")), hours-from-duration(xs:duration("P3DT25H"))`, `-1 -2 4 1`},
		{`minutes-from-duration(xs:dayTimeDuration("-PT90M")), seconds-from-duration(xs:dayTimeDuration("PT61.5S")), years-from-duration(())`, `-30 decimal(1.5)`},
		{`year-from-dateTime(xs:dateTime("2026-12-14T10:30:15.25+01:00")), month-from-dateTime(xs:dateTime("2026-12-14T10:30:15.25+01:00")), day-from-dateTime(xs:dateTime("2026-12-14T10:30:15.25+01:00"))`, `2026 12 14`},
		{`hours-from-dateTime(xs:dateTime("2026-12-14T10:30:15.25+01:00")), minutes-from-dateTime(xs:dateTime("2026-12-14T10:30:15.25+01:00")), seconds-from-dateTime(xs:dateTime("2026-12-14T10:30:15.25+01:00")), timezone-from-dateTime(xs:dateTime("2026-12-14T10:30:15.25+01:00"))`, `10 30 decimal(15.25) dayTimeDuration(PT1H)`},
		{`year-from-date(xs:date("-0044-03-15")), month-from-date(xs:date("2026-12-14")), day-from-date(xs:date("2026-12-14")), timezone-from-date(xs:date("2026-12-14"))`, `-44 12 14`},
		{`hours-from-time(xs:time("10:30:15Z")), minutes-from-time(xs:time("10:30:15Z")), seconds-from-time(xs:time("10:30:15Z")), timezone-from-time(xs:time("10:30:15Z"))`, `10 30 decimal(15) dayTimeDuration(PT0S)`},
		{`dateTime(xs:date("2026-12-14"), xs:time("10:30:00Z")), dateTime(xs:date("2026-12-14+01:00"), xs:time("10:30:00+01:00")), dateTime((), xs:time("10:30:00"))`, `dateTime(2026-12-14T10:30:00Z) dateTime(2026-12-14T10:30:00+01:00)`},
		{`dateTime(xs:date("2026-12-14+01:00"), xs:time("10:30:00Z"))`, `error FORG0008`},
		{`adjust-dateTime-to-timezone(xs:dateTime("2026-12-14T10:30:00Z"), xs:dayTimeDuration("PT2H")), adjust-dateTime-to-timezone(xs:dateTime("2026-12-14T10:30:00Z"), ())`, `dateTime(2026-12-14T12:30:00+02:00) dateTime(2026-12-14T10:30:00)`},
		{`adjust-date-to-timezone(xs:date("2026-12-14+01:00"), xs:dayTimeDuration("-PT10H")), adjust-time-to-timezone(xs:time("10:30:00"), xs:dayTimeDuration("PT1H")), adjust-time-to-timezone(xs:time("10:30:00Z"))`, `date(2026-12-13-10:00) time(10:30:00+01:00) time(10:30:00Z)`},
		{`adjust-time-to-timezone(xs:time("10:30:00Z"), xs:dayTimeDuration("PT15H"))`, `error FODT0003`},
		{`adjust-time-to-timezone(xs:time("10:30:00Z"), xs:dayTimeDuration("PT1H0.5S"))`, `error FODT0003`},
		{`parse-ietf-date("Wed, 06 Jun 1994 07:29:35 GMT"), parse-ietf-date("Wed Jun 06 11:54:45 EST 2013"), parse-ietf-date(" sunday, 06-nov-94 08:49:37.5 +0530 (gmt) "), parse-ietf-date(())`, `dateTime(1994-06-06T07:29:35Z) dateTime(2013-06-06T11:54:45-05:00) dateTime(1994-11-06T08:49:37.5+05:30)`},
		{`parse-ietf-date("31 Feb 2026 10:00")`, `error FORG0010`},
		{`parse-ietf-date("2026-12-14T10:00:00Z")`, `error FORG0010`},
	})
}

// REQ: FO-012 API-007
func TestCurrentDateTime(t *testing.T) {
	warsaw := time.FixedZone("", 3600)
	now := time.Date(2026, 12, 14, 10, 30, 15, 250_000_000, warsaw)
	for _, tc := range []row{
		{`current-dateTime(), current-date(), current-time(), implicit-timezone()`, `dateTimeStamp(2026-12-14T10:30:15.25+01:00) date(2026-12-14+01:00) time(10:30:15.25+01:00) dayTimeDuration(PT1H)`},
		{`current-dateTime() eq current-dateTime(), xs:dateTime("2026-12-14T10:00:00") eq xs:dateTime("2026-12-14T09:00:00Z")`, `true true`},
		{`adjust-dateTime-to-timezone(xs:dateTime("2026-12-14T10:30:00Z")), xs:date("2026-12-14") - xs:date("2026-12-14Z")`, `dateTime(2026-12-14T11:30:00+01:00) dayTimeDuration(-PT1H)`},
	} {
		e, err := Compile(tc.src, CompileOptions{})
		if err != nil {
			t.Fatal(err)
		}
		v, err := e.Evaluate(context.Background(), nil, EvalOptions{Now: now})
		if got := show(v); err != nil || got != tc.want {
			t.Errorf("%s\n got  %s %v\n want %s", tc.src, got, err, tc.want)
		}
	}
	// without Now: the clock is read once, the timezone is UTC
	e, _ := Compile(`current-dateTime() eq current-dateTime(), implicit-timezone(), year-from-date(current-date()) ge 2026`, CompileOptions{})
	v, err := e.Evaluate(context.Background(), nil, EvalOptions{})
	if got := show(v); err != nil || got != `true dayTimeDuration(PT0S) true` {
		t.Errorf("got %s %v", got, err)
	}
}

// REQ: FO-013
func TestFormatInteger(t *testing.T) {
	runRows(t, nil, CompileOptions{}, []row{
		{`format-integer(123, "0000"), format-integer(1500000, "#,###,000"), format-integer(123456789, "00,00,00"), format-integer(-5, "1"), format-integer((), "1")`, `"0123" "1,500,000" "1,23,45,67,89" "-5" ""`},
		{`format-integer(27, "a"), format-integer(28, "A"), format-integer(1999, "i"), format-integer(14, "I"), format-integer(0, "I")`, `"aa" "AB" "mcmxcix" "XIV" "0"`},
		{`format-integer(123, "w"), format-integer(21, "Ww"), format-integer(1001, "W"), format-integer(0, "w")`, `"one hundred and twenty-three" "Twenty-One" "ONE THOUSAND AND ONE" "zero"`},
		{`format-integer(21, "1;o"), format-integer(112, "1;o"), format-integer(3, "w;o"), format-integer(40, "Ww;o"), format-integer(5, "١")`, `"21st" "112th" "third" "Fortieth" "٥"`},
		{`format-integer(123, "w", "pl"), format-integer(2026, "w", "pl"), format-integer(5000000, "w", "pl"), format-integer(22, "Ww", "pl-PL")`, `"sto dwadzieścia trzy" "dwa tysiące dwadzieścia sześć" "pięć milionów" "Dwadzieścia Dwa"`},
		{`format-integer(21, "w;o", "pl"), format-integer(1999, "w;o", "pl"), format-integer(300, "w;o", "pl"), format-integer(2000, "w;o", "pl"), format-integer(7, "1;o", "pl"), format-integer(10000, "w;o", "pl")`, `"dwudziesty pierwszy" "tysiąc dziewięćset dziewięćdziesiąty dziewiąty" "trzechsetny" "dwutysięczny" "7." "10000."`},
		{`format-integer(7, "w", "xx"), format-integer(7, "#a")`, `"seven" "7"`},
		{`format-integer(1, "")`, `error FODF1310`},
		{`format-integer(1, "0,")`, `error FODF1310`},
		{`format-integer(1, "0#")`, `error FODF1310`},
		{`format-integer(1, "1;x")`, `error FODF1310`},
	})
}

// REQ: FO-014 API-008
func TestFormatNumber(t *testing.T) {
	runRows(t, nil, CompileOptions{}, []row{
		{`format-number(12345.6, "#,###.00"), format-number(12345678.9, "9,999.99"), format-number(123.9, "9999"), format-number(0.14, "01%"), format-number(-6, "000")`, `"12,345.60" "12,345,678.90" "0124" "14%" "-006"`},
		{`format-number(1234.5678, "00.000e0"), format-number(0.234, "0.0e0"), format-number(0.234, "#.00e0"), format-number(0.234, ".00e0")`, `"12.346e2" "2.3e-1" "0.23e0" ".23e0"`},
		{`format-number(-3.5, "0.0;(0.0)"), format-number(2.5, "0"), format-number(3.5, "0"), format-number(0.5, "#‰"), format-number(1e0 div 0, "0"), format-number((), "0"), format-number(xs:double("NaN"), "0")`, `"(3.5)" "2" "4" "500‰" "Infinity" "NaN" "NaN"`},
		{`format-number(1e300, "0%") , format-number(1e308, "0%"), format-number(0.1e0, "0.00000000000000000000"), format-number(xs:float("0.1"), "0.0########")`, `"1` + zeros(302) + `%" "Infinity%" "0.10000000000000000000" "0.1"`},
		{`format-number(1, "")`, `error FODF1310`},
		{`format-number(1, "0.0.0")`, `error FODF1310`},
		{`format-number(1, "0;0;0")`, `error FODF1310`},
		{`format-number(1, "0#")`, `error FODF1310`},
		{`format-number(1, "%0%")`, `error FODF1310`},
		{`format-number(1, "0", "missing")`, `error FODF1280`},
	})
	pl := DecimalFormat{DecimalSeparator: ',', GroupingSeparator: ' ', MinusSign: '−', NaN: "brak"}
	opts := CompileOptions{Namespaces: ns, DecimalFormats: map[Name]DecimalFormat{{Local: "pl"}: pl, {Space: "urn:p", Local: "pl"}: pl, {}: {Infinity: "∞", ZeroDigit: '٠'}}}
	runRows(t, nil, opts, []row{
		{`format-number(-1234567.891, "#` + " " + `##0,00", "pl"), format-number((), "0", " p:pl "), format-number(5, "0", "Q{urn:p}pl")`, `"−1` + " " + `234` + " " + `567,89" "brak" "5"`},
		{`format-number(1e0 div 0, "٠"), format-number(12, "٠٠٠")`, `"∞" "٠١٢"`},
		{`format-number(1, "0", "q:pl")`, `error FODF1280`},
	})
	for _, bad := range []DecimalFormat{{DecimalSeparator: ','}, {ZeroDigit: '1'}, {Digit: '5'}} {
		if _, err := Compile(`1`, CompileOptions{DecimalFormats: map[Name]DecimalFormat{{}: bad}}); code(err) != CodeUsage {
			t.Errorf("%+v: got %v", bad, err)
		}
	}
}

func zeros(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = '0'
	}
	return string(b)
}

// REQ: FO-015
func TestFormatDateTime(t *testing.T) {
	runRows(t, nil, CompileOptions{}, []row{
		{`format-date(xs:date("2026-12-14"), "[Y0001]-[M01]-[D01]"), format-date(xs:date("2026-12-04"), "[D1o] [MNn] [Y]"), format-date(xs:date("2026-12-14"), "[FNn], [D] [MNn,3-3] [Y01]"), format-date((), "[Y]")`, `"2026-12-14" "4th December 2026" "Monday, 14 Dec 26"`},
		{`format-date(xs:date("2026-12-14"), "[[[d]]] [W] [w] [F1] [MI] [Dw] [E] [C]"), format-date(xs:date("-0044-03-15"), "[Y] [EN]"), format-date(xs:date("-0044-03-15"), "[Y][E]", (), "ISO", ())`, `"[348] 51 3 1 XII fourteen ad ad" "45 BC" "44-"`},
		{`format-time(xs:time("15:05:09.123456+05:30"), "[H01]:[m]:[s] [h]:[m01] [PN] [f001] [f] [f1,2-2] [Z] [z] [Z0] [Z0000] [ZZ] [ZN]")`, `"15:05:09 3:05 PM 123 123456 12 +05:30 GMT+05:30 +5:30 +0530 +05:30 IST"`},
		{`format-time(xs:time("00:00:00Z"), "[h] [P] [Z01:01t] [ZZ]"), format-time(xs:time("12:00:00"), "[h][P]|[Z]|[ZZ]"), format-time(xs:time("12:00:00-05:00"), "[ZZ] [ZN]")`, `"12 am Z Z" "12pm||J" "R EST"`},
		{`format-dateTime(xs:dateTime("2026-12-14T10:30:00+01:00"), "[FNn,*-3], [D01] [MNn,*-3] [Y0001] [H01]:[m01]:[s01] [Z0000]"), format-dateTime(xs:dateTime("2026-12-14T10:30:00Z"), "[Y9,999,*] [YI] [Y,2-2] [M,3]")`, `"Mon, 14 Dec 2026 10:30:00 +0100" "2,026 MMXXVI 26 012"`},
		{`format-date(xs:date("2026-12-14"), "[D] [Mn] [Y]", "pl", (), ()), format-date(xs:date("2026-12-14"), "[MNn] [Y]", "pl", (), ()), format-date(xs:date("2026-12-14"), "[FN] [FNn,*-3] [Dwo] [D1o]", "pl", (), ()), format-date(xs:date("-0044-03-15"), "[Y] [E]", "pl", (), ())`, `"14 grudnia 2026" "Grudzień 2026" "PONIEDZIAŁEK Pon czternasty 14." "45 p.n.e."`},
		{`format-date(xs:date("2026-12-14"), "[MNn]", "xx", (), ()), format-date(xs:date("2026-12-14"), "[D]", "en", "CB", ()), format-date(xs:date("2026-12-14"), "[D]", "en", "Q{urn:c}x", "pl")`, `"[Language: en]December" "[Calendar: AD]14" "[Calendar: AD]14"`},
		{`format-date(xs:date("2026-12-14"), "[H]")`, `error FOFD1350`},
		{`format-time(xs:time("10:00:00"), "[Y]")`, `error FOFD1350`},
		{`format-date(xs:date("2026-12-14"), "[Q]")`, `error FOFD1340`},
		{`format-date(xs:date("2026-12-14"), "[Y")`, `error FOFD1340`},
		{`format-date(xs:date("2026-12-14"), "]")`, `error FOFD1340`},
		{`format-date(xs:date("2026-12-14"), "[Y,3-2]")`, `error FOFD1340`},
		{`format-date(xs:date("2026-12-14"), "[Y]", (), "ZODIAC", ())`, `error FOFD1340`},
		{`format-time(xs:time("10:00:00.5"), "[f#0]")`, `error FOFD1340`},
	})
}
