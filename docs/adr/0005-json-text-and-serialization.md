# ADR 0005: JSON, zasoby tekstowe, `parse-xml`, normalizacja Unicode i serializacja

Status: **przyjęta** przez właściciela 2026-12-14 (etap 4), z uwagą do pkt 11: czytanie encji zewnętrznych
w `parse-xml` można wprowadzić jako opcję włączaną przez wywołującego (jeszcze niezrobione, `docs/roadmap.md`).
Metody `html` i `xhtml` (pkt 17) właściciel kazał dopisać tutaj, przed etapem 5.

## Kontekst

Etap 4 dodaje funkcje, które czytają albo piszą tekst w obcym formacie: JSON (F&O 3.1, 17.4–17.5), zasoby
tekstowe (14.6.5–14.6.7), `parse-xml` i `parse-xml-fragment` (14.7.1–14.7.2), `normalize-unicode` (5.4.6),
`collation-key` (5.3.8) i `serialize` (14.7.3 z rekomendacją Serialization 3.1). W kilku miejscach rekomendacje
zostawiają wybór implementacji, w kilku tekst normatywny i zestaw QT3 się rozchodzą.

## Decyzje

### JSON

1. **Własny czytnik JSON** (RFC 7159) w `xpath3/json.go`, jeden dla `parse-json`, `json-doc` i `json-to-xml`:
   czyta raz i przekazuje zdarzenia budowniczemu map i tablic albo budowniczemu drzewa. Pakietu `encoding/json`
   nie używamy: nie zachowuje zapisu liczb ani kolejności kluczy i nie ma opcji `escape` i `fallback`.
2. **Opcja `liberal`** nie dopuszcza niczego ponad RFC 7159 (zakres odstępstw jest zdefiniowany przez
   implementację): wejście niezgodne z gramatyką to zawsze `FOJS0001`.
3. **Wartości opcji** przechodzą reguły konwersji argumentów funkcji: zły typ (`map{"liberal":"yes"}`) to
   `XPTY0004`, a wartość spoza dozwolonych (`duplicates`) to `FOJS0005`. Tak oczekuje QT3; F&O 1.5 nie mówi tego
   wprost.
4. **`escape` w `parse-json` ma domyślnie `false`.** Tabela opcji w rekomendacji podaje `true`, ale przykłady
   w tym samym rozdziale i QT3 wymagają `false`.
5. **Funkcja `fallback`** dostaje ucieczkę w tym zapisie, w jakim stała na wejściu (`\uDEAD` albo `\udead`),
   a dla znaku zapisanego wprost ucieczkę z wielkimi literami.
6. **Zagnieżdżenie** tablic i obiektów jest ograniczone do 512 poziomów (`xpath3-limit-tree-depth`), tak jak
   głębokość drzewa XML.
7. **`xml-to-json` poprzedza ukośnik `/` ukośnikiem wstecznym w obu postaciach napisu.** Reguła dla napisu bez
   ucieczek go nie wymienia, ale lista zmian rekomendacji (błąd 29665) i QT3 tak. Opcja `indent` nie zmienia
   wyniku (rekomendacja pozwala dodać białe znaki, nie każe).

### Zasoby tekstowe

8. **`EvalOptions.Text`** zwraca oktety zasobu o bezwzględnym URI razem z tym, co o nich wiadomo z zewnątrz
   (`TextResource`: `Data`, `Encoding`, `MediaType`). Pakiet sam nie otwiera plików ani połączeń: bez tej funkcji
   każdy zasób jest niedostępny (`FOUT1170`).
9. **Kodowania**: UTF-8, UTF-16 (ze znacznikiem kolejności bajtów, bez niego big-endian, oraz UTF-16LE
   i UTF-16BE), ISO-8859-1 i US-ASCII. Kolejność ustalania jak w F&O 14.6.5: informacja zewnętrzna, dla typów
   XML deklaracja XML, argument funkcji, znacznik kolejności bajtów, UTF-8. Inne kodowanie to `FOUT1190`.
10. **Jeden odczyt na obliczenie**: wynik (tekst albo błąd) dla danego URI i kodowania jest pamiętany, więc
    `unparsed-text-available` i późniejsze `unparsed-text` zgadzają się ze sobą. Limit albo anulowanie nie są
    odpowiedzią „niedostępny”: `unparsed-text-available` je przepuszcza.

### `parse-xml` i `parse-xml-fragment`

11. **Czytnik goxmlgo z jego limitami domyślnymi**: XML 1.0, bez walidacji, **bez encji zewnętrznych**.
    Dokument, który odwołuje się do encji zewnętrznej, daje `FODC0006`. To różnica wobec jednego przypadku QT3
    (`parse-xml-010`), świadoma: bezpieczeństwo jest pierwszym priorytetem.
12. Kodowanie z deklaracji XML nie ma znaczenia (wejście jest napisem); przed czytaniem zastępujemy je `utf-8`.
13. `parse-xml-fragment` zdejmuje deklarację tekstu (sprawdzoną według produkcji `TextDecl`) i czyta resztę jako
    zawartość jednego elementu, którego w drzewie nie ma. Tekst bezpośrednio pod korzeniem zostaje.
