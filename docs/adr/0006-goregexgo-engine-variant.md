# ADR 0006: goregexgo jako wariant silnika wyrażeń regularnych

**Zmieniona przez ADR 0010** (2026-12-17): goregexgo jest silnikiem domyślnym, `regexp` z Go wybiera znacznik
`stdregexp`. Niżej stan z 2026-12-15.

Status: **przyjęta** 2026-12-15 (propozycja z 2026-12-14): właściciel zgodził się, żeby goregexgo zostało
w `go.mod`, choć odbiorcy (goxsdgo) zobaczą je na liście modułów. Kod wariantu jest za znacznikiem budowania
i bez niego nie trafia do binarki (pkt 3). Silnikiem domyślnym zostaje `regexp` co najmniej do v0.1.0;
zmiana domyślnego dopiero po kampanii fuzzingu goregexgo (decyzja właściciela z 2026-12-15 przekazana przez sesję
XSLT, `open-questions.md` pkt 8). Wariant wymaga goregexgo z wywołaniami `*Steps`
(od commitu `b884bdf` z 2026-12-14; ostatnio sprawdzony `a5f6397`). Od `1fd3de3` krok silnika nie mierzy już
czasu (przejścia odczytane z tablicy kosztują tyle co wyliczone), więc limit jest ostrożniejszy, nigdy luźniejszy.

## Kontekst

Decyzja właściciela z 2026-12-14 (`open-questions.md` pkt 13): wyrażenia regularne ruszają na `regexp` z Go,
własny silnik `goregexgo` rozwija się obok, „na razie jako opt-in, później jako opt-out”, a wybór zapada przy
kompilacji. ADR 0004 opisuje wariant na `regexp`. Sesja goregexgo zgłosiła 2026-12-14 gotowość silnika
(commit `c380d13`: odmiana XPath 3.1, odwołania wsteczne, zestaw `fn/matches.re.xml` przechodzi na samym
silniku) i poprosiła o podłączenie.

## Decyzje

1. **Dwa warianty za jedną warstwą.** `xpath3/regex_engine.go` definiuje to, czego funkcje potrzebują od
   silnika (`compiledRegex`: `MatchString`, `FindAll`, `MatchesEmpty`, `Groups`, `Parent`; dopasowanie może
   zwrócić błąd). `regex_re2.go` (bez znacznika) to dotychczasowy `internal/xregex`; `regex_goregexgo.go`
   (znacznik budowania `goregexgo`) to `github.com/polestorm/goregexgo/regex`. Binarka linkuje jeden.
2. **Domyślny zostaje wariant na `regexp`**, dopóki goregexgo nie ma wydania i kampanii fuzzingu; zmiana
   domyślnego (opt-out) to osobna decyzja.
3. **Zależność.** goregexgo jest prywatne i bez tagu, więc `go.mod` go jeszcze nie wymienia: wariant buduje
   się w przestrzeni roboczej Go (`go.work` z `.`, `tools/qt3run` i `../goregexgo`, poza gitem, wskazany przez
   `GOWORK`). Skutek: budowa domyślna i CI nie zmieniają się, ale `go mod tidy` nie przejdzie, dopóki moduł nie
   jest dostępny, a wariantu nie zbuduje nikt bez kopii goregexgo obok. **Do decyzji właściciela:** czy tak
   zostaje do pierwszego tagu goregexgo (propozycja), czy `go.mod` dostaje od razu `require` z pseudowersją
   (wtedy CI potrzebuje dostępu do prywatnego repozytorium). Po tagu: `require` w `go.mod` i `go.sum`
   w katalogu głównym (odstępstwo od „jedyna zależność: goxmlgo”, zapowiedziane w pkt 13).

   **Zmiana 2026-12-15.** goregexgo jest publiczne (jeszcze bez tagu), a zostawienie `go.mod` bez zmian okazało
   się nie do utrzymania: `go mod vendor` (którego używa `fuzzboard submit`) i `go mod tidy` czytają pliki
   wszystkich znaczników budowania i kończą się błędem „no required module provides package”, więc kampanii
   fuzzingu nie dało się zlecić. `go.mod` ma odtąd `require github.com/polestorm/goregexgo` z pseudowersją
   commitu `ea295c7` (kod biblioteki ten sam co w zmierzonym `a5f6397`), jest `go.sum`, test `TestModule`
   i wymaganie API-003 dopuszczają obie zależności. Przestrzeń robocza `out/go.work` nie jest już potrzebna.
   Tego samego dnia goregexgo wydało **v0.1.0** (podpisany tag na `0bf4257`, kod biblioteki z `a5f6397`)
   i `go.mod` wymaga odtąd `v0.1.0`; QT3 w wariancie na tagu: 21 662 / 46 / 10 113, pięć zestawów wyrażeń
   regularnych 1 343 / 0 / 24. Zrobione przez Claude'a bez osobnej decyzji właściciela
   (pkt 16 pytań otwartych pytał o to samo); właściciel potwierdził wpis tego samego dnia.
