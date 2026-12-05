# Arkusz próbny wydruku (K8)

`sheet.pdf` (i źródło `sheet.html`) wytwarza `go run . sheet -out ../../docs/print-test -gopdfgo P -gopdfgo-fonts D`
w `tools/compare`; numer commita jest w nagłówku arkusza. Arkusz ma 20 symboli: każdą symbolikę w wielkości
nominalnej i w najmniejszej, jaką chcemy drukować.

Jak wykonać próbę:

1. wydrukować `sheet.pdf` w skali 100% (bez dopasowania do strony);
2. zeskanować każdy symbol telefonem i sprawdzić, czy czytnik pokazał treść z podpisu;
3. wpisać wynik niżej i dodać zdjęcie wydruku (`photo-RRRR-MM-DD.jpg`).

## Wynik

Próbę wykonał właściciel; drukarki, telefonu i aplikacji nie podał, zdjęcia wydruku nie ma.

| Data | Commit arkusza | Drukarka i rozdzielczość | Telefon i aplikacja | Odczytane / wszystkie | Nieodczytane (numery) |
|---|---|---|---|---|---|
| 2026-12-05 | `3518364` (arkusz z `213479c`) | nie podano | nie podano | 20 / 20 | – |
