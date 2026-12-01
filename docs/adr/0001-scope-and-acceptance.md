# 0001 Zakres i kryteria gotowości

Status: przyjęta (robocza) · 2026-11-26

## Kontekst

Odbiorcy potrzebują kodów na wydrukach i etykietach: QR z adresem na dokumencie, GS1 DataMatrix i GS1-128 na etykietach
wyrobów (UDI), Code 128 i QR na oznaczeniach. Biblioteki Go istnieją, ale bez zmierzonej odczytywalności, z różną
jakością GS1 i bez umowy SVG zgodnej z resztą rodziny (bez `id` i `<defs>`, wymiary w mm). Kod kreskowy, którego nie da
się odczytać albo który koduje co innego niż zamierzono, to błąd etykietowania, więc odczytywalność jest kryterium
mierzonym, nie domniemanym.

## Decyzja

1. **Symboliki v1.**
   - QR Code Model 2: wersje 1–40, poziomy L, M, Q, H; tryby numeryczny, alfanumeryczny, bajtowy, kanji; ECI (UTF-8
     domyślnie dla danych spoza ISO 8859-1, według opcji); FNC1 w pierwszej pozycji (GS1 QR); podział na segmenty
     minimalizujący długość; wybór maski według reguły kar; opcja wymuszenia wersji, poziomu i maski.
   - Data Matrix ECC 200: wszystkie rozmiary kwadratowe i prostokątne; kodowania ASCII, C40, Text, X12, EDIFACT, Base 256
     z wyborem minimalizującym długość; FNC1 (GS1 DataMatrix); opcja kształtu.
   - Code 128 z optymalnym przełączaniem zestawów A, B, C; GS1-128; EAN-13, EAN-8, UPC-A; ITF-14.
2. **GS1** (`gs1`): zapis w nawiasach → dane z FNC1; tabela identyfikatorów zastosowania (długość stała lub zmienna,
   zestaw znaków, wymaganie separatora) według GS1 General Specifications; cyfry kontrolne GTIN-8/12/13/14, SSCC, GLN.
   Znaczenie (które AI są wymagane dla UDI, format dat) poza zakresem.
3. **Model symbolu.** Wynik kodowania to macierz modułów (2D) albo szerokości pasków (1D), z wymaganą strefą ciszy
   i tekstem do wydruku pod symbolem (HRI) jako napis; rysowanie HRI należy do wywołującego.
4. **Zapis.** SVG: jedna ścieżka (`<path>`) z sąsiednimi modułami połączonymi w prostokąty, wymiary w mm (`width`,
   `height`, `viewBox` w modułach), strefa ciszy wliczona, kolory jako parametr (domyślnie czarny na przezroczystym);
   bez `id`, `<defs>`, `url(#)`, `<script>`, `<text>`. PNG: `image/png`, skala całkowita, 1 bit na piksel.
5. **Własny dekoder macierzy w testach** (`internal/verify`): odczytuje idealną macierz (bez przetwarzania obrazu)
   z powrotem do danych. Daje wyrocznię dla fuzzingu bez programów zewnętrznych; niezależność zapewniają dekodery
   zewnętrzne w K1.
6. **Poza zakresem:** dekodowanie obrazów, ocena jakości druku, Micro QR, rMQR, Aztec, MaxiCode, DotCode,
   Structured Append. PDF417 wchodzi do v1 decyzją właściciela z 2026-11-28 (etap 9 w `../roadmap.md`).

## Kryteria gotowości

| # | Kryterium | Miara | ROADIE |
|---|---|---|---|
| K1 | odczyt | ≥ 100 000 losowych danych na symbolikę, rozłożonych na wszystkie wersje i rozmiary, tryby, poziomy korekcji i GS1; PNG w skali 4; 100% odczytanych identycznie przez co najmniej 2 niezależne dekodery (QR, Code 128, GS1-128, EAN, UPC-A, ITF-14: zxing-cpp i zbar; Data Matrix: zxing-cpp i libdmtx); odczyt niezgodny albo pusty wolno powtórzyć tym samym dekoderem na tym samym obrazie z innym ustawieniem szukania symbolu, a liczbę takich powtórek i wynik bez nich podaje się obok wyniku (decyzja właściciela z 2026-11-28, pytanie 6) | R |
| K2 | sprawność | wersja QR i rozmiar Data Matrix nie większe niż najlepszy z koderów odniesienia (libqrencode, zxing-cpp, libdmtx) dla ≥ 99% danych; porównujemy z symbolami odniesienia, które niosą te same bajty co podane (koder odniesienia, który przekodował dane, np. UTF-8 na Shift JIS, nie liczy się dla tej próbki; decyzja właściciela z 2026-11-27); każdy większy opisany w `../differences.md` | E |
| K3 | wektory | przykłady z GS1 General Specifications (dane po FNC1) i publicznie opisane przykłady QR (macierz co do modułu przy ustalonej wersji, poziomie, masce i segmentach) | I |
| K4 | wymagania | każde wymaganie ma test; testy przechodzą | R |
| K5 | odporność | `FuzzEncode` bez paniki ≥ 24 h łącznie na kandydacie do wydania; każdy wynik odczytany przez `internal/verify` do tych samych danych albo jawny błąd | I |
| K6 | umowa SVG | test: bez `id`, `<defs>`, `url(#)`, `<script>`, `<text>`; jedna ścieżka; wymiary w mm; strefa ciszy (QR 4 moduły, Data Matrix 1, Code 128, GS1-128 i ITF-14 10, EAN i UPC-A według symboliki); powtarzalność co do bajta | D |
| K7 | wydajność | QR z ok. 60 znakami i Data Matrix GS1 typowej etykiety: kodowanie + SVG < 1 ms | E |
| K8 | odbiorca | SVG w PDF przez `gopdfgo`, raster 300 dpi, odczyt dekoderami; arkusz próbny wydrukowany i zeskanowany telefonem (zapis z datą) | R |
| K9 | dowód | pakiet dowodów: wymagania → testy → wynik ostatniego przebiegu | R |

K5 liczymy w godzinach pracy rdzeni (decyzja właściciela z 2026-12-01): próg to praca równa 24 godzinom na
jednym rdzeniu. Wolno ją podzielić na osobne rdzenie, o ile podział niczego nie spowalnia: procesów roboczych
jest najwyżej tyle, ile rdzeni maszyny, i każdy ma rdzeń dla siebie. Przebieg na N rdzeniach przez T godzin liczy
się wtedy jako N × T godzin. Celem nie jest wykonać mniej prób, tylko tę samą pracę rozłożyć. Wynik podaje host,
sprzęt, liczbę rdzeni i procesów, czas zegarowy i liczbę wykonań.

## Konsekwencje

+ odczytywalność i sprawność są zmierzone, co jest dowodem przy etykietowaniu;
+ ta sama umowa SVG co w `gomermaidgo`, więc symbole osadza się w HTML i PDF bez obróbki;
− K1 i K2 wymagają programów zewnętrznych (zxing-cpp, zbar, libdmtx, libqrencode) lokalnie i w osobnym zadaniu CI;
− bez tekstów norm ISO część szczegółów potwierdzamy dekoderami, nie tekstem (`../provenance.md`).
