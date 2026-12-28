# Pomiary

Datowane pomiary szybkości i limitów. Każda liczba ma datę, commit i sposób pomiaru.

## Benchmarki biblioteki (2026-12-15)

`go test ./xpath3 -run '^$' -bench . -count 5`, drzewo robocze po commicie `2e9d20c` (z kosztem tekstu z ADR 0008;
`BenchmarkAssertion` dopisany i zmierzony osobno po dodaniu typów węzłów), Apple M4 (MacBook Air) na zasilaczu,
Go 1.26, darwin/arm64. Mediana z 5 przebiegów; surowy wynik: `docs/results/bench-2026-12-15.txt`. W tle działała
inna praca tej sesji, więc różnice poniżej ok. 10% nic nie znaczą.

| Operacja | Czas | Pamięć | Alokacje |
|---|---:|---:|---:|
| kompilacja `@a lt @b` | 0,56 µs | 2,3 kB | 15 |
| kompilacja `count(//item[@n mod 7 = 0])` | 1,37 µs | 4,2 kB | 30 |
| kompilacja `map:size(map:merge(item ! map{string(@n): .}))` | 2,07 µs | 7,2 kB | 32 |
| ocena `@a lt @b` (atrybuty bez typów) | 242 ns | 624 B | 11 |
| ocena `xs:integer(@a) lt xs:integer(@b)` | 444 ns | 864 B | 17 |
| ocena `not(@a = 'x' and @c)` | 286 ns | 728 B | 13 |
| ocena `(1 + 2) * 3 - 4 div 5` | 1,05 µs | 1,7 kB | 59 |
| ocena `count(item)`, 1000 dzieci | 12,5 µs | 35,6 kB | 17 |
| ocena `count(//item[@n mod 7 = 0])`, 1000 pozycji | 371 µs | 643 kB | 10 043 |
| ocena `string-join(item/@n, ',')`, 1000 pozycji | 110 µs | 284 kB | 3 043 |
| ocena `sum(for $i in item return xs:integer($i/@n))`, 1000 pozycji | 237 µs | 367 kB | 7 031 |
| ocena `count(item[matches(@n, '^[0-9]*7$')])`, 1000 pozycji | 357 µs | 492 kB | 10 091 |
| ocena `sort(item/@n ! xs:integer(.))[last()]`, 1000 pozycji | 370 µs | 732 kB | 13 045 |
| czytanie dokumentu 1000 pozycji (ok. 27 kB) | 371 µs | 879 kB | 4 031 |
| asercja XSD 1.1 `@a lt @b`, tryb 2.0, atrybuty bez typów | 253 ns | 656 B | 13 |
| asercja XSD 1.1 `@a lt @b`, tryb 2.0, atrybuty `xs:integer` | 202 ns | 464 B | 9 |
| asercja `not(@a = 3 and @c)`, atrybuty z typami | 264 ns | 648 B | 12 |

Koszt testu `xs:alternative` liczony tak, jak płaci go walidator (`BenchmarkTypeAlternative`, 5 przebiegów,
drzewo robocze po `4640663`, ten sam sprzęt): budowa drzewa z elementu i trzech atrybutów przez `Builder` 260 ns,
1,9 kB, 7 alokacji; budowa i ocena `@kind = 'circle' and not(@side)` razem 594 ns, 2,6 kB, 21 alokacji. Milion
elementów z tabelą typów to więc ok. 0,6 s i 21 mln alokacji; tor bez budowy drzewa nie jest zrobiony.

Wnioski: stały koszt jednej oceny to ok. 200–250 ns i ok. 10 alokacji (kontekst dynamiczny, ramka, wynik);
wyrażenie stałe `(1 + 2) * 3 - 4 div 5` nie jest zwijane przy kompilacji i kosztuje 59 alokacji; na ścieżkach
każdy węzeł wyniku kosztuje ok. 10 alokacji przy predykacie. Tani tor oceny i zwijanie stałych nie są zrobione.

## Porównanie z innymi bibliotekami (2026-12-15)

