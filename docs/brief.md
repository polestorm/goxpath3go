# goxpath3go — plan startowy

Spisane 2026-12-14 w sesji goxsltgo, żeby osobna sesja mogła zaplanować i zacząć projekt bez powtarzania ustaleń.
Liczby i oceny bez pomiaru są oznaczone jako szacunki; to, czego nie sprawdzono w specyfikacji, jest oznaczone
„do sprawdzenia”.

## Po co

1. **Podstawa goxslt3go** (`../goxslt3go`): XSLT 3.0 stoi na XPath 3.x i XDM. Bez tego modułu nie ma XSLT 2.0/3.0.
2. **Walidacja XSD 1.1** w `goxsdgo`: asercje (`xs:assert`) i alternatywy typów używają XPath 2.0 (w praktyce
   podzbioru). Możliwy pierwszy odbiorca, zanim powstanie goxslt3go.
3. **Schematron**: reguły z wiązaniem zapytań XSLT 2.0/3.0 (do sprawdzenia: artefakty walidacyjne e-faktur
   EN 16931 i Peppol BIS); wymagają goxslt3go, ale wyrażenia to XPath 2.0+.
4. W rodzinie: zapytania do dokumentów z typami (daty, liczby dziesiętne), wyrażenia regularne, JSON.

Konkurencja w Go (do potwierdzenia przy porównaniu): `knroy/go-xml` (XSLT 2.0/3.0, więc i XPath 2/3),
`speedata/goxpath` (XPath 2.0/3.1, według README), w innych językach Saxon (Java/.NET/C/JS), BaseX, eXist-db,
`elementpath` (Python), `fontoxpath` (JavaScript).

## Zakres (propozycja do ADR 0001)

- **XPath 3.1** (rekomendacja W3C z 2017-03-21) z modelem **XDM 3.1** i funkcjami **F&O 3.1**; XPath 2.0 i 3.0
  jako podzbiory (wyrażenia 2.0 działają w 3.1; różnice zgodności wstecznej do przejrzenia w specyfikacji).
- Typy: wbudowane typy XML Schema potrzebne XPath (`xs:string`, `xs:boolean`, `xs:decimal`, `xs:integer`
  i pochodne, `xs:double`, `xs:float`, daty i czasy, czasy trwania, `xs:QName`, `xs:anyURI`, binarne,
  `xs:untypedAtomic`), bez walidacji według schematu (procesor bez obsługi schematów, *non-schema-aware*).
- Mapy, tablice, funkcje wyższego rzędu (do sprawdzenia, które z nich są w XPath 3.1 obowiązkowe, a które
  należą do cech opcjonalnych), `parse-json`, `json-to-xml`, `xml-to-json`.
- Wyrażenia regularne w odmianie XSD z rozszerzeniami F&O (flagi, grupy, odwołania wsteczne w `fn:replace` i we
  wzorcu): **własny silnik**, bo `regexp` z Go (RE2) nie ma odwołań wstecznych i ma inną składnię klas. Musi mieć
  gwarancje czasu (limit kroków albo algorytm bez wykładniczego nawracania) — to sprawa bezpieczeństwa.
- `xs:decimal` o dowolnej precyzji (minimum według specyfikacji do sprawdzenia; goxsltgo ma własną arytmetykę
  dziesiętną do `format-number` w `xslt/decimal.go` — wolno czytać, to nasz kod).
- Kolacje: obowiązkowa kolacja punktów kodowych Unicode; UCA (`http://www.w3.org/2013/collation/UCA`) opcjonalna,
  na później.
- Formatowanie: `format-integer`, `format-number`, `format-date`/`format-dateTime`/`format-time` (obrazki,
  języki: co najmniej `en`, w rodzinie także `pl`).
- Serializacja 3.1 dla `fn:serialize` (metody `xml`, `json`, `adaptive` w zakresie do ustalenia).
- **Poza zakresem na start**: obsługa schematów (typy z XSD), statyczne typowanie (cecha opcjonalna), XQuery,
  `fn:transform` i `fn:load-xquery-module`, dostęp do sieci i plików inaczej niż przez resolver podany przez
  wywołującego.

## Specyfikacje (źródła wolno czytać)

- XML Path Language (XPath) 3.1, W3C Recommendation 2017-03-21
- XQuery and XPath Data Model 3.1
- XPath and XQuery Functions and Operators 3.1 (F&O)
- XSLT and XQuery Serialization 3.1
- XML Schema 1.1 Part 2: Datatypes (typy atomowe, leksyka, odmiana wyrażeń regularnych)
- dla zgodności wstecznej: XPath 2.0 (Second Edition) i 3.0, ich F&O
- errata wszystkich powyższych

## Testy i wyrocznia

- **QT3 test suite** (`w3c/qt3tests` na GitHubie): testy XPath 3.1 i XQuery 3.1 z metadanymi zależności (wersja
  języka, cechy opcjonalne). Bierzemy przypadki, które nie wymagają XQuery ani cech spoza zakresu. Ten sam układ
  co `goxsltgo/tools/w3cfetch` i `w3crun`: manifest z przypiętym commitem i SHA-256, narzędzie pobierające,
  plik znanych różnic z przyczyną każdej, `-check` jako test regresji. **Licencja testów W3C do sprawdzenia
  i zapisania w NOTICE** (w goxsltgo: W3C test suite licenses).
