# ADR 0007: tryb XPath 2.0 i węzły z typami dla XSD 1.1

Status: **przyjęta** 2026-12-15 co do kierunku i kolejności (decyzja właściciela: „Zgoda, rób 1, 2, 3. Zrób też
przegląd, konsumentów za bardzo nie ma poza obecnym *xsd lub ew. *xml”). Kształt API z pkt 4–6 to projekt
Claude'a, do uzgodnienia z sesją goxsdgo przy implementacji; zmiany w nim dopisujemy tutaj.

## Kontekst

goxsdgo ma dostać XSD 1.1. Dwie jego konstrukcje używają XPath 2.0: `xs:alternative` (warunkowe przypisanie
typu) i `xs:assert` oraz faseta `assertion`. Sesja goxsdgo zapytała 2026-12-15, czy goxpath3go to obsłuży.
Rozważone drogi: (a) rozwinąć ten pakiet, (b) zrobić z niego osobny pakiet XPath 2.0, (c) osobny pakiet
„XPath 3 rozszerzony”. Właściciel wybrał (a) w postaci opcji, które niczego nie zmieniają, gdy się ich nie użyje.

## Co mówią rekomendacje (lektura własna 2026-12-15)

XSD 1.1 część 1 (REC 2012-04-05):

- **§3.12.4, alternatywy typu.** Drzewo to kopia elementu i jego atrybutów (także odziedziczonych), **bez dzieci
  i bez rodzica**, zbudowana z właściwości bazowych infosetu, więc węzły są **nietypowane**; korzeniem jest
  element, nie węzeł dokumentu. Błąd dynamiczny albo błąd typu daje wynik „fałsz”.
- **§3.12.6, wymagany podzbiór.** Procesor musi przyjąć wyrażenia z gramatyki `Test` (`or`, `and`, nawiasy,
  `fn:not(…)`, porównania ogólne `= != < <= > >=` między atrybutem albo literałem, opcjonalnie z `cast as`
  do typu wbudowanego albo w konstruktorze typu wbudowanego). Wolno obsłużyć więcej („may but are not required”).
  Sygnatury funkcji muszą obejmować `fn:not` i konstruktory typów wbudowanych; reszta zależy od implementacji.
- **§3.13.4.1, asercje.** Element jest walidowany bez asercji, z częściowego PSVI powstaje drzewo XDM: korzeniem
  jest **element**, są w nim atrybuty i potomkowie **z typami z walidacji**; niczego poza elementem nie ma.
  Zmienna `$value`: gdy typ ma zawartość prostą, jest to wartość w reprezentacji XDM o **najbliższych typach
  wbudowanych**; w innych razach pusta sekwencja. Wynik przechodzi przez `fn:boolean`; błąd dynamiczny albo błąd
  typu oznacza niespełnioną asercję.
- **§3.13.4.2, kontekst dynamiczny.** Pozycja i rozmiar 1, brak dostępnych dokumentów i kolekcji, bieżąca data
  i strefa stałe w czasie jednej oceny.
- **§3.13.6.2, kontekst statyczny.** Tryb zgodności z XPath 1.0 wyłączony, statyczne typowanie wyłączone,
  domyślna przestrzeń nazw elementów i typów z `xpathDefaultNamespace`, domyślna przestrzeń funkcji `fn`,
  **typy w zasięgu to wyłącznie typy wbudowane**, kolacja punktów kodowych. Asercje wymagają funkcji z przestrzeni
  `fn` i konstruktorów typów wbudowanych (§3.13.6.1).
- XSD 1.1 część 2 §4.3.13 (faseta `assertion`, odczyt podagenta): bez elementu kontekstu, tylko `$value`.

Różnice XPath 2.0 wobec 3.1 według samych rekomendacji:

- XPath 3.1, dodatek H.2: zastrzeżone nazwy funkcji (`function`, `namespace-node`, `switch`) oraz
  `instance of element(*, U)` dla typu unii U (bez znaczenia tutaj: typy w zasięgu są tylko wbudowane);
- F&O 3.0, dodatek F.2: w wyrażeniach regularnych bez flagi `m` kropka w 3.0 nie dopasowuje `#xD` (w 2.0
  dopasowywała); poza tym doprecyzowania;
