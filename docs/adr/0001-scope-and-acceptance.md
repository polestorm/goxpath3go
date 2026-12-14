# 0001 Zakres, model danych i kryteria gotowości

Status: **przyjęta** · 2026-12-14 (decyzja właściciela z 2026-12-14: „przyjmuję ADR 0001, możesz zacząć etap 1”;
wcześniej tego dnia pkt 1–5: „Ad.1. Zgoda, Ad.2. Zgoda (xpath3), Ad.3. Zgoda, Ad.4. Zgoda, Ad.5. Zgoda”).

## Kontekst

Decyzja właściciela z 2026-12-14 (sesja goxsltgo): XSLT 2.0/3.0 nie rozbudowuje goxsltgo; kolejność to goxpath3go
(XPath 3.1), potem goxslt3go (XSLT 3.0). Plan startowy: `docs/brief.md`. Priorytety właściciela dla stosu XML:
bezpieczeństwo, szybkość, niezależność (własny kod), walidowalność; rozmiar na końcu.

XPath 3.1 nie jest rozszerzeniem XPath 1.0: wartością jest sekwencja elementów z typami, porównania i konwersje
mają inne reguły. Dlatego goxpath3go nie importuje goxpathgo i nie dzieli z nim modelu danych (goxpathgo zostaje
biblioteką XPath 1.0 dla goxsltgo i goxadesgo).

## Decyzja

1. **Pierwszy odbiorca: goxslt3go.** v0.1.0 to pełne XPath 3.1 w zakresie z pkt 5. Asercje XSD 1.1 w goxsdgo są
   możliwym drugim odbiorcą: wymagają węzłów z typami ze schematu, czego na start nie ma. W modelu węzła zostaje
   miejsce na adnotację typu i wartość typowaną podaną przez wywołującego, żeby goxsdgo mógł je później dostarczyć
   bez zmiany API.
2. **Moduł `github.com/polestorm/goxpath3go`, pakiet `xpath3`** (`github.com/polestorm/goxpath3go/xpath3`), czyste
   Go, bez cgo. Jedyna zależność: `goxmlgo` (czytnik `xmlreader`, drzewo `xmltree` tylko w `FromTree`, tablice
   `xmlchars`).
3. **Własne drzewo XDM, tylko do odczytu.** Drzewo `goxmlgo/xmltree` służy do edycji i zapisu bez utraty (osobne
   kawałki tekstu i CDATA, atrybuty bez węzła i rodzica, brak numeracji porządku dokumentu), więc jest innym
   modelem niż XDM. Trzy drogi budowy, jak w goxpathgo (ADR 0001 i 0002 tamże):
   - `Parse` wprost z tokenów `xmlreader`, bez drzewa pośredniego;
   - `Builder` węzeł po węźle (drzewa tymczasowe i wynikowe goxslt3go);
   - `FromTree(*xmltree.Document)` z odsyłaczem do węzła źródłowego.

   Dokument po zbudowaniu nie zmienia się i można go czytać z wielu wątków. Węzeł ma własności XDM 3.1:
   rodzaj, nazwę, wartość napisową, wartość typowaną (`xs:untypedAtomic` dla węzłów bez typu), adnotację typu
   (`xs:untyped`, `xs:untypedAtomic`), `base-uri`, `document-uri`, przestrzenie nazw w zasięgu, `is-id`,
   `is-idrefs`. Kod z goxpathgo czytamy i przenosimy świadomie (wpis w `docs/provenance.md`), nie importujemy.
4. **Cechy opcjonalne i części zależne od implementacji:**

   | Cecha | Na start | Uwagi |
   |---|---|---|
   | funkcje wyższego rzędu (funkcje inline, częściowe zastosowanie, `fn:for-each`, `fn:filter`, `fn:fold-left`, `fn:sort`…) | **tak** | goxslt3go ich potrzebuje; 1947 przypadków QT3 |
   | mapy i tablice | **tak** | część języka 3.1, nie cecha opcjonalna |
   | statyczne typowanie | nie | jedyna cecha opcjonalna wymieniona w rozdziale o zgodności XPath 3.1 |
   | obsługa schematów (`schemaImport`, `schemaValidation`) | nie | procesor bez schematów; miejsce na typy od wywołującego (pkt 1) |
   | kolacja UCA | nie | URI rodziny `http://www.w3.org/2013/collation/UCA` trzeba rozpoznać (F&O 5.3.3); przy `fallback=yes` wolno użyć innej kolacji, przy `fallback=no` zgłaszamy błąd. Sposób zastąpienia do ustalenia w etapie 1 |
   | kolacja punktów kodowych i `html-ascii-case-insensitive` | **tak** | obie obowiązkowe (F&O 5.3.2 i 5.3.4) |
   | `fn:transform`, `fn:load-xquery-module` | nie | pierwsza może dojść z goxslt3go przez funkcję wywołującego |
   | oś `namespace` | do decyzji w etapie 1 | przestarzała od XPath 2.0, „need not be supported by a host language”; 36 przypadków QT3; XSLT 3.0 jej wymaga (do sprawdzenia) |
   | tryb zgodności z XPath 1.0 | do decyzji razem z goxslt3go | 5 przypadków QT3 |
   | dostęp do sieci i plików | nie | `fn:doc`, `fn:collection`, `fn:unparsed-text`, `fn:json-doc` tylko przez resolver wywołującego |

