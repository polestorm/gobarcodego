# Comparison with other Go barcode libraries

Written by `go run . rivals` in `tools/compare` on 2026-11-29 at commit `42c5a9e` (darwin/arm64, 10 CPU, go1.26.6); do not edit by hand. Method, corpus
and settings: [methodology.md](methodology.md). Raw result: [measurements/rivals.json](measurements/rivals.json).
🥇 marks the best value in a row.

## Versions

|  | gobarcodego | boombuler/barcode | makiuchi-d/gozxing | skip2/go-qrcode | yeqown/go-qrcode | rsc.io/qr |
|---|:---:|:---:|:---:|:---:|:---:|:---:|
| Version measured | `42c5a9e` | `v1.1.1` | `v0.1.1` | `v0.0.0-20200617195104-da1b6568686e` | `v2.3.0` | `v0.2.0` |

## Symbols read back

Of the corpus samples every library can be given (text without GS1 options; the count is in the first column),
the number for which the library produced a symbol that two independent decoders read back as exactly the input.
A dash means the library does not encode the symbology.

| Symbology (samples) | gobarcodego | boombuler/barcode | makiuchi-d/gozxing | skip2/go-qrcode | yeqown/go-qrcode | rsc.io/qr |
|---|:---:|:---:|:---:|:---:|:---:|:---:|
| QR Code (1558) | 1476 🥇 | 1476 🥇 | 1476 🥇 | 1476 🥇 | 1475 | 1476 🥇 |
| Data Matrix (1038) | 1038 🥇 | 962 | 1038 🥇 | – | – | – |
| PDF417 (761) | 752 🥇 | 178 | – | – | – | – |
| Code 128 (2000) | 2000 🥇 | 2000 🥇 | 2000 🥇 | – | – | – |
| EAN-13 (2000) | 2000 🥇 | 2000 🥇 | 2000 🥇 | – | – | – |
| EAN-8 (2000) | 2000 🥇 | 2000 🥇 | 2000 🥇 | – | – | – |
| UPC-A (2000) | 2000 🥇 | – | 2000 🥇 | – | – | – |
| ITF-14 (2000) | 2000 🥇 | 2000 🥇 | 2000 🥇 | – | – | – |

## Why a sample was not read back

"Refused" is an error that says the data does not fit; "error" is any other error or a panic; "unreadable" is a
symbol that was produced but that at least one of the two decoders did not read back as the input.

| Symbology | Library | Samples | Refused | Error | Unreadable | Example |
|---|---|---:|---:|---:|---:|---|
| QR Code | gobarcodego | 1558 | 82 | 0 | 0 |  |
| QR Code | boombuler/barcode | 1558 | 82 | 0 | 0 |  |
| QR Code | makiuchi-d/gozxing | 1558 | 82 | 0 | 0 |  |
| QR Code | skip2/go-qrcode | 1558 | 82 | 0 | 0 |  |
| QR Code | yeqown/go-qrcode | 1558 | 82 | 0 | 1 | sample 139 (utf8, 4 bytes): zxing: read 4 byte(s) "\x83\x98\x86\xfb", want 4 byte(s) "S伴" |
| QR Code | rsc.io/qr | 1558 | 82 | 0 | 0 |  |
| Data Matrix | gobarcodego | 1038 | 0 | 0 | 0 |  |
| Data Matrix | boombuler/barcode | 1038 | 76 | 0 | 0 |  |
| Data Matrix | makiuchi-d/gozxing | 1038 | 0 | 0 | 0 |  |
| PDF417 | gobarcodego | 761 | 9 | 0 | 0 |  |
| PDF417 | boombuler/barcode | 761 | 20 | 0 | 563 | sample 0 (digits, 56 bytes): zxing: not read: no symbol found |
| Code 128 | gobarcodego | 2000 | 0 | 0 | 0 |  |
| Code 128 | boombuler/barcode | 2000 | 0 | 0 | 0 |  |
| Code 128 | makiuchi-d/gozxing | 2000 | 0 | 0 | 0 |  |
| EAN-13 | gobarcodego | 2000 | 0 | 0 | 0 |  |
| EAN-13 | boombuler/barcode | 2000 | 0 | 0 | 0 |  |
| EAN-13 | makiuchi-d/gozxing | 2000 | 0 | 0 | 0 |  |
| EAN-8 | gobarcodego | 2000 | 0 | 0 | 0 |  |
| EAN-8 | boombuler/barcode | 2000 | 0 | 0 | 0 |  |
| EAN-8 | makiuchi-d/gozxing | 2000 | 0 | 0 | 0 |  |
| UPC-A | gobarcodego | 2000 | 0 | 0 | 0 |  |
| UPC-A | makiuchi-d/gozxing | 2000 | 0 | 0 | 0 |  |
| ITF-14 | gobarcodego | 2000 | 0 | 0 | 0 |  |
| ITF-14 | boombuler/barcode | 2000 | 0 | 0 | 0 |  |
| ITF-14 | makiuchi-d/gozxing | 2000 | 0 | 0 | 0 |  |

