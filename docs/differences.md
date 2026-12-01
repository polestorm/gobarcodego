# Różnice względem koderów i dekoderów odniesienia

Każdy symbol większy niż u najlepszego kodera odniesienia (K2) i każda rozbieżność odczytu (K1) ma wpis: dane, nasz
wynik, wynik odniesienia, przyczyna, kto ma rację.

| Dane | `gobarcodego` | Odniesienie | Uzasadnienie |
|---|---|---|---|
| QR, tekst UTF-8 spoza ASCII | nagłówek ECI 26 (12 bitów); czasem wersja o 1 większa | libqrencode: bez nagłówka | czytnik nie musi zgadywać kodowania; decyzja w ADR 0002, pytanie 8 |
| QR, tekst japoński w UTF-8 | tryb bajtowy, 24 bity na znak | zxing-cpp: zamiana na Shift JIS i tryb kanji, 13 bitów na znak | symbol odniesienia niesie inne bajty niż podane; ADR 0002, pytanie 7 |
| Data Matrix 16×48, próbka 95865 (ziarno 1), PNG w skali 4 | symbol poprawny: czyta go zxing-cpp, a libdmtx w skalach 3, 5, 6, 8 oraz w skali 4 z `-q 10` albo `-S 2` | libdmtx 0.7.8 z ustawieniami domyślnymi w skali 4: 4 przypadkowe bajty | lokalizator dekodera bierze fragment symbolu za mały symbol; pytanie 6 |
| Code 128, 31 cyfr, próbka 65500 (ziarno 1) | symbol poprawny: czyta go zbar, a zxing-cpp z `-formats "Code 128"` | zxing-cpp 3.2.0 z szukaniem wszystkich symbolik: EAN-13 „1140057027014” | fałszywe wskazanie dekodera; tak samo czyta symbol własnego kodera zxing-cpp dla tych danych |
| PDF417, krótkie dane z bajtami spoza ASCII (tekst UTF-8; w pełnym pomiarze z 2026-12-01 także 5 próbek binarnych i 3 mieszane na 100 000) | bajty bez zmian, nagłówek ECI 26 | ZXingWriter: zamiana na inne kodowanie znaków, mniej słów danych | symbol odniesienia niesie inne bajty niż podane; ADR 0006 |
| PDF417, wymuszona liczba kolumn, w której dane się nie mieszczą | błąd `too-large` | ZXingWriter: po cichu więcej kolumn | wymuszona opcja jest dotrzymywana; ADR 0006, pkt 5 |
