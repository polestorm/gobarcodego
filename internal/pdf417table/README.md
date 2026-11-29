# Tablica wzorców słów kodowych PDF417

`patterns.txt` to 2787 wzorców: 929 wartości słowa kodowego w każdym z trzech klastrów (0, 3, 6), każdy jako
szerokości czterech kresek i czterech przerw.

Tablica jest częścią definicji symboliki (norma ISO/IEC 15438, płatna; nie wchodzi do repozytorium ani do sesji)
i nie ma jej w źródłach publicznych, z których piszemy. Ustaliliśmy ją **pomiarem** na koderze odniesienia
uruchamianym jako czarna skrzynka, bez czytania jego kodu:

| | |
|---|---|
| Polecenie | `go run . pdf417table -out ../../internal/pdf417table/patterns.txt` w `tools/compare` |
| Koder odniesienia | ZXingWriter z zxing-cpp 3.2.0 (Homebrew) |
| Data | 2026-11-28; ziarna 1 i 7 dają ten sam plik |

Jak działa pomiar: narzędzie samo liczy ciąg słów kodowych losowych danych bajtowych (długość, tryb bajtowy,
wypełnienie, słowa korekcji Reed–Solomona nad GF(929), wskaźniki wierszy; wszystko według opisów publicznych),
odczytuje z obrazu symbolu szerokości kresek i przerw każdego słowa i przypisuje parze (klaster, wartość) wzorzec.
Pomiar sprawdza sam siebie: ta sama para musi zawsze dać ten sam wzorzec, żaden wzorzec nie może należeć do dwóch
par, a każdy wzorzec musi spełniać publiczny wzór klastra. Jedna niezgodność przerywa polecenie, więc zgodny
wynik potwierdza zarazem nasze liczenie słów korekcji i wskaźników wierszy.

`go run ./internal/pdf417table` (z katalogu głównego) wytwarza z pliku `internal/pdf417tab/table_gen.go`; test
`TestGeneratedTableIsCurrent` sprawdza budowę wzorców i zgodność wytworzonego pliku.

Decyzja i jej uzasadnienie: `docs/adr/0006-pdf417.md`; przyjęta przez właściciela 2026-11-29 (pytanie 9 w
`docs/adr/open-questions.md`).
