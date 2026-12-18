# Pytania otwarte — goxpath3go

Spisane 2026-12-14 przy zakładaniu katalogu (sesja goxsltgo). Każde do decyzji właściciela; odpowiedź dopisujemy
z datą, decyzję przenosimy do ADR.

1. **Pierwszy odbiorca**: goxslt3go (wtedy pełne XPath 3.1 przed wydaniem) czy asercje XSD 1.1 w goxsdgo (wtedy
   wcześniejsze wydanie z podzbiorem: model danych, typy, funkcje podstawowe, wyrażenia regularne)?
   *(2026-12-14, właściciel: „Zgoda” na goxslt3go; w modelu węzła miejsce na adnotację typu dla goxsdgo. ADR 0001
   pkt 1. Zamknięte.)*
2. **Nazwa modułu**: `goxpath3go` (XPath 3.1, obejmuje 2.0 i 3.0) — zgodnie z założeniem katalogu; czy
   potwierdzone?
   *(2026-12-14, właściciel: „Zgoda (xpath3)”: moduł `github.com/polestorm/goxpath3go`, pakiet `xpath3`. ADR 0001
   pkt 2. Zamknięte.)*
3. **Drzewo**: własne drzewo XDM (jak `goxpathgo`) czy drzewo z `goxmlgo` z nakładką? Decyzja po przejrzeniu API
   goxmlgo; wpływa na szybkość i na to, jak goxslt3go buduje drzewa wyniku.
   *(2026-12-14, właściciel: „Zgoda” na własne drzewo XDM tylko do odczytu z `Parse`, `Builder`, `FromTree`.
   ADR 0001 pkt 3. Zamknięte.)*
4. **Cechy opcjonalne**: które z cech opcjonalnych XPath 3.1 i F&O 3.1 bierzemy na start (funkcje wyższego rzędu,
   kolacja UCA, `fn:transform` — propozycja: bez `fn:transform` i bez UCA na start)?
   *(2026-12-14, właściciel: „Zgoda”: funkcje wyższego rzędu tak; bez statycznego typowania, UCA, `fn:transform`
   i `fn:load-xquery-module`. ADR 0001 pkt 4. Zamknięte; szczegóły UCA i osi `namespace` w pkt 9 i 10 niżej.)*
5. **Wyrocznia**: Saxon HE jako czarna skrzynka (wymaga Javy na Macu i w CI) — zgoda na instalację? Alternatywa:
   tylko oczekiwane wyniki z QT3.
   *(2026-12-14, właściciel: „Zgoda” na start od oczekiwanych wyników QT3; Saxon HE dopiero w etapie 5, za osobną
   zgodą na instalację Javy. ADR 0001 pkt 7. Zamknięte.)*
6. **Licencja testów QT3**: sprawdzić i zapisać w NOTICE, jak w goxsltgo dla xslt30-test.
   *(2026-12-14: `guide/running.html` zestawu: „The QT3 test suite is made available under the terms of the W3C
   Licenses described at: http://www.w3.org/Consortium/Legal/2008/04-testsuite-copyright”. Zapisane w `NOTICE`;
   zestawu nie trzymamy w repozytorium, tylko manifest. Zamknięte.)*
7. **Kody błędów**: kody W3C (`XPTY0004` itd.) jako stałe kody biblioteki — propozycja w `docs/brief.md`.
   *(2026-12-14: propozycja w ADR 0001 pkt 10; ADR 0001 przyjęty. Zamknięte.)*
