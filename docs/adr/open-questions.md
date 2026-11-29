# Pytania otwarte

1. **Teksty norm.** ISO/IEC 18004 (QR), 16022 (Data Matrix), 15417 (Code 128), 15420 (EAN/UPC), 16390 (ITF) są płatne
   i nie wchodzą do kontekstu sesji. Rekomendacja: piszemy ze źródeł publicznych z `../provenance.md`, a rozstrzygnięcia
   bez źródła publicznego (np. szczegóły minimalizacji kodowań Data Matrix) potwierdzamy zgodnością z dekoderami (K1)
   i zapisujemy w ADR. Czy właściciel ma dostęp do tych norm i może sprawdzać pojedyncze punkty poza sesją?
   **Odpowiedź właściciela (2026-11-27):** dostępu nie ma, spróbuje normy zdobyć. Etap 0 nie czeka: piszemy ze źródeł
   publicznych, a wątpliwości do sprawdzenia w normie zbieramy tutaj jako listę punktów (pytanie, symbolika, czego
   dotyczy), żeby właściciel mógł je sprawdzić poza sesją, gdy normy będą dostępne. Teksty norm nadal nie trafiają do
   repozytorium ani do kontekstu sesji.
   Punkty do sprawdzenia w normach (stan 2026-11-27):
   - ISO/IEC 16022, kodowania C40/Text/X12, koniec symbolu: czy przy jednym wolnym słowie po pełnej trójce i braku
     danych norma każe pisać słowo powrotu 254 (tak robimy, za koderami odniesienia), czy wypełnienie 129; czy
     ostatnie słowo ASCII bez słowa powrotu może być parą cyfr (tak robimy, za libdmtx);
   - ISO/IEC 16022, EDIFACT: czy reguła „najwyżej dwa słowa do końca symbolu po pełnej czwórce → ASCII bez
     wartości kończącej” jest sformułowana tak, jak ją stosujemy (ADR 0003, pkt 4);
   - ISO/IEC 16022, 144×144: kolejność przeplotu słów korekcji między blokami (ADR 0003, pkt 5);
   - ISO/IEC 18004: brak punktów;
   - ISO/IEC 15438 (PDF417, też płatna): tablica wzorców słów kodowych z pomiaru (`internal/pdf417table`)
     do porównania z tablicą normy; reguła dopełniania niepełnej pary w trybie tekstowym; domyślna
     interpretacja bajtów bez ECI.
     Drugi punkt (2026-11-29): czy wartość 29 w podtrybie interpunkcji, stojąca jako ostatnia wartość przed
     słowem 913, przełącza podtryb na wielkie litery (tak czyta zxing-cpp), czy jest pomijana (tak czyta
     pdf417decoder); koder tej konstrukcji nie używa (`0006-pdf417.md`).
2. **Podział z modułem UDI odbiorcy.** Rekomendacja: `gs1` tu zawiera tylko składnię (tabela AI, FNC1, cyfry kontrolne);
   znaczenie danych UDI, wymagane AI i formaty dat po stronie odbiorcy.
   Stan 2026-11-27: `gs1` zrobiony według tej rekomendacji (ADR 0005); czeka na potwierdzenie właściciela.
   **Odpowiedź właściciela (2026-11-28):** zgoda: w `gs1` tylko składnia, znaczenie danych UDI u odbiorcy.
3. **HRI.** Czy biblioteka ma też rysować tekst pod symbolami 1D (wtedy potrzebny font i metryki, jak w `gomermaidgo`),
   czy tylko zwracać napis? Rekomendacja: tylko napis w v1; układ etykiety należy do szablonu odbiorcy.
   **Odpowiedź właściciela (2026-11-28):** tylko napis (`Symbol.Text`); biblioteka go nie rysuje.
4. **Kolejne symboliki.** PDF417 (dokumenty przewozowe), Aztec (bilety), DotCode (tytoń), rMQR: po v1, jeśli pojawi się
   odbiorca.
   **Odpowiedź właściciela (2026-11-28):** PDF417 wchodzi do v1 (etap 9 w `../roadmap.md`); Aztec, DotCode i rMQR
   po v1, gdy pojawi się odbiorca.
5. **Wzorce wydruku.** Czy dodajemy pomocnik minimalnego rozmiaru modułu według zastosowania (np. tabela wymiarów
   symboli GS1 dla opieki zdrowotnej z GS1 General Specifications), żeby szablon etykiety mógł sprawdzić, czy symbol
   jest drukowalny? Rekomendacja: tak, w `gs1`, jako dane z odwołaniem do rozdziału specyfikacji GS1.
   **Odpowiedź właściciela (2026-11-28):** tak, w v1 (etap 10 w `../roadmap.md`). Zrobione 2026-11-29
   (`0007-gs1-symbol-specifications.md`).
