# 0008 Symbol: wiersze powtarzane zapisane raz (`RowHeight`)

Status: przyjęta · 2026-11-29

## Kontekst

Od etapu 4 symbol 1D był pełną siatką modułów: wiersz kresek powielony tyle razy, ile modułów ma wysokość
kresek (ADR 0004, pkt 1). Tak samo PDF417 powielał każdy wiersz tyle razy, ile wynosi wysokość wiersza. Pomiar
porównawczy z 2026-11-29 (`../comparison.md`) pokazał koszt: Code 128 z 13 znaków zajmował 12,4 kB i 1,3 µs,
a inne biblioteki Go, które zwracają jeden wiersz, 1,3 kB i 0,8–0,9 µs. Pomiar z wysokością 1 moduł (ten sam
koder, 0,63 µs i 1,6 kB) potwierdził, że cała różnica to powielanie wiersza.

Zmiana zapisu siatki to zmiana publicznego typu `barcode.Symbol`. Właściciel dopuścił ją 2026-11-29: żaden
odbiorca nie używa jeszcze modułu, a wersja 0.1.0 nie ma tagu, więc to najtańszy moment.

## Decyzja

1. **Pole `Symbol.RowHeight`**: liczba modułów wysokości, którą pokrywa jeden zapisany wiersz. `Height` pozostaje
   wysokością symbolu w modułach, a `Modules` niesie `Width × Rows()` wartości, gdzie `Rows() = Height / RowHeight`.
   Wartość 0 znaczy 1, więc symbol złożony ręcznie bez tego pola jest pełną siatką jak dotąd.
2. **Kody 1D**: jeden wiersz, `RowHeight` równe wysokości kresek. **ITF-14 z ramką**: wiersz zapisu ma wysokość
   największego wspólnego dzielnika grubości ramki (2) i wysokości kresek, więc ramka i kreski to całe wiersze
   (domyślnie 18 wierszy po 2 moduły); pole pozostaje jedno, bez osobnego opisu ramki.
3. **PDF417**: jeden zapisany wiersz na wiersz symbolu, `RowHeight` równe wysokości wiersza (domyślnie 3).
4. **QR i Data Matrix** bez zmian (`RowHeight` 1).
5. **`Dark(x, y)` przyjmuje położenie w modułach** i jest zalecaną drogą dla kodu, który rysuje symbol sam;
   kod czytający `Modules` wprost ma rozciągnąć każdy wiersz do `RowHeight` modułów.
6. **`render`** szuka prostokątów po zapisanych wierszach i mnoży wysokości przez `RowHeight`. Wynik jest ten
   sam co do bajta co dla pełnej siatki (OUT-007): łączenie modułów w prostokąty działa wierszami jednakowymi
   w całej grupie, więc daje te same prostokąty.
7. **`internal/verify`** czyta symbole przez `Dark`, bo czyta też pełne siatki odtworzone z obrazów koderów
   odniesienia.
8. Przy okazji tablice planu Code 128 dla danych do 48 bajtów leżą na stosie (wybór zestawów bez zmian).

## Sprawdzenie

- SVG (dwa zestawy opcji) i PNG (skala 1 i 3) 19 424 symboli wszystkich symbolik (300 próbek każdej, ziarno 1;
  kody 1D w pięciu wysokościach z ramką i bez, PDF417 w trzech wysokościach wiersza) mają ten sam skrót SHA-256
  przed zmianą i po niej. Pomiary odczytu i rozmiaru (K1, K2) dotyczą obrazów, więc pozostają ważne.
- `TestRowHeight` (OUT-007), `TestHeightAndText` i `TestBearerRows` (LIN-010), test wiersza PDF417 (PDF-002).
- Pomiar po zmianie: `../comparison.md`, wiersz w `../testing.md`.

## Skutki

+ pamięć symbolu 1D nie zależy od wysokości kresek; zapis SVG kodu 1D przegląda jeden wiersz;
+ symbol 1D i PDF417 mówi wprost, co jest danymi, a co wysokością;
− kod, który czyta `Modules` wprost i pominie `RowHeight`, narysuje kod 1D o wysokości jednego modułu; dlatego
  komentarz pola odsyła do `Dark`, a README pokazuje tę metodę;
− zmiana niezgodna wstecz dla kodu sprzed 0.1.0 (takiego kodu u odbiorców nie ma).
