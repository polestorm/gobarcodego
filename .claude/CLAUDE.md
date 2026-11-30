# gobarcodego — instrukcje dla Claude Code

Projekt: generator kodów kreskowych i dwuwymiarowych w czystym Go (QR, Data Matrix ECC 200, Code 128, GS1-128,
EAN/UPC, ITF-14, PDF417) z zapisem do SVG i PNG. Cele: zero cgo i zero zależności poza biblioteką standardową, każdy symbol
odczytywalny przez niezależne dekodery, symbole nie większe niż u uznanych koderów, SVG gotowe do druku i do osadzenia
w HTML i PDF, powtarzalny wynik co do bajta. Projekt jest agnostyczny wobec odbiorców.

Zacznij od `README.md`, potem `docs/roadmap.md`, `docs/adr/0001-scope-and-acceptance.md`, `docs/provenance.md`
i `docs/adr/open-questions.md`.

## Po co i w jakim układzie (stan 2026-11-26)

- Typowe użycia u odbiorców:
  - **QR na wydruku dokumentu** z adresem, pod którym sprawdza się, czy wydanie jest aktualne (nadzór nad nieaktualnymi
    kopiami papierowymi);
  - **etykiety** wyrobów i partii: GS1 DataMatrix i GS1-128 z GTIN, datą ważności, partią, numerem seryjnym (UDI);
    semantykę UDI robi odbiorca (osobny moduł), tu jest kodowanie i składnia GS1;
  - **oznaczenia** sprzętu, próbek i miejsc (Code 128, QR).
- SVG trafia do HTML i dalej do `../gopdfgo` (HTML + CSS + SVG → PDF), tak jak diagramy z `../gomermaidgo`, więc obowiązuje
  ta sama umowa: bez `id`, `<defs>`, `url(#)`, skryptów i tekstu; wymiary w milimetrach.
- Rodzina: `../gomdgo`, `../goxsdgo`, `../gomermaidgo`, `../gopdfgo` powstają tak samo (od zera ze specyfikacji, czarna
  skrzynka jako odniesienie, korpus, wymagania, datowane pomiary). Wzoruj układ testów i dokumentów na `../goxsdgo`
  (`docs/testing.md`, `requirements/`, `tools/compare` jako osobny moduł, `TestRequirementsCovered`, pakiet dowodów
  `tools/evidence`). Kodu innych koderów nie czytaj (`docs/provenance.md`).

## Kryteria gotowości (skrót ADR 0001)

| # | Kryterium | Gdzie mierzone | ROADIE |
|---|---|---|---|
| K1 | odczyt: ≥ 100 000 losowych danych na symbolikę (wszystkie wersje i rozmiary, tryby, poziomy korekcji, GS1), 100% odczytanych identycznie przez co najmniej 2 niezależne dekodery z PNG | `tools/compare` (osobny moduł; zxing-cpp, zbar, libdmtx) | R |
| K2 | sprawność: wersja QR i rozmiar Data Matrix nie większe niż najlepszy z koderów odniesienia (libqrencode, zxing-cpp, libdmtx) dla ≥ 99% danych, liczone wobec symboli odniesienia niosących te same bajty; każdy większy opisany w `docs/differences.md` | `tools/compare` | E |
| K3 | wektory publiczne: przykłady z GS1 General Specifications i publicznie opisane przykłady QR odtworzone (macierz co do modułu, gdy wersja, poziom, maska i podział na segmenty są ustalone) | `TestVectors` | I |
| K4 | każde wymaganie z `requirements/` ma test; testy przechodzą | `TestRequirementsCovered` | R |
| K5 | fuzzing ≥ 24 h łącznie bez paniki; każdy symbol z fuzzingu odczytany przez własny dekoder macierzy do tych samych danych albo jawny błąd „za dużo danych” | `FuzzEncode`, `internal/verify` | I |
| K6 | SVG: bez `id`, `<defs>`, `url(#)`, `<script>`, `<text>`; jedna ścieżka na symbol; wymiary w mm; strefa ciszy wymagana przez symbolikę; ten sam wynik co do bajta | `TestSVGContract`, `TestDeterministic` | D |
| K7 | QR z adresem (ok. 60 znaków) zakodowany i zapisany jako SVG w < 1 ms; Data Matrix GS1 typowej etykiety w < 1 ms | `BenchmarkEncode` | E |
| K8 | odbiorca: SVG osadzone w PDF przez `gopdfgo`, zrastrowane w 300 dpi (czarna skrzynka), odczytane przez dekodery; arkusz próbny wydrukowany i zeskanowany telefonem (raz, z datą i zdjęciem w `docs/`) | `tools/compare`, ręcznie | R |
| K9 | pakiet dowodów: wymagania → testy → wynik ostatniego przebiegu | etap 8 | R |

