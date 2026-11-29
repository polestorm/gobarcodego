# Dane testowe

| Katalog | Zawartość | Źródło | W repozytorium |
|---|---|---|---|
| `vectors/gs1.txt` | ciągi elementów z GS1 General Specifications, wydanie 26.0: zapis z nawiasami, dane symbolu, miejsce w specyfikacji | https://ref.gs1.org/standards/genspecs/ | tak, z numerem rozdziału, rysunku i strony |
| `vectors/*.matrix` | symbole QR i Data Matrix koderów odniesienia (ZXingWriter, qrencode, dmtxwrite) odczytane z ich obrazów: nagłówek `symbology`, `source`, `options`, `data` (szesnastkowo), potem wiersze modułów (`#` ciemny, `.` jasny) | `go test -run TestMatrixVectors -update-vectors` w `tools/compare` | tak; `TestVectors` porównuje je z symbolami biblioteki bez programów odniesienia |
| `corpus/*.jsonl` | pierwsze 50 próbek korpusu każdej symboliki (ziarno 1), po jednej w wierszu jako JSON: `Index`, `Symbology`, `Class`, `Data` (base64 bajtów, które ma zwrócić dekoder), `GS1`, `Elements` (zapis z nawiasami), `Level`, `Columns`, `Rect` | `go run . gen -symbology S -n 50` w `tools/compare`; `TestCorpusFiles` porównuje pliki z generatorem | tak |
| `fetched/` | wyniki programów odniesienia | `tools/compare` | nie |

Pełny korpus pomiarów (do 100 000 próbek na symbolikę) nie jest przechowywany: generuje go `internal/gen`
z ziarna zapisanego w każdym raporcie, a `go run . gen -symbology S -seed N -n K` w `tools/compare` wypisuje go
w tym samym zapisie co pliki `corpus/`, do użycia z dowolnym innym programem. Próbka o numerze *i* zależy tylko
od symboliki, ziarna i *i*. Klasy danych i ich udział opisuje `docs/methodology.md` („Input data”).
Na etykietach w przykładach tylko GTIN z zakresów przeznaczonych na przykłady w dokumentacji GS1, nigdy prawdziwe
numery wyrobów odbiorców.
