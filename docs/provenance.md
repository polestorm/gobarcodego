# Rodowód kodu

`gobarcodego` powstaje od zera. Ten plik mówi, z czego wolno korzystać, a z czego nie.

## Źródła, z których piszemy

- **GS1 General Specifications** (bezpłatne, gs1.org): identyfikatory zastosowania, FNC1, cyfry kontrolne, wymiary
  symboli, przykłady; tabela wymiarów symboli w `gs1/symbolspec.go` jest przepisana z wydania 26.0 (ADR 0007);
- publiczne opisy algorytmów symbolik: opisy krok po kroku budowy QR (pojemności, bloki, rozmieszczenie, maski, BCH),
  opisy Data Matrix ECC 200 i jego kodowań, opisy Code 128, EAN/UPC i ITF; wygasłe patenty opisujące te symboliki
  (publiczne teksty urzędów patentowych). Każde źródło z adresem w komentarzu albo w ADR;
- **GS1 Barcode Syntax Dictionary** (plik danych GS1 AISBL, Apache 2.0): tabela identyfikatorów zastosowania
  pakietu `gs1` jest z niego wytwarzana. To dane opisujące system GS1, nie kod kodera; nagłówek pliku wymienia
  wśród autorów projekty BWIPP i Zint, dlatego decyzję podjął właściciel (ADR 0005). Linterów i innego kodu
  z tamtych projektów nie czytamy;
- **tablica wzorców słów kodowych PDF417**: ustalona pomiarem na koderze odniesienia jako czarnej skrzynce
  (`internal/pdf417table/README.md`, ADR 0006); to dane definiujące symbolikę, nie kod kodera;
- literatura o kodach Reed–Solomona i BCH oraz arytmetyce ciał skończonych.

## Czego nie robimy

- nie czytamy, nie kopiujemy i nie przenosimy kodu koderów i dekoderów: zxing, zxing-cpp, libqrencode, libdmtx, zint,
  zbar, pdf417decoder, boombuler/barcode, skip2/go-qrcode, yeqown/go-qrcode, makiuchi-d/gozxing, rsc.io/qr i ich
  portów;
- nie wczytujemy do kontekstu ani do repozytorium tekstów norm płatnych (ISO/IEC 18004, 16022, 15417, 15420, 16390, 15438).

## Co wolno

- uruchamiać kodery i dekodery jako czarną skrzynkę (`tools/compare`): porównywać odczytane dane, wersje i rozmiary;
- porównywać wynik z publicznie opublikowanymi przykładami symboli (obraz albo opis macierzy).