- F&O 3.1, dodatek G: ściślejszy typ wyniku `min` i `max`, zachowanie bez bazowego URI.

Reszta różnicy to to, czego w 2.0 **nie ma**: składnia (`||`, `!`, `=>`, `?`, `let`, funkcje inline, `f#1`,
wywołania dynamiczne, mapy, tablice, `Q{…}`, testy `namespace-node()` i typów funkcji) oraz funkcje dodane
w 3.0 i 3.1.

## Decyzja

1. **Jeden pakiet, opcje.** Nie powstaje osobny pakiet XPath 2.0 ani kopia interpretera. Kto nie ustawi nowych
   opcji, dostaje dotychczasowe zachowanie; test na to: zestaw QT3 daje te same liczby.
2. **Kolejność.** (1) etap 5 i v0.1.0 jako XPath 3.1 bez typów ze schematu; (2) etap 6: tryb XPath 2.0, podzbiór
   dla alternatyw typu, element jako korzeń drzewa; (3) etap 7: węzły z typami i `$value` dla asercji; potem
   pomiar kosztu jednej oceny. Etapy 6 i 7 wychodzą jako v0.2.0.
3. **Typów użytkownika nie wprowadzamy.** Wyrażenie w XSD 1.1 nie może nazwać typu ze schematu (typy w zasięgu
   to typy wbudowane), a `$value` ma z definicji najbliższe typy wbudowane. Wartość typowaną węzła wywołujący
   podaje więc jako sekwencję wartości o typach wbudowanych, a adnotację jako typ wbudowany. To interpretacja
   Claude'a: wartość o typie użytkownika i o jego najbliższym typie wbudowanym są w takim wyrażeniu
   nieodróżnialne. Gdyby odbiorcą został procesor XSLT ze schematami (typy użytkownika w zasięgu), będzie
   potrzebny opis typu od wywołującego; `Type` zostaje wtedy typem wbudowanym, a opis dochodzi obok.
4. **Wersja języka** (etap 6): `CompileOptions.Language` z wartościami `XPath31` (zero, domyślna), `XPath20`
   i `XPath20TypeAlternative` (wymagany podzbiór z §3.12.6). W `XPath20` składnia i funkcje spoza 2.0 dają
   błąd statyczny (`XPST0003`, `XPST0017`); typy `xs:dateTimeStamp`, `xs:yearMonthDuration` i pozostałe
   wbudowane XSD 1.1 zostają, bo XSD 1.1 wymaga ich konstruktorów. Kropka w wyrażeniach regularnych: do
   rozstrzygnięcia przy implementacji, czy tryb 2.0 odtwarza dawne zachowanie; jeśli nie, różnica trafia tutaj.
5. **Element jako korzeń** (etap 6): drzewo bez węzła dokumentu, potrzebne obu konstrukcjom (dziś `Builder`
   zawsze tworzy węzeł dokumentu). Kształt do ustalenia: opcja `BuildOptions` albo osobne zakończenie budowy.
6. **Typy węzłów** (etap 7): `Builder` dostaje wywołanie, które bieżącemu elementowi albo ostatniemu atrybutowi
   nadaje adnotację typu i wartość typowaną (albo znacznik „zawartość tylko elementowa”, dla której atomizacja
   jest błędem `FOTY0012`, oraz `nilled`); `Node` dostaje odczyt adnotacji i wartości typowanej. Adnotacje leżą
   poza strukturą węzła (w dokumencie), żeby drzewo bez typów nie rosło. Zmieniają się: atomizacja,
   `fn:data`, `fn:nilled`, testy `element(*, T)` i `attribute(*, T)`.

## Stan po etapie 6 (2026-12-15)

Zrobione: `CompileOptions.Language` (`LanguageXPath31`, `LanguageXPath20`, `LanguageXSDTypeAlternative`), kod
błędu `xpath3-subset`, tablica funkcji F&O 2.0 spisana z sygnatur rekomendacji z 14 grudnia 2010 r. (111 nazw),
`qt3run -xpath20`, element jako korzeń drzewa (`BuildOptions.ElementRoot`, test `TestElementRoot`).

