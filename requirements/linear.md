# Symboliki jednowymiarowe

Pakiet `linear`. Źródła publiczne: Wikipedia („Code 128”: tabela wzorów, zestawy A, B, C, suma kontrolna, przykład
„PJJ123C”; „International Article Number”: wzory L, G, R, tabela parzystości pierwszej cyfry; „Universal Product
Code”; „Interleaved 2 of 5”: wzory cyfr, start i stop), GS1 General Specifications (GS1-128: FNC1 po znaku startu
i jako separator; wymiary i strefy ciszy symboli EAN/UPC, ITF-14 i GS1-128; ramka ITF-14; cyfra kontrolna) oraz
pomiary dekoderami (`docs/testing.md`). Wybory własne są w `docs/adr/0004-linear.md`.

| Id | Wymaganie | Źródło |
|---|---|---|
| LIN-001 | Tabela Code 128 ma 106 wzorów po 11 modułów (trzy kreski i trzy przerwy o szerokościach 1–4, łączna szerokość kresek parzysta) oraz znak stopu o 13 modułach; wszystkie wzory są różne. | Wikipedia, „Code 128” |
| LIN-002 | Symbol Code 128: znak startu, dane, znak kontrolny (start + suma wartości ważonych pozycją, modulo 103), stop; strefa ciszy 10 modułów z obu stron. Publiczny przykład „PJJ123C” (znak kontrolny 54) odtworzony. | Wikipedia, „Code 128” |
| LIN-003 | Zestawy A (znaki 0–95), B (32–127) i C (pary cyfr) z przełączaniem i znakiem Shift; liczba znaków symbolu jest najmniejsza możliwa (zgodność z pełnym przeglądem na krótkich danych). Bajty ≥ 128 dają błąd `invalid-data`. | Wikipedia; ADR 0004 |
| LIN-004 | GS1-128: FNC1 zaraz po znaku startu; separator GS w danych jest zapisany jako FNC1. | GS1 General Specifications, „GS1-128” |
| LIN-005 | EAN-13: 95 modułów (znaki ochronne 101, 01010, 101; sześć cyfr L/G według pierwszej cyfry, sześć cyfr R), strefa ciszy 11 modułów z lewej i 7 z prawej. | Wikipedia; GS1 General Specifications |
| LIN-006 | EAN-8: 67 modułów (cztery cyfry L i cztery R), strefa ciszy 7 modułów z obu stron. | Wikipedia; GS1 General Specifications |
| LIN-007 | UPC-A: 95 modułów, układ jak EAN-13 z pierwszą cyfrą 0, strefa ciszy 9 modułów z obu stron. | Wikipedia; GS1 General Specifications |
| LIN-008 | EAN-13, EAN-8, UPC-A i ITF-14 przyjmują cyfry bez cyfry kontrolnej (koder ją dopisuje) albo z nią (koder ją sprawdza); zła cyfra kontrolna, zła długość i znak inny niż cyfra dają błąd `invalid-data`. | GS1 General Specifications (cyfra kontrolna) |
| LIN-009 | ITF-14: 14 cyfr w siedmiu parach (pierwsza cyfra pary w kreskach, druga w przerwach), start 1010 i stop „szeroka kreska, przerwa, kreska”, element szeroki to 3 moduły; strefa ciszy 10 modułów; poziome kreski ramki o grubości 2 modułów nad i pod symbolem, chyba że wyłączone opcją. | Wikipedia, „Interleaved 2 of 5”; GS1 General Specifications, „ITF-14” |
| LIN-010 | Symbol 1D ma wszystkie wiersze kresek jednakowe; wysokość w modułach jest opcją, a domyślna wynika z wymiarów nominalnych GS1. Kreski są zapisane raz (jeden wiersz, `RowHeight` równe wysokości kresek); z ramką ITF-14 wiersz zapisu ma wysokość największego wspólnego dzielnika grubości ramki i wysokości kresek. Symbol niesie napis do wydruku (HRI): cyfry z cyfrą kontrolną dla EAN, UPC i ITF-14, dane dla Code 128. | GS1 General Specifications (wymiary symboli); ADR 0004, ADR 0008 |
| LIN-011 | Opcje spoza zakresu dają błąd `invalid-option`, dane puste albo niemożliwe do zapisania `invalid-data`, dane za długie `too-large`; błędy mają typ `*barcode.Error`. | ADR 0004 |
| LIN-012 | Dowolne dane i opcje dają symbol odczytywany przez własny dekoder do tych samych danych albo jawny błąd; koder nie panikuje. | ADR 0001, K5 |