`tools/compare`, metoda w `docs/methodology.md`, wynik w `docs/results/compare.md` (20 przebiegów, to samo drzewo
robocze sprzed dodania typów węzłów, ten sam sprzęt; w czasie pomiaru sesja uruchomiła krótkie testy, więc
pomiar trzeba powtórzyć na commicie wydania). W skrócie: zgodność na 19 872 wybranych przypadkach QT3: knroy/go-xml
19 843, lestrrat-go/helium 19 835, goxpath3go 19 815, speedata/goxpath 17 167; średnia geometryczna oceny 17
wyrażeń: goxpath3go 848 µs, speedata 961 µs, knroy 1,01 ms, helium 1,72 ms; `//name` i `count(//item)` liczymy
ok. 10 razy wolniej niż knroy/go-xml (1,9 ms wobec 0,18 ms), a dokument czytamy 2 razy wolniej niż helium.

## Benchmarki biblioteki, powtórka na commicie `9533ff7` (2026-12-16)

To samo polecenie, czyste drzewo na `9533ff7`, Apple M4 na zasilaczu, 5 przebiegów, 15:42–15:46, obciążenie
1-minutowe ok. 3,7 (inne sesje otwarte, bez testów); surowy wynik: `docs/results/bench-2026-12-16.txt`. Mediany
różnią się od tabeli z 2026-12-15 o −15% do +14%, w większości o mniej niż 5%; kierunek nie jest stały, więc
to szum, a tabela wyżej zostaje aktualna. Przykłady: ocena `@a lt @b` 254 ns, asercja XSD 1.1 na atrybutach
`xs:integer` 207 ns, budowa i ocena alternatywy typu 597 ns, czytanie dokumentu 1000 pozycji 408 µs. Pierwsza
próba tego dnia (14:49–14:53) trafiła na testy innej sesji (obciążenie do 10) i dała czasy 1,5–3 razy dłuższe;
odrzucona, nie jest zapisana.

## Silniki wyrażeń regularnych: `regexp` i goregexgo (2026-12-16)

`BenchmarkRegex` (7 wyrażeń na dokumencie 1000 pozycji, wzorce bez odwołań wstecznych, więc ten sam wynik w obu
wariantach), drzewo robocze na `255b986` z goregexgo v0.2.0 w `go.mod`, Apple M4 na zasilaczu, 10 przebiegów na
wariant, obciążenie 1-minutowe 2,5–3,4 (inne sesje otwarte); mediany, surowy wynik
`docs/results/regex-engines-2026-12-16.txt`. Wariant goregexgo v0.1.0 przez `-modfile` z `go.mod` commitu `255b986`.

| Wyrażenie | `regexp` | goregexgo v0.2.0 | goregexgo v0.1.0 |
|---|---:|---:|---:|
| `matches(@n, '^[0-9]*7$')` | 357 µs | 335 µs | 309 µs |
| `matches(., 'TEXT', 'i')` | 354 µs | 330 µs | 331 µs |
| `matches(., '^\p{L}+$')` | 504 µs | 329 µs | 333 µs |
| `matches` ze wzorcem budowanym dla każdej pozycji | 720 µs | 748 µs | 760 µs |
| `replace(…, '([0-9])([0-9])', '$2$1')` | 277 µs | 216 µs | 365 µs |
| `tokenize(…, '\s+')` | 252 µs | 194 µs | 229 µs |
| `analyze-string(…, '[0-9]+7')` | 251 µs | 278 µs | 277 µs |

goregexgo v0.2.0 wobec `regexp`: od −35% (klasa Unicode) do +11% (`analyze-string`), w większości szybciej;
wobec v0.1.0 szybciej w `replace` (−41%) i `tokenize` (−15%), reszta w szumie. Czas oceny zdominowany przez
XPath (ok. 11 alokacji na pozycję), nie przez silnik. Rozmiar programu z `tools/compare/size/goxpath3go`
(`-trimpath -ldflags="-s -w"`): `regexp` 3 668 066 B, goregexgo 3 650 930 B (o 17 kB mniej, bo bez pakietu
`regexp`). Wniosek dla ADR 0006: szybkość i rozmiar nie przemawiają przeciw zmianie silnika domyślnego.

