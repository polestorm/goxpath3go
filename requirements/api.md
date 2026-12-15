# Wymagania: API i błędy

Status: przyjęte

Źródło: ADR 0001, pkt 9; ADR 0002. Przyjęte 2026-12-14 (etap 1).

| Id | Wymaganie |
|---|---|
| API-001 | Każde wymaganie przyjęte ma test (`TestRequirementsCovered`). |
| API-002 | Błędy biblioteki to `*Error`: kod W3C albo stały kod `xpath3-*` z `docs/errors.md`; test sprawdza, że każda stała `Code*` jest w katalogu i odwrotnie. Komunikaty po angielsku nie są częścią kontraktu. |
| API-003 | Moduł buduje się z `CGO_ENABLED=0`; zależności to `goxmlgo` i `goregexgo` (to drugie używane tylko w wariancie ze znacznikiem budowania `goregexgo`, ADR 0006); `go.mod` ma `go 1.26`. |
| API-004 | Każdy eksportowany identyfikator ma komentarz dokumentacyjny po angielsku; główna droga użycia ma `Example`. |
| API-006 | Skompilowane wyrażenie można obliczać współbieżnie. |
| API-007 | `EvalOptions.Now` podaje bieżącą chwilę i strefę domyślną; w jednym obliczeniu `current-dateTime()` ma jedną wartość; bez `Now` strefą domyślną jest UTC (ADR 0003). |
| API-008 | `CompileOptions.DecimalFormats` podaje formaty dziesiętne dla `format-number`; format bez nazwy jest zawsze; błędny format to `xpath3-usage` przy `Compile`. |
| API-009 | `EvalOptions.Text` daje zasoby tekstowe (`TextResource`: oktety, kodowanie i typ znane z zewnątrz); bez niej żaden zasób nie jest dostępny. |
| API-010 | `IsLimit(err)` rozpoznaje błędy limitów pakietu (nie anulowanie kontekstu); `EffectiveBoolean` i `Expr.EvaluateBool` dają efektywną wartość logiczną wyniku (FORG0006, gdy jej nie ma). |