Kolumna „ROADIE” podaje literę zasad rodziny (`../polestorm/README.md`), której kryterium służy; układ
repozytorium opisuje sekcja „Układ repozytoriów go*go” w globalnym `CLAUDE.md`.

Po każdym etapie dopisz wiersz do tabeli pomiarów w `docs/testing.md` i zaktualizuj kolumnę „Stan” w `docs/roadmap.md`.

## Jak pracujemy

- etapy w kolejności z `docs/roadmap.md`; zrobione 2026-11-27: etap 0 (`tools/compare`, `internal/gen`,
  `internal/svgcheck`, `TestRequirementsCovered`, `FuzzEncode`), etap 1 (`internal/rs`), etap 2 (`qr`, wspólny typ
  `barcode.Symbol` i błąd `barcode.Error`, tablice `internal/qrtab`, dekoder idealnej macierzy `internal/verify`)
  oraz zapis `render` (SVG, PNG) dla symboli macierzowych, etap 3 (`datamatrix`, tablica `internal/dmtab`, dekoder
  Data Matrix w `internal/verify`); decyzje w `docs/adr/0002-qr.md` i `docs/adr/0003-datamatrix.md`;
  etap 4 (`linear`: Code 128, GS1-128, EAN-13, EAN-8, UPC-A, ITF-14; `docs/adr/0004-linear.md`) oraz etapy 6 i 7
  w całości, etap 5 (`gs1`; tabela identyfikatorów wytwarzana z GS1 Barcode Syntax Dictionary przez
  `go run ./internal/gs1table`, `docs/adr/0005-gs1.md`); **następny krok: etap 8** (odbiór: K1 i K2 na pełnym
  korpusie 100 000 próbek, fuzzing 24 h na Synology, K3, próba w PDF przez `gopdfgo`, wydruk i skan, pakiet
  dowodów, metodologia porównań po angielsku);
- szczegóły, których nie ma w źródłach publicznych (koniec symbolu Data Matrix, bloki 144×144), ustalamy pomiarem
  w obie strony: dekodery zewnętrzne czytają nasze symbole, a `internal/verify` czyta symbole koderów odniesienia
  z ich obrazów (`TestVerifyReadsReferenceDataMatrix`);
- etap 8 w toku (2026-11-28): zrobione K3 (`testdata/vectors`, `TestVectors`), K8 przez PDF (kandydat
  `gobarcodego-pdf` w `tools/compare`), arkusz próbny (`docs/print-test`), pakiet dowodów (`tools/evidence`),
  metodologia (`docs/methodology.md`) oraz pełny pomiar K1/K2 na 100 000 próbek (`docs/measurements`; K1
  i K2 spełnione; K1 z powtórkami odczytu liczonymi w raporcie, decyzja właściciela z 2026-11-28); decyzje
  właściciela z 2026-11-28: `gs1` tylko składnia, HRI tylko jako napis, **PDF417 wchodzi do v1 (etap 9)**, tabela
  wymiarów symboli GS1 w v1 (etap 10); etap 9 zrobiony 2026-11-28 (`pdf417`,
  tablica wzorców z pomiaru: `internal/pdf417table`, `internal/pdf417tab`, dekoder w `internal/verify`,
  `docs/adr/0006-pdf417.md`); pytanie 9 rozstrzygnięte 2026-11-29 (tablica z pomiaru przyjęta; drugi dekoder PDF417 to pakiet
  `pdf417decoder` w `tools/compare/.venv`, wołany przez `tools/compare/pdf417decode.py`; koder omija
  konstrukcję, którą ten dekoder czyta inaczej niż zxing-cpp: PDF-014, ADR 0006); czekają:
  kampania fuzzingu 24 h w kolejce Synology (`~/fuzz/gobarcodego/42c5a9e`, zlecona 2026-11-29 po zmianie zapisu symbolu z ADR 0008, obejmuje
  cel `pdf417`; kampania `154a1f0` przepadła przy restarcie NAS-u 2026-11-28 i nie ruszyła), pełny pomiar
  PDF417 na 100 000 próbek; etap 10 zrobiony 2026-11-29 (`gs1/symbolspec.go`: tabela wymiarów symboli
  przepisana z GS1 General Specifications 26.0, `docs/adr/0007-gs1-symbol-specifications.md`); wydruk i skan arkusza przez właściciela, odsyłacze z README do liczb;