8. **Wyrażenia regularne: własny silnik tutaj, wspólna biblioteka rodziny (`goregexgo`), czy tłumaczenie na
   `regexp`?** Właściciel, 2026-12-14: „do tego jeszcze wrócimy, bo należy sprawdzić, czy już jakiegoś nie mamy
   swojego w innych projektach go*go, [i] zastanowić się, czy nie jest to biblioteka, która mogłaby być
   agnostyczna do pozostałych (goregexgo)”.

   **Rozpoznanie (2026-12-14, przeszukane katalogi `go*go`):**
   - jedyny kod wyrażeń regularnych w rodzinie to `goxsdgo/internal/regex` (ok. 730 wierszy plus tablice Unicode
     i zbiory przedziałów, ADR 0005 w goxsdgo). **Nie jest silnikiem**: tłumaczy wyrażenie XSD 1.0 (część 2,
     dodatek F) na składnię RE2 i dopasowuje pakietem `regexp` z biblioteki standardowej, zawsze na całym
     napisie. Własne są w nim: parser odmiany XSD, klasy znaków liczone jako zbiory przedziałów (odejmowanie
     klas, `\i`, `\c`, kategorie i bloki Unicode), limity rozmiaru po rozwinięciu liczników;
   - pozostałe projekty (gomermaidgo, gopdfgo, gosettingsgo, goauthgo, gopeekgo, goxmlgo) używają zwykłego
     `regexp` do własnych, stałych wzorców; własnego dopasowywania nie mają.

   **Czego F&O 3.1 wymaga ponad to, co ma goxsdgo** (z pamięci, do potwierdzenia w F&O 5.6.1): flagi `s`, `m`,
   `i`, `x`, `q`; kotwice `^` i `$`; kwantyfikatory niechętne (`*?`); grupy przechwytujące i nieprzechwytujące
   (`(?:…)`); **odwołania wsteczne we wzorcu** (`\1`); dopasowanie w dowolnym miejscu napisu i kolejne
   dopasowania (`replace`, `tokenize`, `analyze-string`). Wszystko poza odwołaniami wstecznymi `regexp` (RE2)
   potrafi; odwołań wstecznych nie ma i mieć nie będzie.

   **Warianty do decyzji:**
   - (a) **`goregexgo`: osobna biblioteka rodziny** z odmianami XSD 1.0/1.1 i XPath/F&O, własnym dopasowywaniem
     (automat w czasie liniowym dla wzorców bez odwołań wstecznych, ograniczone nawracanie z limitem kroków dla
     wzorców z odwołaniami), bez zależności od XML poza tablicami znaków nazw. Odbiorcy: goxpath3go, goxslt3go
     (`xsl:analyze-string`), goxsdgo (zamiast `internal/regex`, osobna decyzja tamże). Zgodne z priorytetem
     „niezależność (własny kod)”; koszt: kolejne repozytorium ze szkieletem rodziny, własnym fuzzingiem
     i porównaniem z `regexp`;
   - (b) **tłumaczenie na `regexp` jak w goxsdgo**, a własne dopasowywanie tylko dla wzorców z odwołaniami
     wstecznymi. Najmniej kodu i czas liniowy za darmo; dwie ścieżki o różnym zachowaniu w szczegółach
     (np. wielkość liter według F&O a `(?i)` w RE2 — do sprawdzenia) i zależność od zachowania biblioteki
     standardowej między wersjami Go;
   - (c) **silnik wewnątrz goxpath3go** (`internal/regex`), wyniesiony do `goregexgo` dopiero, gdy pojawi się
     drugi odbiorca.

   Do ustalenia przed decyzją: czy `goregexgo` miałby obsługiwać też inne odmiany (np. składnię RE2 albo ECMAScript
   dla gohighlightgo), bo to zmienia zakres z „XSD i XPath” na bibliotekę ogólną. Etapy 1, 2 i 4 nie zależą od
   tej decyzji.
   *(2026-12-14, właściciel pyta: „regex w go nie ma zabezpieczeń, które by nam się przydały? Czy jesteśmy w stanie
   napisać uniwersalną i wydajną bibliotekę regex spełniającą nasze kryteria?” Odpowiedź sesji: `regexp` ma
   gwarancję czasu liniowego, brakuje mu funkcji (odwołania wsteczne, składnia XSD, liczniki powyżej 1000, kontrola
   rozmiaru programu, wersja Unicode niezależna od Go). Własna biblioteka jest wykonalna: automat symulowany
   równolegle (czas liniowy, grupy) dla wzorców bez odwołań wstecznych, nawracanie z budżetem kroków dla
   pozostałych; szybkość na poziomie `regexp` realna, poziom RE2 wymaga leniwego automatu deterministycznego
   i filtrów literałów; odmiany XSD i XPath na start, Perl/ECMAScript to osobny zakres; walidacja: testy różnicowe
   i fuzzing względem `regexp`, testy QT3, zestaw testów XSD. Rekomendacja sesji: wariant (a), osobne repozytorium
   od początku.)*
   *(2026-12-15, właściciel: „przyjmuję rekomendacje”, odpowiedź przekazana przez sesję XSLT: rozstrzyga pkt 13
   i ADR 0006. Silnikiem domyślnym zostaje `regexp` co najmniej do v0.1.0; zmiana domyślnego dopiero po kampanii
   fuzzingu goregexgo. Zamknięte.)*
