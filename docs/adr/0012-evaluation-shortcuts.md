# ADR 0012: proste skróty obliczania (`//`, `[last()]`, wyrażenia stałe przy kompilacji, porównania bez sekwencji)

Status: **przyjęta** 2026-12-20 (etap 9 roadmapy, polecenie właściciela „zgoda na te kroki” z 2026-12-18
i „kontynuuj” z 2026-12-20; szczegóły zostawione wykonawcy, tak jak w ADR 0008 i 0011).

## Kontekst

goxpath3go to interpreter, który chodzi po drzewie wyrażenia, bez optymalizatora. Porównanie z 2026-12-17
(`docs/testing.md`) pokazało trzy miejsca, gdzie traci bez powodu wynikającego z rekomendacji: `//name`
(ok. 9 razy wolniej niż knroy/go-xml), `[last()]` (ok. 4 razy wolniej niż speedata/goxpath) i wyrażenia stałe
(liczone od nowa przy każdym obliczeniu, np. `$value le 10 * 1000` w asercji XSD 1.1). Roadmapa (etap 9) wymienia
szybsze `//` i zwijanie stałych.

## Decyzja

1. **`E//T[P]` to `E/descendant::T[P]`**, gdy krok po `//` jest krokiem osi `child` i żaden predykat nie może
   zależeć od pozycji: wartość predykatu na pewno nie jest liczbą (porównanie, `and`/`or`, `instance of`, krok
   osi, ścieżka kończąca się krokiem osi, funkcja zwracająca `xs:boolean`) i predykat nie woła `position()` ani
   `last()` dla swojego fokusu. Uzasadnienie równoważności: rekomendacja 3.3.5 definiuje `//` przez
   `descendant-or-self::node()/`; każdy potomek węzła jest dzieckiem dokładnie jednego węzła z
   `descendant-or-self`, a predykat niepozycyjny daje dla węzła ten sam wynik bez względu na to, z którego rodzica
   go wybrano. Analiza jest zachowawcza: nieznany rodzaj wyrażenia traktujemy jak pozycyjny (XP-014,
   `xpath3/rewrite.go`).
2. **`[last()]` wybiera ostatni element** sekwencji bez obliczania predykatu dla każdego elementu, tak jak już
   dotąd stała liczbowa `[n]` (XP-015, `filter` w `xpath3/eval.go`).
3. **Wyrażenia stałe zwija parser** (XP-016, `xpath3/fold.go`): operator arytmetyczny, porównanie, `and`, `or`,
   `||`, rzutowanie, konstruktor `xs:…`, `if` ze stałym warunkiem i wybrane funkcje F&O, gdy każdy argument jest
   pojedynczą liczbą, napisem albo wartością logiczną. Zasady:
   - wynik zastępuje wyrażenie tylko wtedy, gdy jest jedną taką wartością albo pustą sekwencją; daty, czasy
     i czasy trwania nie są zwijane, bo ich porównania zależą od strefy domyślnej z `EvalOptions.Now`;
   - błąd przy zwijaniu (np. `1 div 0`) zostawia wyrażenie bez zmian, więc zgłosi go obliczenie i tylko wtedy,
     gdy do niego dojdzie (gałąź `if`, prawa strona `and`);
   - stała pamięta najdłuższy napis, który obliczenie bez zwijania sprawdziłoby limitem `MaxStringLength`,
     i sprawdza go przy każdym obliczeniu, więc ten limit daje ten sam wynik ze zwijaniem i bez;
   - wynik jest osobnym węzłem `constExpr`, nie literałem, więc reguły wymagające literału w źródle (rzutowanie
     na `xs:QName` w XPath 2.0) widzą wyrażenie, jak je napisano; w podzbiorze alternatyw typów XSD 1.1
     (`LanguageXSDTypeAlternative`) zwijania nie ma, bo sprawdzenie podzbioru patrzy na składnię;
   - funkcje bez argumentów, które czytają fokus (`string()`, `number()`), nie są zwijane; zwijane bez
     argumentów są tylko `true()` i `false()`.
4. **Limity kroków i pamięci nie liczą pracy, którą skróty pomijają albo wykonują przy kompilacji.** Liczba kroków
   i oszacowanie pamięci tego samego wyrażenia mogą więc być mniejsze niż przed tą zmianą; nadal są
   deterministyczne. Praca przy kompilacji jest ograniczona osobno (65 536 kroków, sekwencja 16, napis 64 KiB
   na jedno zwinięcie) i rośnie liniowo z długością wyrażenia, które ogranicza `MaxExprDepth` i sam wywołujący.
5. **Porównanie ogólne, `and` i `or` dają wartość logiczną bez sekwencji** (XP-017, dopisane 2026-12-27 po
   „kontynuuj, przyspiesz sumę zbiorów `|`”): predykat i warunek (`filter`, `evalBool`) pytają o nią wprost,
   pojedynczy węzeł bez adnotacji typu jest operandem porównania bez budowania sekwencji jego wartości, a `@nazwa`
   bez predykatu bierze atrybut wprost z węzła kontekstu. Pomiar pokazał, że `|` sam jest tani: czas
   `/catalog/item[@kind = 'k1'] | /catalog/item[@kind = 'k2']` szedł na sześć przydziałów pamięci na element w
   predykacie. Inaczej niż w pkt 4 ten skrót **liczy kroki i pamięć dokładnie tak jak droga zwykła** (te same
   wywołania `step`, `checkLen`, `chargeMem` co krok osi i `evalAtomized`), bo niczego nie pomija, tylko nie buduje
   wartości pośrednich.

## Sprawdzenie

Testy porównują wynik i kod błędu z wynikiem bez przepisania: dla `//` pełny zapis
`/descendant-or-self::node()/child::`, którego parser nie przepisuje (45 wyrażeń, także z predykatami
pozycyjnymi na zagnieżdżonych elementach), dla `[last()]` zapis `[position() = last()]`, dla stałych ta sama
kompilacja z wyłączonym zwijaniem (49 wyrażeń, limit napisu przy pięciu wartościach), dla porównań ta sama
postać z operandami przez `data(…)` i predykatem przez `if` (22 wyrażenia, także atrybuty z adnotacją typu i błędy)
oraz najmniejsze `MaxSteps` i `MaxMemory` 17 wyrażeń, równe zmierzonym na `6dd9ce1`. QT3 w obu trybach bez zmian.
Pomiary: `docs/testing.md`, `docs/test-log.md`.

## Odrzucone

- **Ogólny optymalizator** (przepisywanie drzewa w osobnym przebiegu, analiza typów statycznych): duży nakład
  i ryzyko błędnej równoważności przy wyniku, który dają już trzy lokalne przepisania.
- **Zwijanie zakresów i sekwencji** (`1 to 3`, `(1, 2)`): wynik może być duży, a jego koszt omijałby limity
  sekwencji i pamięci obliczenia.
- **Zwijanie dat i czasów**: wynik porównania zależy od strefy domyślnej, którą daje dopiero obliczenie.
