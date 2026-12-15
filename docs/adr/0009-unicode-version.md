# ADR 0009: wersja Unicode i XSD

Status: **przyjęta** przez właściciela 2026-12-15 („przyjmuję rekomendacje”, odpowiedź przekazana przez sesję
XSLT; `open-questions.md` pkt 12 i 18).

## Decyzja

1. **Tablice własne pakietu** (normalizacja w `internal/xnorm`, bloki w `internal/xregex`) są przypięte do wersji
   Unicode z Go podanego w `go.mod` (Go 1.26: Unicode 15.0.0). Testy `TestTablesVersion` i `TestBlocksVersion`
   pilnują tej wersji, a inną wersję w używanym Go tylko odnotowują.
2. **Kategorie znaków i wielkość liter** pochodzą z pakietu `unicode` z Go, więc przy nowszym Go są z nowszego
   Unicode (Go „stable” z 2026-12-15: 17.0.0). Wynik wyrażenia, które od nich zależy, może się różnić między
   wersjami Go.
3. **Pełny determinizm da osobna biblioteka `gounicodego`**, wybierana przy kompilacji tak jak goregexgo (opt-in,
   pkt 13 pytań otwartych). Powstaje po v0.1.0 i nie blokuje wydania.
4. **Typy wbudowane są według XSD 1.1.**

Przy podniesieniu wersji Go w `go.mod` tablice generuje się od nowa (`gentables.go`) i zmienia wersję w testach.
