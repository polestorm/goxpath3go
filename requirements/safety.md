# Wymagania: bezpieczeństwo i zasoby

Status: przyjęte

Źródło: ADR 0001, pkt 10; ADR 0002. Przyjęte 2026-12-14 (etap 1). Wartości domyślne limitów są tymczasowe
(`docs/adr/open-questions.md`): budżet czasu i pamięci wyznaczy pomiar w etapie 5.

| Id | Wymaganie |
|---|---|
| SAFE-001 | Zagnieżdżenie wyrażenia (nawiasy, predykaty, argumenty, konstruktory, typy sekwencji) ogranicza `CompileOptions.MaxDepth`; przekroczenie daje `xpath3-limit-expr-depth`, a nie przepełnienie stosu. |
| SAFE-002 | Praca jednego obliczenia jest liczona w krokach i ograniczona `EvalOptions.MaxSteps` (`xpath3-limit-steps`); anulowanie albo termin kontekstu przerywa obliczenie w krótkim czasie (`xpath3-canceled`, `errors.Is` widzi błąd kontekstu). |
| SAFE-003 | Długość sekwencji ogranicza `EvalOptions.MaxSequence` (`xpath3-limit-sequence`), długość budowanego napisu `EvalOptions.MaxStringLength` (`xpath3-limit-string`), zagnieżdżenie wywołań funkcji `EvalOptions.MaxCallDepth` (`xpath3-limit-call-depth`); liczba cyfr `xs:integer` i `xs:decimal` jest ograniczona (kody W3C `FOAR0002` i `FOCA0003`). |
| SAFE-004 | Dokument ma limit liczby węzłów (`xpath3-limit-nodes`) i zagnieżdżenia elementów (`xpath3-limit-tree-depth`) w `Parse`, `ReadDocument`, `FromTree` i `Builder`; `Parse` stosuje limity czytnika goxmlgo. Limitu nie da się wyłączyć: zero i wartość ujemna znaczą wartość domyślną. |
| SAFE-005 | Biblioteka nie otwiera plików ani połączeń: nie importuje pakietów wejścia i wyjścia systemu, sieci, `reflect` ani `unsafe`. |
| SAFE-006 | Wyrażenie nie sięga poza to, co dał wywołujący: `fn:doc` dostaje dokumenty tylko z `EvalOptions.Doc` (ten sam URI to ten sam węzeł w jednym obliczeniu), kolekcji i zmiennych środowiska nie ma. |
| SAFE-007 | Fuzzery `FuzzCompile`, `FuzzEvaluate` i `FuzzParseDocument`: dowolne wejście kończy się wynikiem albo `*Error` z kodem, bez paniki i w granicach limitów; obliczenie jest powtarzalne. |
| SAFE-008 | Dopasowanie wyrażenia regularnego jest liniowe względem długości napisu (silnik bez nawrotów); wyrażenie za duże po rozwinięciu liczników daje `xpath3-limit-regex`, a wyniki `replace` i `tokenize` podlegają limitom napisu i sekwencji (ADR 0004). |
| SAFE-009 | Funkcje etapu 4 nie otwierają plików ani połączeń: zasoby tekstowe daje tylko `EvalOptions.Text`, a `parse-xml` nie czyta encji zewnętrznych (`FODC0006`); czytnik JSON i serializator podlegają limitom kroków, napisu i zagnieżdżenia. |
| SAFE-010 | W domyślnym wariancie (goregexgo, ADR 0010; nie ze znacznikiem `stdregexp`) praca dopasowania wyrażenia regularnego jest odliczana od `EvalOptions.MaxSteps`; przekroczenie daje `xpath3-limit-steps` (a limit stanów silnika `xpath3-limit-regex`), nigdy odpowiedź „nie pasuje” (ADR 0006). |
| SAFE-011 | Krok obliczenia obejmuje tekst: każde 8 bajtów napisu, który wyrażenie czyta albo buduje (argumenty i wynik funkcji, porównania, `\|\|`, atomizacja węzłów), liczy się jako krok, więc powtarzana praca na długim napisie kończy się `xpath3-limit-steps` (ADR 0008). |
| SAFE-012 | `BuildOptions.MaxText` ogranicza łączną długość tekstu i wartości atrybutów podanych budowniczemu (kod `xpath3-limit-text`); domyślnie bez limitu. |
| SAFE-013 | `EvalOptions.MaxMemory` ogranicza oszacowanie pamięci wartości utworzonych w obliczeniu (sekwencje, napisy, mapy, tablice, dokumenty z `parse-xml` i `json-to-xml`; kod `xpath3-limit-memory`, ADR 0011); domyślnie bez limitu; oszacowanie jest sumą, nie stanem sterty, więc ten sam próg daje ten sam wynik. |
