# Wymagania

Każde wymaganie ma identyfikator `PREFIKS-nnn`. Testy odwołują się do nich przez `REQ: PREFIKS-nnn`; test
`TestRequirementsCovered` sprawdza pokrycie w obie strony.

| Prefiks | Plik | Zakres |
|---|---|---|
| `RS` | `arithmetic.md` | GF(256), Reed–Solomon, BCH |
| `QR` | `qr.md` | QR Code Model 2 |
| `DM` | `datamatrix.md` | Data Matrix ECC 200 |
| `LIN` | `linear.md` | Code 128, GS1-128, EAN, UPC, ITF-14 |
| `PDF` | `pdf417.md` | PDF417 |
| `GS1` | `gs1.md` | AI, FNC1, cyfry kontrolne, zapis w nawiasach, wymiary symboli |
| `OUT` | `output.md` | SVG, PNG, strefa ciszy, wymiary |
| `DET` | `determinism.md` | powtarzalność, odporność, wydajność |

Wymaganie wskazuje źródło publiczne (rozdział GS1 General Specifications albo opis w `../docs/provenance.md`).
Pliki powstają razem z etapami w `../docs/roadmap.md`.
