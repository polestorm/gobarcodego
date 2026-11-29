# gobarcodego

Generates barcodes in pure Go and writes them as SVG or PNG: QR Code, Data Matrix ECC 200, Code 128, GS1-128,
GS1 DataMatrix, GS1 QR, EAN-13, EAN-8, UPC-A, ITF-14 and PDF417. No cgo, no dependencies outside the Go standard library.

Status: in development. All symbologies, package gs1 and SVG/PNG output work; the 24-hour fuzzing run
and the print test are still to come; PDF417 is new: its full 100 000-sample read measurement is still to come. Measurements: [docs/testing.md](docs/testing.md), method in
[docs/methodology.md](docs/methodology.md), raw results in [docs/measurements](docs/measurements).

API:

```go
sym, err := qr.Encode([]byte("https://example.com/d/F-31/3"), qr.Options{Level: qr.M})
svg := render.SVG(sym, render.Options{ModuleMM: 0.5})        // mm units, quiet zone included, one <path>

ean, err := linear.EAN13([]byte("590123412345"), linear.Options{})   // check digit appended; ean.Text for HRI

doc, err := pdf417.Encode([]byte("Shipment 00340123450000000018"), pdf417.Options{})

data, err := gs1.Parse("(01)09506000134352(17)261231(10)AB-12")
dm, err := datamatrix.Encode(data, datamatrix.Options{GS1: true})

spec, _ := gs1.LookupSymbolSpec(gs1.SST6, gs1.GS1DataMatrix)   // healthcare label: 0.254–0.990 mm
x, dots, ok := spec.FitX(300)                                  // module size in whole printer dots
```

Encoders return a `*barcode.Symbol` (a grid of modules with its quiet zone); errors are `*barcode.Error` values
with a stable code such as `too-large`.

Goals:

- **every symbol decodes**: each generated symbol is checked by independent decoders on a large random corpus;
- **no larger than needed**: QR versions and Data Matrix sizes no larger than those of established encoders;
- **print-ready SVG**: sizes in millimetres, the quiet zone the symbology requires, one path per symbol, no ids,
  `<defs>` or `url(#)`, so many symbols can sit on one HTML page or PDF without collisions;
- **GS1 done right**: FNC1 placement from the Application Identifier table, check digits, and the GS1 symbol
  specification tables (smallest, target and largest module size per use) with a check against printer
  resolution;
- **deterministic**: the same input and options give the same bytes.

Not in scope: decoding images, print quality grading, Micro QR, rMQR, Aztec, MaxiCode, DotCode, MicroPDF417,
Macro PDF417,
QR Structured Append (one message split across several symbols), human-readable text
under linear symbols (the caller lays it out; the library returns the text).

Licence: Apache 2.0.