9. **Kolacja UCA bez UCA**: F&O 5.3.3 wymaga rozpoznania URI rodziny `http://www.w3.org/2013/collation/UCA`;
   przy `fallback=yes` (domyślnie) wolno użyć innej kolacji. Czym zastępujemy na start: kolacją punktów kodowych?
   W QT3: 17 przypadków `simple-uca-fallback`, 31 `advanced-uca-fallback`.
   *(2026-12-14, właściciel: „wybierz wersję najwygodniejszą”. Decyzja: URI rodziny UCA rozpoznajemy; gdy zastąpienie
   jest dozwolone (`fallback=yes`, domyślnie), działa kolacja punktów kodowych; przy `fallback=no` błąd `FOCH0002`.
   Przypadki `advanced-uca-fallback` poza zakresem, `simple-uca-fallback` do sprawdzenia przebiegiem. Zamknięte.)*
10. **Oś `namespace`**: przestarzała od XPath 2.0 i nieobowiązkowa; czy ją mamy (36 przypadków QT3; wymaganie
    XSLT 3.0 do sprawdzenia)?
    *(2026-12-14, właściciel: zaproponować rozwiązanie, rozważyć opcję: dziś opt-out, później opt-in, „i czy w ogóle
    jest to potrzebne”. Propozycja sesji: oś jest tania (węzły przestrzeni nazw na żądanie przeniesione z goxpathgo)
    i potrzebna goxslt3go (`namespace::*` przy kopiowaniu deklaracji; wymaganie XSLT 3.0 do potwierdzenia
    w rekomendacji). `CompileOptions.NamespaceAxis` o trzech wartościach: domyślna, włączona, wyłączona; dziś
    domyślna znaczy włączona, dokumentacja zapowiada odwrócenie; goxslt3go ustawia „włączona” wprost; wyłączona daje
    `XPST0010` przy kompilacji. **Czeka na potwierdzenie właściciela**; etap 1 zrealizował propozycję: `CompileOptions.NamespaceAxis`, test
    `TestNamespaceAxisOption`, wymaganie XP-011, ADR 0002 pkt 8. **Potwierdzone przez właściciela 2026-12-14;
    zamknięte.**)*
11. **Tryb zgodności z XPath 1.0** (`xpath-1.0-compatibility`, 5 przypadków QT3): decyzja razem z goxslt3go
    (arkusze z `version="1.0"`).
    *(2026-12-14, właściciel: jeśli tryb zgodności byłby drogi, rozważyć podłączenie goxpathgo. Odpowiedź sesji: tryb
    zgodności to flaga kontekstu statycznego zmieniająca kilka reguł w tym silniku (pierwszy element sekwencji,
    arytmetyka na `xs:double`, porównania), a wyrażenie dalej używa funkcji i sekwencji 3.1, więc goxpathgo go nie
    zastąpi; szacunek kilkaset wierszy, bez pomiaru. Decyzja odłożona do goxslt3go; arkusze w całości 1.0 obsługuje
    goxsltgo.)*
    *(2026-12-15, właściciel: „przyjmuję rekomendacje”, odpowiedź przekazana przez sesję XSLT: odłożone do goxslt3go,
    jedynego odbiorcy tego trybu; przed v0.1.0 nie ma tu nic do zrobienia. Zamknięte w tym projekcie.)*
