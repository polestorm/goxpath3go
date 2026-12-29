# ADR 0013: funkcje wywołującego, wartości z Go i wspólny budżet obliczeń

Status: **przyjęta** 2026-12-29 (projekt na polecenie właściciela „tak” z 2026-12-29; przyjęty jego „Tak” na
pytanie „Czy przyjmujesz ADR 0013 w tej postaci?”, czyli z nazwami z pkt 1–6 i z błędem `CodeUsage` dla limitów
podanych obok budżetu; kod 2026-12-29). Pytanie 3 (wydanie razem z etapem 9 czy osobno) zostaje otwarte. Rozszerza ADR 0002 („Czego jeszcze nie ma w API”). Zmiana tylko dodaje
API: nic z v0.2.0 nie zmienia znaczenia, więc goxsdgo jej nie odczuje.

## Kontekst

goxslt3go (ADR 0002 tamtego projektu, przyjęty 2026-12-28, pkt 7–9) potrzebuje od goxpath3go trzech rzeczy:

1. **funkcji wywołującego**: `xsl:function` oraz funkcji XSLT (`current()`, `key()`, `document()` i pozostałych).
   Wyrażenie musi się skompilować, zanim powstanie ciało funkcji, bo funkcje arkusza wołają się wzajemnie. Funkcja
   ma działać przy zwykłym wywołaniu, w `name#arity`, w `function-lookup` i przy częściowym zastosowaniu.
   Implementacja w Go musi dostać `context.Context`, fokus i stan jednego przekształcenia, bo jedno `Expr` oceniają
   naraz różne gorutyny;
2. **jednego budżetu na przekształcenie**: kroki, pamięć i głębokość wywołań liczone łącznie dla wszystkich
   wyrażeń, także zagnieżdżonych (wyrażenie woła funkcję arkusza, ta ocenia kolejne wyrażenie). Dziś każde
   `Evaluate` liczy od zera, więc arkusz mógłby obejść limit, dzieląc pracę na wiele wyrażeń;
3. **map i funkcji tworzonych z Go**: `xsl:map`, `xsl:map-entry`, klucze sortowania, funkcje przekazywane jako
   wartości. Dziś pakiet eksportuje tylko `NewArray`.

Do tego goxslt3go pytało (2026-12-27) o typ sekwencji jako osobną wartość (`as="element()*"`). Na start obchodzi się
wyrażeniami `$v instance of T` i `function($x as T) { $x }($v)` (ich ADR 0002 pkt 9).

Wewnątrz pakietu wszystko to już jest: funkcje biblioteki to `builtin` z sygnaturą (`seqType`), wywołanie elementu
funkcyjnego (`callItem`) konwertuje argumenty i liczy głębokość, a limity siedzą w jednym obiekcie `dynamic` na
obliczenie. Brakuje tylko wejścia z zewnątrz.

## Decyzja

1. **Typ sekwencji jako wartość:**

       func ParseSequenceType(src string, opts CompileOptions) (*SequenceType, error)
       func (t *SequenceType) String() string
       func (t *SequenceType) Matches(v Sequence) bool            // instance of
       func (t *SequenceType) Convert(v Sequence) (Sequence, error) // reguły konwersji funkcji, XPath 3.1 3.1.5.2

   Nazwy w `src` rozwiązuje `opts.Namespaces` (i `DefaultElementNamespace` dla nazw elementów i typów). `Convert`
   daje błąd XPTY0004 (albo kod rzutowania wartości `xs:untypedAtomic`), tak jak argument funkcji. Funkcja
   w sekwencji jest opakowywana według 3.1.5.3, jak dziś przy argumentach. `nil` jako `*SequenceType` w sygnaturach
   niżej znaczy `item()*`.

