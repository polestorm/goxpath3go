package xpath3

import (
	"math/big"
	"strings"
)

// The Polish language in fn:format-integer and in the date formatting functions: cardinal and ordinal numerals
// (masculine gender, nominative case), names of months and days of the week.

var (
	polishOnes = []string{"zero", "jeden", "dwa", "trzy", "cztery", "pięć", "sześć", "siedem", "osiem", "dziewięć",
		"dziesięć", "jedenaście", "dwanaście", "trzynaście", "czternaście", "piętnaście", "szesnaście",
		"siedemnaście", "osiemnaście", "dziewiętnaście"}
	polishTens = []string{"", "", "dwadzieścia", "trzydzieści", "czterdzieści", "pięćdziesiąt", "sześćdziesiąt",
		"siedemdziesiąt", "osiemdziesiąt", "dziewięćdziesiąt"}
	polishHundreds = []string{"", "sto", "dwieście", "trzysta", "czterysta", "pięćset", "sześćset", "siedemset",
		"osiemset", "dziewięćset"}
	// polishScales: singular, plural after 2–4, genitive plural
	polishScales = [][3]string{{}, {"tysiąc", "tysiące", "tysięcy"}, {"milion", "miliony", "milionów"},
		{"miliard", "miliardy", "miliardów"}, {"bilion", "biliony", "bilionów"}, {"biliard", "biliardy", "biliardów"},
		{"trylion", "tryliony", "trylionów"}}
	polishOrdinalOnes = []string{"zerowy", "pierwszy", "drugi", "trzeci", "czwarty", "piąty", "szósty", "siódmy",
		"ósmy", "dziewiąty", "dziesiąty", "jedenasty", "dwunasty", "trzynasty", "czternasty", "piętnasty",
		"szesnasty", "siedemnasty", "osiemnasty", "dziewiętnasty"}
	polishOrdinalTens = []string{"", "", "dwudziesty", "trzydziesty", "czterdziesty", "pięćdziesiąty",
		"sześćdziesiąty", "siedemdziesiąty", "osiemdziesiąty", "dziewięćdziesiąty"}
	polishOrdinalHundreds = []string{"", "setny", "dwusetny", "trzechsetny", "czterechsetny", "pięćsetny",
		"sześćsetny", "siedemsetny", "osiemsetny", "dziewięćsetny"}
	polishThousandPrefixes = []string{"", "", "dwu", "trzy", "cztero", "pięcio", "sześcio", "siedmio", "ośmio",
		"dziewięcio"}

	polishMonths = []string{"styczeń", "luty", "marzec", "kwiecień", "maj", "czerwiec", "lipiec", "sierpień",
		"wrzesień", "październik", "listopad", "grudzień"}
	// polishMonthsGenitive: the form in a date with a day (14 grudnia)
	polishMonthsGenitive = []string{"stycznia", "lutego", "marca", "kwietnia", "maja", "czerwca", "lipca",
		"sierpnia", "września", "października", "listopada", "grudnia"}
	polishDays      = []string{"poniedziałek", "wtorek", "środa", "czwartek", "piątek", "sobota", "niedziela"}
	polishDaysShort = []string{"pon", "wt", "śr", "czw", "pt", "sob", "niedz"}
)

// polishBelowThousand: the cardinal numeral for 1…999.
func polishBelowThousand(n int) []string {
	var p []string
	if h := n / 100; h > 0 {
		p = append(p, polishHundreds[h])
	}
	switch r := n % 100; {
	case r == 0:
	case r < 20:
		p = append(p, polishOnes[r])
	default:
		p = append(p, polishTens[r/10])
		if r%10 != 0 {
			p = append(p, polishOnes[r%10])
		}
	}
	return p
}

// polishCardinal: the cardinal numeral for a non-negative number given as digits; false when the number is too large.
func polishCardinal(digits string) ([]string, bool) {
	if len(digits) > 3*len(polishScales) {
		return nil, false
	}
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
		scale := polishScales[groups-1-g]
		if scale[0] == "" {
			parts = append(parts, polishBelowThousand(n)...)
			continue
		}
		switch {
		case n == 1:
			parts = append(parts, scale[0])
		case n%10 >= 2 && n%10 <= 4 && (n%100 < 12 || n%100 > 14):
			parts = append(append(parts, polishBelowThousand(n)...), scale[1])
		default:
			parts = append(append(parts, polishBelowThousand(n)...), scale[2])
		}
	}
	if len(parts) == 0 {
		parts = []string{"zero"}
	}
	return parts, true
}

// polishWords writes a number in words; false when we do not support such a form (then digits are used).
func polishWords(v *big.Int, ordinal bool) (string, bool) {
	digits := v.String()
	if !ordinal {
		parts, ok := polishCardinal(digits)
		return strings.Join(parts, " "), ok
	}
	if len(digits) > 3*len(polishScales) {
		return "", false
	}
	if v.Sign() == 0 {
		return polishOrdinalOnes[0], true
	}
	for len(digits) < 3 {
		digits = "0" + digits
	}
	high, lowDigits := digits[:len(digits)-3], digits[len(digits)-3:]
	low := int(lowDigits[0]-'0')*100 + int(lowDigits[1]-'0')*10 + int(lowDigits[2]-'0')
	if low == 0 {
		// round thousands and a million; we do not make other compounds
		switch {
		case high == "1":
			return "tysięczny", true
		case len(high) == 1:
			return polishThousandPrefixes[high[0]-'0'] + "tysięczny", true
		case high == "1000":
			return "milionowy", true
		}
		return "", false
	}
	var parts []string
	if strings.Trim(high, "0") != "" {
		parts, _ = polishCardinal(high + "000")
	}
	// the tens and units are ordinal, and when there are none, the hundreds
	switch r := low % 100; {
	case r == 0:
		parts = append(parts, polishOrdinalHundreds[low/100])
	default:
		if low >= 100 {
			parts = append(parts, polishHundreds[low/100])
		}
		if r < 20 {
			parts = append(parts, polishOrdinalOnes[r])
		} else {
			parts = append(parts, polishOrdinalTens[r/10])
			if r%10 != 0 {
				parts = append(parts, polishOrdinalOnes[r%10])
			}
		}
	}
	return strings.Join(parts, " "), true
}

// languageOf: the supported language for the given tag, and whether the tag was recognized.
func languageOf(tag string) (lang string, known bool) {
	tag = strings.ToLower(tag)
	switch {
	case tag == "en" || strings.HasPrefix(tag, "en-"):
		return "en", true
	case tag == "pl" || strings.HasPrefix(tag, "pl-"):
		return "pl", true
	}
	return "en", false
}
