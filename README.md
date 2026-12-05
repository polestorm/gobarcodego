# gobarcodego

Generates barcodes in pure Go and writes them as SVG or PNG: QR Code, Data Matrix ECC 200, PDF417, Code 128,
GS1-128, EAN-13, EAN-8, UPC-A and ITF-14, with GS1 element strings checked against the table of Application
Identifiers. Written from public specifications, with no cgo and no dependencies outside the Go standard
library.

Compared with five other Go libraries[^ref] on the same generated input, read back by the same independent
decoders (corpus and method are linked under the table):

| | gobarcodego | [boombuler/barcode](https://github.com/boombuler/barcode) 1.1.1 | [gozxing](https://github.com/makiuchi-d/gozxing) 0.1.1 | [skip2/go-qrcode](https://github.com/skip2/go-qrcode) | [yeqown/go-qrcode](https://github.com/yeqown/go-qrcode) 2.3.0 | [rsc.io/qr](https://pkg.go.dev/rsc.io/qr) 0.2.0 |
|---|:---:|:---:|:---:|:---:|:---:|:---:|
| QR Code: symbols read back, of 1558 inputs[^read] | 1476 🥇 | 1476 🥇 | 1476 🥇 | 1476 🥇 | 1475 | 1476 🥇 |
| Data Matrix: read back, of 1038 | 1038 🥇 | 962 | 1038 🥇 | – | – | – |
| PDF417: read back, of 761 | 752 🥇 | 178 | – | – | – | – |
| Code 128, EAN-13, EAN-8, ITF-14: read back, of 2000 each | 2000 🥇 | 2000 🥇 | 2000 🥇 | – | – | – |
| UPC-A: read back, of 2000 | 2000 🥇 | – | 2000 🥇 | – | – | – |
| QR symbols larger than gobarcodego's[^size] |  | 10.9% | 12.3% | 2.3% | 10.9% | 10.9% |
| QR symbols smaller than gobarcodego's |  | 0.7% | 0.0% | 0.9% | 0.7% | 0.7% |
| Data Matrix symbols larger than gobarcodego's |  | 56.4% | 0.3% | – | – | – |
| Data Matrix symbols smaller than gobarcodego's |  | 0.0% | 0.0% | – | – | – |
| Time, QR Code of a 63-character URL[^bench] | 11.6 µs | 1045 µs | 146 µs | 258 µs | 182 µs | 10.0 µs 🥇 |
| Chooses the QR mask pattern by penalty score[^mask] | yes | yes | yes | yes | yes | always pattern 0 |
| Time with the mask fixed by the caller[^fixed] | 7.8 µs 🥇 |  |  |  |  | 10.0 µs |
| Memory allocated for it | 3.0 kB 🥇 | 127 kB | 143 kB | 236 kB | 107 kB | 28 kB |
| Time, Data Matrix of 39 characters | 4.3 µs | 8.6 µs | 4.0 µs 🥇 | – | – | – |
| Time, PDF417 of 71 characters | 24.7 µs | 8.1 µs 🥇 | – | – | – | – |
| Time, Code 128 of 13 characters | 0.5 µs 🥇 | 0.9 µs | 0.8 µs | – | – | – |
| Memory allocated for it | 0.3 kB 🥇 | 1.3 kB | 1.3 kB | – | – | – |
| Added to a program (QR only)[^prog] | 67 kB 🥇 | 102 kB | 1027 kB | 255 kB | 404 kB | 67 kB |
| Other modules required | 0 🥇 | 0 🥇 | 2 | 0 🥇 | 2 | 0 🥇 |
| GS1 element strings (FNC1, syntax, check digits) | yes | no | no | no | no | no |
| Output | SVG in millimetres, PNG, module grid | image | bit matrix | PNG, image | image file, terminal | PNG, image |
| Reads barcodes | no | no | yes | no | no | no |
| Other symbologies[^other] | – | Aztec, Code 39, Code 93, Codabar, 2 of 5 | Code 39, Code 93, Codabar, UPC-E; more for reading | – | – | – |
| License | Apache 2.0 | MIT | MIT and Apache 2.0 | MIT | MIT | BSD 3-Clause |
| GitHub popularity[^pop] | new | 1,566 stars | 676 stars | 3,019 stars | 869 stars | 312 stars |

Where the input comes from: [The test corpus](#the-test-corpus). How each number was measured and how to
repeat it: [How the comparison was measured](#how-the-comparison-was-measured), in full in
[docs/methodology.md](docs/methodology.md); all tables: [docs/comparison.md](docs/comparison.md); raw result:
[docs/measurements/rivals.json](docs/measurements/rivals.json).

[^ref]: The libraries are only run, through their public API; gobarcodego is written from public
    specifications, not from the source code of other encoders ([docs/provenance.md](docs/provenance.md)).
[^read]: The inputs are the part of the corpus every library can be given: text, no GS1 options. "Read back"
    means the library produced a symbol and two independent decoders (zxing-cpp with zbar, libdmtx or
    pdf417decoder) both returned exactly the input. The inputs not read back are, for QR Code, 82 that are too
    long for any QR Code and that every library refuses; for the rest see
    [docs/comparison.md](docs/comparison.md). 🥇 marks the best value in a row.
[^size]: Share of the inputs that both libraries encoded readably, for the same error correction level. Where
    another library's QR Code is smaller, it leaves out the ECI header that says the text is UTF-8, which
    gobarcodego writes by default for text outside ASCII ([docs/differences.md](docs/differences.md)).
[^bench]: Median of 7 runs on one Apple M4 laptop, Go 1.26.6; encoding only, no image.
[^mask]: Measured: the mask pattern was read from each library's symbols for the same inputs. A QR encoder is
    expected to try the eight patterns and keep the one with the lowest penalty score, so that the symbol has no
    large areas of one colour and nothing a reader could take for a finder pattern. rsc.io/qr always uses
    pattern 0, which is why it is the fastest in the row above.
[^fixed]: gobarcodego with `qr.Options{Mask: qr.Mask0}`, which skips the same step. This is an opt-in that gives
    up a safeguard for readability: the symbol is valid, but may be harder to read from a poor print. The
    default keeps the selection.
[^prog]: Size of a program that encodes one QR Code, minus the same program without a barcode library;
    `go build -trimpath -ldflags="-s -w"`, macOS arm64.
[^other]: According to the documentation of each library; not measured.
[^pop]: Stars on 2026-11-29.

## Why gobarcodego

- **Every symbol is checked by decoders it does not share code with.** 100,000 random inputs per symbology,
  across all versions, sizes, modes and error correction levels, each read back by two independent decoders:
  [docs/testing.md](docs/testing.md).
- **Symbols as small as the data allows.** The encoders search for the shortest encoding (QR segments,
  Data Matrix encodation schemes, Code 128 sets, PDF417 compaction modes) instead of picking one mode for the
  whole input. QR versions and Data Matrix sizes are not larger than those of libqrencode, zxing-cpp and libdmtx
  for the same bytes in at least 99% of cases.
- **GS1 built in.** `gs1.Parse("(01)09506000134352(17)261231(10)AB-12")` checks every element against the
  table of Application Identifiers generated from the GS1 Barcode Syntax Dictionary (length, character set,
  check digits) and places FNC1 where the standard requires it, for GS1 DataMatrix, GS1 QR Code and GS1-128.
  The GS1 symbol specification tables say which module sizes a use allows and pick one for a printer resolution.
- **SVG made for print and for embedding.** Sizes in millimetres, the quiet zone the symbology requires, one
  `<path>` per symbol, and no `id`, `<defs>`, `url(#)`, script or text, so any number of symbols can sit on one
  HTML page or in one PDF without colliding.
- **The same bytes every time**, on every system and Go version: no clock, no randomness, no map order.
- **Small and self-contained**: 67 kB added to a program for QR Code, no other modules, no cgo.
- **Evidence, not claims**: 86 numbered requirements, each with a test; every number here comes from a tool in
  the repository and a raw result next to it.

Where it is weaker: rsc.io/qr encodes a QR Code about a tenth faster by default, because it skips the choice
of the mask pattern (with the mask fixed, gobarcodego is the faster of the two); boombuler/barcode encodes
PDF417 three times faster, though most of its PDF417 symbols were not read back; gozxing encodes Data Matrix
slightly faster and with less memory. It does not read barcodes (gozxing does), draws no text
under linear symbols (it returns the text for the caller to lay out), and has no Aztec, Code 39, Code 93,
Codabar, UPC-E, Micro QR or DataBar. It is new and has no users outside the family of libraries it was written
for.

## Contents

- [Why gobarcodego](#why-gobarcodego) · [Usage](#usage) · [Status](#status) · [Structure](#structure) ·
  [The test corpus](#the-test-corpus) · [How the comparison was measured](#how-the-comparison-was-measured) ·
  [Documentation](#documentation) · [License](#license)
- [All comparison tables](docs/comparison.md)

## Usage

```go
import (
	"github.com/polestorm/gobarcodego/datamatrix"
	"github.com/polestorm/gobarcodego/gs1"
	"github.com/polestorm/gobarcodego/linear"
	"github.com/polestorm/gobarcodego/pdf417"
	"github.com/polestorm/gobarcodego/qr"
	"github.com/polestorm/gobarcodego/render"
)

sym, err := qr.Encode([]byte("https://example.com/d/F-31/3"), qr.Options{Level: qr.M})
svg := render.SVG(sym, render.Options{ModuleMM: 0.5}) // millimetres, quiet zone included, one <path>
png, err := render.PNG(sym, 8)                         // 8 pixels per module

ean, err := linear.EAN13([]byte("590123412345"), linear.Options{}) // check digit appended; ean.Text for the caller to print

doc, err := pdf417.Encode([]byte("Shipment 00395212345000000015"), pdf417.Options{})

data, err := gs1.Parse("(01)09506000134352(17)261231(10)AB-12") // syntax checked, FNC1 placed
dm, err := datamatrix.Encode(data, datamatrix.Options{GS1: true})

spec, _ := gs1.LookupSymbolSpec(gs1.SST6, gs1.GS1DataMatrix) // healthcare label: 0.254–0.990 mm per module
x, dots, ok := spec.FitX(300)                                // a whole number of dots of a 300 dpi printer
```

Every encoder returns a `*barcode.Symbol`: a grid of dark and light modules with the quiet zone its symbology
requires. A linear symbol stores its bars once (one row, with the bar height in `Symbol.RowHeight`) and carries
its human-readable text in `Symbol.Text`; `Symbol.Dark(x, y)` reads any symbol module by module. Errors are
`*barcode.Error` values with one of three stable codes, `too-large`, `invalid-option` and `invalid-data`, so a
caller can tell "the data does not fit" from a mistake without parsing a message.

The options of each package are documented on pkg.go.dev: error correction level, forced version and mask, ECI
and Shift JIS for QR Code; shape and forced size for Data Matrix; level, columns, rows and row height for
PDF417; bar height and bearer bars for the linear symbologies; module size and colours for the output.

## Status

Version 0.1.0. The API may still change before 1.0. Requires Go 1.22 or newer.

- Read rate: 100,000 of 100,000 random inputs per symbology read back by two independent decoders for QR Code,
  Data Matrix, PDF417, Code 128, GS1-128, EAN-13, EAN-8, UPC-A and ITF-14 (inputs too long for the symbology are
  refused with `too-large` and not counted).
- Size: QR versions not larger than the best of libqrencode and zxing-cpp for 99.33% of inputs with the same
  bytes; Data Matrix sizes not larger than the best of libdmtx and zxing-cpp for 100%; PDF417 data codewords
  not more than those of zxing-cpp for 100%.
- Through PDF: symbols written as SVG, placed in a page, converted to PDF and rasterised at 300 dpi are read
  back in every case measured (1,000 inputs per symbology).
- Requirements: 86 of 86 have a test.
- Fuzzing: `FuzzEncode` ran for 72.6 core-hours (12 workers, each on its own core, for 6 h 3 min on an Apple
  M5 Pro; 1.75 billion executions) without a failure; every symbol it produced was read back by the module's
  own decoder. A 24-hour wall-clock run on linux/amd64 (Synology NAS, 3 workers, 344 million executions) also
  ended without a failure; every run is listed in [docs/test-log.md](docs/test-log.md).
- Print and scan: all 20 symbols of the sample sheet ([docs/print-test](docs/print-test/)), every symbology at
  its nominal and at its smallest intended size, printed at 100% and read by a phone (2026-12-05).

## Structure

| Path | Content |
|---|---|
| `qr`, `datamatrix`, `pdf417`, `linear` | the encoders |
| `gs1` | GS1 element strings, Application Identifiers, check digits, symbol specification tables |
| `render` | SVG and PNG output |
| `barcode` | the shared `Symbol` and `Error` types |
| `internal` | Reed–Solomon arithmetic, generated tables, the test decoder of ideal matrices, the corpus generator, tests of the whole module |
| `requirements` | the numbered requirements (in Polish); each is named by a test |
| `testdata` | public vectors and the first samples of the corpus |
| `tools/compare` | the measuring tool, a separate module so that the library has no dependencies |
| `tools/evidence` | builds the evidence pack: requirements, tests, results, checksums |
| `docs` | methodology, comparison, measurements, decisions, changelog |

## The test corpus

Every input used in a table can be obtained by anyone:

- **Generated inputs.** All read-rate, size and comparison numbers use inputs generated from a seed: sample
  *i* of a symbology depends only on the symbology, the seed and *i*. Each symbology has several classes of
  data (digits, text, UTF-8 in several scripts, binary, GS1 element strings and others) in equal shares, with
  lengths spread up to the capacity of the largest symbol. `go run . gen -symbology qr -seed 1 -n 2000` in
  `tools/compare` prints them as JSON lines for use with any other program; every report records its seed and
  sample count.
- **The first 50 samples of every symbology** are also stored in [`testdata/corpus`](testdata/corpus/), and a
  test compares them with the generator, so the generator cannot drift unnoticed.
- **Public vectors** ([`testdata/vectors`](testdata/vectors/)): element strings from the GS1 General
  Specifications with their place in the document, and QR Code and Data Matrix symbols of three reference
  encoders stored module by module, which the library must reproduce exactly.
- **No private data.** Product numbers in examples come from the ranges GS1 reserves for documentation.

Details: [`testdata/README.md`](testdata/README.md) (in Polish) and the "Input data" section of
[docs/methodology.md](docs/methodology.md).

## How the comparison was measured

One tool of the repository, a separate module, so that the library itself has no dependencies:

```sh
cd tools/compare
go run . tools                         # the decoders and reference encoders found, with versions
go run . read -n 100000                # read rate of gobarcodego, every symbology
go run . size -n 100000                # symbol size against reference encoders
go run . rivals -n 2000 -out ../../docs/measurements/rivals.json -doc ../../docs/comparison.md
```

Versions, installation, settings, commands and known sources of noise are in
[docs/methodology.md](docs/methodology.md). In short:

- The decoders are programs that share no code with gobarcodego: zxing-cpp for everything, plus zbar (QR Code
  and linear symbologies), libdmtx (Data Matrix) and pdf417decoder (PDF417). A symbol counts as read only when
  both decoders return exactly the input.
- The other Go libraries get the same inputs as text through their public API, with the error correction
  level of the sample and otherwise their defaults; the settings that differ from a default are listed in the
  methodology. Each returns a grid of modules, and the tool draws every grid the same way, so the comparison is
  of the symbols, not of the libraries' image code.
- Time is the median of 7 runs of encoding one typical input, without drawing; memory is what one call
  allocates. One machine.
- The measurements are dated and name the commit; they are repeated with the same tool when the code, the
  input or a library version changes, never edited by hand.

What the numbers do not show: decoders reading a clean image are more forgiving than a phone reading a print,
and the print-and-scan test is a single sheet on one printer and one phone. The comparison covers the inputs all libraries accept; GS1
data, rectangular Data Matrix and binary data are measured for gobarcodego only.

## Documentation

- pkg.go.dev: the API of each package, with examples.
- [docs/comparison.md](docs/comparison.md) and [docs/methodology.md](docs/methodology.md): all tables and how
  they were made; raw results in [docs/measurements](docs/measurements/).
- [docs/provenance.md](docs/provenance.md) (in Polish): the specifications the code is written from and the
  clean-room rules.
- [docs/test-log.md](docs/test-log.md): every fuzzing run and every corpus run, by release.
- [docs/CHANGELOG.md](docs/CHANGELOG.md): releases; tags are signed.
- In Polish: [docs/testing.md](docs/testing.md) (tests and dated measurements),
  [docs/differences.md](docs/differences.md) (where the output differs from reference encoders, and why),
  [requirements/](requirements/) (numbered requirements), [docs/adr/](docs/adr/) (decisions),
  [docs/roadmap.md](docs/roadmap.md).

## License

Apache 2.0. Data by other authors that the library is built from is listed in [NOTICE](NOTICE).