5. **Zakres**: XPath 3.1 (W3C Recommendation 2017-03-21), XDM 3.1, F&O 3.1, serializacja 3.1 w zakresie
   `fn:serialize`; XPath 2.0 i 3.0 jako podzbiory. Typy atomowe wbudowane (XML Schema 1.1 część 2), `xs:decimal`
   o dowolnej precyzji (specyfikacja wymaga co najmniej 18 cyfr dla `xs:integer` i `xs:decimal`), daty, czasy
   i czasy trwania ze strefami, formatowanie (`format-integer`, `format-number`, `format-date`, `format-dateTime`,
   `format-time`; języki `en` i `pl`), JSON (`parse-json`, `json-to-xml`, `xml-to-json`, `json-doc`), wyrażenia
   regularne (pkt 6). Poza zakresem: XQuery, typy ze schematu, statyczne typowanie.
6. **Wyrażenia regularne: decyzja odłożona** (właściciel, 2026-12-14: „do tego jeszcze wrócimy”): najpierw
   sprawdzić, czy rodzina ma już własny silnik, i rozważyć osobną bibliotekę niezależną od XPath (`goregexgo`).
   Stan rozpoznania i warianty: `open-questions.md`, pkt 8. Niezależnie od wariantu obowiązuje wymaganie
   bezpieczeństwa: czas dopasowania ograniczony (algorytm bez wykładniczego nawracania albo limit kroków).
7. **Wyrocznia: oczekiwane wyniki QT3.** Zestaw W3C `w3c/qt3tests` niesie asercje (`assert-eq`, `assert-deep-eq`,
   `error`…), więc do zgodności nie trzeba cudzej implementacji. Saxon HE jako czarna skrzynka dopiero w etapie 5
   (porównanie szybkości, przypadki sporne); wymaga osobnej zgody na instalację Javy (na Macu właściciela jej nie
   ma, sprawdzone 2026-12-14).