**Etap 7 (2026-12-15):** typy węzłów od wywołującego: `Builder.SetElementType`, `Builder.SetAttributeType`
(atrybut wskazany nazwą, bo `Attribute` potrafi zastąpić wcześniejszy), `NodeType` z rodzajem wartości
(`ValueUntyped`, `ValueTyped`, `ValueAbsent`) i `Nilled`, odczyt `Node.TypeAnnotation`, `TypedValue`, `Nilled`;
wyeksportowane `TypeAnyType`, `TypeAnySimpleType`, `TypeUntyped`. Wpisy leżą w mapie dokumentu, a węzeł ma
tylko bit w `flags`, więc drzewo bez typów nie rośnie. Testy: `TestTypedNodes`, `TestTypedNodeRefusals`,
przykład `ExampleBuilder_SetAttributeType`. `Builder.Copy` typów nie kopiuje. Nie zrobione: pomiar kosztu jednej
oceny asercji po tej zmianie w porównaniu z drzewem bez typów (benchmarki mierzą drzewo bez typów), tani tor
oceny, sprawdzenie na zestawie testów XSD 1.1 (należy do goxsdgo).

Zestaw QT3 w trybie 2.0 (przypadki `XP20` i `XP20+`, `docs/results/qt3-run-2026-12-15-xpath20.tsv`, lista
`testdata/qt3/known-xpath20.tsv`): **15 172 przechodzi, 26 nie, 16 623 pominięte**. Przebieg pokazał różnice
2.0 wobec 3.1, których dodatki rekomendacji nie wymieniają; są wdrożone i mają test `TestXPath20Differences`:

- nazwy `function`, `namespace-node`, `switch`, `map`, `array` nie są w 2.0 zastrzeżone, więc `function()`
  to wywołanie nieistniejącej funkcji (`XPST0017`), a nie błąd składni;
- napis albo `xs:untypedAtomic` rzutuje się na `xs:QName` tylko wtedy, gdy operand jest literałem napisowym
  (`XPTY0004`, a `castable` daje fałsz); dotyczy też konstruktora `xs:QName(…)`;
- `fn:string-join` przyjmuje `xs:string*` (w 3.0 `xs:anyAtomicType*`), `fn:error` z jednym argumentem wymaga
  `xs:QName` (w 3.0 `xs:QName?`); to jedyne zmienione sygnatury wśród funkcji 2.0 (porównanie sygnatur F&O
  z 2010 r. i F&O 3.1 skryptem; `fn:collection` pominięte, bo biblioteka nie daje kolekcji).

Znane różnice trybu 2.0, których nie wdrażamy:

- kropka w wyrażeniu regularnym nie dopasowuje `#xD` (zachowanie 3.0); w 2.0 dopasowywała;
- konwersja `xs:untypedAtomic` na `xs:QName` w argumencie funkcji zgłasza `XPTY0117` (kod z 3.0) zamiast
  `XPTY0004` (2 przypadki QT3); w XSD 1.1 każdy błąd dynamiczny i tak znaczy „fałsz”;
- typ wyniku `min`/`max` i pozostałe doprecyzowania F&O 3.x są jak w 3.1.

Z 26 niepowodzeń: 20 to te same wyrażenia regularne i limity sekwencji co w trybie 3.1, 2 to kod `XPTY0117`,
2 to przypadki oznaczone w zestawie jako `XP20+`, choć używają `generate-id` i `let` (których w 2.0 nie ma),
2 są wspólne z trybem 3.1 (`matches` w trybie wielowierszowym, pełne mapowanie wielkości liter).

## Przegląd publicznego API (2026-12-15, commit `2e9d20c`)

Pytanie: czy pkt 4–6 da się dodać po v0.1.0 bez łamania API.