12. **Wersja Unicode i XSD**: tablice Unicode z biblioteki standardowej Go (wersja zależy od wersji Go) czy
    własne, przypięte (determinizm między wersjami Go)? Typy według XSD 1.0 czy 1.1 (F&O: zależne od
    implementacji; propozycja 1.1)?
    *(2026-12-14, właściciel: „Nie mam zdania, choć jeśli nasze własne zapewnią determinizm, to może warto własne;
    czy to powinna być osobna biblioteka (…) np. gounicodego? Do omówienia za i przeciw”. Za: wynik niezależny od
    wersji Go; biblioteka standardowa nie ma bloków Unicode, normalizacji (NFC/NFD/NFKC/NFKD, potrzebna
    `fn:normalize-unicode`; jest tylko w `golang.org/x/text`, czyli obcej zależności) ani pełnych mapowań
    wielkości liter; Unicode publikuje pliki testów zgodności. Przeciw: kolejne repozytorium, odświeżanie tablic
    przy każdym wydaniu Unicode, powielenie kategorii z biblioteki standardowej. Konsumenci: goxsdgo (ma własne
    wygenerowane tablice w `internal/regex`), goxpath3go, goxslt3go, ewentualne goregexgo, prawdopodobnie gomdgo
    (niesprawdzone). Skłonność sesji: osobne `gounicodego`, bez blokowania etapu 1, który używa pakietu `unicode`
    z Go za warstwą wewnętrzną. Typy XSD 1.0 czy 1.1: etap 1 przyjmuje 1.1.)*
    *(2026-12-15, właściciel: „przyjmuję rekomendacje”, odpowiedź przekazana przez sesję XSLT: osobne `gounicodego`,
    wybierane przy kompilacji (opt-in), po v0.1.0, bez blokowania wydania; typy według XSD 1.1. ADR 0009.
    Zamknięte.)*
13. **Własne `goregexgo` i `gounicodego` obok wersji z Go** (decyzja właściciela z 2026-12-14, do pkt 8 i 12):
    „Możemy dla uproszczenia początkowego rozwoju zastosować wbudowane w Go wersje i jednocześnie rozwijać własne
    *unicode i *regex (na razie jako opt-in, później jako opt-out); i dać możliwość podczas kompilacji zdecydowania,
    czy konsumentowi zależy na determinizmie, czy zmniejszeniu zależności od innych bibliotek”. Skutki:
    - etap 3 rusza na `regexp` z Go przez tłumaczenie składni XSD/XPath (wzór: `goxsdgo/internal/regex`, przenosimy
      świadomie), a tablice znaków bierze z pakietu `unicode`; oba za wąską warstwą wewnętrzną;
    - wybór wariantu przy kompilacji: znaczniki budowania (`-tags`); binarka linkuje tylko wybrany wariant, ale
      `go.mod` wymienia oba moduły, gdy powstaną (odstępstwo od „jedyna zależność: goxmlgo” do zapisania w ADR);
    - w wariancie na `regexp` wzorzec z odwołaniem wstecznym daje błąd `xpath3-unsupported` (RE2 ich nie ma);
      przypadki QT3, które tego wymagają, trafiają do `known.tsv` z tą przyczyną;
    - `goregexgo` i `gounicodego` to osobne repozytoria rodziny; kiedy je założyć i w jakim zakresie, do ustalenia
      z właścicielem (osobne sesje). **Do zapisania w ADR przy starcie etapu 3.**
14. **Metody serializacji `html` i `xhtml`** (2026-12-14, etap 4, ADR 0005 pkt 17): `fn:serialize` ma metody
    `xml`, `text`, `json` i `adaptive`; `html` i `xhtml` dają na razie `SEPM0016`. Dopisać je tutaj przed wydaniem
    (ADR 0001 pkt 5 mówi o serializacji „w zakresie `fn:serialize`”, a goxslt3go będzie ich potrzebować dla
    `xsl:output`), czy zostawić do goxslt3go? Propozycja: tutaj, na początku etapu 5, bo to ta sama funkcja.
    *(2026-12-14, właściciel: „zgoda”: dopisujemy tutaj, przed etapem 5. Zamknięte.)*
