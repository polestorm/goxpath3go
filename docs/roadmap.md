# Plan — goxpath3go

Stan 2026-12-14: etap 1 zrobiony (ADR 0002 przyjęty). QT3: 13 589 przypadków
przechodzi, 7 385 nie (lista z przyczynami: `testdata/qt3/known.tsv`), 10 847 pominiętych jako spoza zakresu
(`docs/results/qt3-run-2026-12-14.tsv`). Zakres i kryteria gotowości v0.1.0: ADR 0001.

| Etap | Zakres | Stan |
|---|---|---|
| 0 | **Szkielet**: ADR 0001, `docs/provenance.md`, `requirements/`, `LICENSE`, `NOTICE`, `go.mod`, CI; `tools/qt3fetch` z manifestem i liczeniem przypadków | zrobione 2026-12-14 (ADR 0001 przyjęty); `git init` 2026-12-14 |
| 1 | **Model, typy, parser, obliczanie**: drzewo XDM (`Parse`, `Builder`, `FromTree`); typy atomowe z rzutowaniem, w tym `xs:decimal` i `xs:integer` dowolnej precyzji; lekser i parser całej gramatyki XPath 3.1 (także funkcje inline, mapy i tablice, które do etapu 4 obliczanie zgłasza jako nieobsługiwane); obliczanie ścieżek, sekwencji, porównań, `for`/`let`/`some`/`every`/`if`, `instance of`/`cast`/`castable`/`treat`; funkcje napisowe, liczbowe, logiczne, sekwencyjne, węzłowe, kontekstu; limity i kody błędów; ADR 0002 (API i limity); `tools/qt3run` z `known.tsv` i `-check`; fuzzery parsera, obliczania i budowy modelu | **zrobione 2026-12-14**, razem z częścią etapu 4, która wyszła przy okazji: obliczanie funkcji inline, częściowego zastosowania, `!`, `=>`, `?`, funkcje `map:*`, `array:*`, wyższego rzędu i `math:*` |
| 2 | **Daty i formatowanie**: daty, czasy, czasy trwania, strefy i ich arytmetyka; `format-integer`, `format-number`, `format-date`/`format-dateTime`/`format-time` (`en`, `pl`) | |
| 3 | **Wyrażenia regularne**: `matches`, `replace`, `tokenize`, `analyze-string` | kierunek ustalony 2026-12-14 (`docs/adr/open-questions.md` pkt 13): najpierw `regexp` z Go za warstwą wewnętrzną, własne `goregexgo` i `gounicodego` rozwijane obok i wybierane przy kompilacji; ADR przy starcie etapu |
| 4 | **JSON, serializacja i reszta funkcji** (mapy, tablice i funkcje wyższego rzędu zrobione w etapie 1): `normalize-unicode`, `collation-key`, `parse-xml`, `parse-xml-fragment`, `unparsed-text*` przez wywołującego; `parse-json`, `json-doc`, `json-to-xml`, `xml-to-json`; `fn:serialize` (`xml`, `json`, `adaptive`); fuzzer `parse-json` | |
| 5 | **Porównanie i wydanie**: `tools/compare` (kandydaci w Go: `speedata/goxpath`, `knroy/go-xml`; Saxon HE za zgodą na Javę), `docs/methodology.md`, surowe wyniki, README z tabelą; pomiar limitów (ADR); kampania fuzzingu wydania przez `fuzzboard submit`, `docs/test-log.md`; v0.1.0 z podpisanym tagiem | |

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
