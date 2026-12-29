# Plan — goxpath3go

Stan 2026-12-14: etapy 1–4 zrobione (ADR 0002–0005 przyjęte). QT3: 21 636 przypadków
przechodzi, 72 nie (lista z przyczynami: `testdata/qt3/known.tsv`), 10 113 pominiętych jako spoza zakresu
(`docs/results/qt3-run-2026-12-14-stage4-html.tsv`). Zakres i kryteria gotowości v0.1.0: ADR 0001.

| Etap | Zakres | Stan |
|---|---|---|
| 0 | **Szkielet**: ADR 0001, `docs/provenance.md`, `requirements/`, `LICENSE`, `NOTICE`, `go.mod`, CI; `tools/qt3fetch` z manifestem i liczeniem przypadków | zrobione 2026-12-14 (ADR 0001 przyjęty); `git init` 2026-12-14 |
| 1 | **Model, typy, parser, obliczanie**: drzewo XDM (`Parse`, `Builder`, `FromTree`); typy atomowe z rzutowaniem, w tym `xs:decimal` i `xs:integer` dowolnej precyzji; lekser i parser całej gramatyki XPath 3.1 (także funkcje inline, mapy i tablice, które do etapu 4 obliczanie zgłasza jako nieobsługiwane); obliczanie ścieżek, sekwencji, porównań, `for`/`let`/`some`/`every`/`if`, `instance of`/`cast`/`castable`/`treat`; funkcje napisowe, liczbowe, logiczne, sekwencyjne, węzłowe, kontekstu; limity i kody błędów; ADR 0002 (API i limity); `tools/qt3run` z `known.tsv` i `-check`; fuzzery parsera, obliczania i budowy modelu | **zrobione 2026-12-14**, razem z częścią etapu 4, która wyszła przy okazji: obliczanie funkcji inline, częściowego zastosowania, `!`, `=>`, `?`, funkcje `map:*`, `array:*`, wyższego rzędu i `math:*` |
| 2 | **Daty i formatowanie**: daty, czasy, czasy trwania, strefy i ich arytmetyka; `format-integer`, `format-number`, `format-date`/`format-dateTime`/`format-time` (`en`, `pl`) | **zrobione 2026-12-14** (ADR 0003 przyjęty), razem z `parse-ietf-date` i formatami dziesiętnymi w `CompileOptions` |
| 3 | **Wyrażenia regularne**: `matches`, `replace`, `tokenize`, `analyze-string` | **zrobione 2026-12-14** na `regexp` z Go za warstwą `internal/xregex` (ADR 0004 przyjęty), bez odwołań wstecznych; własne `goregexgo` i `gounicodego` rozwijane obok i wybierane przy kompilacji (`docs/adr/open-questions.md` pkt 13) jeszcze nie zaczęte |
| 4 | **JSON, serializacja i reszta funkcji** (mapy, tablice i funkcje wyższego rzędu zrobione w etapie 1): `normalize-unicode`, `collation-key`, `parse-xml`, `parse-xml-fragment`, `unparsed-text*` przez wywołującego; `parse-json`, `json-doc`, `json-to-xml`, `xml-to-json`; `fn:serialize` (`xml`, `json`, `adaptive`); fuzzer `parse-json` | **zrobione 2026-12-14** (ADR 0005 przyjęty): JSON, zasoby tekstowe przez `EvalOptions.Text`, `parse-xml` bez encji zewnętrznych, własna normalizacja Unicode (`internal/xnorm`), `serialize` z metodami `xml`, `text`, `json`, `adaptive`; fuzzer `FuzzJSON`. Metody `html` i `xhtml` dopisane 2026-12-14 (decyzja właściciela, `docs/adr/open-questions.md` pkt 14); encje zewnętrzne w `parse-xml` jako opcja: pkt 15 |
| 5 | **Porównanie i wydanie**: `tools/compare` (kandydaci w Go: `speedata/goxpath`, `knroy/go-xml`; Saxon HE za zgodą na Javę), `docs/methodology.md`, surowe wyniki, README z tabelą; pomiar limitów (ADR); kampania fuzzingu wydania przez `fuzzboard submit`, `docs/test-log.md`; v0.1.0 z podpisanym tagiem | **zrobione 2026-12-16**: porównanie (powtórka na `9533ff7`), pomiar limitów (ADR 0008), kampanie fuzzingu na `4640663` (M5 Pro) i `1defa11` (pgx1) bez błędów, v0.1.0 z podpisanym tagiem |
| 6 | **XPath 2.0 dla XSD 1.1, część 1** (ADR 0007): `CompileOptions.Language` (`XPath20`, podzbiór alternatyw typu z XSD 1.1 §3.12.6), lista funkcji F&O 2.0, element jako korzeń drzewa, przypadki QT3 tylko dla `XP20` | **zrobione 2026-12-15**: QT3 w trybie 2.0 15 172 / 26 / 16 623 (`testdata/qt3/known-xpath20.tsv`) |
| 7 | **Węzły z typami** (ADR 0007): adnotacja typu i wartość typowana od wywołującego, `$value`, atomizacja, `fn:data`, `fn:nilled`, testy `element(*, T)`; pomiar kosztu jednej oceny; v0.2.0 | **kod zrobiony 2026-12-15** (`SetElementType`, `SetAttributeType`, `NodeType`); zostaje pomiar kosztu oceny na drzewie z typami i uzgodnienie API z sesją goxsdgo |
| 8 | **v0.2.0**: goregexgo silnikiem domyślnym (ADR 0010), `EvalOptions.EmptyDefaultCollection` dla XSD 1.1 (API-011, prośba goxsdgo); goregexgo v0.3.0 z liniowym `FindAll`, test regresji `a.*b\|a`, kampania fuzzingu obu wariantów, powtórka porównania (rozmiar i czas po zmianie silnika), wydanie | **zrobione 2026-12-18**: zmiana silnika, opcja i goregexgo v0.3.0 (`8c275d5`); kampanie fuzzingu bez błędów (pgx1 i P16, `docs/test-log.md`), porównanie na `8c275d5`, v0.2.0 z podpisanym tagiem |
| 9 | **Po v0.2.0** (przegląd z 2026-12-16, kolejność według przydatności i nakładu): `MaxMemory` (limit pamięci, `open-questions.md` pkt 17); szybsze kroki `//name` (dziś ok. 10 razy wolniej niż knroy/go-xml) i zwijanie wyrażeń stałych; kolejne języki w `format-date` i `format-integer`, gdy będą potrzebne; `gounicodego` z UCA i pełną zamianą wielkości liter (osobny projekt, ADR 0009) | **w toku 2026-12-18**: `MaxMemory` zrobione (ADR 0011, bez wydania); szybsze `//` zrobione (XP-014: `E//T[P]` bez predykatu pozycyjnego to jeden krok osi `descendant`; `//name` 1,81 ms → 0,15 ms); 2026-12-20 skrót `[last()]` (XP-015) i zwijanie stałych (XP-016, ADR 0012); 2026-12-27 `xs:decimal` na int64 bez `math/big` (2,37 ms → 1,41 ms w porównaniu) i porównania bez sekwencji wyniku (XP-017; `|` 1,72 ms → 0,71 ms); z etapu zostają języki w `format-date`/`format-integer` i `gounicodego`, gdy będą potrzebne |
| 10 | **Together with goxslt3go**: functions of the caller, the sequence type as a value, a shared evaluation budget, maps and functions from Go (ADR 0013, request of goxslt3go of 2026-12-27); the XPath 1.0 compatibility mode, `fn:transform` as a hook for the caller | ADR 0013 accepted and done 2026-12-29 (XP-018 to XP-021, not released; release order open); XPath 1.0 mode and `fn:transform` after goxslt3go |

