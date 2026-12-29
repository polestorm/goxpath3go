# goxpath3go — instrukcje dla Claude Code

Projekt: **XPath 3.1 w czystym Go** (model danych XDM 3.1, parser, interpreter, biblioteka funkcji F&O 3.1) na
czytniku i drzewie z `goxmlgo`. Skrót roboczy: *xpath3.

Katalog założony 2026-12-14 w sesji goxsltgo z decyzji właściciela: „utwórz osobny folder pod goxpath3go i zapisz
informacje przydatne do zaplanowania i ruszenia z projektem; w osobnej sesji będę go w wolnej chwili procedował;
kiedy zostanie wykonany i przetestowany, przejdziemy do goxslt3go”. Wcześniej tego dnia ustalone (rozmowa
w goxsltgo): XSLT 2.0/3.0 **nie** rozbudowuje goxsltgo (zostaje procesorem 1.0) i **nie** powstaje osobne *xslt2;
kolejność to najpierw goxpath3go, potem `../goxslt3go` (XSLT 3.0).

**Stan (2026-12-18):** wydane **v0.2.0** (podpisany tag; v0.1.0 z 2026-12-16), etapy 1–8 zrobione (`docs/roadmap.md`). Obsługa XSD 1.1 (ADR 0007: `CompileOptions.Language`,
`BuildOptions.ElementRoot`, `SetElementType`, `SetAttributeType`, `EvaluateBool`, `IsLimit`) jest sprawdzona próbą
w goxsdgo, które jest jej odbiorcą; decyzja właściciela z 2026-12-15: jeden pakiet z opcjami, bez osobnego pakietu
XPath 2.0. Silnik wyrażeń regularnych ma dwa warianty: od 2026-12-17 domyślny goregexgo, a `regexp` z Go za znacznikiem
`stdregexp` (ADR 0010 zmienia ADR 0006; w v0.1.0 było odwrotnie); `go.mod` wymaga goregexgo v0.3.0 (od 2026-12-17,
liniowe `FindAll`). Etap 9 roadmapy w toku: `MaxMemory` zrobione 2026-12-18 (ADR 0011, domyślnie bez limitu), szybsze `//` zrobione 2026-12-18 (XP-014), `[last()]` i zwijanie stałych 2026-12-20 (XP-015, XP-016, ADR 0012), `xs:decimal` na int64 i porównania bez sekwencji (XP-017) 2026-12-27; bez wydania. Stage 10: the API for goxslt3go (functions of the caller, `SequenceType`, `Budget`, `NewMap`, `NewFunction`; ADR 0013) done 2026-12-29, not released; whether to release it together with stage 9 the owner has not decided. Repozytorium publiczne; moduł
`github.com/polestorm/goxpath3go`, pakiet `xpath3`; commit i push na prośbę właściciela. Kampanie fuzzingu wydania
i pomiary: `docs/test-log.md`. Wszystkie pytania z `docs/adr/open-questions.md` są zamknięte; na po v0.1.0 odłożone:
encje zewnętrzne w `parse-xml` (pkt 15), `MaxMemory` (pkt 17), `gounicodego` (pkt 12, ADR 0009). Niezałatwione:
`tools/compare/go.mod` ma `go 1.26.11` (wymaga tego helium), bez decyzji właściciela; wpis w tabeli projektów
`polestorm/README.md` (inne repozytorium).

Zestaw QT3 leży poza gitem: `go -C tools/qt3fetch run . fetch -root ../../testdata/qt3`. Przed zakończeniem pracy
nad kodem: `go test ./xpath3` oraz
`go -C tools/qt3run run . -root ../../testdata/qt3 -known ../../testdata/qt3/known.tsv -check` (oraz to samo z `-xpath20 -known ../../testdata/qt3/known-xpath20.tsv` dla trybu XPath 2.0); po zmianie, która
naprawia albo psuje przypadki, `-update` zamiast `-check`, a nowe liczby trafiają do `docs/test-log.md`
i `docs/results/` (wpisy dopisujemy). `known.tsv` pisze tylko narzędzie.

Pytania do właściciela: `docs/adr/open-questions.md` (pkt 13 wyrażenia
regularne i Unicode: najpierw wersje z Go, własne `goregexgo` i `gounicodego` obok, wybór przy kompilacji). Plan
startowy z sesji goxsltgo: `docs/brief.md` (historyczny).

## Jak pracujemy

- **reguły wspólne rodziny go*go** są w globalnym `~/.claude/CLAUDE.md` i nie są tu powtarzane (układ katalogu,
  README, ROADIE, Go 1.26, podpisane tagi, czysty rodowód, fuzzing poza Makiem właściciela przez `fuzzboard`,
  dziennik testów, porównania z konkurencją);
- priorytety właściciela dla stosu XML: bezpieczeństwo, szybkość, niezależność (własny kod), walidowalność;
  rozmiar na końcu;
- najpierw test, potem kod; commit i push tylko na prośbę właściciela;
- **normy ponad implementacje**: gdy wyrocznia odbiega od rekomendacji W3C, idziemy za rekomendacją i zapisujemy
  różnicę w ADR (tak jak ADR 0003 w goxsltgo i goxpathgo);
- **czysty rodowód**: piszemy z rekomendacji W3C (lista w `docs/provenance.md`); cudzych implementacji XPath 2.0/3.x
  i XQuery **nie czytamy** (lista w `docs/provenance.md`; także katalogów `drivers/` i `tools/` zestawu QT3); wolno je
  uruchamiać jako czarną skrzynkę (wyrocznia);
- kod `../goxmlgo`, `../goxpathgo` i `../goxsltgo` wolno czytać (własny), ale nie edytujemy go stąd: prośby do ich
  sesji.

## Odstępstwa od reguł wspólnych

Brak (na razie).
