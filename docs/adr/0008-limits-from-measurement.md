# ADR 0008: limity po pomiarze, krok obejmuje tekst

Status: **przyjęta w części o czasie** (etap 5 zlecony przez właściciela 2026-12-15, wybór szczegółów zostawiony
wykonawcy, tak jak w goxpathgo ADR 0004); **część o pamięci (pkt 4) przyjęta** 2026-12-15 (wariant (a)
z `open-questions.md` pkt 17, odpowiedź właściciela przekazana przez sesję XSLT). Uzupełnia ADR 0002 pkt 6, którego wartości były tymczasowe. Limit sumy pamięci (`MaxMemory`) dodała ADR 0011
(2026-12-18).

## Decyzja

1. **Krok obejmuje tekst.** Każde 8 bajtów napisu, który obliczenie czyta albo buduje, liczy się jako jeden krok:
   argumenty i wynik funkcji biblioteki i elementu będącego funkcją, operandy porównania wartości i porównania
   ogólnego (krótszy z dwóch napisów), wynik `||`, napisy powstałe z atomizacji węzłów. W sekwencji dłuższej niż
   64 elementy dodatkowo każde 64 elementy to krok (opłaca przejrzenie sekwencji). Powód: przed zmianą funkcja
   napisowa kosztowała jeden krok niezależnie od długości napisu, więc przy napisie 1 MiB krok `upper-case`
   trwał 0,77 ms, a `encode-for-uri` 0,96 ms; przy napisie długości limitu (16 MiB) i 20 mln kroków obliczenie
   mogło trwać dowolnie długo.
2. **Dopasowanie wyrażenia regularnego** kosztuje krok na 4 bajty napisu (było 16); zmierzone 310 ns na krok
   dla `(a|b|c)*d$` na 1 MiB spadło do 50 ns.
3. **Wywołanie elementu będącego funkcją** kosztuje 4 kroki (było 1): rekurencja kosztowała 123 ns na krok.
4. **Wartości domyślne zostają** (`MaxSteps` 20 000 000, `MaxSequence` 1 000 000, `MaxStringLength` 16 MiB,
   `MaxCallDepth` 512, `MaxDepth` 256, węzły 2 000 000, głębokość drzewa 512). Dają one **czas do ok. 1,5 s**
   na sprzęcie odniesienia, ale **pamięć do ok. 0,9 GB**, bo element sekwencji to wartość atomowa w interfejsie
   (ok. 100 bajtów), a limit dotyczy jednej sekwencji, nie sumy. To więcej niż budżet 64 MB z goxpathgo, gdzie
   elementem zbioru jest wskaźnik. Wywołujący, który ocenia niezaufane wyrażenia (walidator XSD 1.1), powinien
   ustawić limity niżej; zalecenie dla asercji: `MaxSteps` 1 000 000, `MaxSequence` 10 000, `MaxStringLength`
   1 MiB. Limit sumy pamięci (`MaxMemory`) jest do rozważenia po v0.1.0.

## Pomiar

`TestLimitBudget` (`xpath3/budget_test.go`, ręcznie: `GOXPATH3GO_BUDGET=1 go test -count=1 -run TestLimitBudget
-v ./xpath3`), 2026-12-15, drzewo robocze po commicie `2e9d20c`, Apple M4 (MacBook Air), Go 1.26, wartości
domyślne limitów. 61 wyrażeń dobranych tak, żeby krok był jak najdroższy albo pamięć jak największa (pętle,
sekwencje po milionie elementów, liczby dowolnej precyzji, funkcje napisowe na napisie 1 MiB, wyrażenia
regularne, mapy, tablice, JSON, osie na dokumencie 5000 pozycji, formatowanie, rekurencja). Surowy wynik:
`docs/results/budget-2026-12-15.txt`.

| Co | Przed zmianą | Po zmianie |
|---|---|---|
| najdłuższe obliczenie | 2,46 s (rekurencja podwójna, limit kroków) | 1,39 s (`some` po dwóch zakresach, limit kroków) |
| najdroższy krok przy ponad milionie kroków | 310 ns (`matches` na 1 MiB), 176 ns (`map:merge`) | 169 ns (`map:merge` miliona map), 145 ns (`1 div 3` jako `xs:decimal`) |
| krok funkcji napisowej na 1 MiB | do 0,96 ms | 0,2–9 ns (limit kroków po ok. 150 wywołaniach) |
| typowy krok | 10–70 ns | 10–70 ns |
| największa sterta | 923 MB (`map:merge` miliona map) | 874 MB (to samo) |
| sterta przy sekwencji miliona liczb | 150–330 MB | 150–330 MB |

Zestaw QT3 po zmianie: 21 636 / 72 / 10 113, bez różnicy (żaden przypadek nie trafia przez nią w limit kroków).
Test: `TestTextCountsAsSteps` (SAFE-011).

## Czego limity nie obejmują

- **Pamięci w sumie.** Limit sekwencji i napisu dotyczy jednej wartości; obliczenie może trzymać kilka naraz
  (pkt 4). Limit kroków kończy je po ok. 1,5 s, ale szczyt pamięci do tego czasu sięga setek megabajtów.
- **Kosztu dokumentu.** Dokument daje wywołujący; `parse-xml` podlega limitom węzłów i czytnika.
- **Sprzętu wolniejszego niż odniesienie**: czas rośnie proporcjonalnie; wywołujący ma `context.Context`.
- **Wariantu goregexgo**: jego kroki silnika schodzą z `MaxSteps` osobnym przelicznikiem (ADR 0006); najgorsze
  zmierzone przypadki 1,4–2,8 s. Pomiar z tego ADR dotyczy wariantu domyślnego.

## Czego nie sprawdzono

Pomiar to jeden przebieg na laptopie; stan zasilania nie był zapisany, a w tle działała inna praca tej
sesji, więc liczby są rzędami wielkości, nie medianami. Nie mierzono
Linuksa ani amd64. Lista wyrażeń jest moim wyborem, nie wynikiem fuzzingu: droższy krok może istnieć.
