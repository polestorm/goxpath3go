# Wymagania: funkcje i operatory

Status: przyjęte

Źródło: XPath and XQuery Functions and Operators 3.1, rekomendacja W3C z 21 marca 2017. Przyjęte 2026-12-14
(etap 1). Numery w nawiasach to rozdziały rekomendacji. Daty i czas trwania (rozdz. 8–9), wyrażenia regularne
(5.6), formatowanie (4.6–4.7, 9.8), JSON (17.4–17.5) i serializacja to etapy 2–4.

| Id | Wymaganie |
|---|---|
| FO-001 | Akcesory, błędy i śledzenie (2–3): `node-name`, `nilled`, `string`, `data`, `base-uri`, `document-uri`, `error`, `trace`. |
| FO-002 | Liczby (4.2–4.5, 4.8): operatory, `abs`, `ceiling`, `floor`, `round`, `round-half-to-even`, `number`, funkcje `math:*`. |
| FO-003 | Napisy (5.2–5.5): `codepoints-to-string`, `string-to-codepoints`, `compare`, `codepoint-equal`, `concat`, `string-join`, `substring`, `string-length`, `normalize-space`, `upper-case`, `lower-case`, `translate`, `contains`, `starts-with`, `ends-with`, `substring-before`, `substring-after`, `contains-token`, `tokenize#1`; kolacje: punktów kodowych, `html-ascii-case-insensitive`, rodzina UCA zastąpiona punktami kodowymi (`fallback=no` daje `FOCH0002`). |
| FO-004 | URI, wartości logiczne i nazwy (6, 7, 10): `resolve-uri`, `encode-for-uri`, `iri-to-uri`, `escape-html-uri`, `true`, `false`, `boolean`, `not`, `QName`, `resolve-QName`, funkcje składników `xs:QName`, `namespace-uri-for-prefix`, `in-scope-prefixes`. |
| FO-005 | Węzły (13): `name`, `local-name`, `namespace-uri`, `lang`, `root`, `path`, `has-children`, `innermost`, `outermost`. |
| FO-006 | Sekwencje (14.1–14.4): `empty`, `exists`, `head`, `tail`, `insert-before`, `remove`, `reverse`, `subsequence`, `unordered`, `distinct-values`, `index-of`, `deep-equal`, `zero-or-one`, `one-or-more`, `exactly-one`, `count`, `avg`, `max`, `min`, `sum`. |
| FO-007 | Identyfikatory i dokumenty (14.5–14.6): `id`, `element-with-id`, `idref`, `generate-id`, `doc`, `doc-available` (przez `EvalOptions.Doc`), `collection` i `uri-collection` (bez kolekcji: `FODC0002`), `environment-variable` (bez zmiennych), `random-number-generator` (powtarzalny). |
| FO-008 | Kontekst (15): `position`, `last`, `static-base-uri`, `default-collation`, `default-language`. |
| FO-009 | Funkcje wyższego rzędu (16): `function-lookup`, `function-name`, `function-arity`, `for-each`, `filter`, `fold-left`, `fold-right`, `for-each-pair`, `sort`, `apply`. |
| FO-010 | Mapy i tablice (17.1, 17.3): wszystkie funkcje `map:*` i `array:*`; mapa zachowuje kolejność dodania kluczy, więc wynik jest powtarzalny. |
