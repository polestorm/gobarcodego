# Surowe wyniki pomiarów

Raporty JSON z opcji `-out` narzędzia `tools/compare` oraz dzienniki przebiegów; metoda w `../methodology.md`,
zestawienie w `../testing.md`. Liczb nie poprawiamy ręcznie: przy zmianie pomiar powtarzamy narzędziem. Jedyna
zmiana po zapisie: w polu `command` ścieżki bezwzględne maszyny pomiarowej zastąpiono względnymi (`../../`,
`<tmp>/`).

| Katalog albo plik | Commit | Data | Zawartość |
|---|---|---|---|
| `full-154a1f0/` | `154a1f0` | 2026-11-28 | odczyt (K1) wszystkich ośmiu symbolik i sprawność (K2) QR i Data Matrix, po 100 000 próbek, ziarno 1; narzędzie powtarzało tylko pusty odczyt libdmtx |
| `full-5483600/` | `5483600` (kodery bez zmian od `154a1f0`) | 2026-11-28 | odczyt Data Matrix i Code 128 powtórzony narzędziem, które powtarza także odczyt niezgodny i liczy powtórki (`retried`) |
| `pdf417-7da738e/` | `7da738e` | 2026-11-28 | PDF417: odczyt (18 000 próbek) i sprawność w słowach danych (9000 próbek), ziarno 1 |
| `pdf417-8ba6c09/` | `8ba6c09` | 2026-11-29 | PDF417 po dodaniu drugiego dekodera zewnętrznego (pdf417decoder) i regule PDF-014: odczyt (18 000 próbek) i sprawność (9000 próbek), ziarno 1 |
| `pdf417-218fb1e/` | `218fb1e` (kodery jak w `42c5a9e`) | 2026-12-01 | PDF417, pełny pomiar: odczyt (K1) i sprawność w słowach danych (K2), po 100 000 próbek, ziarno 1 |
| `rivals.json` | `42c5a9e` | 2026-11-29 | porównanie z pięcioma innymi bibliotekami Go (`go run . rivals -n 2000`): odczyt, rozmiar symboli, czas, pamięć, rozmiar programu, zależności; tabele w `../comparison.md` |
| `pdf-read-1000.json` | `0741851` | 2026-11-27 | odczyt przez PDF (K8), po 1000 próbek |
| `pdf-read-pdf417-1000.json` | `213479c` | 2026-11-29 | odczyt PDF417 przez PDF (K8), 1000 próbek, ziarno 1; dekodery: zxing-cpp i własny dekoder macierzy |
