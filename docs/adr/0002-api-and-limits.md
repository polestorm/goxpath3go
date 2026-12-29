# ADR 0002: API pakietu i limity

Status: **przyjęta** przez właściciela 2026-12-14 (etap 1). Opisuje to, co jest w kodzie; kształt można zmienić w
API przed v0.1.0 bez kosztów zgodności, bo wydania jeszcze nie ma.

## Kontekst

ADR 0001 ustalił zakres, własne drzewo XDM, kody błędów W3C i limity jako część kontraktu. Etap 1 musiał nadać temu
kształt w Go. Pierwszym odbiorcą jest goxslt3go, więc API ma wystarczyć procesorowi XSLT 3.0 (wiele wyrażeń na
jeden arkusz, zmienne, własny kontekst), a zarazem być wygodne dla kogoś, kto chce policzyć jedno wyrażenie.

## Decyzja

1. **Dwa kroki: `Compile` i `Evaluate`.** `Compile(src, CompileOptions)` daje niezmienne `*Expr`; wszystko, co
   rekomendacja nazywa kontekstem statycznym, jest w `CompileOptions` (przestrzenie nazw, domyślna przestrzeń
   elementów, nazwy zmiennych, bazowy URI, oś `namespace`, limit zagnieżdżenia). `(*Expr).Evaluate(ctx, item,
   EvalOptions)` liczy wyrażenie; kontekst dynamiczny jest w `EvalOptions` (wartości zmiennych, pozycja i rozmiar,
   źródło dokumentów, limity). Jedno `*Expr` można liczyć z wielu gorutyn.
2. **Rozstrzyganie nazw przy kompilacji.** Prefiksy, funkcje (nazwa i liczba argumentów) i zmienne są wiązane w
   `Compile`: błędy statyczne (`XPST…`) nie czekają na obliczenie, a obliczanie nie szuka po nazwach. Dlatego
   zmienne zewnętrzne trzeba wymienić w `CompileOptions.Variables`.
3. **Wartości.** `Sequence` to `[]Item`; `Item` to `*Node`, `Atomic`, `*Map`, `*Array` albo `*Function`
   (interfejs zamknięty). `Atomic` jest jedną strukturą dla wszystkich typów atomowych: typ, a wartość w polu
   pasującym do typu (`int64` z przejściem na `*big.Int`, `xs:decimal` jako liczba całkowita ze skalą, `float64`,
   napis). Jedna struktura zamiast interfejsu z typem na każdy typ XSD: mniej alokacji i prostsze porównania
   kosztem większego elementu sekwencji (do zmierzenia w etapie 5).
4. **Typy bez schematu.** `Type` wylicza typy wbudowane XML Schema; węzeł elementu ma `xs:untyped`, atrybut
   `xs:untypedAtomic`. Typów użytkownika nie ma (ADR 0001).
5. **Błędy.** Każdy błąd to `*Error` z kodem W3C albo `xpath3-*` (`docs/errors.md`). Przekroczenie limitu
   implementacji ma własny kod `xpath3-limit-*`, a nie `XPDY0130` ani `FOAR0002`, żeby wywołujący odróżnił
   „wyrażenie jest złe” od „wyrażenie jest za drogie”. Wyjątek: liczba cyfr `xs:integer` i `xs:decimal` (4096
   cyfr) zgłasza kody W3C `FOAR0002` i `FOCA0003`, bo rekomendacja F&O przewiduje je właśnie na ten przypadek.
6. **Limity** (wartości tymczasowe do pomiaru w etapie 5; zero i wartość ujemna znaczą domyślną, limitu nie da
   się wyłączyć):

   | Limit | Opcja | Domyślnie | Kod |
   |---|---|---|---|
   | zagnieżdżenie wyrażenia | `CompileOptions.MaxDepth` | 256 | `xpath3-limit-expr-depth` |
   | kroki obliczenia | `EvalOptions.MaxSteps` | 20 000 000 | `xpath3-limit-steps` |
   | długość sekwencji | `EvalOptions.MaxSequence` | 1 000 000 | `xpath3-limit-sequence` |
   | długość budowanego napisu | `EvalOptions.MaxStringLength` | 16 MiB | `xpath3-limit-string` |
   | zagnieżdżenie wywołań | `EvalOptions.MaxCallDepth` | 512 | `xpath3-limit-call-depth` |
   | węzły dokumentu | `ParseOptions.MaxNodes`, `BuildOptions.MaxNodes` | 2 000 000 | `xpath3-limit-nodes` |
   | zagnieżdżenie elementów | `ParseOptions.MaxDepth`, `BuildOptions.MaxDepth` | 512 | `xpath3-limit-tree-depth` |

   Anulowanie i termin `context.Context` sprawdzamy razem z limitem kroków, co najwyżej co 4096 kroków.
