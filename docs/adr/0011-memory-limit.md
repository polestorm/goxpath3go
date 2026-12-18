# ADR 0011: limit pamięci obliczenia (`EvalOptions.MaxMemory`)

Status: **przyjęta** 2026-12-18 (etap 9 roadmapy, polecenie właściciela „zgoda na te kroki” z 2026-12-18; wybór
szczegółów zostawiony wykonawcy, tak jak w ADR 0008). Realizuje wariant (c) z `open-questions.md` pkt 17, który
ADR 0008 pkt 4 odłożył na po v0.1.0.

## Kontekst

Limity z ADR 0008 ograniczają czas obliczenia (ok. 1,5 s), ale nie pamięć: limit sekwencji i napisu dotyczy jednej
wartości, a obliczenie może ich trzymać wiele. Zmierzony szczyt sterty sięgał 875 MB (`map:merge` miliona map).
Wywołujący, który ocenia niezaufane wyrażenia (asercje XSD 1.1), nie miał jak ograniczyć pamięci wprost.

Pomiaru sterty (`runtime.ReadMemStats`) nie da się użyć: jest wspólny dla całego procesu, zależy od odśmiecania
i zatrzymuje świat. Wynik limitu zależałby od przebiegu, a rodzina wymaga determinizmu (ROADIE, litera D).

## Decyzja

1. **`EvalOptions.MaxMemory int64`**: limit oszacowania pamięci wartości, które tworzy obliczenie; przekroczenie
   to kod `xpath3-limit-memory` (`CodeLimitMemory`, `IsLimit` go rozpoznaje).
2. **Oszacowanie z rozmiarów wartości, nie ze sterty.** Licznik jest sumą stałych kosztów (64-bitowa architektura,
   zaokrąglone w górę), więc ten sam próg daje ten sam wynik przy każdym przebiegu i na każdej maszynie:
   - element dopisany do budowanej sekwencji (konstruktor `,`, `for`, `/`, `!`, `?`, funkcje wyższego rzędu) albo
     element wyniku funkcji biblioteki: 96 B dla wartości atomowej (miejsce 16 B i wartość w interfejsie 80 B),
     16 B dla węzła, funkcji, mapy i tablicy;
   - napis z wyniku funkcji biblioteki, z `||` i z atomizacji węzłów: jego długość w bajtach;
   - zakres `a to b`: 96 B na element, przed budową;
   - mapa: 64 B i 160 B na wpis (konstruktor, `map:entry`, `map:put`, `map:remove`, `map:merge`, `parse-json`);
     tablica: 64 B i 24 B na element (konstruktory, funkcje `array:`, `parse-json`);
   - dokument zbudowany przez `parse-xml`, `parse-xml-fragment`, `json-to-xml` i `analyze-string`: 256 B na
     węzeł. Limit węzłów takiego dokumentu jest obniżany do liczby węzłów, które mieszczą się w reszcie limitu
     pamięci, więc dokument nie rośnie ponad limit w trakcie budowy;
   - sekwencja w budowie wewnątrz funkcji biblioteki sprawdza przy limicie sekwencji, czy jej miejsca (16 B)
     mieszczą się w reszcie limitu; `string-to-codepoints` sprawdza wynik (96 B na znak) przed budową.
3. **Suma, nie stan bieżący.** Licznik dolicza każdą utworzoną wartość, także tę, której obliczenie już nie
   używa; nie da się go zmniejszyć bez liczenia odwołań. Dzięki temu nie jest niższy niż pamięć wartości
   trzymanych naraz. Ceną jest to, że wyrażenie, które wiele razy kopiuje dużą mapę albo tablicę
   (`fold-left` z `map:put`), dochodzi do limitu szybciej, niż wskazywałaby jego pamięć.
