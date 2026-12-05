# Plan

Szacunki z 2026-11-26, w godzinach pracy z asystentem. Kryteria zakończenia całości: ADR 0001, kryteria K1–K9.

| Etap | Zakres | Szacunek | Stan |
|---|---|---|---|
| 0 | infrastruktura: `tools/compare` (dekodery zxing-cpp, zbar, libdmtx i kodery libqrencode, zxing-cpp, libdmtx jako programy zewnętrzne), generator losowych danych na symbolikę, test pokrycia wymagań, szkielet fuzzingu, `TestSVGContract` | 5–7 h | zrobione 2026-11-27 (`testing.md`) |
| 1 | arytmetyka: ciała GF(256) (wielomiany QR i Data Matrix), Reed–Solomon, kody BCH informacji o formacie i wersji QR | 2–3 h | zrobione 2026-11-27 (`internal/rs`, `requirements/arithmetic.md`) |
| 2 | QR: tryby i segmentacja, pojemności, bloki korekcji, układ (wzorce wyszukiwania, wyrównania, taktowania), rozmieszczenie danych, maski i kary, ECI, FNC1 | 12–16 h | zrobione 2026-11-27 (`qr`, ADR 0002, `testing.md`) |
| 3 | Data Matrix ECC 200: kodowania i wybór minimalny, rozmiary i regiony, bloki korekcji, rozmieszczenie, FNC1 | 10–14 h | zrobione 2026-11-27 (`datamatrix`, ADR 0003, `testing.md`) |
| 4 | symboliki 1D: Code 128 z optymalnym przełączaniem, GS1-128, EAN-13, EAN-8, UPC-A, ITF-14, HRI jako napis | 4–6 h | zrobione 2026-11-27 (`linear`, ADR 0004, `testing.md`) |
| 5 | GS1: tabela AI, zapis w nawiasach, FNC1, cyfry kontrolne, wektory z GS1 General Specifications | 3–4 h | zrobione 2026-11-27 (`gs1`, `internal/gs1table`, ADR 0005) |
| 6 | zapis: SVG (jedna ścieżka, mm, strefa ciszy), PNG 1-bit | 2–3 h | zrobione 2026-11-27: `render` dla wszystkich symbolik (symbol 1D to siatka o jednakowych wierszach, ADR 0004; od 2026-11-29 wiersz zapisany raz, ADR 0008) |
| 7 | `internal/verify`: dekoder idealnej macierzy QR i Data Matrix, odczyt szerokości 1D, wyrocznia fuzzingu | 5–7 h | zrobione 2026-11-27: QR, Data Matrix i symboliki 1D, osiem celów `FuzzEncode` |
| 8 | utwardzanie i odbiór: K1 i K2 na pełnym korpusie, fuzzing, wydajność, próba w PDF przez `gopdfgo`, wydruk i skan, pakiet dowodów | 4–6 h | w toku 2026-11-28: K1 i K2 na 100 000 próbek, K3, próba w PDF, pakiet dowodów i metodologia zrobione (`testing.md`); fuzzing K5 zrobiony 2026-12-01 (M5 Pro, 72,6 godziny pracy rdzeni); wydruk i skan zrobione 2026-12-05 (20 / 20); etap zrobiony |
| 9 | PDF417 (decyzja właściciela z 2026-11-28, pytanie 4): tryby tekstowy, bajtowy i liczbowy z wyborem minimalnym, poziomy korekcji 0–8, Reed–Solomon nad GF(929), układ wierszy i kolumn, zapis, dekoder w `internal/verify`, K1 i K2 wobec zxing-cpp | 10–14 h | zrobione 2026-11-28 (`pdf417`, ADR 0006, `testing.md`); drugi dekoder zewnętrzny i tablica wzorców rozstrzygnięte 2026-11-29 (pytanie 9); K1 i K2 na 100 000 próbek spełnione 2026-12-01 |
| 10 | `gs1`: tabela wymiarów symboli według zastosowania z GS1 General Specifications (najmniejszy, docelowy i największy wymiar modułu), pomocnik sprawdzający drukowalność (pytanie 5) | 3–4 h | zrobione 2026-11-29 (`gs1/symbolspec.go`, ADR 0007, `testing.md`) |
| 11 | przygotowanie do publikacji: cztery pliki w katalogu głównym, README z porównaniem z innymi bibliotekami Go, korpus w `testdata/corpus`, metodologia, CHANGELOG i wersja 0.1.0 | 4–6 h | zrobione 2026-11-29 (`comparison.md`, `testing.md`); pełny pomiar PDF417 zrobiony 2026-12-01; kampania fuzzingu zrobiona 2026-12-01, wydruk i skan 2026-12-05; tag `v0.1.0` na polecenie właściciela |
| | **razem** | **60–84 h** | |

Rozmiar docelowy: 4–6 tys. linii kodu bez testów.

Kolejność: etapy 2 i 3 potrzebują etapu 1; etap 6 zaczyna się z pierwszym symbolem; etap 7 rośnie razem z 2–4.
