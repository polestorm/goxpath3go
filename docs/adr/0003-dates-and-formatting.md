# ADR 0003: daty, czas trwania i formatowanie

Status: **przyjęta** przez właściciela 2026-12-14 (etap 2), razem z trzema wyborami, o które pytała sesja: zegar
przy zerowym `Now` (pkt 3), polskie formy w datach (pkt 5), zakres i precyzja (pkt 1–2).

## Kontekst

Etap 2 dodał typy dat, czasu i czasu trwania z arytmetyką (F&O 3.1, rozdz. 8–9) oraz funkcje formatujące
(`format-integer` 4.6, `format-number` 4.7, `format-date`, `format-dateTime`, `format-time` 9.8,
`parse-ietf-date` 9.9). Rekomendacja zostawia tu implementacji sporo wyborów; ten dokument je wylicza, żeby dało
się je zmienić świadomie, a nie odkrywać w kodzie.

## Decyzja

1. **Precyzja: mikrosekunda.** Sekundy mają do 6 cyfr po przecinku; dalsze cyfry zapisu są obcinane (F&O wymaga
   co najmniej milisekundy). Czas trwania to para: miesiące i mikrosekundy, obie w `int64`.
2. **Zakres lat: od −250 000 do 250 000.** Chwila mieści się wtedy w `int64` mikrosekund. Data spoza zakresu
   daje `FODT0001`, czas trwania spoza zakresu `FODT0002`. Rok `0000` jest dozwolony i znaczy 1 p.n.e. (XSD 1.1,
   ISO 8601).
3. **Zegar i strefa domyślna.** `EvalOptions.Now` podaje bieżącą chwilę, a jej strefa jest strefą domyślną
   (implicit timezone) dla wartości bez strefy. Gdy `Now` jest zerowe, zegar jest czytany raz na obliczenie, przy
   pierwszym użyciu, a strefą domyślną jest UTC. To doprecyzowuje ADR 0002 pkt 10 (czas od wywołującego): odczyt
   zegara przy zerowym `Now` jest wygodą, przez którą `current-dateTime()` bez `Now` nie jest powtarzalne; kto
   chce powtarzalności, podaje `Now`. Strefa lokalna komputera nie jest używana nigdy.
4. **Formaty dziesiętne w kontekście statycznym.** `CompileOptions.DecimalFormats` to mapa od nazwy do
   `DecimalFormat`; pusta nazwa to format bez nazwy, który jest zawsze. Pole zerowe znaczy wartość domyślną z
   XSLT (`.`, `,`, `e`, `-`, `%`, `‰`, `0`, `#`, `;`, `Infinity`, `NaN`). Błędny format (powtórzony znak, zero,
   które nie jest cyfrą zero) to `xpath3-usage` przy `Compile`.
5. **Języki: angielski i polski.** Liczebniki słowne i porządkowe (`w`, `W`, `Ww`, modyfikator `o`), nazwy
   miesięcy i dni. Językiem domyślnym jest angielski. W `format-date*` język nieznany daje wynik angielski z
   przedrostkiem `[Language: en]`, jak chce rekomendacja; `format-integer` po cichu używa angielskiego.
   Wybory sesji dla polskiego, potwierdzone przez właściciela:
   - nazwa miesiąca stoi w dopełniaczu, gdy obraz ma też dzień miesiąca (`[D] [Mn] [Y]` daje `14 grudnia 2026`),
     a w mianowniku bez niego (`[MNn] [Y]` daje `Grudzień 2026`); wielkość liter wynika tylko z modyfikatora,
     więc `[MNn]` przy dniu daje `14 Grudnia`;
   - liczebniki porządkowe są w rodzaju męskim i w mianowniku (`czternasty`); liczba porządkowa cyframi ma kropkę
     (`14.`); okrągłe tysiące powyżej 9000 i wyższe rzędy poza milionem są zapisywane cyframi;
   - skróty dni tygodnia: `pon`, `wt`, `śr`, `czw`, `pt`, `sob`, `niedz`; skrót miesiąca to trzy pierwsze litery;
   - era: `n.e.` i `p.n.e.`; oznaczenia `am` i `pm` oraz `GMT` zostają jak w angielskim.
6. **Kalendarze: `AD` (domyślny, to samo co `CE`) i `ISO`.** Inny kalendarz z listy rekomendacji daje wynik w
   `AD` z przedrostkiem `[Calendar: AD]`, nazwa spoza listy `FOFD1340`. Argument `$place` jest pomijany: nie ma
   bazy stref czasowych, więc nazwa IANA nie przesuwa wartości. Nazwy stref dla `[ZN]` są tylko dla kilku
   przesunięć (`GMT`, `CET`, `EET`, `IST` i strefy Ameryki Północnej), reszta wychodzi jako `+01:00`.
7. **Angielskie liczebniki mają „and”** (`one hundred and one`), jak w przykładach rekomendacji. Liczby rzymskie
   są do 9999, słowa do 10^36; powyżej są cyfry.

## Różnice wobec zestawu QT3 (norma ponad wyrocznię)

- `format-date-011`: tydzień w miesiącu (`[w]`) w kalendarzu ISO. Rekomendacja (9.8.4.8) przypisuje tydzień do
  miesiąca, w którym leży jego czwartek, więc 2006-01-30 to tydzień 1 (lutego); zestaw oczekuje 5. Zostajemy przy
  rekomendacji.
- `format-date-038`, `-039`, `-040`: rok 654321 jest poza zakresem z pkt 2.
- `format-number` z obrazem w rodzaju `#e0`: litera rekomendacji (4.7.5) każe usunąć separator dziesiętny, gdy
  obraz go nie ma, co dla 0.2 dałoby `02e0`. Zostawiamy separator (`0.2e0`), tak jak zestaw po zgłoszeniu W3C 28845.
  To jedyne miejsce, gdzie idziemy za zestawem przeciw literze tekstu.

## Co sprawdzono, a co nie

Sprawdzone 2026-12-14 na drzewie roboczym po commicie `76897d4`: testy jednostkowe (`xpath3/time_test.go`) i QT3
(`docs/test-log.md`): zestawy `format-integer`, `format-number`, `format-date`, `format-dateTime`, `format-time`
i `parse-ietf-date` przechodzą poza przypadkami wymienionymi wyżej i tymi, których asercje wymagają wyrażeń
regularnych (etap 3). Niesprawdzone: polskie liczebniki nie mają wyroczni poza testami jednostkowymi napisanymi
w tej sesji; przypadki QT3 dla języków `de`, `fr`, `it` są pomijane.