- QT3 ma oczekiwane wyniki (asercje `assert-eq`, `assert-deep-eq`, `error` itd.), więc wyrocznia zewnętrzna jest
  mniej potrzebna niż w goxsltgo; do porównań szybkości i spornych przypadków: **Saxon HE** jako czarna skrzynka
  (Java; instalacja do sprawdzenia, np. Homebrew `saxon`), ewentualnie BaseX.
- Fuzzery od pierwszego wydania (parser, obliczanie, wyrażenia regularne, `parse-json`), kampanie przez
  `fuzzboard submit`.
- Limity jak w goxpathgo (ADR 0004 tam: budżet czasu i pamięci na obliczenie), tu ważniejsze, bo XPath 3.1 ma
  pętle (`for`), rekurencję przez funkcje wyższego rzędu i budowanie dużych sekwencji.

## Implementacje, których nie czytamy

Saxon (wszystkie wydania, także SaxonJS), BaseX, eXist-db, Altova, `elementpath` (Python), `fontoxpath`,
`xpath2.js` (JavaScript), Zorba, MXQuery, Xerces (XPath 2 w asercjach XSD 1.1), libxml2, a w Go: `knroy/go-xml`,
`speedata/goxpath`, `speedata/goxml`, `antchfx/xpath`, `ChrisTrenkamp/goxpath`, `santhosh-tekuri/xpath`,
`lestrrat-go/helium`, `go-nokogiri`, `jbowtie/gokogiri` i podobne. Wolno czytać ich README i dokumentację API
(do porównań), nie kod.

## Co można wziąć z rodziny (własny kod)

- `goxmlgo`: czytnik i drzewo; sprawdzić, czy jego model drzewa wystarczy do XDM (węzły z typem `xs:untyped`,
  `document-uri`, `base-uri`, kolejność dokumentu), czy trzeba własnego drzewa jak `goxpathgo`.
- `goxpathgo`: podejście do leksera, parsera, kompilacji wyrażeń, limitów, kodów błędów i narzędzi
  (`tools/oracle`, `tools/compare`), ale **nie** sam model danych: XPath 1.0 nie ma sekwencji ani typów, więc
  współdzielenie kodu groziłoby zmianą zachowania 1.0 (powód, dla którego XSLT 2/3 nie trafia do goxsltgo).
- `goxsltgo`: arytmetyka dziesiętna (`format-number`), wzór narzędzi zestawu W3C (`tools/w3cfetch`, `tools/w3crun`,
  `testdata/w3c/known.tsv`, `docs/conformance.md`).

## Kody błędów

XPath 3.1 ma własne kody błędów (`err:XPST0003`, `err:XPTY0004`, `err:FOAR0001` itd., w przestrzeni
`http://www.w3.org/2005/xqt-errors`). Propozycja: błąd biblioteki niesie ten kod jako stały kod (`Code`), bo test
QT3 sprawdza właśnie go; własne kody tylko dla limitów i API (do ADR).

## Szacunek wielkości (bez pomiaru)

Kilka razy więcej niż goxpathgo: XDM z typami, około 200 funkcji, własny silnik wyrażeń regularnych, daty i czasy
trwania ze strefami, formatowanie dat i liczb, JSON, mapy i tablice. Propozycja etapów:

1. Model danych i typy atomowe z rzutowaniem, parser całej gramatyki XPath 3.1, obliczanie bez funkcji wyższego
   rzędu; funkcje napisowe, liczbowe, logiczne, sekwencyjne; testy QT3 tych grup.
2. Daty, czasy, czasy trwania, strefy; `format-*`; arytmetyka dziesiętna.
3. Wyrażenia regularne (`matches`, `replace`, `tokenize`, `analyze-string`).
4. Mapy, tablice, funkcje wyższego rzędu, JSON, `serialize`.
5. Porównanie z konkurencją, fuzzing, wydanie v0.1.0.

Kolejność do decyzji: jeśli pierwszym odbiorcą ma być goxsdgo (asercje XSD 1.1), może wystarczyć wcześniejsze
wydanie po etapach 1–3.

## Pierwsze kroki sesji

1. Przeczytać tę notatkę, `.claude/CLAUDE.md` i `docs/adr/open-questions.md`; przedstawić właścicielowi pytania
   z pkt 1–5 tamtego pliku.
2. Po odpowiedziach: ADR 0001 (zakres i kryteria gotowości, z kolumną ROADIE jak w innych repozytoriach),
   `docs/roadmap.md`, `docs/provenance.md` (lista wyżej), `requirements/` z testem pokrycia, `LICENSE` i `NOTICE`.
3. Pobranie QT3 przez własne narzędzie z manifestem i policzenie przypadków XPath 3.1 bez XQuery (liczba do ADR).
4. `git init` i repozytorium na GitHubie dopiero za zgodą właściciela.