## Symbol size against gobarcodego

On the samples both libraries encoded readably: how often the other library's symbol is larger or smaller than
gobarcodego's (QR: version; Data Matrix: number of modules), for the same data and error correction level.

| Symbology | Library | Compared | Larger than gobarcodego | Smaller than gobarcodego |
|---|---|---:|---:|---:|
| QR Code | boombuler/barcode | 1476 | 161 (10.9%) | 10 (0.7%) |
| QR Code | makiuchi-d/gozxing | 1476 | 182 (12.3%) | 0 (0.0%) |
| QR Code | skip2/go-qrcode | 1476 | 34 (2.3%) | 13 (0.9%) |
| QR Code | yeqown/go-qrcode | 1475 | 161 (10.9%) | 10 (0.7%) |
| QR Code | rsc.io/qr | 1476 | 161 (10.9%) | 10 (0.7%) |
| Data Matrix | boombuler/barcode | 962 | 543 (56.4%) | 0 (0.0%) |
| Data Matrix | makiuchi-d/gozxing | 1038 | 3 (0.3%) | 0 (0.0%) |

## QR mask patterns

The mask pattern read from the QR symbols of each library for the same inputs (the first 400 samples of the common
scope, up to 300 bytes). A QR encoder is expected to try the eight patterns and keep the one with the lowest
penalty score, so that the symbol has no large blank areas or shapes a reader takes for a finder pattern; a
library that always uses one pattern skips that step.

|  | gobarcodego | boombuler/barcode | makiuchi-d/gozxing | skip2/go-qrcode | yeqown/go-qrcode | rsc.io/qr |
|---|:---:|:---:|:---:|:---:|:---:|:---:|
| Mask patterns used | 8 different | 8 different | 8 different | 8 different | 8 different | always pattern 0 |

## Time to encode one symbol

Median of 7 runs, encoding only (no image). Memory is what one call allocates.

|  | gobarcodego | boombuler/barcode | makiuchi-d/gozxing | skip2/go-qrcode | yeqown/go-qrcode | rsc.io/qr |
|---|:---:|:---:|:---:|:---:|:---:|:---:|
| QR Code, 63 characters: time | 11.6 µs | 1044.5 µs | 146.4 µs | 258.2 µs | 182.0 µs | 10.0 µs 🥇 |
| memory, allocations | 3.0 kB in 18 🥇 | 127.3 kB in 743 | 142.7 kB in 1013 | 236.4 kB in 5804 | 106.5 kB in 2195 | 28.3 kB in 71 |
| QR Code with the mask fixed by the caller (`qr.Options.Mask`), no mask selection: time | 7.8 µs |  |  |  |  |  |
| Data Matrix, 39 characters: time | 4.3 µs | 8.6 µs | 4.0 µs 🥇 | – | – | – |
| memory, allocations | 9.4 kB in 17 | 33.7 kB in 257 | 2.6 kB in 44 🥇 | – | – | – |
| PDF417, 71 characters: time | 24.7 µs | 8.1 µs 🥇 | – | – | – | – |
| memory, allocations | 5.5 kB in 22 🥇 | 9.2 kB in 86 | – | – | – | – |
| Code 128, 13 characters: time | 0.5 µs 🥇 | 0.9 µs | 0.8 µs | – | – | – |
| memory, allocations | 0.3 kB in 4 🥇 | 1.3 kB in 7 | 1.3 kB in 12 | – | – | – |
| EAN-13, 13 characters: time | 0.1 µs 🥇 | 0.3 µs | 0.3 µs | – | – | – |
| memory, allocations | 0.2 kB in 4 🥇 | 0.7 kB in 5 | 0.5 kB in 8 | – | – | – |

## Size and dependencies

A program that encodes one QR Code with the library, minus the same program without it
(`go build -trimpath -ldflags="-s -w"`, cgo off); modules outside the standard library that the program pulls in.

|  | gobarcodego | boombuler/barcode | makiuchi-d/gozxing | skip2/go-qrcode | yeqown/go-qrcode | rsc.io/qr |
|---|:---:|:---:|:---:|:---:|:---:|:---:|
| Added to a program (QR only) | 67 kB 🥇 | 102 kB | 1027 kB | 255 kB | 404 kB | 67 kB |
| Other modules required | 0 🥇 | 0 🥇 | 2 | 0 🥇 | 2 | 0 🥇 |