8. **Zestaw QT3 przez manifest.** `tools/qt3fetch` pobiera zestaw z przypiętego commita
   (`201a6e466940cdfc727f4babfedcde5332b9f578`, 2026-05-14) do `testdata/qt3/suite/` (poza gitem); w repozytorium
   jest tylko `testdata/qt3/manifest.tsv` (1412 plików, 34 682 785 bajtów, SHA-256 każdego). Pomijamy `drivers/`
   i `tools/` (kod cudzych implementacji i dla nich, którego nie czytamy), `viewer/`, `releases/`, `xqueryx.zip`.
   Licencja: `guide/running.html` zestawu odsyła do licencji W3C dla zestawów testów
   (http://www.w3.org/Consortium/Legal/2008/04-testsuite-copyright); zapis w `NOTICE`.

   **Miara** (`tools/qt3fetch count`, surowy wynik `docs/results/qt3-count-2026-12-14.tsv`):

   | | Przypadki |
   |---|---|
   | wszystkie w zestawie (428 zbiorów) | 31 821 |
   | dotyczą XPath 3.1 według zależności `spec` | 22 493 |
   | z nich bez cech spoza zakresu (pkt 4) | 22 084 |

   Liczba pochodzi z metadanych zależności, nie z uruchomienia. `tools/qt3run` (etap 1) może ją skorygować: część
   przypadków bez zależności `spec` może być zapisana tylko w XQuery (do sprawdzenia, zwłaszcza 964 w `app/`),
   a zależności `language`, `calendar`, `unicode-version`, `xsd-version` i podobne rozstrzygamy przy danej grupie
   funkcji. Każdy przypadek, którego nie przechodzimy albo nie uruchamiamy, trafia do `testdata/qt3/known.tsv`
   z przyczyną; `qt3run -check` jest testem regresji.
9. **Normy ponad implementacje.** Gdy oczekiwany wynik QT3 albo Saxon odbiega od rekomendacji, idziemy za
   rekomendacją i zapisujemy różnicę w ADR z testem.
10. **Błędy.** Każdy błąd to `*xpath3.Error` z polem `Code`. Dla błędów zdefiniowanych przez W3C kodem jest
    nazwa lokalna z przestrzeni `http://www.w3.org/2005/xqt-errors` (`XPST0003`, `XPTY0004`, `FOAR0001`…), bo
    właśnie ją sprawdzają testy QT3 i będzie jej potrzebować `xsl:try`/`xsl:catch` w goxslt3go. Własne kody
    `xpath3-*` tylko dla limitów, anulowania, API i budowy dokumentu. Komunikaty po angielsku, poza kontraktem.
    Katalog w `docs/errors.md`.
11. **Bezpieczeństwo, limity włączone domyślnie**, każdy z kodem `xpath3-limit-*`: zagnieżdżenie wyrażenia,
    kroki obliczenia, długość sekwencji, długość napisu, rozmiar mapy i tablicy, głębokość wywołań funkcji
    (rekurencja przez funkcje wyższego rzędu), praca wyrażenia regularnego, liczba cyfr `xs:decimal`
    i `xs:integer`, węzły i głębokość dokumentu, limity czytnika goxmlgo. Limit można podnieść, nie można go
    wyłączyć. `context.Context` przerywa obliczenie. Wartości z budżetu zasobów jak w goxpathgo ADR 0004
    (osobny ADR tutaj po pierwszych pomiarach). Moduł nie otwiera plików ani sieci.
12. **Etapy**: `docs/roadmap.md`. Fuzzery powstają razem z kodem, który sprawdzają; kampanie przez
    `fuzzboard submit`.

## Kryteria gotowości v0.1.0

| Kryterium | ROADIE |
|-----------|--------|
| `qt3run -check` przechodzi: każdy przypadek QT3 dla XPath 3.1 w zakresie daje oczekiwany wynik albo ma wpis w `known.tsv` z przyczyną; liczby w `docs/conformance.md` | R, D |
| zestaw pobierany narzędziem z manifestu (przypięty commit, SHA-256), licencja w `NOTICE` | R, O |
| limity z pkt 11 z testami złośliwych wyrażeń, wzorców i dokumentów | E |
| fuzzing parsera, obliczania, wyrażeń regularnych, `parse-json` i budowy modelu poza Makiem właściciela, wpis w `docs/test-log.md` | R |
| zero cgo, zależność tylko od goxmlgo, test importów; brak wejścia i wyjścia poza resolverem | I |
| wynik nie zależy od kolejności map, czasu ani ustawień systemu poza wartościami podanymi w kontekście dynamicznym (bieżąca data, strefa, język) | D |
| README z tabelą porównania z innymi implementacjami XPath 2.0+/3.1, metodologią i surowymi wynikami | O |
| dokumentacja publicznego API po angielsku, przykłady `Example` | O, A |
| benchmarki kompilacji i obliczania z datowanymi wynikami w `docs/testing.md` | E |

## Co sprawdzono, a co nie

- Sprawdzone w tej sesji (2026-12-14): API `goxmlgo/xmltree` (`go doc`), liczby QT3 (narzędzie w repozytorium),
  licencja QT3 (`guide/running.html` w zestawie), brak Javy na Macu.
- Odczytane z rekomendacji przez podagenta (cytaty, bez własnej lektury całości): rozdział o zgodności XPath 3.1
  wymienia jako opcjonalne tylko statyczne typowanie; minimum 18 cyfr (XPath 3.1 §3.1.1); obowiązek rozpoznania
  URI kolacji z F&O 5.3.2–5.3.4. **Do potwierdzenia własną lekturą przy pisaniu wymagań etapu 1.**
- Nie sprawdzono: wymagań XSLT 3.0 wobec osi `namespace`; minimalnych zakresów roku i ułamków sekundy
  (F&O 9.1.1); zakresu serializacji potrzebnego `fn:serialize`.

## Skutki

- goxslt3go czeka na v0.1.0 tego modułu.
- Model danych powstaje czwarty raz w rodzinie (goxmlgo, goxpathgo, widok w goxadesgo, tutaj); to cena rozdzielenia
  XPath 1.0 od 3.1.
- Etap 3 (wyrażenia regularne) nie ruszy przed decyzją z pkt 6; etapy 1, 2 i 4 od niej nie zależą.
