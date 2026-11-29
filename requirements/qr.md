# QR Code Model 2

Pakiet `qr`. Źródła publiczne: opis budowy QR krok po kroku (https://www.thonky.com/qr-code-tutorial/, dalej
„thonky”: analiza danych, kodowanie trybów, tabela bloków korekcji, układ modułów, maski, informacja o formacie
i wersji), GS1 General Specifications (GS1 QR Code: FNC1 na pierwszej pozycji, znak % jako separator w trybie
alfanumerycznym) oraz pomiary dekoderami (`docs/testing.md`). Wybory, których nie rozstrzyga źródło publiczne,
są w `docs/adr/0002-qr.md`.

| Id | Wymaganie | Źródło |
|---|---|---|
| QR-001 | Symbol wersji v (1–40) ma bok 17 + 4v modułów i strefę ciszy 4 moduły z każdej strony. | thonky, „Module Placement” |
| QR-002 | Wzorce funkcyjne: trzy wzorce wyszukiwania 7×7 z separatorami, taktowanie w wierszu 6 i kolumnie 6, wzorce wyrównania 5×5 w położeniach z publicznej tabeli (bez trzech rogów), ciemny moduł w kolumnie 8 i wierszu 4v + 9. | thonky, „Module Placement”, „Alignment Pattern Locations” |
| QR-003 | Liczba słów symbolu wynika z liczby wolnych modułów; liczba słów danych dla wersji i poziomu zgadza się z publiczną tabelą pojemności. | thonky, „Error Correction Table” |
| QR-004 | Tryby numeryczny (3 cyfry w 10 bitach, 2 w 7, 1 w 4), alfanumeryczny (2 znaki w 11 bitach, 1 w 6) i bajtowy są zapisane ze wskaźnikiem trybu i licznikiem o długości zależnej od grupy wersji; po danych terminator, zera do granicy słowa i słowa 236, 17. Publiczne przykłady „HELLO WORLD” 1-M i „01234567” 1-M odtworzone co do słowa. | thonky, „Data Encoding” |
| QR-005 | Podział na segmenty daje najmniejszą możliwą liczbę bitów dla danej grupy wersji (zgodność z pełnym przeglądem podziałów na krótkich danych). | ADR 0002 |
| QR-006 | Koder wybiera najmniejszą wersję, w której dane się mieszczą; dane ponad pojemność wersji 40 (albo wersji wymuszonej) dają błąd `too-large`. Pojemności graniczne wersji 40 zgodne z publiczną tabelą. | thonky, „Character Capacities” |
| QR-007 | Słowa danych są dzielone na bloki (krótsze pierwsze), każdy blok dostaje słowa korekcji Reeda–Solomona, a słowa są przeplatane; własny dekoder odczytuje dane dla każdej wersji i każdego poziomu. | thonky, „Structure Final Message” |
| QR-008 | Bity są rozmieszczane parami kolumn od prawej, na przemian w górę i w dół, z pominięciem modułów funkcyjnych; każda z ośmiu masek działa według swojego wzoru i tylko na moduły danych. | thonky, „Module Placement”, „Mask Patterns” |
| QR-009 | Bez wymuszenia koder wybiera maskę o najniższej ocenie karnej (cztery reguły; w regule 3 układ 1:1:3:1:1 z czterema jasnymi modułami po którejkolwiek stronie liczy się raz, a obszar poza krawędzią symbolu jest jasny), przy remisie o najniższym numerze. Wybór zgadza się z koderem odniesienia zxing-cpp. | thonky, „Data Masking” |
| QR-010 | Informacja o formacie (poziom i maska) jest zapisana w obu kopiach, informacja o wersji (wersje 7–40) w obu blokach. | thonky, „Format and Version Information” |
| QR-011 | Nagłówek ECI: automatycznie UTF-8 (26) dla danych spoza ASCII będących poprawnym UTF-8, w pozostałych przypadkach brak; numer wymuszony opcją jest zapisany w 1, 2 albo 3 bajtach. | ADR 0002 |
| QR-012 | GS1 QR: wskaźnik FNC1 na pierwszej pozycji przed danymi; separator GS jest zapisany jako % w trybie alfanumerycznym i jako bajt 0x1D w bajtowym, a znak % w trybie alfanumerycznym jako %%. | GS1 General Specifications, „GS1 QR Code” |
| QR-013 | Z opcją `ShiftJIS` znaki dwubajtowe z zakresów 0x8140–0x9FFC i 0xE040–0xEBBF mogą być zapisane w trybie kanji (13 bitów na znak); para bajtów znaku nie jest rozdzielana. Publiczny przykład wartości 13-bitowych odtworzony. | thonky, „Kanji Mode Encoding” |
| QR-014 | Opcje spoza zakresu i sprzeczne dają błąd `invalid-option`; błędy mają typ `*barcode.Error` ze stałym kodem. | ADR 0002 |
| QR-015 | Dowolne dane i opcje dają symbol odczytywany przez własny dekoder do tych samych danych albo jawny błąd; koder nie panikuje. | ADR 0001, K5 |
| QR-016 | Wybór maski liczony na wierszach i kolumnach spakowanych w bity daje dla każdej wersji, poziomu i maski tę samą ocenę karną i tę samą maskę, co prosty zapis moduł po module. | ADR 0002 |