- przygotowanie do publikacji (etap 11, 2026-11-29): w katalogu głównym tylko `LICENSE`, `NOTICE`, `README.md`,
  `go.mod`; testy całego modułu (`TestRequirementsCovered`, `TestVectors`, `TestCorpusFiles`, `FuzzEncode`) są
  w `internal/project` i biegną z katalogiem głównym jako bieżącym (binarkę fuzzingu dla Synology buduje się
  z `./internal/project` i uruchamia w katalogu `<zadanie>/internal/project`); porównanie z innymi bibliotekami
  Go: `go run . rivals` w `tools/compare` pisze `docs/comparison.md` i `docs/measurements/rivals.json`, a tabela
  w README jest z nich przepisana (przy każdej zmianie kodera albo wersji bibliotek pomiar powtórzyć); wersja
  0.1.0 opisana w `docs/CHANGELOG.md`, tag podpisany tworzymy dopiero na polecenie właściciela;
- nowy koder dopisuje się w czterech miejscach: `candidateSupports` i `candidateEncode` w
  `tools/compare/candidate.go`, `fuzzTargets` w `internal/project/fuzz_test.go`, `contractCases` w `render/contract_test.go` oraz
  dekoder w `internal/verify`;
- K2 liczymy wobec symboli odniesienia, które niosą te same bajty (decyzja właściciela z 2026-11-27, ADR 0001);
  narzędzie podaje też liczbę wobec wszystkich symboli odniesienia. ECI 26 dla UTF-8 spoza ASCII zostaje domyślne;
- normy ISO: właściciel nie ma dostępu i spróbuje je zdobyć; punkty do sprawdzenia w normie zbieramy w pytaniu 1
  (`docs/adr/open-questions.md`);
- wymagania piszemy razem z etapem, w plikach według prefiksów z `requirements/README.md`;
- najpierw test, potem kod;
- repozytorium `github.com/polestorm/gobarcodego` (prywatne, założone 2026-11-28); commit i push tylko na prośbę właściciela.

Zasady:
- **czysty rodowód** (`docs/provenance.md`): nie czytaj, nie kopiuj i nie przenoś kodu koderów i dekoderów (zxing,
  zxing-cpp, libqrencode, libdmtx, zint, zbar, boombuler/barcode, skip2/go-qrcode, yeqown/go-qrcode,
  makiuchi-d/gozxing, rsc.io/qr i podobnych). Wolno uruchamiać je jako czarną skrzynkę;
- **teksty norm płatnych** (ISO/IEC 18004, 16022, 15417, 15420, 16390, 15438) nie trafiają do repozytorium ani do kontekstu
  sesji (tak jak normy PKN w innych projektach). Piszemy ze źródeł publicznych wymienionych w `docs/provenance.md`;
  wątpliwość, której nie rozstrzyga źródło publiczne ani dekodery, zapisujemy jako pytanie do właściciela;
- **zero zależności i zero cgo**: `go.mod` w katalogu głównym nie ma sekcji `require`; narzędzia porównawcze w osobnych
  modułach;
- nazwy plików, pakietów i identyfikatorów po angielsku; repozytorium jest przeznaczone do publikacji, więc komentarze
  dokumentacyjne publicznego API (`doc.go`, eksportowane deklaracje, `Example*`) i `README.md` po angielsku; komentarze
  wewnętrzne, dokumenty projektowe (`docs/`, `requirements/`) i ten plik po polsku (reguła globalna o publikowanych
  projektach Go); błędy biblioteki po angielsku, ze stałym kodem;
- **przed publikacją** (nie wcześniej wymagane): osobny dokument metodologii porównań z koderami odniesienia (po
  angielsku), narzędzie pomiaru i surowy wynik przebiegu w repozytorium, odsyłacze z README (reguła globalna
  o porównaniach z konkurencją);
- fuzzing K5 (≥ 24 h) biegnie na Synology przez wspólną kolejkę, nie na Macu (reguła globalna o fuzzingu); wynik
  z hostem i sprzętem trafia do `docs/testing.md`;
- każdy obsługiwany element ma wymaganie w `requirements/` i test, który je wskazuje;
- każda decyzja = plik w `docs/adr/`; pytania bez decyzji w `docs/adr/open-questions.md`;
- liczby są datowane i podpisane sposobem pomiaru;
- opisy commitów po angielsku; przed commitem muszą przechodzić `gofmt`, `go vet ./...` i `go test ./...`.
