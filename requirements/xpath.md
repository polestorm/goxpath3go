# Wymagania: XPath 3.1

Status: przyjęte

Źródło: XML Path Language (XPath) 3.1, rekomendacja W3C z 21 marca 2017; ADR 0001. Przyjęte 2026-12-14 (etap 1).
Numery w nawiasach to rozdziały rekomendacji.

| Id | Wymaganie |
|---|---|
| XP-001 | Literały liczbowe i napisowe (3.1.1) oraz arytmetyka (3.5): `+ - * div idiv mod`, minus jednoargumentowy, promocja typów liczbowych, `xs:integer` i `xs:decimal` dowolnej precyzji, dzielenie `xs:decimal` do 18 cyfr po przecinku. |
| XP-002 | Sekwencje (3.4): przecinek, zakres `to`, `union`/`|`, `intersect`, `except`; wyrażenia `for`, `let`, `some`, `every`, `if` (3.9–3.12); operator `!` (3.15) i `||` (3.6). |
| XP-003 | Porównania (3.7): wartości (`eq`…), ogólne (`=`…) z rzutowaniem `xs:untypedAtomic`, węzłów (`is`, `<<`, `>>`); `and`, `or` (3.8). |
| XP-004 | Typy (3.14, 2.5): `instance of`, `cast as`, `castable as`, `treat as`, funkcje konstruktorów; typy sekwencji z testami rodzaju, typami funkcji, map i tablic. |
| XP-005 | Ścieżki (3.3): trzynaście osi, testy nazw z symbolami wieloznacznymi i `Q{uri}local`, testy rodzaju, predykaty z pozycją w kierunku osi, skróty `//`, `..`, `@`; wynik w porządku dokumentu bez powtórzeń. |
| XP-006 | Wywołania funkcji (3.1.5): funkcje biblioteki po nazwie i liczbie argumentów, reguły konwersji argumentów (atomizacja, rzutowanie `xs:untypedAtomic`, promocja), kontekst (`position()`, `last()`, element kontekstu). |
| XP-007 | Funkcje jako wartości (3.1.6–3.1.7, 3.2.2, 3.16): odwołanie `f#n`, funkcja inline z domknięciem, wywołanie dynamiczne, częściowe zastosowanie `?`, operator `=>`, koercja funkcji. |
| XP-008 | Mapy i tablice (3.11): konstruktory `map { }`, `[ ]`, `array { }`, wywołanie mapy i tablicy jak funkcji, operator `?` jedno- i dwuargumentowy z `*`; klucze porównywane przez `op:same-key`. |
| XP-009 | Zmienne zewnętrzne: nazwy z `CompileOptions.Variables`, wartości z `EvalOptions.Variables`; odwołanie do nieznanej zmiennej to błąd statyczny `XPST0008`. |
| XP-010 | Błędy mają kody W3C: statyczne (`XPST0003`, `XPST0008`, `XPST0017`, `XPST0051`, `XPST0081`) przy kompilacji, typów (`XPTY0004`, `XPTY0019`, `XPTY0020`) i dynamiczne (`XPDY0002`, `XPDY0050`, `FO*`) przy obliczaniu. |
| XP-011 | Oś `namespace` jest opcją statyczną (`CompileOptions.NamespaceAxis`): domyślnie obsługiwana, po wyłączeniu wyrażenie z osią `namespace` albo testem `namespace-node()` bez osi daje `XPST0010`. |
| XP-012 | `CompileOptions.Language` równe `LanguageXPath20` daje XPath 2.0: składnia dodana w 3.0 i 3.1 jest błędem `XPST0003`, funkcja spoza F&O 2.0 (z 2010 r.) błędem `XPST0017`; typy wbudowane XSD 1.1 i ich konstruktory zostają (ADR 0007). |
| XP-013 | `LanguageXSDTypeAlternative` przyjmuje tylko wymagany podzbiór XPath z XSD 1.1 część 1 §3.12.6; wyrażenie XPath 2.0 spoza podzbioru daje `xpath3-subset`. |
| XP-014 | Skrót `E//T[P]` bez predykatu pozycyjnego jest liczony jednym krokiem osi `descendant` (`E/descendant::T[P]`), z tym samym wynikiem co pełny zapis `E/descendant-or-self::node()/child::T[P]` (3.3.5); predykat, który może dać liczbę albo woła `position()` lub `last()`, zostawia pełny zapis. Etap 9 roadmapy, 2026-12-18. |
| XP-015 | Predykat `[last()]` (wywołanie `fn:last` bez argumentów) wybiera ostatni element sekwencji bez obliczania predykatu dla każdego elementu, z tym samym wynikiem co `[position() = last()]`, także na osiach odwrotnych (pozycja w kierunku osi). Etap 9 roadmapy, 2026-12-20. |
| XP-016 | Wyrażenia stałe (operatory arytmetyczne, porównania, `and`, `or`, `||`, rzutowanie, konstruktory, `if` ze stałym warunkiem i wybrane funkcje F&O na stałych liczbach, napisach i wartościach logicznych) są liczone przy kompilacji, z tym samym wynikiem i kodem błędu co bez zwijania; błąd zostawia wyrażenie do obliczenia; limit długości napisu działa jak bez zwijania; wartości innych typów (daty, czasy) nie są zwijane, bo zależą od strefy domyślnej. W podzbiorze alternatyw typów XSD 1.1 zwijania nie ma. Etap 9 roadmapy, 2026-12-20. |
| XP-017 | Porównanie ogólne, `and` i `or` w predykacie i w warunku są liczone bez budowania sekwencji wyniku, a operand `@nazwa` porównania ogólnego bierze atrybut wprost z węzła kontekstu; wynik, kod błędu, liczba kroków i oszacowanie pamięci są takie jak bez skrótu. Etap 9 roadmapy, 2026-12-27. |
| XP-018 | Functions of the caller (`CompileOptions.Functions`, `HostFunction`): call, `name#arity`, partial application and `function-lookup`; conversion of arguments and result to the types of the signature; the focus only for functions with `Focus`; the state of the evaluation through `Call.State`, safe with many goroutines; an error from outside the package as `CodeFunction`; a name in a library namespace or a repeated one is `CodeUsage`; `HasFunction`. ADR 0013, 2026-12-29. |
| XP-019 | The sequence type as a value (`ParseSequenceType`): `Matches` like `instance of`, `Convert` by the function conversion rules (XPath 3.1, 3.1.5.2). ADR 0013, 2026-12-29. |
| XP-020 | A shared evaluation budget (`Budget`, `EvalOptions.Budget`, `Call.Evaluate`): the steps, memory estimate and call depth of several evaluations, nested ones included, add up and are under one limit; limits given next to a budget are `CodeUsage`. ADR 0013, 2026-12-29. |
| XP-021 | Maps and functions from Go (`NewMap`, `Map.Put`, `NewFunction`, `Function.Invoke`, `Call.Invoke`): values equal to those built by an expression; a repeated key in `NewMap` is `CodeUsage`. ADR 0013, 2026-12-29. |
