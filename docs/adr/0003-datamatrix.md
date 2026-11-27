# 0003 Data Matrix: opcje, wybór kodowań, reguły końca symbolu, bloki 144×144

Status: przyjęta (robocza) · 2026-11-27

## Kontekst

Etap 3. Źródła publiczne (Wikipedia, GS1 General Specifications) opisują słowa kodowe, pakowanie kodowań
i rozmiary, ale nie rozstrzygają szczegółów końca symbolu ani podziału na bloki w 144×144; tekstu ISO/IEC 16022
nie mamy. Te szczegóły ustaliliśmy pomiarem: dekoderami zewnętrznymi (zxing-cpp, libdmtx) na naszych symbolach
i własnym dekoderem (`internal/verify`) na symbolach koderów odniesienia (dmtxwrite, ZXingWriter), czytanych
z obrazu jako czarna skrzynka (`TestVerifyReadsReferenceDataMatrix` w `tools/compare`).

## Decyzja

1. **Opcje** (`datamatrix.Options`): wartość zerowa to najmniejszy kwadrat. `Shape`: `ShapeSquare`,
   `ShapeRectangle` (tylko 6 prostokątów, najwyżej 49 słów danych) albo `ShapeAny` (najmniejsze pole, przy remisie
   kwadrat). `Rows` i `Columns` wymuszają jeden z 30 rozmiarów i mają pierwszeństwo przed `Shape`. `GS1` dopisuje
   FNC1 na pierwszej pozycji i zapisuje znak GS z danych jako FNC1 (tak samo jak w `qr`).
2. **Dane to bajty**, bez nagłówka ECI: dmtxread nie rozumie ECI i wypisuje go jako dane (`../testing.md`).
   Makra 05 i 06, Structured Append i programowanie czytnika są poza v1.
3. **Wybór kodowań jest optymalny.** Programowanie dynamiczne po pozycjach danych liczy najmniejszą liczbę słów
   dla każdego stanu: ASCII, C40, Text i X12 z liczbą wartości czekających na pełną trójkę, EDIFACT z liczbą
   wartości w czwórce, Base 256 (ciągi do 249 bajtów jako krawędzie, dłuższe jako stan z dwubajtową długością).
   Koder próbuje rozmiary od najmniejszego; dla każdego sprawdza zakończenia dopuszczone regułami końca symbolu,
   a o tym, czy zapis jest poprawny w danym rozmiarze, rozstrzyga funkcja zapisu (`emit`), która zna liczbę słów
   do końca symbolu. Przy równym koszcie wygrywa zakończenie w ASCII. Test porównuje wynik z pełnym przeglądem
   przypisań kodowań do znaków na krótkich danych.
4. **Reguły końca symbolu** (DM-009), wszystkie potwierdzone odczytem obu dekoderów:
   - C40, Text, X12 i EDIFACT kończące się równo z symbolem nie mają słowa powrotu;
   - po pełnej trójce C40, Text albo X12, gdy zostało jedno słowo: ostatni znak albo para cyfr idzie w ASCII bez
     słowa powrotu (parę cyfr stosuje dmtxwrite; czytają ją oba dekodery); gdy danych już nie ma, to słowo jest
     słowem powrotu 254 (tak piszą oba kodery odniesienia), a nie wypełnieniem;
   - dwie ostatnie wartości C40 albo Text przy dokładnie dwóch wolnych słowach dopełnia przesunięcie 0;
   - po pełnej czwórce EDIFACT, gdy do końca symbolu zostały najwyżej dwa słowa, reszta jest w ASCII bez
     wartości kończącej; z tego samego powodu czwórka EDIFACT nie może się zaczynać, gdy zostały mniej niż trzy
     słowa (koder takich zapisów nie tworzy);
   - Base 256 sięgające końca symbolu ma długość 0, gdy dłuższy zapis by się nie zmieścił (ciągi od 250 bajtów).
5. **Bloki w 144×144.** Słowo danych i należy do bloku i mod 10, słowo korekcji j do bloku j mod 10. Wariant,
   w którym numer bloku liczy się ciągle przez granicę danych i korekcji (pierwsze słowo korekcji w bloku 8),
   czyta zxing-cpp, ale nie libdmtx (pomiar 2026-11-27: 158 z 158 symboli 144×144 nieodczytanych); oba kodery
   odniesienia piszą wariant przyjęty. W pozostałych rozmiarach oba warianty są tożsame.
6. **Tablica rozmiarów** jest w `internal/dmtab`, wspólna dla kodera i `internal/verify`; rozmieszczenie słów
   dekoder liczy po swojemu.

## Konsekwencje

+ odczyt 100% przez zxing-cpp i libdmtx we wszystkich 30 rozmiarach, rozmiar nie większy niż u koderów odniesienia
  na całej próbie (`../testing.md`);
+ `internal/verify` czyta symbole obu koderów odniesienia, więc rozmieszczenie, bloki i kodowania mają
  potwierdzenie niezależne od naszego kodera;
− reguły końca symbolu i podział bloków 144×144 opierają się na zachowaniu dekoderów, nie na tekście normy:
  punkty do sprawdzenia w ISO/IEC 16022 są w pytaniu 1 (`open-questions.md`);
− tekst spoza ASCII jest niesiony jako bajty bez wskazania zestawu znaków (inaczej niż w `qr`, gdzie domyślnie
  jest ECI 26).