15. **Encje zewnętrzne w `parse-xml` jako opcja** (2026-12-14, właściciel przy przyjęciu ADR 0005: „parse-xml
    czytające [encje] zewnętrzne można by wprowadzić jako opt-in”). Domyślnie zostaje błąd `FODC0006`. Do
    ustalenia kształt: funkcja wywołującego, która daje oktety encji o danym URI (jak `EvalOptions.Text`), co
    wymaga też takiej możliwości w czytniku goxmlgo (prośba do jego sesji).
    *(2026-12-15, właściciel: „przyjmuję rekomendacje”, odpowiedź przekazana przez sesję XSLT: po v0.1.0, w kształcie
    opisanym wyżej; domyślnie zostaje `FODC0006`. ADR 0005, dopisek na końcu. Zamknięte.)*
16. **Zależność od goregexgo** (2026-12-14, ADR 0006 pkt 3): wariant silnika za znacznikiem `goregexgo` buduje
    się dziś tylko w przestrzeni roboczej Go z kopią `../goregexgo`; `go.mod` go nie wymienia. Zostawić tak do
    pierwszego tagu goregexgo (propozycja), czy dodać `require` z pseudowersją już teraz?
    **Rozstrzygnięte 2026-12-15:** właściciel zgodził się, żeby wpis w `go.mod` został.
    **Stan 2026-12-15:** goregexgo wydało v0.1.0 i `go.mod` wymaga tego tagu (ADR 0006 pkt 3, „Zmiana
    2026-12-15”); bez `require` nie działał `go mod vendor` ani `fuzzboard submit`.
17. **Budżet pamięci jednego obliczenia** (2026-12-15, ADR 0008 pkt 4): przy wartościach domyślnych czas jest
    ograniczony do ok. 1,5 s, ale sterta sięga 0,3 GB dla sekwencji miliona liczb i 0,9 GB dla `map:merge`
    miliona map. Warianty: (a) zostawić wartości domyślne i opisać niższe dla niezaufanych wyrażeń (stan
    obecny, propozycja); (b) obniżyć domyślne `MaxSequence` (np. do 100 000; 7 przypadków QT3 już dziś nie
    przechodzi przez limit miliona, byłoby ich więcej); (c) dodać licznik sumy pamięci (`MaxMemory`), co wymaga
    doliczania przy każdej alokacji sekwencji, map i napisów; (d) zmniejszyć wartość atomową (dziś ok. 72 bajty
    plus interfejs), co obniża pamięć kilkukrotnie, ale jest dużą zmianą modelu.
    *(2026-12-15, właściciel: „przyjmuję rekomendacje”, odpowiedź przekazana przez sesję XSLT: wariant (a) na v0.1.0;
    wariant (c) `MaxMemory` do rozważenia po v0.1.0, bo bezpieczeństwo to pierwszy priorytet rodziny. ADR 0008
    pkt 4. Zamknięte.)*
    *(2026-12-18: wariant (c) zrobiony w etapie 9, ADR 0011: `EvalOptions.MaxMemory`, domyślnie bez limitu.)*
18. **Wersja Unicode przy nowszym Go** (2026-12-15): po upublicznieniu CI ruszyło pierwszy raz i pokazało, że Go
    „stable” ma Unicode 17.0.0, a nasze tablice (normalizacja w `internal/xnorm`, bloki w `internal/xregex`) są
    z 15.0.0, jak Go 1.26. Testy wersji wymagały równości i padały. Zmienione przez Claude'a: tablice przypięte do
    wersji Unicode z Go 1.26 (wersja z `go.mod`), a test tylko odnotowuje różnicę. Skutek: normalizacja i bloki nie
    zależą od wersji Go, ale kategorie znaków (`\p{L}`, wielkość liter) pochodzą z pakietu `unicode` i przy nowszym
    Go są z nowszego Unicode. Do decyzji: (a) zostawić tak, (b) przejść w całości na własne tablice (`gounicodego`,
    pkt 13), żeby wynik nie zależał od wersji Go.
    *(2026-12-15, właściciel: „przyjmuję rekomendacje”, odpowiedź przekazana przez sesję XSLT: wariant (a); pełny
    determinizm przyjdzie z `gounicodego` (pkt 12). ADR 0009. Zamknięte.)*
