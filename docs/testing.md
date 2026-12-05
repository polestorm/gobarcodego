# Testy i porównania

## Warstwy

| Warstwa | Gdzie | Co sprawdza |
|---|---|---|
| wymagania | `requirements/*.md`, `TestRequirementsCovered` | każde wymaganie ma test; każde `REQ:` wskazuje istniejące wymaganie |
| wektory | `testdata/vectors/`, `TestVectors`; `TestMatrixVectors` w `tools/compare` | ciągi elementów z GS1 General Specifications; macierze QR i Data Matrix równe co do modułu symbolom koderów odniesienia (K3) |
| własna wyrocznia | `internal/verify` | zakodowane → odczytane z idealnej macierzy = dane wejściowe; dla Data Matrix także symbole koderów odniesienia odczytane z ich obrazów (`tools/compare`) |
| odczyt zewnętrzny | `tools/compare` (osobny moduł) | PNG przez zxing-cpp, zbar, libdmtx (K1) |
| sprawność | `tools/compare` | wersja i rozmiar wobec libqrencode, zxing-cpp, libdmtx (K2) |
| umowa SVG | `TestSVGContract` | bez `id`, `<defs>`, `url(#)`, `<script>`, `<text>`; jedna ścieżka; mm; strefa ciszy (K6) |
| powtarzalność | `TestDeterministic` | te same bajty |
| odporność | `FuzzEncode` | bez paniki; wynik odczytany przez wyrocznię albo jawny błąd (K5) |
| wydajność | `BenchmarkEncode` | K7 |

## Narzędzie `tools/compare`

Osobny moduł Go (biblioteka pozostaje bez zależności). Programy odniesienia uruchamia jako czarną skrzynkę; na macOS
instaluje je `brew install zxing-cpp zbar dmtx-utils qrencode`.

```
cd tools/compare
go run . tools                                    # programy odniesienia i ich wersje
go run . gen  -symbology qr -n 5                  # próbki generatora (JSON); -index N odtwarza jedną
go run . png  -symbology qr -index 7 -out s.png   # obraz jednej próbki, do powtórzenia rozbieżności
go run . read -n 100000 -out read.json            # K1
go run . size -n 100000 -out size.json            # K2 (QR i Data Matrix)
go run . read -candidate zxing -n 1000            # sprawdzenie samego narzędzia na koderze odniesienia
```

- **Dane** wytwarza `internal/gen` z ziarna: próbka zależy tylko od symboliki, ziarna i numeru. Klasy danych i poziomy
  korekcji wynikają z numeru próbki (równe udziały), długość jest losowa z rozkładem wyrównującym wersje i rozmiary.
  `TestPinned` przypina strumień skrótem, więc pomiar wystarczy podpisać ziarnem i liczbą próbek.
- **Odczyt (K1):** symbol w PNG (skala 4) czytają dwa dekodery: zxing-cpp i zbar (QR, 1D) albo zxing-cpp i libdmtx
  (Data Matrix). Zgodność to równość bajtów; dla danych tekstowych wystarcza równość treści po zamianie na UTF-8
  przez dekoder (liczona osobno jako `readByText`). Dla GS1 zxing-cpp musi zgłosić identyfikator symboliki GS1
  (`]Q3`, `]d2`, `]C1`), a libdmtx FNC1 na początku. Odmowa „za dużo danych” jest liczona osobno i nie jest błędem.
  Odczyt niezgodny albo pusty narzędzie powtarza na tym samym obrazie z innym ustawieniem szukania symbolu
  (libdmtx: `-q 10`, potem `-S 2`; zxing-cpp: tylko oczekiwana symbolika) i liczy takie próbki osobno (`retried`);
  czy to odczyt w rozumieniu K1, rozstrzyga pytanie 6.
- **Sprawność (K2):** wersję QR i rozmiar Data Matrix każdego kodera odczytuje z jego obrazu zxing-cpp, tak samo dla
  kandydata i dla odniesień; porównanie z najmniejszym symbolem spośród koderów odniesienia.
