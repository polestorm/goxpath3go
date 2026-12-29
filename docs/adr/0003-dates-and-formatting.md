# ADR 0003: dates, durations and formatting

Status: **accepted** by the owner 2026-12-14 (stage 2), together with three choices the session asked about: the
clock with a zero `Now` (point 3), Polish forms in dates (point 5), range and precision (points 1–2).

## Context

Stage 2 added the date, time and duration types with arithmetic (F&O 3.1, chapters 8–9) and the formatting functions
(`format-integer` 4.6, `format-number` 4.7, `format-date`, `format-dateTime`, `format-time` 9.8,
`parse-ietf-date` 9.9). The recommendation leaves the implementation many choices here; this document lists them, so
that they can be changed deliberately instead of being discovered in the code.

## Decision

1. **Precision: microsecond.** Seconds have up to 6 fractional digits; further digits of the lexical form are
   truncated (F&O requires at least milliseconds). A duration is a pair: months and microseconds, both in `int64`.
2. **Range of years: from −250 000 to 250 000.** An instant then fits in an `int64` of microseconds. A date out of
   range gives `FODT0001`, a duration out of range `FODT0002`. The year `0000` is allowed and means 1 BC (XSD 1.1,
   ISO 8601).
3. **Clock and implicit timezone.** `EvalOptions.Now` gives the current instant, and its timezone is the implicit
   timezone for values without a timezone. When `Now` is zero, the clock is read once per evaluation, at first use,
   and the implicit timezone is UTC. This refines ADR 0002 point 10 (time from the caller): reading the clock with a
   zero `Now` is a convenience that makes `current-dateTime()` without `Now` not reproducible; whoever wants
   reproducibility supplies `Now`. The computer's local timezone is never used.
4. **Decimal formats in the static context.** `CompileOptions.DecimalFormats` is a map from a name to a
   `DecimalFormat`; the empty name is the unnamed format, which is always present. A zero field means the default
   value from XSLT (`.`, `,`, `e`, `-`, `%`, `‰`, `0`, `#`, `;`, `Infinity`, `NaN`). An invalid format (a repeated
   character, a zero that is not a zero digit) is `xpath3-usage` at `Compile`.
5. **Languages: English and Polish.** Cardinal and ordinal numbers in words (`w`, `W`, `Ww`, the `o` modifier), names
   of months and days. The default language is English. In `format-date*` an unknown language gives an English
   result with the prefix `[Language: en]`, as the recommendation wants; `format-integer` silently uses English.
   The session's choices for Polish, confirmed by the owner:
   - the month name is in the genitive when the picture also has the day of the month (`[D] [Mn] [Y]` gives
     `14 grudnia 2026`), and in the nominative without it (`[MNn] [Y]` gives `Grudzień 2026`); letter case follows
     only from the modifier, so `[MNn]` with a day gives `14 Grudnia`;
   - ordinal numbers are masculine and nominative (`czternasty`); an ordinal number in digits has a full stop
     (`14.`); round thousands above 9000 and higher orders beyond a million are written in digits;
   - abbreviations of weekdays: `pon`, `wt`, `śr`, `czw`, `pt`, `sob`, `niedz`; the month abbreviation is the first
     three letters;
   - era: `n.e.` and `p.n.e.`; the markers `am` and `pm` and `GMT` stay as in English.
6. **Calendars: `AD` (the default, the same as `CE`) and `ISO`.** Another calendar from the recommendation's list
   gives a result in `AD` with the prefix `[Calendar: AD]`, a name not on the list `FOFD1340`. The `$place` argument
   is ignored: there is no timezone database, so an IANA name does not shift the value. Timezone names for `[ZN]`
   exist only for a few offsets (`GMT`, `CET`, `EET`, `IST` and the North American zones), the rest come out as
   `+01:00`.
7. **English numbers have "and"** (`one hundred and one`), as in the recommendation's examples. Roman numerals go
   up to 9999, words up to 10^36; above that there are digits.

## Differences from the QT3 suite (standard over oracle)

- `format-date-011`: week in month (`[w]`) in the ISO calendar. The recommendation (9.8.4.8) assigns a week to the
  month in which its Thursday lies, so 2006-01-30 is week 1 (of February); the suite expects 5. We stay with the
  recommendation.
- `format-date-038`, `-039`, `-040`: the year 654321 is outside the range from point 2.
- `format-number` with a picture of the kind `#e0`: the letter of the recommendation (4.7.5) says to remove the decimal
  separator when the picture does not have one, which for 0.2 would give `02e0`. We keep the separator (`0.2e0`), as
  the suite does after W3C bug 28845. This is the only place where we follow the suite against the letter of the text.

## What was checked and what was not

Checked 2026-12-14 on the working tree after commit `76897d4`: unit tests (`xpath3/time_test.go`) and QT3
(`docs/test-log.md`): the `format-integer`, `format-number`, `format-date`, `format-dateTime`, `format-time`
and `parse-ietf-date` test sets pass apart from the test cases listed above and those whose assertions need regular
expressions (stage 3). Not checked: the Polish numbers have no oracle beyond the unit tests written in this session;
QT3 test cases for the languages `de`, `fr`, `it` are skipped.