2. **Funkcja wywołującego** w kontekście statycznym:

       type HostFunction struct {
           Name   Name            // z przestrzenią nazw; nie fn, xs, math, map, array ani err
           Params []*SequenceType // liczba argumentów to len(Params)
           Result *SequenceType
           Focus  bool            // zależy od fokusu (np. key#2 z XSLT): name#arity zapamiętuje fokus
           Call   func(call *Call, args []Sequence) (Sequence, error)
       }
       // CompileOptions.Functions []HostFunction

   - Funkcję szuka się po nazwie i liczbie argumentów, po funkcjach biblioteki: w wywołaniu, w `name#arity`,
     w częściowym zastosowaniu i w `function-lookup`. Dwie funkcje o tej samej nazwie i liczbie argumentów albo
     nazwa w przestrzeni zarezerwowanej (`fn`, `xs`, `math`, `map`, `array`, `err`) to błąd `CodeUsage`
     z `Compile`. Inaczej wyrażenie z nieznaną funkcją daje XPST0017 jak dziś.
   - Argumenty przed wywołaniem i wynik po nim przechodzą konwersję do typów z sygnatury (XPTY0004 przy
     niezgodności), jak funkcje biblioteki.
   - `Call` jest polem, a nie implementacją podawaną osobno, bo domknięcie Go rozwiązuje rekurencję wzajemną:
     goxslt3go buduje sygnatury wszystkich funkcji, kompiluje ciała z tym samym `CompileOptions.Functions`,
     a `Call` sięga do ciała skompilowanego później przez wskaźnik ustawiony po kompilacji.
   - `Call` musi być bezpieczne dla wielu gorutyn naraz. Stan jednego przekształcenia nie siedzi w domknięciu,
     tylko przychodzi z obliczenia: `EvalOptions.State any`, czytany przez `call.State()`.
   - Błąd z `Call`: `*Error` przechodzi bez zmian (goxslt3go zgłosi w nim własny kod XSLT z przestrzenią
     `NamespaceErrors`), każdy inny błąd dostaje kod `CodeFunction` (zarezerwowany od v0.1.0) z błędem
     pierwotnym w `Err`.

3. **Kontekst wywołania** (`*Call`, ważny tylko w czasie `Call`):

       func (c *Call) Context() context.Context
       func (c *Call) Item() Item       // nil bez fokusu; zawsze nil, gdy Focus jest fałszem
       func (c *Call) Position() int
       func (c *Call) Size() int
       func (c *Call) State() any       // EvalOptions.State obliczenia
       func (c *Call) Evaluate(e *Expr, item Item, opts EvalOptions) (Sequence, error)
       func (c *Call) Invoke(f Item, args []Sequence) (Sequence, error)

   `Evaluate` i `Invoke` liczą się w budżecie bieżącego obliczenia (pkt 4) i od jego głębokości wywołań, z tymi
   samymi `Now`, `Doc`, `Text` i `State`, chyba że `opts` je podaje. Funkcja bez `Focus` nie widzi fokusu, jak
   ciało funkcji arkusza w XSLT 3.0 (tam fokus jest nieobecny). `current()` goxslt3go zrobi z `State`.

4. **Wspólny budżet:**

       func NewBudget(opts EvalOptions) *Budget // bierze MaxSteps, MaxMemory, MaxCallDepth, MaxSequence, MaxStringLength
       func (b *Budget) Steps() int
       func (b *Budget) Memory() int64
       // EvalOptions.Budget *Budget

   Obliczenie z `Budget` dolicza kroki i oszacowanie pamięci do budżetu zamiast do własnego licznika, a głębokość
   wywołań idzie dalej od stanu budżetu. Limity podane w obu miejscach (w `EvalOptions` i w budżecie) to błąd
   `CodeUsage`, żeby nie było wątpliwości, który obowiązuje. Budżet nie jest bezpieczny dla wielu gorutyn naraz:
   jedno przekształcenie to jedna gorutyna (goxslt3go, ADR 0002 pkt 7). Bez `Budget` zachowanie jest jak dziś.

