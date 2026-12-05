# Changelog

Versions follow semantic versioning. In 0.x the API may grow; an incompatible change needs a decision record in
`docs/adr/`. Release tags are signed from v0.1.0 on.

## v0.1.0 (not yet tagged)

First release. Stages 0 to 10 of the plan (`docs/roadmap.md`).

- Encoders, each returning a `*barcode.Symbol` (a grid of modules with the quiet zone the symbology requires;
  rows that repeat are stored once, with their height in `RowHeight`: the bars of a linear symbol, the rows of
  PDF417):
  - `qr`: QR Code Model 2, versions 1 to 40, levels L, M, Q, H; numeric, alphanumeric, byte and kanji modes
    with the segmentation that gives the fewest bits; ECI; GS1 (FNC1 in first position); forced version and mask.
  - `datamatrix`: Data Matrix ECC 200, all 24 square and 6 rectangular sizes; ASCII, C40, Text, X12, EDIFACT
    and Base 256 with the choice that gives the fewest codewords; GS1 DataMatrix.
  - `pdf417`: PDF417 with text, byte and numeric compaction chosen for the fewest codewords, error correction
    levels 0 to 8, automatic or forced shape, ECI.
  - `linear`: Code 128 (sets A, B and C chosen for the shortest symbol), GS1-128, EAN-13, EAN-8, UPC-A and
    ITF-14 with bearer bars; check digits are computed or verified.
- `gs1`: GS1 element strings in bracketed notation to encoder data with FNC1 separators and back; syntax checks
  against the table of Application Identifiers generated from the GS1 Barcode Syntax Dictionary; check digits;
  the GS1 symbol specification tables (General Specifications 26.0) with a check of a print size and the choice
  of a module size for a printer resolution.
- `render`: SVG in millimetres with one `<path>` per symbol and no `id`, `<defs>`, `url(#)`, script or text, so
  that many symbols can share one HTML page or PDF; PNG. The same input gives the same bytes.
- Errors are `*barcode.Error` values with the stable codes `too-large`, `invalid-option` and `invalid-data`.
- No cgo and no dependencies outside the Go standard library. Requires Go 1.22 or newer.

Measured (`docs/testing.md`, `docs/measurements`): every symbol of 100,000 random inputs per symbology read
back by two independent decoders for QR Code, Data Matrix, PDF417, Code 128, GS1-128, EAN-13, EAN-8, UPC-A and ITF-14;
QR versions and Data Matrix sizes not larger than those of libqrencode, zxing-cpp and libdmtx for the same
bytes in at least 99% of cases; PDF417 data codewords not more than those of zxing-cpp for the same bytes.

Fuzzing: `FuzzEncode` ran for 72.6 core-hours (12 workers, each on its own core, for 6 h 3 min; 1.75 billion
executions) and for 24 h 10 min of wall-clock time on linux/amd64 (3 workers, 344 million executions),
both without a failure.

Print and scan: all 20 symbols of the sample sheet (`docs/print-test`) printed at 100% and read by a phone.
