# Różnice względem koderów i dekoderów odniesienia

Każdy symbol większy niż u najlepszego kodera odniesienia (K2) i każda rozbieżność odczytu (K1) ma wpis: dane, nasz
wynik, wynik odniesienia, przyczyna, kto ma rację.

| Dane | `gobarcodego` | Odniesienie | Uzasadnienie |
|---|---|---|---|
| QR, tekst UTF-8 spoza ASCII | nagłówek ECI 26 (12 bitów); czasem wersja o 1 większa | libqrencode: bez nagłówka | czytnik nie musi zgadywać kodowania; decyzja w ADR 0002, pytanie 8 |
| QR, tekst japoński w UTF-8 | tryb bajtowy, 24 bity na znak | zxing-cpp: zamiana na Shift JIS i tryb kanji, 13 bitów na znak | symbol odniesienia niesie inne bajty niż podane; ADR 0002, pytanie 7 |
