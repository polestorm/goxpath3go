# ADR 0010: goregexgo jako domyślny silnik wyrażeń regularnych

Status: **przyjęta** 2026-12-17 (polecenie właściciela „Rób 1..4”, w tym pkt 4: zmiana silnika domyślnego).
Zmienia ADR 0006 pkt 2 (domyślny `regexp`) i pkt 6 (`known.tsv` opisuje teraz wariant goregexgo).

## Kontekst

ADR 0006 zostawił `regexp` z Go jako silnik domyślny, dopóki goregexgo nie ma wydania i kampanii fuzzingu;
zmianę domyślnego (opt-out zamiast opt-in) odłożył do osobnej decyzji. Oba warunki są spełnione: goregexgo
wydało v0.1.0 (2026-12-15) i v0.2.0 (2026-12-16), każde po kampanii fuzzingu w swoim repozytorium.

Przed zmianą sprawdziliśmy wzorzec, który według sesji goregexgo bywa w `FindAll` kwadratowy (`a.*b|a`)
na napisie z samych `a` (`tokenize`, `replace`, `analyze-string`; 2026-12-17, Apple M4, `go test` z próbnym
testem, usuniętym po pomiarze):

| Silnik | 10 000 znaków | 100 000 znaków |
|---|---|---|
| `regexp` z Go (domyślny w v0.1.0) | 0,43–0,45 s, wynik | 78 s, wynik; obliczenia nie przerywa ani `MaxSteps`, ani kontekst |
| goregexgo v0.2.0 | 0,46 s, `xpath3-limit-steps` | 0,46 s, `xpath3-limit-steps` |
| goregexgo `dd5ee30` (kandydat v0.3.0, ADR 0010 i 0011 goregexgo) | 3–5 ms, wynik | 16–27 ms, wynik |

`regexp` znajduje każde dopasowanie w czasie liniowym, ale kolejne dopasowania zaczyna od kolejnych pozycji,
więc całe `FindAll` bywa kwadratowe; wariant na `regexp` nalicza krokami tylko długość napisu, a samego
dopasowania nie umie przerwać. To wyrażenie z niezaufanego źródła może więc zająć procesor na godziny
(1 MiB napisu), co przeczy obietnicy pakietu, że limity ograniczają czas obliczenia.

## Decyzje

1. **Domyślnym silnikiem jest goregexgo.** Pliki `regex_goregexgo.go` i `regex_goregexgo_test.go` mają
   `//go:build !stdregexp`, a `regex_re2.go` i `regex_re2_test.go` `//go:build stdregexp`. Znacznik
   `goregexgo` niczego już nie zmienia.
2. **`regexp` z Go zostaje jako opt-out** pod znacznikiem `stdregexp`: dla tych, którzy chcą biblioteki
   standardowej i ufają wyrażeniom oraz napisom. Dokumentacja mówi wprost, że w tym wariancie praca
   dopasowania nie ma limitu i nie ma odwołań wstecznych.
3. **Wydanie z nowym domyślnym czeka na goregexgo v0.3.0**, które usuwa kwadratowe `FindAll` (goregexgo
   ADR 0011). Na v0.2.0 takie wyrażenie kończy się błędem limitu zamiast wyniku: to bezpieczne, ale gorsze
   niż wynik. Po wydaniu v0.3.0: `go.mod` na v0.3.0, test regresji z wzorcem `a.*b|a` na 100 000 znaków
   (wynik w domyślnym limicie), kampania fuzzingu obu wariantów, potem wydanie.
4. **Testy i CI.** `known.tsv` i `known-xpath20.tsv` opisują wariant domyślny (goregexgo); CI uruchamia
   testy także ze znacznikiem `stdregexp`. Wyniki QT3 wariantu `stdregexp` zapisujemy w `docs/results/`.
5. **Zależność.** goregexgo jest teraz kompilowane w budowie domyślnej. ADR 0001 („jedyna zależność:
   goxmlgo”) dopuszczał już goregexgo w `go.mod` (ADR 0006 pkt 3); teraz jest to zależność także w binarce.
   Obie są z tej samej rodziny i z czystym rodowodem.

## Skutki

- QT3 w wariancie domyślnym (2026-12-17, drzewo robocze na `3114505` z tą zmianą, goregexgo v0.2.0):
  21 662 / 46 / 10 113 (było 21 636 / 72 / 10 113); tryb XPath 2.0: 15 187 / 11 / 16 623 (było
  15 172 / 26 / 16 623). Wariant `stdregexp` bez zmian względem dawnego domyślnego. Surowe wyniki:
  `docs/results/qt3-run-2026-12-17*.tsv`.
- Odwołania wsteczne działają bez znacznika budowania.
- Szybkość na zwykłych wyrażeniach: goregexgo v0.2.0 wobec `regexp` od −35% do +11% (`docs/testing.md`,
  2026-12-16); rozmiar programu o 17 kB mniejszy. Liczby w tabeli porównania README powtarzamy przy wydaniu.
- Wariant `stdregexp` zachowuje lukę opisaną wyżej; nie naprawiamy jej (nie da się przerwać `regexp`), tylko ją
  opisujemy.

## Zmiana 2026-12-17: goregexgo v0.3.0

goregexgo wydało v0.3.0 (podpisany tag na `6979134`, kod biblioteki z `dd5ee30`, 4 × 24 h rdzenia fuzzingu
w jego repozytorium). `go.mod` modułu oraz `tools/qt3run` i `tools/compare` wymagają v0.3.0. Test
`TestRegexFindAllLinear` (wzorzec `a.*b|a` na 100 000 znaków w `tokenize`, `replace` i `analyze-string`)
przechodzi w domyślnym limicie; na v0.2.0 kończył się `xpath3-limit-steps`. Liniowe `FindAll` obejmuje napisy do
1 MiB; dłuższe idą starą drogą i taki wzorzec może na nich skończyć się `xpath3-limit-steps` (bezpiecznie, ale bez
wyniku). QT3 bez zmian: 21 662 / 46 / 10 113, tryb XPath 2.0 15 187 / 11 / 16 623.