14. Dokument zbudowany w czasie obliczenia (`parse-xml`, `parse-xml-fragment`, `json-to-xml`) ma bazowy URI
    z kontekstu statycznego i nie ma `document-uri`.

### Normalizacja Unicode i klucz kolacji

15. **Własna normalizacja** w `internal/xnorm` (biblioteka standardowa Go jej nie ma, a zależności nie
    dodajemy): algorytm z UAX #15, tablice generowane z `UnicodeData.txt` i `DerivedNormalizationProps.txt`
    wersji Unicode, którą ma pakiet `unicode` z Go (dziś 15.0.0; test pilnuje zgodności wersji). Sprawdzana
    plikiem testów zgodności `NormalizationTest.txt` z tej samej wersji (w `testdata`, spakowany). Postaci NFC,
    NFD, NFKC, NFKD; `FULLY-NORMALIZED` nie ma (`FOCH0003`). To pierwszy własny fragment Unicode; przejdzie do
    `gounicodego`, gdy to repozytorium powstanie (`open-questions.md` pkt 13).
16. **`collation-key`** zwraca klucz kolacji jako `xs:base64Binary` z bajtów UTF-8 (ich porządek to porządek
    punktów kodowych). Kolacji UCA nadal nie ma (ADR 0001, pkt 4).

### Serializacja

17. **Metody `xml`, `text`, `json` i `adaptive`**, a od 2026-12-14 (po decyzji właściciela,
    `open-questions.md` pkt 14) także **`html` i `xhtml`**. Wybory w miejscach zostawionych implementacji:
    - `html-version` ma domyślnie 5.0 w obu metodach; obsługiwane wersje to 1.0–5.0 (inne: `SESU0013`);
      w metodzie `html` bez `html-version` wersję HTML podaje `version`;
    - `basefont`, `frame` i `isindex` są puste także w HTML5;
    - z encji znakowych używamy tylko `&nbsp;`; pozostałe znaki spoza kodowania idą odwołaniem liczbowym;
    - `include-content-type` i `escape-uri-attributes` mają domyślnie `yes`, typ treści w elemencie `meta`
      to `media-type` (domyślnie `text/html`), a kodowanie to wartość `encoding`;
    - wcięcia: jak w metodzie `xml`, ale nie w elemencie, który ma wśród dzieci element występujący
      w tekście (`a`, `b`, `span`…), i nie w `pre`, `script`, `style`, `textarea`, `title`.
18. **Bez fazy kodowania**: wynikiem jest napis. Parametr `encoding` trafia do deklaracji XML i decyduje, które
    znaki są zapisywane odwołaniem znakowym (XML) albo ucieczką (JSON): UTF-8 i UTF-16 mieszczą wszystko,
    US-ASCII i ISO-8859-1 swoje zakresy; inne kodowanie to `SESU0007`. `byte-order-mark`, `media-type`,
    `escape-uri-attributes`, `include-content-type` i `html-version` są sprawdzane i poza tym bez skutku.
19. **Parametry z elementu** `output:serialization-parameters` mają te same wartości domyślne co parametry
    z mapy (rekomendacja zostawia je implementacji), w tym `omit-xml-declaration=yes`.
20. **Wcięcia** (`indent`): po dwie spacje na poziom, tylko w elementach, które mają dzieci-elementy i żadnego
    tekstu poza białymi znakami; nie w zasięgu `xml:space="preserve"` ani w elementach z `suppress-indentation`.
21. `SEPM0004` (doctype albo `standalone` dla wyniku, który nie jest dokumentem) zgłaszamy, nie naprawiamy.
22. Liczby w JSON-ie mają zapis `xs:string` swojej wartości (`1000`, `2.5`, `1.0E21`); klucze mapy idą
    w kolejności wpisów mapy, czyli powtarzalnie.

## Znane różnice wobec QT3

- `parse-xml-010`: encja zewnętrzna (pkt 11);
- `collation-key-009l`: wymaga prawdziwego UCA (pkt 16).

## Co sprawdzono, a co nie

2026-12-14, drzewo robocze po commicie `c325490`: testy jednostkowe (`xpath3/stage4_test.go`,
`internal/xnorm`), plik zgodności normalizacji Unicode 15.0.0 w całości, QT3 (`docs/test-log.md`). Nie mierzono
czasu ani pamięci czytnika JSON i serializatora; nie sprawdzano metody `xml` z wersją 1.1 poza odwołaniami
znakowymi i odwiązywaniem prefiksów.

## Dopisek 2026-12-15: encje zewnętrzne w `parse-xml`

Decyzja właściciela (`open-questions.md` pkt 15, przekazana przez sesję XSLT): opcja powstaje po v0.1.0. Domyślnie
zostaje `FODC0006`. Kształt: funkcja wywołującego dająca oktety encji o danym URI, jak `EvalOptions.Text`; wymaga
to takiej możliwości w czytniku goxmlgo (prośba do jego sesji, gdy przyjdzie czas).
