# Wymagania

Każde wymaganie ma identyfikator `PREFIKS-nnn`. Testy odwołują się do nich komentarzem `REQ: PREFIKS-nnn`;
`TestRequirementsCovered` (`xpath3/project_test.go`) sprawdza pokrycie w obie strony: każde przyjęte wymaganie ma
test, każde odwołanie wskazuje istniejące wymaganie.

| Prefiks | Plik | Zakres | Status |
|---|---|---|---|
| `XP` | `xpath.md` | XPath 3.1: składnia, obliczanie, typy sekwencji | przyjęte (etap 1) |
| `XDM` | `model.md` | model danych: `Parse`, `Builder`, `FromTree`, własności węzłów, typy atomowe i rzutowanie | przyjęte (etap 1) |
| `FO` | `functions.md` | funkcje i operatory F&O 3.1, według rozdziałów | etap 1 przyjęte; etapy 2–4 do napisania |
| `SAFE` | `safety.md` | limity, anulowanie, brak wejścia i wyjścia | przyjęte (etap 1) |
| `API` | `api.md` | API, kody błędów, dokumentacja, zależności | przyjęte (etap 1) |

Plik ma wiersz `Status: szkic` albo `Status: przyjęte`; dotyczy tabel pod nim, do następnego takiego wiersza.
Test jest wymagany tylko dla wymagań przyjętych. Identyfikator raz przyjęty nie zmienia znaczenia; wymaganie
wycofane zostaje w pliku z dopiskiem.

Źródło wymagań: ADR 0001 i rekomendacje W3C z `docs/provenance.md`; wymaganie podaje numer rozdziału rekomendacji.
Testy jednostkowe pokazują, że wymaganie jest realizowane; szerokość pokrycia rekomendacji mierzy zestaw QT3
(`tools/qt3run`, `testdata/qt3/known.tsv`), a nie te tabele.

Wymagania `XDM-001`…`XDM-007` przyszły z goxpathgo (`requirements/model.md` tamże, `MOD-001`…`MOD-007`, commit
`aed83cc`) razem z kodem modelu i jego testami; `MOD-008` (fragment drzewa wyniku XSLT 1.0) nie został przeniesiony.