- **Raport** (`-out`): ziarno, commit, wersje programów, liczniki, pokrycie klas, wersji i poziomów, pierwsze 50
  rozbieżności z numerami próbek.

Metodologia po angielsku: `methodology.md`. Surowe wyniki przebiegów, z których pochodzą liczby do README, leżą
w `measurements/` (raporty JSON z opcji `-out`).

Próba przez PDF (K8): `go run . read -candidate gobarcodego-pdf -gopdfgo P -gopdfgo-fonts D -n 1000` zapisuje każdy
symbol jako SVG na stronie HTML, zamienia ją na PDF programem `gopdfgo`, rastruje w 300 dpi (`pdftoppm`) i czyta
tymi samymi dekoderami. Arkusz do wydruku i skanu telefonem wytwarza `go run . sheet -out ../../docs/print-test`.

Pakiet dowodów (K9): `go -C tools/evidence run . -root ../..` zapisuje w `out/evidence/<data>-<commit>/` wynik
przebiegu testów, macierz wymaganie → testy → wynik i sumy kontrolne danych.

### Programy odniesienia: zachowania ustalone pomiarem (2026-11-27)

Wersje: zxing-cpp 3.2.0 (ZXingWriter zbudowany „with zint backend”), zbar 0.23.95, dmtx-utils 0.7.5 z libdmtx 0.7.8,
qrencode 4.1.1; Homebrew, macOS arm64.

| Program | Zachowanie | Co z tym robimy |
|---|---|---|
| ZXingReader, zbarimg | UPC-A zgłaszają jako EAN-13 z zerem na początku | porównanie z danymi poprzedzonymi zerem |
| zbarimg | nie odróżnia GS1 od zwykłych danych; separatory GS zwraca | GS1 potwierdza zxing-cpp |
| zbarimg | bez `-Sbinary` zgaduje zestaw znaków treści bajtowej QR; tekst UTF-8 bez ECI i mieszanki z Shift JIS potrafi odczytać błędnie (symbole z ZXingWriter: 34 z 1987) | bajty z `-Sbinary`, treść tylko jako druga próba; wybór kodowania tekstu w QR rozstrzygamy w etapie 2 pomiarem na zbar |
| dmtxread | bez `-G` gubi FNC1; z `-G 29` wypisuje GS także za początkowy FNC1 | GS1 czytamy z `-G 29` i oczekujemy GS na początku |
| dmtxread | nie rozumie ECI: sekwencję ECI wypisuje jako dane (symbole z `ZXingWriter -binary`) | wniosek dla etapu 3: Data Matrix bez ECI, chyba że wywołujący o nie poprosi |
| dmtxread | w skali 4 gubi część symboli prostokątnych (8×32, 16×36) przy domyślnym szukaniu | druga i trzecia próba z `-q 10` i `-S 2`; pytanie otwarte 6 |
| ZXingWriter | Data Matrix: bez `forceSquare` wybiera rozmiary DMRE (np. 26×40) spoza ECC 200 | zawsze `forceSquare`; prostokąty porównujemy tylko z dmtxwrite |
| dmtxread | symbol 144×144 czyta tylko wtedy, gdy słowo korekcji j należy do bloku j mod 10; ZXingReader czyta także wariant z numeracją ciągłą | koder pisze wariant czytany przez oba (ADR 0003) |
| dmtxwrite, ZXingWriter | po C40, Text albo X12 z jednym wolnym słowem i bez danych piszą słowo powrotu 254 | koder robi tak samo; `internal/verify` przyjmuje też wypełnienie |
| ZXingWriter | dane spoza UTF-8 przyjmuje tylko z pliku (`-binary`) i dodaje wtedy ECI 899 | symbol bywa większy; to wynik odniesienia, nie błąd |
| qrencode | bez `-8` ucina dane na pierwszym bajcie zerowym | dane z NUL kodujemy z `-8` |
| ZXingReader | szuka domyślnie wszystkich symbolik i w symbolu Code 128 z samych cyfr znajduje czasem fałszywy EAN-13 (1 ze 100 000; także w symbolu z ZXingWriter) | odczyt niezgodny narzędzie powtarza z `-formats` oczekiwanej symboliki i liczy powtórki |
| dmtxread | w skali 4 bierze czasem fragment symbolu prostokątnego za mały symbol i zwraca przypadkowe bajty (1 ze 100 000, 16×48) | odczyt niezgodny narzędzie powtarza z `-q 10`, potem `-S 2`, i liczy powtórki (pytanie 6) |
| zbarimg | z domyślnymi ustawieniami szuka wszystkich symbolik i w gęstym QR znajduje czasem fałszywy kod 1D, który dopisuje do wyniku (5 z 17 349) | narzędzie włącza tylko oczekiwaną symbolikę (`-Sdisable -S<nazwa>.enable`) |
| qrencode | maskę wybiera inaczej niż ZXingWriter (zgodność w 129 z 200 próbek); biblioteka zgadza się z ZXingWriter w 200 z 200 | wzorcem wyboru maski jest ZXingWriter (ADR 0002, pkt 10) |
| ZXingWriter | część danych podanych jako argument kończy program wyjątkiem (`stoi: no conversion`) | próbka liczy się jako brak odniesienia |
| qrencode | nie koduje GS1 (FNC1) ani trybu kanji z UTF-8 | dla GS1 QR odniesieniem jest tylko ZXingWriter |

