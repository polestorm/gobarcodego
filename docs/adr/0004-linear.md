# 0004 Symboliki 1D: model symbolu, wysokość, ramka ITF-14, zestawy Code 128

Status: przyjęta (robocza) · 2026-11-27

## Kontekst

Etap 4. ADR 0001 mówi, że wynik kodowania 1D to „szerokości pasków” z napisem HRI; trzeba było rozstrzygnąć, jak
to pogodzić z jednym typem `barcode.Symbol` i jednym zapisem `render`, oraz kilka szczegółów symbolik, które
norma zostawia wyborowi albo które zależą od sposobu druku.

## Decyzja

1. **Symbol 1D to ta sama siatka modułów** (zapis siatki zmieniony 2026-11-29: kreski są zapisane raz,
   ADR 0008; zapis SVG i PNG pozostał ten sam co do bajta). Każdy wiersz niesie te same kreski, a liczba wierszy to wysokość
   kresek w modułach. `render` (SVG i PNG) działa bez zmian: łączenie modułów w prostokąty daje jeden prostokąt
   na kreskę. `barcode.Symbol` dostał pole `Text` (HRI); rysowanie tekstu należy do wywołującego (pytanie 3).
2. **Wysokość** jest opcją w modułach (`linear.Options.Height`); wartości domyślne wynikają z wymiarów nominalnych
   GS1 General Specifications: EAN-13 i UPC-A 69 (22,85 mm przy module 0,33 mm), EAN-8 55 (18,23 mm), ITF-14 32
   (32 mm przy 1,016 mm), GS1-128 i Code 128 64 (32 mm przy 0,495 mm). Wysokość jest wielokrotnością modułu;
   wysokość w milimetrach niezależną od modułu może w razie potrzeby dodać `render` (nie w v1). Kreski ochronne
   EAN/UPC mają tę samą wysokość co pozostałe (bez wydłużenia w dół).
3. **Strefa ciszy** w modułach: Code 128, GS1-128 i ITF-14 po 10; EAN-13 11 z lewej i 7 z prawej; EAN-8 po 7;
   UPC-A po 9. Nad i pod symbolem 0.
4. **ITF-14:** element szeroki ma 3 moduły (stosunek 3:1 mieści się w zakresie GS1 2,25–3; 2,5 wymagałoby modułu
   połówkowego). Domyślnie koder dodaje poziome kreski ramki nad i pod symbolem o grubości 2 modułów (minimum GS1
   dla druku bez form drukowych); `NoBearer` je wyłącza. Pełnej ramki z kreskami pionowymi nie rysujemy.
5. **Code 128:** wybór zestawów A, B, C jest optymalny (programowanie dynamiczne po parach pozycja × zestaw; przy
   remisie zestaw A przed B przed C, co odtwarza publiczny przykład „PJJ123C”). Bajty ≥ 128 (mechanizm FNC4)
   dają błąd `invalid-data`: zbar i część czytników nie interpretują FNC4 jednakowo, a u odbiorców nie ma takich
   danych. Dane są ograniczone do 256 bajtów. FNC2, FNC3 i znaki startu w danych nie są dostępne.
6. **GS1-128:** dane jak w `qr` i `datamatrix` (ciąg elementów ze znakiem GS jako separatorem); koder dopisuje
   FNC1 po starcie. Pole `Text` to zapis z nawiasami z pakietu `gs1`, gdy dane są poprawnym ciągiem elementów
   (ADR 0005, pkt 6); inaczej jest puste. Granicy 48
   znaków danych GS1-128 pilnuje `gs1`, nie koder.
7. **EAN-13, EAN-8, UPC-A, ITF-14** przyjmują cyfry z cyfrą kontrolną (sprawdzaną) albo bez (dopisywaną).
8. **`internal/verify`** czyta szerokości elementów z siatki (wszystkie wiersze jednakowe, poza wierszami ramki)
   i ma własne kopie tabel wzorów.

## Konsekwencje

+ jeden typ symbolu i jeden zapis dla 1D i 2D; umowa SVG (K6) obejmuje symbole 1D bez osobnego kodu;
+ odczyt przez zxing-cpp i zbar zmierzony dla wszystkich sześciu symbolik (`../testing.md`);
− wysokość kresek jest wielokrotnością modułu; siatka symbolu 1D powiela wiersz (kilkadziesiąt kilobajtów dla
  długiego Code 128), co nie ma znaczenia dla czasu (`../testing.md`);
− bez FNC4 Code 128 nie zakoduje znaków spoza ASCII.