Poza zakresem (przegląd z 2026-12-16): encje zewnętrzne w `parse-xml` (tylko na wyraźną potrzebę, ryzyko XXE),
sekwencje leniwe, cecha schema-aware, `fn:load-xquery-module`, cecha static typing.

Kolejność jest zależnością poza etapem 3: etapy 2 i 4 można zrobić przed nim. Każdy etap kończy się przebiegiem
`qt3run -check` na swoich grupach testów z wpisem w `docs/test-log.md`.

## Miara zgodności

Zestaw QT3 (`w3c/qt3tests` na commicie `201a6e4`), policzony 2026-12-14 przez `tools/qt3fetch count`
(`docs/results/qt3-count-2026-12-14.tsv`): 31 821 przypadków, z czego 22 493 dotyczą XPath 3.1, a 22 084 z nich nie
wymagają cech spoza zakresu. Rozkład według katalogów zestawu (przypadki bez cech spoza zakresu):

| Katalog | Przypadki | Etap |
|---|---|---|
| `prod` (konstrukcje języka) | 7 056 | 1 i 4 |
| `fn` (funkcje) | 9 633 | 1–4 według grupy funkcji |
| `op` (operatory) | 3 568 | 1 i 2 |
| `app` (zastosowania) | 964 | do sprawdzenia, ile jest zapisanych w XPath |
| `map`, `array` | 219, 183 | 4 |
| `misc`, `math`, `xs` | 172, 149, 140 | 1–4 |

