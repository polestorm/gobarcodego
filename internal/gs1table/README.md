# Tabela identyfikatorów zastosowania GS1

`gs1-syntax-dictionary.txt` to GS1 Barcode Syntax Dictionary, plik danych utrzymywany przez GS1 AISBL.

| | |
|---|---|
| Źródło | https://github.com/gs1/gs1-syntax-dictionary (`gs1-syntax-dictionary.txt`) |
| Commit | `c63d8a12210dd0cfaceac4aae45ccf57b48eb15b` (2026-08-29), pobrany 2026-11-27 |
| SHA-256 | `1ea02f4e3b81d3092e095987600e01c7fd55310f4da5181f5a070262ff6ffc94` |
| Licencja | Apache License 2.0; prawa autorskie według nagłówka pliku: BWIPP project, Zint Project, GS1 AISBL |

Plik jest w repozytorium bez zmian. `go run ./internal/gs1table` (z katalogu głównego) wytwarza z niego
`gs1/table_gen.go`; test `TestGeneratedTableIsCurrent` sprawdza sumę kontrolną i zgodność wytworzonego pliku.
Aktualizacja: podmienić plik, poprawić commit i sumę tutaj oraz stałą `dictionarySHA256` w `main.go`, uruchomić
generator, przejrzeć różnicę w `gs1/table_gen.go`.

Decyzja o użyciu słownika (właściciel, 2026-11-27) i zakres tego, co z niego bierzemy: `docs/adr/0005-gs1.md`.