7. **Bez wejścia i wyjścia.** `fn:doc` pyta `EvalOptions.Doc`; bez niej żaden dokument nie jest dostępny. Kolekcji,
   zmiennych środowiska i `unparsed-text` z plików nie ma. Pakiet nie importuje `os`, `net`, `reflect`, `unsafe`.
8. **Oś `namespace` jako opcja** (`open-questions.md` pkt 10, potwierdzone przez właściciela 2026-12-14): `NamespaceAxisDefault`
   dziś znaczy „obsługiwana”; `NamespaceAxisOff` daje `XPST0010`. Przyszła zmiana wartości domyślnej nie zepsuje
   wywołującego, który ustawił `NamespaceAxisOn`.
9. **Kolacje.** Punkty kodowe, `html-ascii-case-insensitive`, a rodzina UCA jest zastępowana (właściciel
   2026-12-14: „wybierz wersję najwygodniejszą”): bez `strength` albo z siłą trzeciorzędną punktami kodowymi;
   `fallback=no` daje `FOCH0002`. Wybór sesji, przyjęty przez właściciela 2026-12-14 („OK, nie mam zdania”): siła `primary`/`secondary` to porównanie bez
   wielkości liter (`strings.ToLower`), bo tego oczekują przypadki QT3 dla `compare`, `contains`, `starts-with`, `ends-with`,
   `substring-before`/`-after` i `deep-equal` (nie policzone osobno); znaki diakrytyczne są dalej
   rozróżniane, więc to przybliżenie, a nie UCA.
10. **Powtarzalność.** Mapa pamięta kolejność dodania kluczy, `random-number-generator` zależy tylko od ziarna,
    `current-dateTime` (etap 2) dostanie czas od wywołującego. To samo wyrażenie na tych samych danych daje ten
    sam wynik, także w kolejności `map:keys`.

## Czego jeszcze nie ma w API (do decyzji przed v0.1.0)

- **Funkcje wywołującego** (`CompileOptions.Functions`): goxslt3go będzie ich potrzebować (`current()`, `key()`,
  funkcje arkusza). Kod `xpath3-function` jest zarezerwowany. *Zrobione 2026-12-29: ADR 0013.*
- **Tworzenie `*Function` i `*Map` z Go** poza `NewArray`: dziś wywołujący nie zbuduje mapy. *Zrobione
  2026-12-29: ADR 0013.*
- **Leniwe sekwencje**: `1 to 10000000` zajmuje pamięć od razu, więc limit sekwencji odrzuca wyrażenia, które
  leniwy silnik policzyłby tanio (7 przypadków QT3 w `known.tsv` z przyczyną `limit`). Rozważyć zakres jako
  wartość leniwą, jeśli pomiar w etapie 5 pokaże, że warto.
- **Tryb zgodności z XPath 1.0** (`open-questions.md` pkt 11): flaga statyczna, do zrobienia z goxslt3go.

## Co sprawdzono, a co nie

- **Sprawdzone (2026-12-14):** testy pakietu z `-race`; QT3 przez `tools/qt3run` (13 589 przypadków przechodzi,
  7 385 nie, z czego 7 232 to daty, wyrażenia regularne, formatowanie, JSON i inne funkcje etapów 2–4; lista w
  `testdata/qt3/known.tsv`); krótkie przebiegi trzech fuzzerów (`docs/test-log.md`).
- **Niesprawdzone:** wartości domyślne limitów nie pochodzą z pomiaru; szybkości i pamięci nikt nie mierzył;
  API nie było jeszcze używane przez żadnego odbiorcę; fakty z rekomendacji zebrane przez podagenta w etapie 0
  (18 cyfr dzielenia, URI kolacji, lista cech opcjonalnych) są potwierdzone pośrednio przez testy QT3, nie przez
  ponowną lekturę.