4. **Błędy wariantu goregexgo:**
   - błąd składni, wyrażenie za duże albo za głęboko zagnieżdżone: `FORX0002`. Dwa ostatnie to limity silnika,
     nie błędy gramatyki, ale QT3 (`cbcl-matches-004`, licznik ponad 2^31) oczekuje `FORX0002` albo wyniku;
     wariant na `regexp` daje dla wyrażeń za dużych `xpath3-limit-regex`;
   - odwołania wsteczne działają, więc `xpath3-regex-back-reference` nie występuje;
   - silnik nie zna odpowiedzi w limicie pracy (`budget`): `xpath3-limit-steps`, gdy skończył się limit
     obliczenia, inaczej `xpath3-limit-regex`; nigdy „nie pasuje”;
   - defekt silnika (`internal`): nowy kod `xpath3-internal`.
5. **Praca dopasowania idzie na konto limitu kroków obliczenia.** Silnik sam ogranicza pracę wyrażenia bez
   odwołań tylko iloczynem długości napisu i 16 384 stanów; zmierzone 2026-12-14 na goregexgo `c380d13`:
   `matches` z `(a?){500}a{500}b` na 100 000 znaków trwało 16,4 s w jednym wywołaniu (wariant na `regexp`:
   0,9 s), a obliczenie nie umiało go przerwać. Po zgłoszeniu goregexgo dostało wywołania z budżetem kroków
   (`MatchStringSteps`, `FindAllSteps`), które zwracają też wykonaną pracę. Wariant daje dopasowaniu to, co
   zostało z `EvalOptions.MaxSteps` (1 krok obliczenia = 4 kroki silnika), i odlicza wykonane kroki: długie
   dopasowanie kończy się `xpath3-limit-steps`, tak samo na każdej maszynie. Przy domyślnych 20 mln kroków
   zmierzone najgorsze przypadki trwają 1,4–2,8 s (goregexgo `a5f6397`, Mac właściciela; na `a4728be` było
   2,4–4,6 s); przelicznik można zmniejszyć, gdy to za dużo. Limit stanów silnika na jednej pozycji zostaje i daje `xpath3-limit-regex`.
6. **Testy.** Wiersze zależne od silnika są w `regex_re2_test.go` i `regex_goregexgo_test.go`; reszta testów
   jest wspólna. `known.tsv` opisuje wariant domyślny; wynik wariantu goregexgo zapisujemy osobno
   w `docs/results/`.

## Różnice między wariantami (QT3 `201a6e4`, 2026-12-14)

| | `regexp` (domyślny) | `goregexgo` |
|---|---|---|
| pięć zestawów z wyrażeniami regularnymi (`matches`, `matches.re`, `replace`, `tokenize`, `analyze-string`) | 1 317 przechodzi, 26 nie | 1 343 przechodzi, 0 nie |
| cały zestaw | 21 636 / 72 / 10 113 | 21 662 / 46 / 10 113 |

Różni się dokładnie 26 przypadków (23 odwołania wsteczne, 2 wielkie liczniki, 1 kotwica w trybie
wielowierszowym), wszystkie na korzyść goregexgo; żaden przypadek nie przechodzi tylko w wariancie domyślnym
i żaden nie trafia w limit pracy.

## Co sprawdzono, a co nie

Testy jednostkowe obu wariantów, wariant goregexgo także z `-race`; QT3 w obu wariantach; 45 s `FuzzEvaluate`
w wariancie goregexgo (1 547 631 wykonań, bez błędu). Nie mierzono szybkości wariantów na zwykłych wyrażeniach
i nie było kampanii fuzzingu wariantu goregexgo.