| Miejsce | Stan | Wniosek |
|---|---|---|
| `CompileOptions`, `EvalOptions`, `BuildOptions` | struktury z wartością zerową jako domyślną | nowe pola są zgodne wstecz |
| `Type` (`uint8`, typy wbudowane; kolejność poza kontraktem) | bez typów użytkownika | wystarcza (pkt 3); typy nieatomowe (`xs:untyped`, `xs:anyType`) są dziś nieeksportowane i trzeba je wyeksportować w etapie 7 |
| `Atomic` (struktura nieprzezroczysta) | typ wbudowany | bez zmian |
| `Node` (typ konkretny, pola nieeksportowane) | brak adnotacji | nowe metody są zgodne wstecz |
| `Builder` | zawsze węzeł dokumentu | nowa opcja albo metoda, zgodna wstecz |
| `Document.Root()` | zwraca węzeł dokumentu | przy elemencie jako korzeniu zwróci element: opis w dokumentacji trzeba poszerzyć przed v0.1.0 albo dodać osobny typ; rozstrzyga etap 6 |
| `Item` (interfejs zamknięty) | pięć rodzajów | bez zmian |
| zmienne (`CompileOptions.Variables`, `EvalOptions.Variables`) | dowolna `Sequence` | `$value` działa już dziś |
| kontekst dynamiczny | `Doc`, `Text` równe `nil` znaczą brak zasobów; `Now` | zgodne z §3.13.4.2 bez zmian |

Wniosek: żadna z planowanych zmian nie wymaga złamania API wydanego jako v0.1.0. Jedyne miejsce, które warto
dopowiedzieć przed wydaniem, to opis `Document.Root()`. Skoro poza goxsdgo i ewentualnie goxmlgo nie ma odbiorców
(właściciel, 2026-12-15), ewentualna niezgodna poprawka w v0.2.0 jest dopuszczalna, ale nie jest planowana.

## Czego nie sprawdzono

- Szybkości: nie ma benchmarków, koszt jednej oceny `@a lt @b` i liczba alokacji są nieznane (etap 5).
- Przypadków QT3 oznaczonych tylko `XP20`: runner je dziś pomija; etap 6 je uruchomi w trybie `XPath20`.
- Listy funkcji F&O 2.0 (rekomendacja z 2010 r.): do spisania z niej w etapie 6.
- Fasety `assertion` w części 2 własną lekturą (znana z odczytu podagenta).

## Próba z walidatorem (2026-12-15, wynik sesji goxsdgo)

Sesja goxsdgo wpięła commit `1defa11` w kopii roboczej poza swoim repozytorium (goxsdgo `bb91169`, zestaw W3C
XSD `7bc3365c`, Apple M4) i przysłała wynik; liczb nie powtarzałem u siebie. Przypadki XSD 1.1 przechodzące przed
próbą i po niej: tylko `xs:assert` 3 → 181 z 184, faseta `assertion` 0 → 80 z 83, tylko `xs:alternative` 13 → 62
z 69, alternatywa z `xs:error` 0 → 9 z 9, połączenia 0 → 16 z 16. Żaden pozostały błąd nie wynika według nich
z XPath. Pomiar na dokumencie syntetycznym (100 000 elementów, 8,3 MB, mediana z 7 przebiegów): walidacja bez
konstrukcji 1.1 256 ms, z `xs:alternative` 335 ms (budowa drzewa 27 ms, ocena 25 ms), z `xs:assert` 585 ms
(budowa 95 ms, ocena 92 ms). Wnioski dla tego pakietu:

- kształt API wystarcza: unie i listy, `EvaluateBool` i `IsLimit` nie wymagały obejść;
- `DefaultElementNamespace` jest sprawdzone słabiej: wyrażenia z `##targetNamespace`, `##local` i jawnym URI
  kompilują się w jednym przypadku (complex002), który pada z innego powodu, więc wyniku oceny nie potwierdza;
- tani tor dla alternatyw nie jest pilny (najwyżej ok. 27 ms na 100 000 elementów) i zostaje odłożony;
- dwie pułapki dopisane do dokumentacji `BuildOptions.ElementRoot`: korzeń musi dostać wszystkie przestrzenie
  nazw w zasięgu, a oceniany element zostaje nietypowany (§3.13.4.1);
- przyszły interfejs węzła musi pozwolić, by ten sam element był raz nietypowanym korzeniem, raz typowanym
  potomkiem;
- moduł podbija u odbiorcy goxmlgo z v0.5.0 do v0.6.0.