## Porównanie z innymi bibliotekami, powtórka na commicie `9533ff7` (2026-12-16)

To samo narzędzie i ta sama metoda, czyste drzewo na `9533ff7` (kod biblioteki taki jak przy wydaniu), Apple M4 na
zasilaczu, 20 przebiegów; przed startem skończyła się kopia zapasowa, w czasie pomiaru biegły inne sesje, ale
nie ich testy (obciążenie ok. 4 przy 10 rdzeniach). Wynik: `docs/results/compare.md`. Zgodność: knroy/go-xml
19 843, lestrrat-go/helium 19 835, goxpath3go 19 815 (jak 2026-12-15), speedata/goxpath 17 168 (o jeden więcej:
kilka jej przypadków z `deep-equal` na mapach daje w różnych przebiegach różny wynik, `docs/methodology.md`).
Średnia geometryczna oceny 17 wyrażeń: goxpath3go 893 µs, speedata 949 µs, knroy 1,03 ms, helium 1,73 ms;
czytanie dokumentu: helium 4,02 ms, knroy 5,66 ms, goxpath3go 7,90 ms, speedata 16,0 ms; rozmiar bez zmian.
Różnice wobec 2026-12-15 mieszczą się w szumie (do ok. 5%), medale w README się nie zmieniły.

## Porównanie z innymi bibliotekami, powtórka na commicie `8c275d5` (2026-12-17)

To samo narzędzie i ta sama metoda, czyste drzewo na `8c275d5` (kod biblioteki v0.2.0: goregexgo v0.3.0 silnikiem
domyślnym), Apple M4 na zasilaczu, 20 przebiegów. Wynik: `docs/results/compare.md`. Zgodność: knroy/go-xml 19 843,
goxpath3go 19 840 (było 19 815; 25 przypadków to wyrażenia regularne, które obsługuje goregexgo: odwołania wstecz,
duże powtórzenia, tryb wielowierszowy), lestrrat-go/helium 19 835, speedata/goxpath 17 168. Średnia geometryczna
oceny 17 wyrażeń: goxpath3go 845 µs, speedata 927 µs, knroy 985 µs, helium 1,69 ms; czytanie dokumentu: helium
3,76 ms, knroy 5,68 ms, goxpath3go 7,81 ms, speedata 15,7 ms; rozmiar programu: goxpath3go 1993 kB (z goregexgo),
speedata 3364 kB, knroy 4475 kB, helium 10 830 kB. Kroki `//name` nadal ok. dziewięć razy wolniej niż w knroy
(1,81 ms wobec 0,20 ms). W README zmienił się medal zgodności goxpath3go (srebro, wcześniej brąz).

## Krok `//` jako oś `descendant` (2026-12-18)

Drzewo robocze na `8845e8b` z przepisaniem `E//T[P]` na `E/descendant::T[P]`, gdy żaden predykat nie może zależeć
od pozycji (XP-014, `xpath3/rewrite.go`). Apple M4 na zasilaczu, obciążenie ok. 3 od innych sesji.
`BenchmarkEvaluate`, 2 × 5 przebiegów na przemian `8845e8b` i drzewo robocze (mediany; surowy wynik
`docs/results/bench-2026-12-18-descendant.txt`): `//item` na 1000 elementach 91,0 µs → 11,3 µs,
`count(//item[@n mod 7 = 0])` 389 µs → 311 µs (resztę zajmuje predykat), `//item[1]` bez zmian (nie jest
przepisywany). Część szybkości narzędzia `tools/compare`, 10 przebiegów (`docs/results/compare-speed-2026-12-18-descendant.tsv`):
`//name` 0,152 ms (knroy/go-xml 0,180 ms; na `8c275d5` było 1,81 ms), `count(//item)` 0,164 ms (knroy 0,168 ms),
średnia geometryczna 17 wyrażeń 567 µs (było 845 µs; policzona z pliku tsv). To nie jest pomiar wydania: tabela
README zostaje przy `docs/results/compare.md` do pełnej powtórki narzędziem.

## Porównanie z innymi bibliotekami, powtórka na commicie `5c99849` (2026-12-20)