Liczby pochodzą z metadanych, nie z uruchomienia; `tools/qt3run` je urealni (ADR 0001 pkt 8).

## Stan po etapie 1 (2026-12-14)

`tools/qt3run` na całym zestawie (`go -C tools/qt3run run . -root ../../testdata/qt3 -known
../../testdata/qt3/known.tsv -check`), wynik na zestaw testów w `docs/results/qt3-run-2026-12-14.tsv`:

| Katalog | Przechodzi | Nie przechodzi | Pominięte |
|---|---|---|---|
| `prod` | 5 081 | 1 911 | 5 215 |
| `fn` | 5 397 | 3 776 | 1 962 |
| `op` | 2 018 | 1 527 | 821 |
| `app` | 273 | 137 | 1 747 |
| `map`, `array` | 208, 171 | 9, 8 | 3, 30 |
| `misc`, `math`, `xs` | 162, 149, 130 | 10, 0, 7 | 699, 0, 27 |
| `ser` | 0 | 0 | 343 |
| **razem** | **13 589** | **7 385** | **10 847** |

Przyczyny 7 385 niepowodzeń według `known.tsv`: 3 433 to daty i czas trwania (etap 2), 3 799 to brak funkcji
(wyrażenia regularne 1 420, `format-*` 363, funkcje dat i stref, JSON, `serialize`, `normalize-unicode`,
`unparsed-text`: etapy 2–4), 7 to limit długości sekwencji, 146 to zły wynik. Z tych 146 aż 141 to testy
`function-lookup` dla funkcji, których jeszcze nie ma; pozostałe 5 to braki własne: kolacja UCA (3 przypadki
`compare`), pełne mapowanie wielkości liter (`upper-case` dla ligatury) i jeden przypadek `idiv`, którego asercja
wymaga `fn:matches`.

Pominięte: 9 328 przypadków nie jest dla XPath 3.1 (XQuery), reszta wymaga cech spoza zakresu albo środowiska,
którego runner jeszcze nie składa (format liczb 583, zasoby tekstowe 146, schemat 142, kolekcje 101).

## Stan po etapie 2 (2026-12-14)

To samo polecenie, drzewo robocze po commicie `76897d4`, wynik na zestaw testów w
`docs/results/qt3-run-2026-12-14-stage2.tsv`:

| Katalog | Przechodzi | Nie przechodzi | Pominięte |
|---|---|---|---|
| `prod` | 6 942 | 50 | 5 215 |
| `fn` | 7 272 | 1 938 | 1 925 |
| `op` | 3 540 | 5 | 821 |
| `app` | 852 | 106 | 1 199 |
| `map`, `array` | 217, 173 | 0, 6 | 3, 30 |
| `misc`, `math`, `xs` | 165, 149, 137 | 7, 0, 0 | 699, 0, 27 |
| `ser` | 0 | 0 | 343 |
| **razem** | **19 447** | **2 112** | **10 262** |