## Pomiary

| Data | Commit | Odczyt (zgodne / próbki) | Sprawność (nie większe / próbki) | Uwagi |
|---|---|---|---|---|
| 2026-11-27 | brak (przed pierwszym commitem) | — | — | etap 0: biblioteka bez koderów; sprawdzone samo narzędzie, tabela niżej |
| 2026-11-27 | brak (przed pierwszym commitem) | — | — | etap 1: `internal/rs` (GF(256), Reed–Solomon, BCH); 7 wymagań RS, wszystkie z testem; publiczne wektory QR 1-M i Data Matrix „123456” odtworzone; `BenchmarkCheck` (blok 116 + 30 słów): 3,6 µs, Apple Silicon, `go test -bench` |
| 2026-11-27 | brak (przed pierwszym commitem) | QR: 17 349 / 17 349 (zxing-cpp 3.2.0 i zbar 0.23.95; 18 000 próbek, ziarno 1, 651 odmów „za dużo danych”, wszystkie 40 wersji) | QR: 7608 / 8944 = 85,06% wobec wszystkich odniesień; 8599 / 8658 = 99,32% wobec odniesień niosących te same bajty (9000 próbek, ziarno 1) | etap 2: `qr`, `render`, `internal/verify`; `go run . read -symbology qr -n 18000` i `size -symbology qr -n 9000`; większe symbole: kana 940, mixed 360, utf8 36 (pytania 7 i 8); 30 wymagań z testem; `BenchmarkEncode` (adres 62 znaki): 0,17 ms; fuzzing lokalny 40 s bez błędu (to nie K5) |
| 2026-11-27 | brak (przed pierwszym commitem) | Data Matrix: 17 999 / 17 999 (zxing-cpp 3.2.0 i libdmtx 0.7.8; 18 000 próbek, ziarno 1, 1 odmowa „za dużo danych”, wszystkie 30 rozmiarów, 9 klas danych) | Data Matrix: 9000 / 9000 = 100% (1 mniejszy, 8999 równych; odniesienia dmtxwrite i ZXingWriter; 9000 próbek, ziarno 1) | etap 3: `datamatrix`, dekoder w `internal/verify`; `go run . read -symbology datamatrix -n 18000` i `size -symbology datamatrix -n 9000`; `internal/verify` czyta symbole obu koderów odniesienia (600 z 600 dmtxwrite, 363 z 363 ZXingWriter, `TestVerifyReadsReferenceDataMatrix`); 45 wymagań z testem; `BenchmarkEncode` (etykieta GS1, kodowanie i SVG): 0,010 ms; fuzzing lokalny 60 s bez błędu (to nie K5) |
| 2026-11-27 | brak (przed pierwszym commitem) | Code 128, GS1-128, EAN-13, EAN-8, UPC-A, ITF-14: każda 18 000 / 18 000 (zxing-cpp 3.2.0 i zbar 0.23.95; ziarno 1, bez odmów i błędów) | — (K2 dotyczy QR i Data Matrix) | etap 4: `linear`, dekodery 1D w `internal/verify`; `go run . read -symbology S -n 18000` dla każdej symboliki; ITF-14 z poziomymi kreskami ramki; 57 wymagań z testem; `BenchmarkCode128` (GS1-128, 39 znaków, kodowanie i SVG): 0,13 ms; fuzzing lokalny 30 s bez błędu (to nie K5) |
| 2026-11-27 | brak (przed pierwszym commitem) | — (bez nowych symbolik; próbka K1 w `go test` modułu `tools/compare` przechodzi) | — | etap 5: `gs1` (tabela 224 wpisów ze słownika GS1, commit `c63d8a1`, suma w `internal/gs1table/README.md`); 65 wymagań z testem; `Parse` i `Format` zgodne w obie strony z 2000 próbek generatora pomiarów; `FuzzParse` lokalnie 20 s bez błędu |
| 2026-11-27 | brak (zmiana po `6b29bba`) | — (pełny pomiar na 100 000 próbek zaplanowany na noc) | — | etap 8, K3: 11 ciągów elementów z GS1 General Specifications 26.0 (`testdata/vectors/gs1.txt`); 16 macierzy koderów odniesienia równych co do modułu symbolom biblioteki (9 QR: ZXingWriter i qrencode, wersje 1–25; 7 Data Matrix: dmtxwrite, 10×10–144×144 i dwa prostokąty); zmiana reguły 3 oceny masek QR: wybór maski zgodny z ZXingWriter w 200 z 200 próbek (ADR 0002, pkt 10) |
| 2026-11-27 | `0741851` (kodery bez zmian od `154a1f0`) | przez PDF (K8): QR 956 / 956, Data Matrix 1000 / 1000, Code 128, GS1-128, EAN-13, EAN-8, UPC-A, ITF-14 po 1000 / 1000 (1000 próbek na symbolikę, ziarno 1; `measurements/pdf-read-1000.json`; `gopdfgo` `5de1cdb`, raster 300 dpi, moduł 0,5 mm dla 2D i ITF-14, 0,33 mm dla pozostałych 1D) | — | etap 8: kandydat `gobarcodego-pdf`; arkusz próbny `docs/print-test`; pakiet dowodów `tools/evidence` (87 testów, 65 wymagań z testem, który przeszedł); metodologia `methodology.md` |
| 2026-11-28 | `154a1f0`; Data Matrix i Code 128 powtórzone na `5483600` (kodery bez zmian) | pełny pomiar K1, 100 000 próbek na symbolikę, ziarno 1, skala 4: QR 96 437 / 96 437 (3563 odmowy „za dużo danych”, 40 wersji, 4 poziomy); Data Matrix 99 998 / 99 998 (2 odmowy, 30 rozmiarów), w tym 115 odczytów libdmtx dopiero po powtórce z innym ustawieniem szukania; Code 128 100 000 / 100 000, w tym 1 odczyt zxing-cpp po powtórce; GS1-128, EAN-13, EAN-8, UPC-A, ITF-14 po 100 000 / 100 000 bez powtórek. Bez powtórek odczytu niezgodnego (przebieg na `154a1f0`): Data Matrix 99 997 / 99 998, Code 128 99 999 / 100 000 | pełny pomiar K2, 100 000 próbek: QR 95 795 / 96 444 = 99,33% wobec odniesień niosących te same bajty (21 mniejszych, 95 774 równe, 649 większych), 84 704 / 99 396 = 85,22% wobec wszystkich odniesień (większe: kana 10 436, mixed 3952, utf8 304; pytania 7 i 8); Data Matrix 99 998 / 99 998 = 100% (29 mniejszych, 99 969 równych) | etap 8; MacBook (Apple M4, 10 rdzeni), noc 00:00–02:06, zasilanie sieciowe; surowe raporty i dzienniki w `measurements/full-154a1f0` i `measurements/full-5483600`; obie rozbieżności pierwszego przebiegu to fałszywe wskazania dekoderów (libdmtx: fragment symbolu 16×48 wzięty za mały symbol, próbka 95865; zxing-cpp: fałszywy EAN-13 w Code 128, próbka 65500, tak samo w symbolu własnego kodera zxing-cpp); uznanie odczytu po powtórce za odczyt K1 czeka na właściciela (pytanie 6) |
| 2026-11-28 | `7da738e` | PDF417: 16 768 / 16 768 odczytane przez zxing-cpp 3.2.0 i przez własny dekoder `internal/verify` (18 000 próbek, ziarno 1, 1232 odmowy „za dużo danych”, 7 klas danych, poziomy 0–8 i wybór automatyczny). **To nie jest jeszcze K1:** drugiego niezależnego dekodera zewnętrznego nie ma (pytanie 9) | PDF417, liczba słów danych: 8861 / 8861 = 100% wobec symboli ZXingWriter niosących te same bajty (2313 mniejszych, 6548 równych); 8861 / 8924 = 99,29% wobec wszystkich (63 większe: ZXingWriter zamienia krótki tekst UTF-8 na inne kodowanie); 9000 próbek, ziarno 1 | etap 9: `pdf417`, tablica wzorców z pomiaru (`internal/pdf417table`, 2787 wzorców, ziarna 1 i 7 zgodne), dekoder w `internal/verify` czyta też wszystkie symbole ZXingWriter z pomiaru sprawności; 78 wymagań z testem, 102 testy; `BenchmarkEncode` (71 znaków, samo kodowanie): 0,036 ms; fuzzing lokalny 60 s bez błędu (to nie K5); surowe raporty w `measurements/pdf417-7da738e` |
| 2026-11-29 | `9fae831` + etap 10 | — | — | etap 10: tabela wymiarów symboli GS1 (`gs1/symbolspec.go`, 70 wierszy z tablic 1–13 GS1 General Specifications 26.0, przepisane ręcznie); każdy wymiar w milimetrach zgodny z osobno przepisanym wymiarem w calach (`TestSymbolSpecInches`), strefy ciszy koderów spełniają każdy wiersz (`TestEncodersMeetQuietZones`); 83 wymagania, każde z testem, 109 testów; kampania fuzzingu 24 h zlecona tego dnia w kolejce Synology z commita `9fae831` (z celem `pdf417`; poprzednia `154a1f0` przepadła przy restarcie NAS-u i nie ruszyła), wyniku jeszcze nie ma |
| 2026-11-29 | `213479c` | przez PDF (K8): PDF417 931 / 931 odczytane przez zxing-cpp 3.2.0 i przez własny dekoder `internal/verify` (1000 próbek, ziarno 1, 69 odmów „za dużo danych”; `measurements/pdf-read-pdf417-1000.json`; `gopdfgo` `5de1cdb`, raster 300 dpi, moduł 0,33 mm). Drugiego dekodera zewnętrznego nie ma (pytanie 9) | — | własny dekoder próbkuje symbol z obrazu, w którym moduł nie ma całkowitej liczby pikseli (`pdf417FromRaster` w `tools/compare`); arkusz próbny `docs/print-test` ma 20 symboli, w tym dwa PDF417 (moduł 0,33 i 0,25 mm) |
| 2026-11-29 | `8ba6c09` | PDF417: 16 768 / 16 768 odczytane przez dwa niezależne dekodery zewnętrzne, zxing-cpp 3.2.0 i pdf417decoder 1.0.8 (18 000 próbek, ziarno 1, 1232 odmowy „za dużo danych”). Pełny pomiar K1 na 100 000 próbek jeszcze nie wykonany | PDF417, liczba słów danych: 8861 / 8861 = 100% wobec symboli ZXingWriter niosących te same bajty (2313 mniejszych, 6548 równych); 8861 / 8924 = 99,29% wobec wszystkich; 9000 próbek, ziarno 1; bez zmiany względem `7da738e` | pytanie 9 rozstrzygnięte (tablica z pomiaru przyjęta, drugi dekoder zainstalowany). Pierwszy przebieg z pdf417decoder (2000 próbek, przed poprawką): 1848 / 1856, 8 symboli z wartością 29 w interpunkcji przed słowem 913 czytanych inaczej niż przez zxing-cpp; koder tej konstrukcji już nie używa (PDF-014, ADR 0006). 84 wymagania z testem, 110 testów. Fuzzing lokalny `FuzzEncode` 15 min (907 002 wykonania, 4 wątki, Apple Silicon, na polecenie właściciela) bez błędu; to nie K5, kampania 24 h z `8ba6c09` czeka w kolejce Synology. Surowe raporty w `measurements/pdf417-8ba6c09` |
| 2026-11-29 | `c84745e` | porównanie z innymi bibliotekami Go na wspólnym zakresie korpusu (tekst bez GS1; 2000 próbek na symbolikę, ziarno 1), odczytane przez dwa dekodery: QR 1476 / 1558 (82 odmowy „za dużo danych” u każdej biblioteki; yeqown 1475), Data Matrix gobarcodego i gozxing 1038 / 1038, boombuler 962; PDF417 gobarcodego 752 / 761 (9 odmów), boombuler 178; Code 128, EAN-13, EAN-8, UPC-A, ITF-14 po 2000 / 2000 u każdej biblioteki, która je koduje | symbol QR większy niż nasz: boombuler, yeqown i rsc 10,9%, gozxing 12,3%, skip2 2,3%; mniejszy 0–0,9% (bez nagłówka ECI); Data Matrix większy: boombuler 56,4%, gozxing 0,3%; mniejszy 0% | przygotowanie do publikacji (etap 11): `tools/compare rivals`, `comparison.md`, `measurements/rivals.json`; czas QR (adres 63 znaki) 91 µs wobec 10,8 µs rsc.io/qr i 149–1029 µs pozostałych; program z QR +50 kB (najmniej); testy całego modułu przeniesione do `internal/project` (w katalogu głównym 4 pliki), `testdata/corpus`, `CHANGELOG.md` z wersją 0.1.0 (tag jeszcze nie utworzony) |
| 2026-11-29 | `5d97e60` | porównanie powtórzone po przyspieszeniu kodera QR: liczby odczytu bez zmian (QR 1476 / 1558, Data Matrix 1038 / 1038, PDF417 752 / 761, kody liniowe po 2000 / 2000) | rozmiary symboli bez zmian | szybki wybór maski QR na bitach (`qr/mask.go`, QR-016; symbole bez zmiany): adres 63 znaki 11,4 µs (było 91 µs) wobec 10,2 µs rsc.io/qr, który według pomiaru zawsze używa maski 0; ze stałą maską (`qr.Options.Mask`, opcja) 7,7 µs; pamięć 3,0 kB; planowanie PDF417 9,7 kB zamiast 49,9 kB na symbol przy tych samych planach (320 000 danych porównanych z poprzednim zapisem), czas 25,8 µs; program z QR +67 kB; 85 wymagań z testem; `measurements/rivals.json`, `comparison.md` |
| 2026-11-29 | `42c5a9e` | porównanie powtórzone po zmianie zapisu symbolu (`RowHeight`, ADR 0008): liczby odczytu bez zmian (QR 1476 / 1558, Data Matrix 1038 / 1038, PDF417 752 / 761, kody liniowe po 2000 / 2000); SVG i PNG 19 424 symboli wszystkich symbolik identyczne co do bajta przed zmianą i po niej (skrót SHA-256) | rozmiary symboli bez zmian | kreski kodu 1D i wiersze PDF417 zapisane raz: Code 128 z 13 znaków 0,5 µs i 0,3 kB (było 1,3 µs i 12,4 kB; inne biblioteki 0,8–0,9 µs i 1,3 kB), EAN-13 0,1 µs i 0,2 kB (było 0,6 µs i 7,2 kB), PDF417 24,7 µs i 5,5 kB (było 9,7 kB); QR 11,6 µs wobec 10,0 µs rsc.io/qr, ze stałą maską 7,8 µs; pierwszy przebieg tego dnia odrzucony w całości, bo inne zadania na maszynie zawyżyły czasy QR (17,4 µs); 86 wymagań z testem; `measurements/rivals.json`, `comparison.md` |
| 2026-11-30 | `49267aa` (kodery jak w `42c5a9e`) | – | – | krótki fuzzing lokalny po zmianie zapisu symbolu (zgoda właściciela; nie liczy się do 24 h z K5): `FuzzEncode`, 15 min, 2 wątki, Apple M4, zasilanie sieciowe; 1 471 347 wykonań, 380 nowych wejść w korpusie, bez paniki i bez niezgodności z własnym dekoderem |
| 2026-12-01 | `218fb1e` (kodery jak w `42c5a9e`) | **PDF417, pełny pomiar K1:** 93 138 / 93 138 odczytane identycznie przez dwa niezależne dekodery zewnętrzne, zxing-cpp 3.2.0 i pdf417decoder 1.0.8 (100 000 próbek, ziarno 1, 6862 odmowy „za dużo danych”, 7 klas danych, poziomy 0–8 i wybór automatyczny; bez powtórek odczytu) | **PDF417, pełny pomiar K2**, liczba słów danych: 98 444 / 98 444 = 100% wobec symboli ZXingWriter niosących te same bajty (25 757 mniejszych, 72 687 równych); 98 444 / 99 194 = 99,24% wobec wszystkich (750 większych: 742 UTF-8, 5 binarnych, 3 mieszane; w każdym symbol odniesienia niesie inne bajty niż podane, `differences.md`); 806 próbek bez symbolu odniesienia, z tego 744 odrzucone przez oba kodery; 100 000 próbek, ziarno 1 | przebieg nocny na Apple M4 (10 rdzeni, zasilanie sieciowe) z zamrożonego drzewa commita: odczyt 2 h 45 min, sprawność 49 min; surowe raporty i dziennik w `measurements/pdf417-218fb1e` |
| 2026-12-01 | `42c5a9e` (kodery bez zmian do `638d2b6`) | – | – | **kampania fuzzingu K5** na stacji M5 Pro (Mac mini, Apple M5 Pro, 15 rdzeni: 5 + 10, 24 GB RAM, macOS 27.2.1, go1.26.6 darwin/arm64), binarki z instrumentacją pokrycia, 12 procesów roboczych, każdy na osobnym rdzeniu: `FuzzEncode` 6 h 3 min czasu zegarowego = 72,6 godziny pracy rdzeni (próg: 24), 1 753 570 589 wykonań, bez błędu (1222 nowe wejścia w pamięci podręcznej, żadnego łamiącego niezmiennik); `FuzzParse` (`gs1`) 30 min = 6 godzin pracy rdzeni, 1 101 026 090 wykonań, bez błędu. **K5 spełnione** według decyzji właściciela z 2026-12-01 (ADR 0001: próg to praca równa 24 godzinom na jednym rdzeniu, podzielona na osobne rdzenie bez spowalniania). Na Synology (DS224+, linux/amd64) biegnie od tego dnia przebieg 24 h czasu zegarowego z `dec85f5` jako potwierdzenie na drugiej platformie; zadanie `42c5a9e` zlecone tam 2026-11-29 padło przy starcie `FuzzEncode` (binarka wołana ścieżką względną, test zmienia katalog bieżący) i nie liczy się |
| 2026-12-02 | `dec85f5` (kodery jak w `42c5a9e`) | – | – | kampania fuzzingu na Synology DS224+ (Celeron J4125, 4 rdzenie, linux/amd64), binarki z instrumentacją pokrycia, 3 procesy robocze: `FuzzParse` 30 min, 66 847 521 wykonań; `FuzzEncode` 24 h 10 min czasu zegarowego (2026-12-01 10:54 – 2026-12-02 11:04), 344 090 336 wykonań, 1269 nowych wejść; oba bez błędu. Potwierdzenie K5 na drugiej platformie (spełnione już przez kampanię na M5 Pro); `test-log.md` |
| 2026-12-02 | `42c5a9e` | – | – | kampania fuzzingu na stacji M6 (Mac mini, Apple M6, 12 rdzeni, 16 GB RAM, go1.26.6 darwin/arm64), binarka z instrumentacją pokrycia, 6 procesów roboczych: `FuzzEncode` 18 h 10 min czasu zegarowego (2026-12-01 10:01 – 2026-12-02 04:11) = 109 godzin pracy rdzeni, 3 148 980 994 wykonania, 1257 nowych wejść, bez błędu. Dopełnia przebiegi na M5 Pro i Synology; `test-log.md` |
| 2026-12-05 | arkusz z `213479c` (nagłówek: `3518364`) | wydruk i skan (K8): 20 / 20 symboli arkusza `docs/print-test/sheet.pdf` (każda symbolika w wielkości nominalnej i najmniejszej), wydruk w skali 100%, odczyt telefonem; próba właściciela, drukarki, telefonu i aplikacji nie podano | – | K8 spełnione w obu częściach (przez PDF i wydruk); `print-test/README.md` |