5. **Wartości z Go:**

       type MapEntry struct { Key Atomic; Value Sequence }
       func NewMap(entries []MapEntry) (*Map, error)                  // ten sam klucz dwa razy: CodeUsage
       func (m *Map) Put(k Atomic, v Sequence) *Map                    // nowa mapa, jak map:put
       func NewFunction(name Name, params []*SequenceType, result *SequenceType,
           call func(call *Call, args []Sequence) (Sequence, error)) *Function
       func (f *Function) Invoke(ctx context.Context, args []Sequence, opts EvalOptions) (Sequence, error)

   - Klucze porównuje się jak w `map:merge` (op:same-key). Powtórzony klucz w `NewMap` to błąd `CodeUsage`;
     goxslt3go sprawdza go sam przez `Get`, jeśli chce zgłosić XTDE3365.
   - `NewFunction` z zerowym `Name` daje funkcję anonimową. Funkcja z Go nie widzi fokusu (jak element funkcyjny
     z wyrażenia inline).
   - `(*Function).Invoke` wywołuje dowolny element funkcyjny spoza obliczenia (z `Budget` w `opts` liczy się we
     wspólnym budżecie); wewnątrz `Call` służy do tego `Call.Invoke`.

6. **Pomocnicze:** `HasFunction(name Name, arity int, opts CompileOptions) bool` mówi, czy wywołanie by się
   skompilowało (funkcja biblioteki w danej wersji języka, konstruktor typu albo funkcja z `opts.Functions`).
   Przyda się do `function-available` z XSLT.

7. **Bez zmian:** wzorce XSLT analizuje goxslt3go (ich ADR 0002 pkt 10), drzewa składni nie wystawiamy (zmienia
   się przy skrótach z ADR 0012). Tryb zgodności z XPath 1.0 zostaje odłożony (`open-questions.md` pkt 11).

## Kolejność i sprawdzenie

Najpierw testy (wymagania XP-018 do XP-021 w `requirements/xpath.md`): funkcja wywołującego w każdym z czterech
miejsc użycia, konwersja argumentów i wyniku, błędy kompilacji, fokus i `State` z dwóch gorutyn naraz (`-race`),
rekurencja wzajemna przez domknięcia, budżet (suma kroków dwóch obliczeń równa krokom jednego, które robi obie
rzeczy; limit głębokości przez zagnieżdżone `Call.Evaluate`), mapy i funkcje z Go porównane z tymi samymi
wartościami zbudowanymi wyrażeniem. `FuzzEvaluate` dostaje jedną funkcję wywołującego i mapę z Go w kontekście.
Potem wydanie v0.3.0 według zwykłej drogi (kampania fuzzingu przez fuzzboard, pełne porównanie na commicie
wydania, podpisany tag po zgodzie właściciela). Sesja goxslt3go dostaje znać po wydaniu.

## Odrzucone

- **Implementacje w `EvalOptions`, sygnatury w `CompileOptions`**: dwie listy, które muszą się zgadzać, i błąd
  dopiero przy obliczeniu, gdy brakuje implementacji. `EvalOptions.State` daje to samo (stan per obliczenie) bez
  tej wady.
- **Sygnatury jako tekst** (`Params []string`): błąd w typie wychodziłby przy każdej kompilacji wyrażenia, a nie
  raz; `*SequenceType` jest potrzebny i tak (pkt 1).
- **Budżet bezpieczny dla wielu gorutyn**: koszt atomowych operacji przy każdym kroku, a odbiorca go nie
  potrzebuje. Można dodać później bez zmiany API.
- **Wystawienie drzewa składni albo parsera** dla wzorców XSLT: zamroziłoby wewnętrzną postać, którą zmieniają
  skróty obliczania.

## Pytania do właściciela

1. Nazwy: `HostFunction`, `Call`, `Budget`, `SequenceType`, `NewMap`, `NewFunction`, `Invoke` — czy pasują?
2. Limity podane i w `EvalOptions`, i w `Budget`: błąd (propozycja) czy pierwszeństwo budżetu?
3. Czy wydać to jako v0.3.0 razem z przyspieszeniami z etapu 9, czy osobno?