Przyczyny 2 112 niepowodzeń według `known.tsv`: 2 020 to brak funkcji (wyrażenia regularne 1 456: `tokenize` 767,
`matches` 524, `replace` 130, `analyze-string` 35; JSON 282; `serialize` 91; `unparsed-text*` 81;
`normalize-unicode` 46; `parse-xml*` 45; `collation-key` 18; `transform` 1), 7 to limity, 85 to zły wynik. Z tych
85: 55 to testy `function-lookup` dla funkcji, których jeszcze nie ma, 24 to kolacja UCA (3 w `fn/compare`, 21
przykładów rekomendacji w `app/fo-spec-examples`, które runner uruchamia od etapu 2), 4 to świadome różnice dat
(ADR 0003), 1 to pełne mapowanie wielkości liter i 1 to przypadek `idiv`, którego asercja wymaga `fn:matches`.

Pominiętych ubyło 585: runner składa teraz środowiska z formatem dziesiętnym i uruchamia przypadki
`format-integer` dla ciągów numeracji, które pakiet obsługuje.

## Stan po etapie 3 (2026-12-14)

To samo polecenie, drzewo robocze po commicie `1c86f63`, wynik na zestaw testów w
`docs/results/qt3-run-2026-12-14-stage3.tsv`:

| Katalog | Przechodzi | Nie przechodzi | Pominięte |
|---|---|---|---|
| `prod` | 6 970 | 22 | 5 215 |
| `fn` | 8 609 | 601 | 1 925 |
| `op` | 3 541 | 4 | 821 |
| `app` | 923 | 35 | 1 199 |
| `map`, `array` | 217, 177 | 0, 2 | 3, 30 |
| `misc`, `math`, `xs` | 171, 149, 137 | 1, 0, 0 | 699, 0, 27 |
| `ser` | 0 | 0 | 343 |
| **razem** | **20 894** | **665** | **10 262** |

Przyczyny 665 niepowodzeń według `known.tsv`: 564 to brak funkcji z etapu 4 (JSON 282, `serialize` 91,
`unparsed-text*` 81, `normalize-unicode` 46, `parse-xml*` 45, `collation-key` 18, `transform` 1), 9 to limity
(w tym 2 bardzo duże liczniki wyrażeń regularnych), 92 to zły wynik: 39 testów `function-lookup` dla funkcji,
których jeszcze nie ma, 24 kolacja UCA, 23 odwołania wsteczne w wyrażeniach regularnych i 1 tryb wielowierszowy
(ADR 0004), 4 różnice dat (ADR 0003), 1 pełne mapowanie wielkości liter.

## Stan po etapie 4 (2026-12-14)

To samo polecenie, drzewo robocze po commicie `c325490`, wynik na zestaw testów w
`docs/results/qt3-run-2026-12-14-stage4.tsv`:

| Katalog | Przechodzi | Nie przechodzi | Pominięte |
|---|---|---|---|
| `prod` | 6 992 | 0 | 5 215 |
| `fn` | 9 304 | 49 | 1 782 |
| `op` | 3 541 | 4 | 821 |
| `app` | 941 | 21 | 1 195 |
| `map`, `array` | 219, 179 | 0, 0 | 1, 30 |
| `misc`, `math`, `xs` | 172, 149, 137 | 0, 0, 0 | 699, 0, 27 |
| `ser` | 0 | 0 | 343 |
| **razem** | **21 634** | **74** | **10 113** |

Przyczyny 74 niepowodzeń według `known.tsv`: 26 to wyrażenia regularne (23 odwołania wsteczne, 2 bardzo duże
liczniki, 1 tryb wielowierszowy; ADR 0004), 25 to kolacja UCA (21 przykładów z rekomendacji w `app`, 3 `compare`,
1 `collation-key`), 8 to funkcje spoza zakresu (`transform`, `load-xquery-module`: 6 w `function-lookup`,
2 w `transform`), 7 to limity sekwencji, 4 to różnice dat (ADR 0003), 2 to metoda serializacji `html`, 1 to encja
zewnętrzna w `parse-xml` (ADR 0005), 1 to pełne mapowanie wielkości liter. Katalog `ser` to testy serializacji
zapisane w XQuery, stąd pominięte.

Po dopisaniu metod `html` i `xhtml` (2026-12-14, drzewo robocze po commicie `e4b82ed`,
`docs/results/qt3-run-2026-12-14-stage4-html.tsv`): 21 636 przechodzi, 72 nie, 10 113 pominiętych; z listy
przyczyn znikają 2 przypadki metody `html`.
