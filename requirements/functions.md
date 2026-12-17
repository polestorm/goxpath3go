# Wymagania: funkcje i operatory

Status: przyjęte

Źródło: XPath and XQuery Functions and Operators 3.1, rekomendacja W3C z 21 marca 2017. Przyjęte 2026-12-14
(etap 1). Numery w nawiasach to rozdziały rekomendacji. Daty, czas trwania i formatowanie
(rozdz. 8–9, 4.6–4.7; `FO-011`…`FO-015`) doszły w etapie 2; wyrażenia regularne (5.6; `FO-016`) w etapie 3; JSON, zasoby tekstowe, `parse-xml`, normalizacja
i serializacja (`FO-017`…`FO-021`) w etapie 4.

| Id | Wymaganie |
|---|---|
| FO-001 | Akcesory, błędy i śledzenie (2–3): `node-name`, `nilled`, `string`, `data`, `base-uri`, `document-uri`, `error`, `trace`. |
| FO-002 | Liczby (4.2–4.5, 4.8): operatory, `abs`, `ceiling`, `floor`, `round`, `round-half-to-even`, `number`, funkcje `math:*`. |
| FO-003 | Napisy (5.2–5.5): `codepoints-to-string`, `string-to-codepoints`, `compare`, `codepoint-equal`, `concat`, `string-join`, `substring`, `string-length`, `normalize-space`, `upper-case`, `lower-case`, `translate`, `contains`, `starts-with`, `ends-with`, `substring-before`, `substring-after`, `contains-token`, `tokenize#1`; kolacje: punktów kodowych, `html-ascii-case-insensitive`, rodzina UCA zastąpiona punktami kodowymi (`fallback=no` daje `FOCH0002`). |
| FO-004 | URI, wartości logiczne i nazwy (6, 7, 10): `resolve-uri`, `encode-for-uri`, `iri-to-uri`, `escape-html-uri`, `true`, `false`, `boolean`, `not`, `QName`, `resolve-QName`, funkcje składników `xs:QName`, `namespace-uri-for-prefix`, `in-scope-prefixes`. |
| FO-005 | Węzły (13): `name`, `local-name`, `namespace-uri`, `lang`, `root`, `path`, `has-children`, `innermost`, `outermost`. |
| FO-006 | Sekwencje (14.1–14.4): `empty`, `exists`, `head`, `tail`, `insert-before`, `remove`, `reverse`, `subsequence`, `unordered`, `distinct-values`, `index-of`, `deep-equal`, `zero-or-one`, `one-or-more`, `exactly-one`, `count`, `avg`, `max`, `min`, `sum`. |
| FO-007 | Identyfikatory i dokumenty (14.5–14.6): `id`, `element-with-id`, `idref`, `generate-id`, `doc`, `doc-available` (przez `EvalOptions.Doc`), `collection` i `uri-collection` (bez kolekcji: `FODC0002`; domyślna pusta na żądanie, API-011), `environment-variable` (bez zmiennych), `random-number-generator` (powtarzalny). |
| FO-008 | Kontekst (15): `position`, `last`, `static-base-uri`, `default-collation`, `default-language`. |
| FO-009 | Funkcje wyższego rzędu (16): `function-lookup`, `function-name`, `function-arity`, `for-each`, `filter`, `fold-left`, `fold-right`, `for-each-pair`, `sort`, `apply`. |
| FO-010 | Mapy i tablice (17.1, 17.3): wszystkie funkcje `map:*` i `array:*`; mapa zachowuje kolejność dodania kluczy, więc wynik jest powtarzalny. |
| FO-011 | Porównania i arytmetyka dat i czasu trwania (8.2–8.4, 9.4, 9.7): porównanie chwil ze strefą domyślną, równość i porządek czasu trwania, różnica dat, data ± czas trwania, czas trwania × i ÷ liczba, iloraz czasów trwania; `min`, `max`, `sum`, `avg`, `distinct-values`, `deep-equal` na tych typach; `FODT0001`, `FODT0002`, `FOCA0005`. |
| FO-012 | Funkcje dat (8.3, 9.3, 9.5–9.6, 9.9, 15.1): składniki czasu trwania, daty i czasu, `dateTime`, `adjust-*-to-timezone` (`FODT0003`), `current-dateTime`, `current-date`, `current-time`, `implicit-timezone`, `parse-ietf-date` (`FORG0010`). |
| FO-013 | `format-integer` (4.6): wzorzec cyfr dowolnej rodziny z separatorami grup, litery, liczby rzymskie, słowa i liczebniki porządkowe po angielsku i po polsku; zły obraz daje `FODF1310`. |
| FO-014 | `format-number` (4.7): obraz z częścią dla liczb ujemnych, grupowanie, procent i promil, wykładnik, zaokrąglanie do parzystej; formaty dziesiętne z kontekstu statycznego po nazwie (`FODF1280`); zły obraz daje `FODF1310`. |
| FO-015 | `format-date`, `format-dateTime`, `format-time` (9.8): wszystkie składniki obrazu, modyfikatory prezentacji i szerokości, strefy (liczbowo, wojskowo, z nazwą), języki `en` i `pl`, kalendarze `AD` i `ISO`; `FOFD1340` dla złego obrazu, `FOFD1350` dla składnika, którego wartość nie ma. |
| FO-016 | Wyrażenia regularne (5.6): `matches`, `replace`, `tokenize`, `analyze-string` ze składnią XML Schema i rozszerzeniami XPath (kotwice, liczniki leniwe, grupy przechwytujące i `(?:)`), flagami `s`, `m`, `i`, `x`, `q`, kategoriami i blokami Unicode; `FORX0001`…`FORX0004`. Odwołania wsteczne daje `xpath3-regex-back-reference` (ADR 0004). |
| FO-017 | JSON (17.4–17.5): `parse-json`, `json-doc`, `json-to-xml`, `xml-to-json` z opcjami `liberal`, `duplicates`, `escape`, `fallback`, `validate`, `indent`; `FOJS0001`…`FOJS0007`; zagnieżdżenie do 512 poziomów (ADR 0005). |
| FO-018 | Zasoby tekstowe (14.6.5–14.6.7): `unparsed-text`, `unparsed-text-lines`, `unparsed-text-available` z kodowaniami UTF-8, UTF-16, ISO-8859-1 i US-ASCII; `FOUT1170`, `FOUT1190`, `FOUT1200`; ten sam zasób jest w jednym obliczeniu czytany raz. |
| FO-019 | `parse-xml` i `parse-xml-fragment` (14.7.1–14.7.2): dokument z bazowym URI z kontekstu statycznego i bez `document-uri`; fragment z deklaracją tekstu i tekstem pod korzeniem; `FODC0006`. |
| FO-020 | `normalize-unicode` (5.4.6) w postaciach NFC, NFD, NFKC, NFKD (`FOCH0003` dla innych) i `collation-key` (5.3.8). |
| FO-021 | `serialize` (14.7.3, Serialization 3.1): metody `xml`, `text`, `json`, `adaptive`; parametry z mapy i z elementu `output:serialization-parameters`; normalizacja sekwencji, deklaracja XML, doctype, sekcje CDATA, wcięcia, mapy znaków, normalizacja Unicode, odwiązywanie prefiksów; błędy `SENR0001`, `SEPM*`, `SERE*`, `SESU*` (ADR 0005). |
| FO-022 | `serialize` z metodami `html` i `xhtml` (Serialization 3.1, rozdz. 6 i 7): elementy puste, atrybuty logiczne, `script` i `style` bez ucieczek, wyspy XML, normalizacja prefiksów i `<!DOCTYPE html>` dla HTML5, element `meta` z typem treści, ucieczki w atrybutach z URI, wcięcia poza elementami w tekście; `SERE0014`, `SERE0015`, `SESU0013`. |
