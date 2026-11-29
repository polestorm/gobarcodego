# 0007 GS1: tabela wymiarów symboli i sprawdzenie drukowalności

Status: przyjęta · 2026-11-29

## Kontekst

Etap 10 (decyzja właściciela z 2026-11-28, pytanie 5): szablon etykiety ma móc sprawdzić, czy symbol o danym
wymiarze modułu wolno wydrukować w danym zastosowaniu. GS1 General Specifications podają to w rozdziale 5.12.3
jako 13 tablic („symbol specification tables”) z dodatkami; o tym, która tablica obowiązuje, mówią standardy
zastosowań w rozdziale 2 specyfikacji.

## Decyzja

1. **Źródło:** GS1 General Specifications, wydanie 26.0 (ratyfikowane w styczniu 2026), tablice 5-44 … 5-59.
   Dokument jest bezpłatny (`https://ref.gs1.org/standards/genspecs/`; plik PDF pobrany 2026-11-29 ma SHA-256
   `d32eae37039bdce4931714d6eae73fd682d060c692edecc23620233b0733efe6`). Tablice istnieją tylko w PDF, więc są
   **przepisane ręcznie** do `gs1/symbolspec.go` (inaczej niż tabela identyfikatorów, wytwarzana ze słownika).
   Pliku PDF nie ma w repozytorium. Stała `SymbolSpecRelease` podaje wydanie.
2. **Kontrola przepisania:** tablice podają każdy wymiar w milimetrach i w calach. Kod niesie milimetry, a test
   `TestSymbolSpecInches` osobno przepisane cale; różnica ponad 0,02 mm (moduł) albo 0,05 mm (wysokość) to
   błąd. Tolerancja wynika z zaokrągleń samej specyfikacji (0,396 mm stoi w niej obok 0.0150″ i obok 0.0156″).
3. **Zakres wierszy:** tylko symboliki, które moduł koduje: EAN-13, EAN-8, UPC-A, ITF-14, GS1-128,
   GS1 DataMatrix, GS1 QR Code oraz Data Matrix i QR Code z adresem GS1 Digital Link. Pominięte: UPC-E,
   GS1 DataBar, składniki Composite, GS1 DotCode, dodatki +2 i +5. Razem 70 wierszy.
4. **Klucz to tablica, nie nazwa zastosowania.** Typ `SpecTable` ma wartość dla każdej tablicy i dodatku
   (`SST1`, `SST1Addendum1`, …), a tablice 7 i 12, które dzielą się na części o różnych wymiarach, mają po
   wartości na część (`SST7MedicalA`, `SST12UnitPack`, …). Wyboru tablicy dla zastosowania (drzewo decyzyjne
   z rozdziału 5.12.3 i standardy z rozdziału 2) biblioteka nie robi: to znaczenie danych, po stronie odbiorcy
   (pytanie 2, ADR 0005).
5. **Wiersz** (`SymbolSpec`): najmniejszy, docelowy i największy wymiar modułu; najmniejsza wysokość kresek
   symbolu liniowego dla tych trzech wymiarów (0 dla symboli 2D); strefy ciszy w modułach; wymaganie jakości
   jako napis w zapisie tablicy (stopień/apertura/długość fali). Tablica 13 nie podaje wymiaru docelowego (0),
   a jej apertura to 80% wybranego wymiaru modułu (zapis `0.8X`).
6. **Wyjątki z przypisów nie są stosowane:** moduł poniżej 0,264 mm dla druku na żądanie, 0,250 mm dla
   przedmiotów za małych na symbol, skrócone kreski (12,70 mm i 5,08 mm), większy wymiar dla oznaczeń miejsc
   (tablica 9), 0,375 mm dla świeżej żywności o zmiennej masie (dodatek do tablicy 1), jakość 0,5/20/660 dla
   ITF-14 drukowanego na tekturze. `Check` trzyma się samej tablicy; odbiorca, który korzysta z wyjątku,
   porównuje pola sam.
7. **Wysokość między wymiarami z tablicy** (`MinHeight`) jest interpolowana liniowo. To wybór własny: tablica
   podaje wysokość tylko dla trzech wymiarów. Dla EAN/UPC wysokość jest proporcjonalna do modułu, a dla
   GS1-128 i ITF-14 stała, więc interpolacja jest tam dokładna; w tablicy 6 (EAN od 0,170 mm przy wysokości jak
   dla 0,264 mm) daje wartość nie mniejszą niż dla mniejszego z sąsiednich wymiarów.
8. **Drukowalność** (`FitX`): drukarka kładzie całkowitą liczbę kropek, więc pomocnik dla rozdzielczości
   w dpi zwraca wymiar modułu będący wielokrotnością kropki, w zakresie wiersza, najbliższy docelowemu (przy
   remisie szerszy; bez wymiaru docelowego najwęższy), zaokrąglony do sześciu miejsc jak `render.Options.ModuleMM`.
   Jakości wydruku (kontrast, przyrost kreski) biblioteka nie ocenia.
9. Błędy `Check` mają kod `invalid-option`: wymiar jest ustawieniem wydruku, nie danymi.

## Konsekwencje

+ szablon etykiety sprawdza wymiar jednym wywołaniem i dostaje odwołanie do tablicy i rozdziału;
+ test `TestEncodersMeetQuietZones` pilnuje, że strefy ciszy koderów spełniają każdy wiersz;
− nowe wydanie specyfikacji wymaga ręcznego porównania tablic (wydania są coroczne; zmiany tablic wymienia
  „Change Log” na początku dokumentu);
− kontrola calami nie wykryje pomyłki, która jest w obu zapisach jednakowa, ani pomyłki w strefie ciszy
  i w wymaganiu jakości (te pilnuje test budowy wierszy: strefa ciszy zależy tylko od symboliki).
