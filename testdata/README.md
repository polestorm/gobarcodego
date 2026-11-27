# Dane testowe

| Katalog | Zawartość | Źródło | W repozytorium |
|---|---|---|---|
| `vectors/gs1.txt` | ciągi elementów z GS1 General Specifications, wydanie 26.0: zapis z nawiasami, dane symbolu, miejsce w specyfikacji | https://ref.gs1.org/standards/genspecs/ | tak, z numerem rozdziału, rysunku i strony |
| `vectors/*.matrix` | symbole QR i Data Matrix koderów odniesienia (ZXingWriter, qrencode, dmtxwrite) odczytane z ich obrazów: nagłówek `symbology`, `source`, `options`, `data` (szesnastkowo), potem wiersze modułów (`#` ciemny, `.` jasny) | `go test -run TestMatrixVectors -update-vectors` w `tools/compare` | tak; `TestVectors` porównuje je z symbolami biblioteki bez programów odniesienia |
| `fetched/` | wyniki programów odniesienia | `tools/compare` | nie |

Dane losowe do K1 i K2 generuje `tools/compare` z ustalonego ziarna (zapisanego w pomiarze), więc nie są przechowywane.
Na etykietach w przykładach tylko GTIN z zakresów przeznaczonych na przykłady w dokumentacji GS1, nigdy prawdziwe
numery wyrobów odbiorców.
