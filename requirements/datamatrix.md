# Data Matrix ECC 200

Pakiet `datamatrix`. Źródła publiczne: opis Data Matrix w Wikipedii (https://en.wikipedia.org/wiki/Data_Matrix,
dalej „Wikipedia”: tabela słów kodowych, pakowanie C40/Text/X12, EDIFACT, nagłówek i maskowanie Base 256,
przykład „Wikipedia” ze wszystkimi 24 słowami symbolu 16×16), GS1 General Specifications („GS1 DataMatrix”:
FNC1 na pierwszej pozycji i jako separator, tabela rozmiarów symboli) oraz pomiary dekoderami i koderami
odniesienia (`docs/testing.md`). Wybory, których nie rozstrzyga źródło publiczne, są w
`docs/adr/0003-datamatrix.md`.

| Id | Wymaganie | Źródło |
|---|---|---|
| DM-001 | Koder zna 24 rozmiary kwadratowe (10×10…144×144) i 6 prostokątnych (8×18…16×48); w każdym liczba słów danych i korekcji daje razem liczbę pełnych ósemek modułów macierzy danych, a słowa korekcji dzielą się równo na bloki. Strefa ciszy to 1 moduł z każdej strony. | GS1 General Specifications, „GS1 DataMatrix” (tabela atrybutów) |
| DM-002 | Każdy region danych ma obramowanie: lewa kolumna i dolny wiersz ciemne, górny wiersz i prawa kolumna na przemian; prawy górny moduł regionu jest jasny. | Wikipedia; GS1 General Specifications |
| DM-003 | Rozmieszczenie: każdy moduł macierzy danych należy do dokładnie jednego bitu jednego słowa albo do stałego wzorca w prawym dolnym rogu (gdy liczba modułów daje resztę 4 z dzielenia przez 8); każde słowo ma 8 modułów. Symbole koderów odniesienia są odczytywane przez własny dekoder. | Wikipedia (opis układu); pomiar koderami odniesienia |
| DM-004 | Kodowanie ASCII: znak + 1, para cyfr jako 130 + wartość, znak ≥ 128 jako 235 i znak − 127. Publiczne przykłady „123456” i „Wikipedia” (wszystkie 24 słowa symbolu) odtworzone co do słowa. | Wikipedia |
| DM-005 | Kodowania C40, Text i X12: trzy wartości w dwóch słowach (1600·C1 + 40·C2 + C3 + 1), zestawy podstawowe i przesunięcia 1–3, znaki ≥ 128 przez przesunięcie górne; powrót do ASCII słowem 254. | Wikipedia |
| DM-006 | Kodowanie EDIFACT: znaki 32–94 jako wartości 6-bitowe, cztery w trzech słowach, wartość 31 kończy kodowanie, a ASCII zaczyna się od następnego słowa. | Wikipedia |
| DM-007 | Kodowanie Base 256: słowo 231, długość w jednym słowie (1–249) albo w dwóch, wszystkie słowa po 231 zamaskowane ciągiem (149·n) mod 255 + 1 według pozycji n. | Wikipedia |
| DM-008 | Wypełnienie: pierwsze słowo 129, kolejne 129 + (149·n) mod 253 + 1 (z zawinięciem ponad 254) według pozycji n. Publiczny przykład „Wikipedia” (129, 251, 147) odtworzony. | Wikipedia (przykład); ADR 0003 |
| DM-009 | Reguły końca symbolu: C40, Text, X12 i EDIFACT nie potrzebują słowa powrotu, gdy kończą się równo z symbolem; ostatni znak albo ostatnia para cyfr po pełnej trójce mogą być zapisane w ASCII bez słowa powrotu, gdy zostało jedno słowo (gdy danych już nie ma, to słowo jest słowem powrotu 254); dwie ostatnie wartości C40/Text dopełnia przesunięcie 0; po pełnej czwórce EDIFACT ostatnie jedno lub dwa słowa symbolu są czytane jako ASCII; Base 256 do końca symbolu może mieć długość 0. | ADR 0003; pomiar dekoderami |
| DM-010 | Wybór kodowań daje najmniejszy możliwy symbol: zgodność z pełnym przeglądem przypisań kodowań do znaków na krótkich danych. | ADR 0003 |
| DM-011 | Koder wybiera najmniejszy symbol żądanego kształtu (kwadrat, prostokąt, dowolny), w którym dane się mieszczą, albo rozmiar wymuszony; dane ponad pojemność dają błąd `too-large`. | ADR 0003 |
| DM-012 | Każdy blok dostaje słowa korekcji Reeda–Solomona, słowo danych i należy do bloku i mod liczba bloków, a słowo korekcji j do bloku j mod liczba bloków (także w 144×144, gdzie bloki danych mają różną długość); własny dekoder odczytuje dane w każdym rozmiarze. | ADR 0003; pomiar dekoderami |
| DM-013 | GS1 DataMatrix: słowo FNC1 (232) na pierwszej pozycji; separator GS w danych jest zapisany jako FNC1 (232 w ASCII, przesunięcie 2 i wartość 27 w C40 i Text). | GS1 General Specifications, „GS1 DataMatrix” |
| DM-014 | Opcje spoza zakresu (kształt, rozmiar spoza tabeli) dają błąd `invalid-option`; błędy mają typ `*barcode.Error` ze stałym kodem. | ADR 0003 |
| DM-015 | Dowolne dane i opcje dają symbol odczytywany przez własny dekoder do tych samych danych albo jawny błąd; koder nie panikuje. | ADR 0001, K5 |