To samo narzędzie i ta sama metoda, czyste drzewo na `5c99849` (po v0.2.0: `MaxMemory` i `//` jako oś `descendant`),
Apple M4 na zasilaczu, obciążenie 1-minutowe ok. 1,6 na starcie, 20 przebiegów; w czasie pomiaru sesja nie
uruchamiała niczego innego. Wynik: `docs/results/compare.md`. Zgodność bez zmian: knroy/go-xml 19 843, goxpath3go
19 840, lestrrat-go/helium 19 835, speedata/goxpath 17 168. Średnia geometryczna oceny 17 wyrażeń: goxpath3go
572 µs (było 845 µs), speedata 932 µs, knroy 1,00 ms, helium 1,73 ms; czytanie dokumentu: helium 3,86 ms, knroy
5,80 ms, goxpath3go 7,85 ms, speedata 16,1 ms; rozmiar programu: goxpath3go 2010 kB (było 1993 kB), speedata 3364 kB,
knroy 4475 kB, helium 10 830 kB. `//name` 0,150 ms (knroy 0,180 ms), `count(//item)` 0,163 ms (knroy 0,170 ms).
Najwolniej względem najlepszego: porównania i suma `xs:decimal` (2,37 i 2,52 ms wobec 1,35 i 1,25 ms w speedata)
oraz `last()` (0,336 ms wobec 0,079 ms). Medale w README bez zmian; zmieniły się liczby i przypis o różnicach.

## Skróty `[last()]` i zwijanie stałych (2026-12-20)

Drzewo robocze na `871a9ae` (XP-015, XP-016, ADR 0012), Apple M4 na zasilaczu, obciążenie 2–3,6 od innych sesji;
`BenchmarkCompile` i `BenchmarkEvaluate`, 3 × 3 przebiegi na przemian `871a9ae` i drzewo robocze, mediany (surowy
wynik `docs/results/bench-2026-12-20-shortcuts.txt`). Ocena: `item[last()]` na 1000 elementach 71,2 µs → 8,7 µs,
`sort(…)[last()]` 384 µs → 316 µs, `(1 + 2) * 3 - 4 div 5` 1055 ns → 75 ns, `xs:integer(@a) le 10 * 1000 - 1`
454 ns → 315 ns; pozostałe wyrażenia w granicach ±1%; średnia geometryczna wszystkich median (kompilacja
i ocena) −18%. Kompilacja wyrażenia ze stałymi trwa dłużej: `(1 + 2) * 3 - 4 div 5` 1,26 µs → 2,64 µs,
`xs:integer(@a) le 10 * 1000 - 1` 1,16 µs → 1,54 µs; bez stałych bez zmian. Zwijanie kosztownych stałych
(`round(1.5, 999999999)` i podobne, 13 wyrażeń) trwa przy kompilacji najwyżej 0,45 ms.

## `xs:decimal` na int64 (2026-12-27)

Drzewo robocze na `9773c91`: rzutowanie napisu na `xs:decimal`, porównanie, `+`, `-` i `*` na wartościach,
których współczynnik mieści się w int64, bez `math/big` (`xpath3/decimal_small.go`); `atomize` jednego węzła
bez kopii. Apple M4 na zasilaczu, obciążenie ok. 3,5 od innych sesji. `BenchmarkEvaluate`, 3 × 3 przebiegi na
przemian `9773c91` i drzewo robocze, mediany (surowy wynik `docs/results/bench-2026-12-27-decimal.txt`):
`sum(item/@n/xs:decimal(.)) * 0.5` na 1000 elementach 388 µs → 272 µs, `count(item[xs:decimal(@n) * 0.01 gt
5.5])` 528 µs → 341 µs, `@a lt @b` 285 ns → 257 ns (atomizacja); żadne wyrażenie nie zwolniło o więcej niż 3%;
średnia geometryczna 34 median −6,6%. Część szybkości `tools/compare`, 10 przebiegów
(`docs/results/compare-speed-2026-12-27-decimal.tsv`, liczby policzone z pliku): `xs:decimal(price) gt 90`
1,41 ms (speedata 1,35 ms; na `5c99849` było 2,37 ms), suma 1,45 ms (speedata 1,26 ms; było 2,52 ms),
`[last()]` 0,042 ms (speedata 0,080 ms; było 0,336 ms), średnia geometryczna 17 wyrażeń 464 µs (na `5c99849`
572 µs; zawiera też skrót `[last()]` z `9773c91`). Największa strata względem najlepszego to teraz `|`
(1,72 ms wobec 1,19 ms w speedata) i porównanie atrybutu (0,80 ms wobec 0,46 ms w helium). To nie jest pomiar
wydania: README zostaje przy `docs/results/compare.md`.

