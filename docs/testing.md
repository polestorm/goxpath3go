# Pomiary

Datowane pomiary szybkości i limitów. Każda liczba ma datę, commit i sposób pomiaru.

Stan 2026-12-14: **żadnego pomiaru szybkości ani pamięci jeszcze nie ma.** Wartości domyślne limitów (ADR 0002,
pkt 6) są tymczasowe i nie pochodzą z pomiaru; wyznaczy je etap 5 (budżet czasu i pamięci jednego obliczenia,
wzór: goxpathgo ADR 0004). Jedyna liczba, jaką mamy: cały zestaw QT3 (20 974 uruchomione przypadki) przechodzi
przez `tools/qt3run` w ok. 0,6 s na Macu właściciela (Apple M4, Go 1.26.6, jeden przebieg, `time`), co mówi tylko
tyle, że żaden przypadek nie trwa długo.
