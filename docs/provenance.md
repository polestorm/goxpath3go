# Rodowód

Kod goxpath3go piszemy z rekomendacji W3C i innych źródeł publicznych. Cudzych implementacji XPath 2.0/3.x
i XQuery nie czytamy i nie kopiujemy; wolno je uruchamiać jako czarną skrzynkę oraz czytać ich README
i dokumentację API (do porównań).

## Źródła, z których piszemy

- W3C, *XML Path Language (XPath) 3.1*, Recommendation 21 March 2017.
- W3C, *XQuery and XPath Data Model 3.1*, Recommendation 21 March 2017.
- W3C, *XPath and XQuery Functions and Operators 3.1*, Recommendation 21 March 2017.
- W3C, *XSLT and XQuery Serialization 3.1*, Recommendation 21 March 2017.
- W3C, *XML Schema Definition Language (XSD) 1.1 Part 2: Datatypes* (typy atomowe, zapis leksykalny, odmiana
  wyrażeń regularnych).
- Dla zgodności wstecznej: *XPath 2.0 (Second Edition)*, *XPath 3.0* i ich F&O.
- Errata powyższych.
- RFC 7159 i RFC 8259 (JSON), Unicode Standard i jego tablice danych (UCD), Unicode Standard Annex #15
  (*Unicode Normalization Forms*): algorytm normalizacji w `internal/xnorm`.
- W3C, *XML 1.0*, *Namespaces in XML* — przez `goxmlgo` (`xmlreader`, `xmltree`, `xmlchars`).

## Testy cudzego autorstwa

- Zestaw **QT3** (`https://github.com/w3c/qt3tests`): przypadki testowe z oczekiwanymi wynikami. To dane testowe,
  nie implementacja. Pobiera je `tools/qt3fetch` z przypiętego commita; w repozytorium jest tylko manifest
  (`testdata/qt3/manifest.tsv`). **Katalogów `drivers/` i `tools/` zestawu nie pobieramy i nie czytamy**: zawierają
  kod sterowników cudzych implementacji (Saxon, BaseX) i narzędzia dla nich.

## Implementacje, których nie czytamy

Saxon (wszystkie wydania, także SaxonJS i SaxonC), BaseX, eXist-db, Altova, `elementpath` (Python), `fontoxpath`,
`xpath2.js` (JavaScript), Zorba, MXQuery, Xerces (XPath 2 w asercjach XSD 1.1), libxml2, a w Go: `knroy/go-xml`,
`speedata/goxpath`, `speedata/goxml`, `antchfx/xpath`, `ChrisTrenkamp/goxpath`, `santhosh-tekuri/xpath`,
`lestrrat-go/helium`, `go-nokogiri`, `jbowtie/gokogiri` i podobne. Dla wyrażeń regularnych także silniki z odmianą
XSD albo XPath w tych projektach. Biblioteka standardowa Go jest źródłem publicznym, którego używamy jako
zależności; jej kodu nie przepisujemy.

## Kod z rodziny (własny)

Wolno czytać i przenosić świadomie; każde przeniesienie dostaje wiersz w tabeli niżej (plik źródłowy z commitem,
plik tutaj, co się zmieniło).

- `goxpathgo`: podejście do leksera, parsera, limitów, kodów błędów, budowy dokumentu ze strumienia.
- `goxsltgo`: arytmetyka dziesiętna `format-number` (`xslt/decimal.go`), wzór narzędzi zestawu W3C
  (`tools/w3cfetch`, `tools/w3crun`).
- `goxsdgo`: zapis leksykalny typów (`internal/datatypes`), tłumaczenie wyrażeń regularnych XSD
  (`internal/regex`).

| Plik źródłowy | Plik tutaj | Co się zmieniło |
|---|---|---|
| goxsltgo `tools/w3cfetch/main.go` (stan z 2026-12-14) | `tools/qt3fetch/main.go` | wzór manifestu i poleceń `update`/`fetch`/`verify`; pobieranie jednym archiwum commita zamiast plik po pliku; wybór plików przez wyłączenie katalogów; nowe polecenie `count` |
| goxpathgo `xpath/node.go`, `xpath/build.go` (commit `aed83cc`) | `xpath3/node.go`, `xpath3/build.go` | pakiet `xpath3`; `KindRoot` → `KindDocument`; zbiór węzłów to `[]*Node`; bez `BuildOptions.Opaque` (fragment drzewa wyniku XSLT 1.0); nowe własności atrybutu is-id i is-idrefs (`IsID`, `IsIDREFS`), normalizacja wartości `xml:id` |
| goxpathgo `xpath/node_test.go`, `xpath/build_test.go`, `xpath/project_test.go` (commit `aed83cc`) | `xpath3/model_node_test.go`, `xpath3/model_build_test.go`, `xpath3/project_test.go`, pomoce w `xpath3/helpers_test.go` | wyrażenia w testach obliczane silnikiem XPath 3.1; wymagania `MOD-00n` → `XDM-00n`; kody `xpath-*` → `xpath3-*`; bez testu wzorców XSLT |
| goxsltgo `tools/w3crun` (wzór, stan z 2026-12-14) | `tools/qt3run/main.go` | tylko układ: wynik na przypadek, `known.tsv`, `-check`; kod napisany od nowa pod katalog i asercje QT3 |
| goxsdgo `internal/regex/regex.go`, `rangeset.go`, `gentables.go` (commit `a0a1d09`) | `internal/xregex/xregex.go`, `rangeset.go`, `gentables.go` | pakiet `xregex`; wyrażenie nie jest kotwiczone; doszły kotwice `^` i `$`, liczniki leniwe, grupy przechwytujące i `(?:)`, sprawdzanie odwołań wstecznych, flagi `s`, `m`, `i`, `x`, `q` i warianty wielkości liter; `\i` i `\c` tylko według XML 1.0 Fifth Edition; myślnik po przedziale jest znakiem; bloki z bieżącej wersji Unicode zamiast 3.1 (generator napisany od nowa); komunikaty po angielsku |
| goxpathgo `tools/compare` (commit `aed83cc`): `speed.go`, `size.go`, `summary.go`, `main.go`, układ `candidates.go` | `tools/compare` | metoda pomiaru szybkości i rozmiaru oraz układ plików wyników przeniesione; zgodność liczona na zestawie QT3 zamiast korpusu wyroczni; sterowniki kandydatów napisane od nowa z `go doc` i README (kodu kandydatów nie czytano); napisane przez podagenta tej sesji 2026-12-15 |