4. **Domyślnie bez limitu** (zero albo wartość ujemna), tak jak `BuildOptions.MaxText` (SAFE-012). Powód: przy
   domyślnych limitach kroków poprawne wyrażenia mają oszacowanie do ok. 1,9 GB (`fold-left` z 5000 wywołań
   `map:put`, 0,4 s, sterta 11 MB), a największy zmierzony szczyt sterty to 875 MB przy oszacowaniu 473 MB.
   Limit domyślny, który nie psuje poprawnych wyrażeń, musiałby być rzędu kilku GB i nie chroniłby niczego
   ponad limit kroków. Bez limitu licznik w ogóle nie liczy (koszt liczenia to ok. 3% czasu oceny w
   `BenchmarkEvaluate`, po pominięciu ok. 1%, w granicach szumu).
5. **Zalecenie dla niezaufanych wyrażeń: 64 MiB**, razem z limitami z ADR 0008 pkt 4 (`MaxSteps` 1 000 000,
   `MaxSequence` 10 000, `MaxStringLength` 1 MiB). Sterta może przed odśmieceniem sięgnąć ok. dwukrotności
   oszacowania (Go z `GOGC=100`), co zapisuje dokumentacja opcji.

Odrzucone: (a) obniżenie domyślnego `MaxSequence` (nie ogranicza sumy, psuje przypadki QT3); (b) pomiar sterty
(niedeterministyczny, wspólny dla procesu); (d) mniejsza wartość atomowa (duża zmiana modelu, osobny temat).

## Pomiar

`TestLimitBudget` (`xpath3/budget_test.go`) z nową kolumną `estMB` (oszacowanie), 2026-12-18, drzewo robocze po
commicie `eae7017` (v0.2.0), Apple M4 (MacBook Air) na zasilaczu, Go 1.26.6, te same 61 wyrażeń co w ADR 0008.
Dwa przebiegi: `GOXPATH3GO_BUDGET=nomem` (oszacowanie bez limitu,
`docs/results/budget-2026-12-18-nomem.txt`) i `GOXPATH3GO_BUDGET=mem64` (limit 64 MiB,
`docs/results/budget-2026-12-18-mem64.txt`). Przebieg z limitem biegł równolegle z testami tej sesji, więc jego
czasy są zawyżone; liczby pamięci od tego nie zależą.

| Co | Bez limitu | `MaxMemory` 64 MiB |
|---|---|---|
| największy szczyt sterty (próbkowany co 2 ms) | 876 MB | 124 MB |
| wyrażenia zatrzymane limitem pamięci | — | 35 z 61 |
| największy stosunek szczytu sterty do oszacowania | ok. 2 (`string(/)` w pętli: 303 MB przy 153 MB) | ok. 1,9 |
| najdłuższe obliczenie | 1,49 s | 1,26 s |

W przebiegu bez limitu wyrażenia, których szczyt sterty przekracza oszacowanie, tworzą dużo krótkotrwałych
napisów (atomizacja dokumentu w pętli, `encode-for-uri` na 1 MiB, `||` w `fold-left`): sterta zawiera tam
śmieci, których odśmiecacz jeszcze nie zebrał, a wartości trzymane naraz są mniejsze od oszacowania. Wyrażenia
z wieloma trzymanymi wartościami (`map:merge`, `array:join`, `remove` na milionie elementów) mają oszacowanie
1,5–2 razy większe od szczytu sterty.

Zestaw QT3 bez zmian (21 662 / 46 / 10 113, w trybie XPath 2.0 15 187 / 11 / 16 623): limit domyślnie nie działa.
Testy: `TestMaxMemory` i `TestMaxMemoryDeterministic` (SAFE-013) w `xpath3/memory_test.go`: 16 wyrażeń
z wieloma wartościami kończy się limitem przy 8 MiB, a bez limitu się kończy; próg wyznaczony bisekcją daje
ten sam wynik w kolejnych przebiegach.

## Czego limit nie obejmuje

- **Pamięci pośredniej funkcji biblioteki**: bufor `strings.Builder`, tablice robocze sortowania, automat
  wyrażenia regularnego. Te ogranicza limit kroków i limit napisu.
- **Stosu wywołań**: ogranicza go `MaxCallDepth`.
- **Dokumentów od wywołującego** (`Parse`, `EvalOptions.Doc`): ich pamięć należy do wywołującego.
- **Dokładności**: oszacowanie zakłada 64-bitową architekturę i rozmiary struktur z Go 1.26; na 32-bitowej
  przeszacowuje.