6. **libdmtx w skali 4 (K1).** `dmtxread` 0.7.5 z domyślnymi ustawieniami nie znajduje części symboli prostokątnych
   w PNG o skali 4 (pomiar 2026-11-27 na symbolach z własnego kodera libdmtx: 3 z 2000 i 1 z 6000), choć czyta je
   z innym ustawieniem szukania (`-q 10`, `-S 2`) albo w skali 5 i większej. `tools/compare` powtarza więc nieudany
   odczyt z tymi dwiema opcjami; po tej zmianie 10 000 z 10 000. Rekomendacja: uznać to za odczyt w rozumieniu K1
   (ten sam obraz, ten sam dekoder, inne ustawienie lokalizatora) i dopisać to do K1 w ADR 0001. Alternatywa:
   podnieść skalę PNG dla Data Matrix do 8.
   Uzupełnienie 2026-11-28 (pełny pomiar, 100 000 próbek na symbolikę): doszły dwa przypadki tego samego rodzaju,
   w których dekoder nie milczy, tylko zwraca coś innego. (a) libdmtx w skali 4 wziął fragment naszego symbolu
   16×48 za mały symbol i zwrócił 4 przypadkowe bajty (próbka 95865); w skalach 3, 5, 6 i 8 oraz z `-q 10` albo
   `-S 2` czyta poprawnie. (b) zxing-cpp z szukaniem wszystkich symbolik znalazł w symbolu Code 128 z 31 cyfr
   fałszywy EAN-13 (próbka 65500); to samo robi z symbolem własnego kodera, a z `-formats "Code 128"` czyta
   poprawnie. `tools/compare` powtarza teraz także odczyt niezgodny (nie tylko pusty) z innym ustawieniem
   szukania i podaje w raporcie liczbę takich powtórek (`retried`). Rekomendacja bez zmian, rozszerzona na zxing-cpp:
   uznać odczyt po powtórce za odczyt w rozumieniu K1, z liczbą powtórek podaną obok wyniku. Bez tej zgody wynik
   K1 to 99 997 z 99 998 (Data Matrix) i 99 999 ze 100 000 (Code 128), pozostałe symboliki 100%.
   **Odpowiedź właściciela (2026-11-28):** zgoda na rekomendację, z zastrzeżeniem, że liczą się bezpieczeństwo,
   powtarzalność i możliwość walidacji. Odczyt po powtórce tym samym dekoderem na tym samym obrazie liczy się w K1;
   narzędzie podaje liczbę powtórek, a wynik bez powtórek zapisujemy obok (dopisane do ADR 0001).
7. **Kanji z tekstu UTF-8 a K2.** zxing-cpp zamienia tekst japoński z UTF-8 na Shift JIS i zapisuje go w trybie
   kanji (13 bitów na znak zamiast 24), więc jego symbol jest mniejszy, ale niesie inne bajty niż podane. Nasz koder
   nie zmienia bajtów (ADR 0002), dlatego w klasach `kana` i `mixed` generatora jest większy, a K2 liczone wprost
   wypada poniżej 99% (pomiar w `../testing.md`). Rekomendacja: (a) K2 liczyć wobec symboli odniesienia niosących te
   same bajty (narzędzie podaje już tę liczbę osobno) i dopisać to do ADR 0001; (b) zamianę UTF-8 → Shift JIS
   z tabelą JIS X 0208 odłożyć za v1, bo u odbiorców nie ma tekstów japońskich. Alternatywa: dodać tabelę
   (publiczny plik mapowania Unicode, ok. 14 KB danych) i opcję, która zmienia niesione bajty.
   **Odpowiedź właściciela (2026-11-27):** zgoda na rekomendację. K2 liczymy wobec symboli odniesienia niosących te
   same bajty (dopisane do ADR 0001); zamiana UTF-8 → Shift JIS odłożona za v1.
8. **Domyślny nagłówek ECI w QR.** Dla tekstu UTF-8 spoza ASCII koder domyślnie dopisuje ECI 26 (12 bitów). Oba
   dekodery z K1 czytają takie symbole; libqrencode nagłówka nie pisze, więc w ok. 0,7% próbek jego symbol jest
   o wersję mniejszy. Rekomendacja: zostawić ECI domyślnie (czytnik nie musi zgadywać kodowania polskich znaków)
   i opisać różnicę w `../differences.md`. Alternatywa: domyślnie bez nagłówka, ECI na życzenie.
   **Odpowiedź właściciela (2026-11-27):** zgoda na rekomendację: ECI 26 zostaje domyślne (ADR 0002).
9. **PDF417: tablica wzorców i drugi dekoder (2026-11-28).** (a) Tablicy wzorców słów kodowych nie ma w źródłach
   publicznych, więc została ustalona pomiarem na koderze odniesienia jako czarnej skrzynce (ADR 0006, pkt 1).
   Rekomendacja: przyjąć; alternatywa to zakup normy ISO/IEC 15438 i przepisanie tablicy poza sesją.
   (b) K1 wymaga dwóch niezależnych dekoderów, a dla PDF417 mamy jeden (zxing-cpp); zbar go nie czyta.
   Kandydat: pakiet Pythona `pdf417decoder` 1.0.8 (PyPI), uruchamiany jako czarna skrzynka z osobnego środowiska
   wirtualnego; instalacja nie została wykonana, bo wymaga zgody właściciela. Rekomendacja: zgoda na instalację w `tools/compare/.venv`
   (poza gitem) i dopisanie do metodologii; alternatywa: uznać dla PDF417 jeden dekoder zewnętrzny plus
   `internal/verify` i zapisać to jako odstępstwo od K1 w ADR 0001.
   **Odpowiedź właściciela (2026-11-29):** (a) tak, tablica z pomiaru przyjęta; (b) tak, zgoda na instalację
   `pdf417decoder` w `tools/compare/.venv`. Zrobione tego dnia: pakiet jest drugim dekoderem PDF417
   w `tools/compare` (`../methodology.md`, `0006-pdf417.md`).