Przebiegi pośrednie etapu 3 (to samo ziarno), które zmieniły koder: (1) 4000 próbek, libdmtx nie odczytał żadnego
z 158 symboli 144×144 → zmiana przeplotu słów korekcji (ADR 0003, pkt 5); (2) rozmiar 8995 / 9000: w 5 próbkach
dmtxwrite był mniejszy, bo ostatnią parę cyfr po C40 albo Text zapisuje jednym słowem ASCII bez słowa powrotu →
koder robi teraz to samo (ADR 0003, pkt 4).

### Sprawdzenie narzędzia na koderach odniesienia (2026-11-27)

Kandydatem jest koder odniesienia, nie `gobarcodego`; pomiar pokazuje, że potok (generator, PNG, dwa dekodery,
porównanie) nie zgłasza fałszywych rozbieżności. Ziarno 1, skala 4, MacBook (darwin/arm64), polecenia
`go run . read|size -candidate K -symbology S -n N`.

| Symbolika | Kandydat | Próbki | Zakodowane | Oba dekodery | Uwagi |
|---|---|---|---|---|---|
| QR | qrencode | 2000 | 1696 | 1696 | 222 próbki GS1 poza zakresem qrencode, 82 odmowy „za dużo danych”; 40 wersji |
| QR | zxing | 2000 | 1987 | 1953 | 34 rozbieżności w zbar: zgadywanie zestawu znaków (tabela wyżej) |
| Data Matrix | dmtxwrite | 10 000 | 10 000 | 10 000 | 30 rozmiarów (24 kwadratowe, 6 prostokątnych) |
| Data Matrix | zxing | 2000 | 1505 | 1205 | 495 prostokątów poza zakresem; 300 rozbieżności w libdmtx, w obejrzanych przypadkach (pierwsze 5) ECI 899 z `-binary` |
| Code 128 | zxing | 2000 | 2000 | 2000 | |
| GS1-128 | zxing | 2000 | 2000 | 2000 | |
| EAN-13 | zxing | 2000 | 2000 | 2000 | |
| EAN-8 | zxing | 2000 | 2000 | 2000 | |
| UPC-A | zxing | 2000 | 2000 | 2000 | |
| ITF-14 | zxing | 2000 | 2000 | 2000 | |

Sprawność koderów odniesienia między sobą (to poprzeczka K2 dla etapów 2 i 3):

| Symbolika | Kandydat | Odniesienie | Porównane | Mniejszy | Równy | Większy | Uwagi |
|---|---|---|---|---|---|---|---|
| QR | qrencode | zxing | 1765 | 24 | 1455 | 286 | qrencode większy dla kana i danych mieszanych (brak trybu kanji), mniejszy dla binarnych i UTF-8 (zxing dodaje ECI) |
| Data Matrix | dmtxwrite | zxing | 1505 | 28 | 1477 | 0 | tylko kwadraty |
