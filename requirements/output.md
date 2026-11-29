# Zapis: SVG i PNG

Pakiet `render`. Źródło: umowa SVG z ADR 0001 (pkt 4, kryterium K6), wspólna z `gomermaidgo` i `gopdfgo`.
Strefy ciszy symbolik 1D i Data Matrix dochodzą z etapami 3 i 4.

| Id | Wymaganie | Źródło |
|---|---|---|
| OUT-001 | SVG spełnia umowę: tylko elementy `svg`, `path` i najwyżej jeden `rect` tła; bez `id`, `<defs>`, `url(#)`, `<script>`, `<text>`, stylów i odsyłaczy; dokładnie jedna ścieżka; ciemne moduły nie wchodzą w strefę ciszy. | ADR 0001, K6 |
| OUT-002 | `width` i `height` są w milimetrach i równe liczbie modułów ze strefą ciszy razy rozmiar modułu (domyślnie 1 mm); `viewBox` jest w modułach. | ADR 0001 |
| OUT-003 | Ścieżka pokrywa dokładnie ciemne moduły symbolu: prostokąty nie nachodzą na siebie, a ich suma odtwarza macierz. | ADR 0001 |
| OUT-004 | Kolory są parametrem: domyślnie czarny bez tła; kolor tła dodaje jeden prostokąt; kolor trafia do SVG wyłącznie jako `#rrggbb`. | ADR 0001 |
| OUT-005 | PNG ma 1 bit na piksel, skalę całkowitą i strefę ciszy; piksele odtwarzają macierz. | ADR 0001 |
| OUT-006 | Strefa ciszy QR to 4 moduły z każdej strony. | thonky, „Module Placement” |
| OUT-007 | Symbol, którego wiersze są zapisane raz i mają wysokość `RowHeight` modułów (kreski kodu 1D, wiersze PDF417), daje SVG i PNG identyczne co do bajta z zapisem tego samego symbolu z pełną siatką; `Dark` przyjmuje położenie w modułach, a `RowHeight` równe 0 znaczy 1. | ADR 0008 |
