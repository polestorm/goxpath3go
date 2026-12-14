# ADR 0004: wyrażenia regularne

Status: **propozycja** z 2026-12-14 (etap 3), do przyjęcia przez właściciela. Realizuje kierunek z
`open-questions.md` pkt 13 (decyzja właściciela z 2026-12-14): najpierw silnik z Go za warstwą wewnętrzną, własny
`goregexgo` rozwijany obok i wybierany przy kompilacji.

## Kontekst

F&O 3.1, 5.6 definiuje `matches`, `replace`, `tokenize` i `analyze-string` na składni wyrażeń XML Schema
z rozszerzeniami: kotwice `^` i `$`, liczniki leniwe, grupy przechwytujące i `(?:)`, odwołania wsteczne, flagi
`s`, `m`, `i`, `x`, `q`. Pakiet `regexp` z Go ma inną składnię (RE2), inne klasy znaków i nie ma odwołań
wstecznych, ale dopasowuje w czasie liniowym, co jest pierwszym priorytetem tego stosu (bezpieczeństwo).

## Decyzja

1. **Warstwa wewnętrzna `internal/xregex`.** Pakiet `xpath3` nie importuje `regexp`; zna tylko
   `xregex.Compile(pattern, flags)` i wynik z metodami `MatchString`, `FindAll`, `Groups`, `Parent`,
   `MatchesEmpty`. Własny silnik (`goregexgo`) wejdzie jako druga implementacja tego samego interfejsu, wybierana
   znacznikiem kompilacji; do tego czasu znacznika nie ma, bo nie ma między czym wybierać.
2. **Tłumaczenie na RE2 z jawnymi zbiorami znaków.** Własny parser sprawdza składnię XPath (`FORX0002`) i liczy
   każdą klasę jako zbiór przedziałów: odejmowanie klas, dopełnienia względem znaków XML, `\d`, `\w`, `\s`, `\i`,
   `\c`, kategorie i bloki Unicode, a przy fladze `i` warianty wielkości liter. Do RE2 trafiają tylko klasy z
   przedziałami, grupy, liczniki i kotwice, więc znaczenie klas nie zależy od RE2. Parser i zbiory przedziałów
   przeniesione z goxsdgo (`internal/regex`), rozszerzone o to, czego XSD nie ma (`docs/provenance.md`).
3. **Odwołań wstecznych nie ma.** Wyrażenie z `\1` jest sprawdzane (odwołanie do grupy nieistniejącej albo
   jeszcze otwartej to `FORX0002`), a poprawne daje błąd własny `xpath3-regex-back-reference`. To różnica wobec
   rekomendacji i 23 przypadki QT3; usunie ją własny silnik.
4. **Limity.** Licznik powyżej 1000 jest rozwijany na odcinki, o ile wyrażenie po rozwinięciu mieści się
   w 1 MiB tekstu i ok. miliona instrukcji programu RE2, a powtarzany fragment nie zawiera grupy przechwytującej
   (kopie zmieniłyby numerację grup). W przeciwnym razie błąd `xpath3-limit-regex`. Zagnieżdżenie grup: 1000.
   Kompilacja i dopasowanie doliczają kroki do `MaxSteps`; jedno obliczenie pamięta do 256 skompilowanych wyrażeń.
5. **Unicode.** Kategorie z pakietu `unicode` z Go (wersja Unicode zależy od wersji Go; dziś 15.0.0), `Cn` i `C`
   liczone samodzielnie. Bloki z `Blocks.txt` tej samej wersji Unicode (`internal/xregex/tables.go`, generator
   `gentables.go`, sumy kontrolne w nagłówku; test pilnuje zgodności wersji z Go) oraz trzy nazwy z tablicy XML
   Schema, których nowe Unicode nie ma (`Greek`, `CombiningMarksforSymbols`, `PrivateUse`). Nieznany blok to
   `FORX0002` (F&O 5.6.1.5). `\i` i `\c` według XML 1.0 Fifth Edition (tablice `goxmlgo/xmlchars`).
6. **Flaga `i`.** Wariantami znaku są znaki z jego orbity prostego zwijania (`unicode.SimpleFold`). Rekomendacja
   definiuje warianty przez `fn:lower-case` i `fn:upper-case`; różnica może dotyczyć znaków, których zmiana
   wielkości daje więcej niż jeden znak. Niesprawdzone poza testami QT3.
7. **Myślnik w klasie znaków** jest znakiem na początku i na końcu klasy oraz po przedziale albo po klasie z
   ucieczki (`[0-9-.]`), jak w XSD 1.1 i w QT3. goxsdgo (XSD 1.0) odrzuca ten ostatni przypadek.
8. **`analyze-string`** zwraca element `fn:analyze-string-result`, którego rodzicem jest węzeł dokumentu (Builder
   tworzy dokumenty); rekomendacja mówi o elemencie i nie określa rodzica. Grupy są zagnieżdżone według nawiasów
   wyrażenia; grupa, której zapamiętany fragment leży poza grupą nadrzędną, nie dostaje elementu.

## Znane różnice wobec rekomendacji

- odwołania wsteczne (pkt 3);
- tryb wielowierszowy: rekomendacja nie pozwala `^` ani `$` pasować po znaku nowego wiersza, który kończy napis;
  RE2 pasuje tam jak w każdym innym wierszu (QT3 `fn-matches-26`). Bez spojrzenia w przód nie da się tego zapisać
  w RE2;
- bardzo duże liczniki (`a{2147483647}`) dają `xpath3-limit-regex` zamiast wyniku (2 przypadki QT3).

## Co sprawdzono, a co nie

2026-12-14, drzewo robocze po commicie `1c86f63`: testy jednostkowe `internal/xregex` i `xpath3/regex_test.go`;
QT3 (`docs/test-log.md`): w zestawach `fn/matches`, `fn/matches.re`, `fn/replace`, `fn/tokenize`,
`fn/analyze-string` przechodzi 1 317 z 1 343 uruchamianych przypadków, pozostałe 26 to różnice wymienione wyżej.
Nie mierzono czasu ani pamięci kompilacji dużych wyrażeń; limity z pkt 4 są przeniesione z goxsdgo, gdzie
powstały po znalezisku fuzzera (KI-15).
