# GS1: identyfikatory zastosowania, FNC1, cyfry kontrolne

Pakiet `gs1`. Źródła publiczne: GS1 General Specifications (identyfikatory zastosowania, długości z góry
określone, zestawy znaków 82 i 39, cyfra kontrolna, zapis do odczytu przez człowieka) oraz GS1 Barcode Syntax
Dictionary (tabela identyfikatorów w postaci czytelnej dla programu; `internal/gs1table/README.md`). Zakres
i wybory własne: `docs/adr/0005-gs1.md`.

| Id | Wymaganie | Źródło |
|---|---|---|
| GS1-001 | Tabela identyfikatorów jest wytworzona ze słownika o przypiętej sumie kontrolnej; każdy wpis ma identyfikator 2–4 cyfr albo zakres, składniki wartości i tytuł; żaden identyfikator nie jest początkiem innego. | GS1 Barcode Syntax Dictionary |
| GS1-002 | Identyfikatory o długości z góry określonej (bez FNC1) to dokładnie te, których dwie pierwsze cyfry są w tabeli GS1: 00–04, 11–20, 31–36, 41; długość ich wartości jest stała i zgodna z tą tabelą. | GS1 General Specifications, „Element strings with predefined length” |
| GS1-003 | Zapis z nawiasami jest zamieniany na dane kodera: identyfikator i wartość bez nawiasów, znak GS po każdym elemencie, którego identyfikator wymaga FNC1, chyba że jest ostatni. Nawias otwierający w wartości zapisuje się jako `\(`. | GS1 General Specifications, „GS1 DataMatrix”, „GS1-128” |
| GS1-004 | Wartość elementu jest sprawdzana: długość (stała, zmienna, składniki opcjonalne) i zestaw znaków każdego składnika (cyfry, zestaw 82, zestaw 39, base64url). | GS1 General Specifications; słownik |
| GS1-005 | Cyfra kontrolna GS1 (wagi 3 i 1 od prawej, modulo 10) jest sprawdzana w każdym składniku oznaczonym w słowniku (GTIN, SSCC, GLN i inne klucze) i dostępna jako funkcja; publiczne przykłady odtworzone. | GS1 General Specifications, „Check digit calculations” |
| GS1-006 | Dane kodera są dzielone z powrotem na elementy i zapisywane z nawiasami (napis do wydruku); zamiana w obie strony jest odwracalna. Separator jest wymagany po elemencie zmiennej długości i dopuszczalny po każdym. | GS1 General Specifications, „Human readable interpretation” |
| GS1-007 | Nieznany identyfikator, błąd zapisu z nawiasami, zła długość, znak spoza zestawu, zła cyfra kontrolna, brak elementów i separator na końcu dają błąd `*barcode.Error` z kodem `invalid-data`. | ADR 0005 |
| GS1-008 | Dane z pakietu `gs1` zakodowane jako GS1 DataMatrix, GS1 QR i GS1-128 wracają z własnego dekodera bez zmian; GS1-128 niesie zapis z nawiasami jako napis do wydruku. | ADR 0005 |