## Porównania bez sekwencji wyniku (2026-12-27)

Drzewo robocze na `6dd9ce1`: porównanie ogólne, `and` i `or` w predykacie i w warunku dają wartość logiczną bez
sekwencji, pojedynczy węzeł bez adnotacji typu i `@nazwa` są operandami porównania bez sekwencji (XP-017, ADR 0012
pkt 5). Profil `item[@n = '7']` przed zmianą: 6 przydziałów pamięci na element (wynik porównania, wartość
atrybutu, wynik kroku `@n`, kontekst predykatu), po zmianie żadnego. Apple M4 na zasilaczu, obciążenie ok. 3
od innych sesji. `BenchmarkEvaluate`, 3 × 3 przebiegi na przemian `6dd9ce1` i drzewo robocze, mediany (surowy wynik
`docs/results/bench-2026-12-27-boolpred.txt`): `count(item[@n = '1'] | item[@n = '2'])` na 1000 elementach
324 µs → 122 µs, `count(item[@n = '7'])` 162 µs → 61 µs, `count(//item[@n mod 7 = 0])` 295 µs → 244 µs,
`not(@a = 'x' and @c)` 306 ns → 223 ns; żadne wyrażenie nie zwolniło o więcej niż 3%; średnia geometryczna 38
median −11,4%. Liczenie kroków i pamięci bez zmian: najmniejsze `MaxSteps` i `MaxMemory` 30 wyrażeń są te same na
`6dd9ce1` i w drzewie roboczym (17 z nich w `TestBoolPredicateAccounting`). Część szybkości `tools/compare`,
10 przebiegów (`docs/results/compare-speed-2026-12-27-boolpred.tsv`, liczby policzone z pliku): `|` 0,71 ms
(było 1,72 ms; speedata 1,17 ms), `/catalog/item[@id = '2500']` 0,32 ms (było 0,80 ms; helium 0,44 ms),
`//item[@id = '2500']/name` 0,43 ms (było 0,93 ms), średnia geometryczna 17 wyrażeń 368 µs (było 464 µs; speedata
938 µs). Największe straty względem najlepszego to teraz suma `xs:decimal` (1,43 ms wobec 1,28 ms w speedata),
`distinct-values` (0,68 ms wobec 0,53 ms w knroy/go-xml) i ścieżka `child` (0,33 ms wobec 0,28 ms w knroy/go-xml).
To nie jest pomiar wydania: README zostaje przy `docs/results/compare.md`.

## Limity

ADR 0008 i `docs/results/budget-2026-12-15.txt`. Limit pamięci (`MaxMemory`, 2026-12-18): ADR 0011,
`docs/results/budget-2026-12-18-nomem.txt` (oszacowanie bez limitu) i `docs/results/budget-2026-12-18-mem64.txt`
(limit 64 MiB: największy szczyt sterty 124 MB zamiast 876 MB).

## Stan wcześniejszy

Stan 2026-12-14: **żadnego pomiaru szybkości ani pamięci jeszcze nie ma.** Wartości domyślne limitów (ADR 0002,
pkt 6) są tymczasowe i nie pochodzą z pomiaru; wyznaczy je etap 5 (budżet czasu i pamięci jednego obliczenia,
wzór: goxpathgo ADR 0004). Jedyna liczba, jaką mamy: cały zestaw QT3 (20 974 uruchomione przypadki) przechodzi
przez `tools/qt3run` w ok. 0,6 s na Macu właściciela (Apple M4, Go 1.26.6, jeden przebieg, `time`), co mówi tylko
tyle, że żaden przypadek nie trwa długo.
