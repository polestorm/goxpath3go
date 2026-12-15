# Wymagania: model danych

Status: przyjęte

Źródło: XQuery and XPath Data Model 3.1; ADR 0001, pkt 3. `XDM-001`…`XDM-007` przeniesione z goxpathgo
(`MOD-001`…`MOD-007`) razem z kodem i testami. Przyjęte 2026-12-14 (etap 1).

| Id | Wymaganie |
|---|---|
| XDM-001 | `Parse` i `ReadDocument` budują model wprost z tokenów `goxmlgo/xmlreader`, bez drzewa pośredniego; numer porządku dokumentu powstaje przy dopisaniu węzła. Wynik jest równy modelowi zbudowanemu przez `FromTree` z tego samego dokumentu. Błąd czytnika jest opakowany w `xpath3-document` i dostępny przez `errors.As`. |
| XDM-002 | `Builder` buduje dokument węzeł po węźle, tylko dopisując na końcu: tekst w kawałkach staje się jednym węzłem, pusty tekst nie tworzy węzła, atrybut o tej samej nazwie zastępuje poprzedni, atrybut i deklaracja przestrzeni nazw po dzieciach albo poza elementem dają `xpath3-build` bez zepsucia budowy; `Copy` kopiuje węzeł z innego dokumentu razem z przestrzeniami nazw w zasięgu. |
| XDM-003 | `FromTree` buduje model z drzewa `goxmlgo/xmltree`; każdy węzeł prowadzi do węzła źródłowego (`Node.Source`). |
| XDM-004 | Węzeł ma pola nieeksportowane; metody zwracające wycinki dają kopie. Gotowy dokument można czytać z wielu gorutyn. |
| XDM-005 | `Before`, `Same` i `SortUnique` realizują porządek dokumentu, także dla węzłów przestrzeni nazw tworzonych na żądanie; węzły różnych dokumentów porządkuje `Sequence`, a przy równym kolejność utworzenia dokumentów. |
| XDM-006 | `LookupNamespace` i `InScopeNamespaces` dają przestrzenie nazw w zasięgu elementu; `*Node` jest `NamespaceResolver` dla kompilacji wyrażeń zapisanych w dokumencie. |
| XDM-007 | Identyfikatory dla `fn:id` i `ElementByID`: atrybuty typu ID z DTD, `xml:id` i nazwy z `ParseOptions.IDAttributes`; przy powtórzeniu wygrywa pierwszy element. |
| XDM-008 | Wartości atomowe (`Atomic`) typów wbudowanych XML Schema poza datami i czasem trwania (etap 2): postać kanoniczna (`String`), rzutowanie (`Cast`) według tabeli F&O 19.1, hierarchia typów (`Type.DerivesFrom`); węzeł bez schematu ma wartość typowaną `xs:untypedAtomic`. |
| XDM-009 | Wartości dat, czasu i czasu trwania (etap 2, ADR 0003): `xs:dateTime`, `xs:dateTimeStamp`, `xs:date`, `xs:time`, typy `xs:g*`, `xs:duration`, `xs:yearMonthDuration`, `xs:dayTimeDuration`; zapis leksykalny z XSD 1.1 (rok `0000`, `24:00:00`), postać kanoniczna, rzutowania według tabeli F&O 19.1; precyzja mikrosekundy, lata od −250 000 do 250 000 (`FODT0001`). |
| XDM-010 | `BuildOptions.ElementRoot` daje drzewo bez węzła dokumentu: korzeniem jest jedyny element najwyższego poziomu, bez rodzica; `/` jest w nim błędem `XPDY0050`, osie nie wychodzą poza element (XSD 1.1 część 1 §3.12.4 i §3.13.4.1, ADR 0007). |
| XDM-011 | Wywołujący może nadać elementowi i atrybutowi adnotację typu i wartość typowaną (`Builder.SetElementType`, `SetAttributeType`, `NodeType`): atomizacja, `fn:data`, `fn:nilled` i testy `element(*, T)`, `attribute(*, T)` ich używają; element o zawartości tylko elementowej daje przy atomizacji `FOTY0012`; drzewo bez typów zachowuje się jak dotąd (ADR 0007). |
