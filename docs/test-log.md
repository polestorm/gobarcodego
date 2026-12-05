# Test log

What each release went through before and after it was tagged: fuzzing campaigns and runs over the test
corpora. Entries are appended and never edited; a repeated run gets a new line. The method of the corpus runs
is in [`methodology.md`](methodology.md), the tables in [`comparison.md`](comparison.md), the raw results in
[`measurements/`](measurements/), and the dated notes (in Polish) in [`testing.md`](testing.md). The format is
the same in every go*go repository.

Fuzzing time is given as **core-hours**: wall-clock time × fuzzing processes, one process per core, so the work
is split over cores without any process slowing another. A campaign marked **wall-clock** ran its full time on
the clock; on the Synology NAS time is counted on the clock only. The test binaries of the campaigns are built
with `-fuzz`, so they carry coverage instrumentation. `FuzzEncode` (`internal/project`) runs every encoder on
random data and options and reads every symbol back with the module's own decoder (`internal/verify`); a
failure is a panic, a symbol read back to other data, or an error other than an explicit `too-large`.
`FuzzParse` (`gs1`) runs the parser of GS1 element strings.

## v0.1.0 (2026-12-05)

The runs below were made before the tag `v0.1.0`. The encoders of the tag are those of `42c5a9e`, so the
runs on `42c5a9e` and later commits (the fuzzing campaigns, the full PDF417 run) tested the released code;
the earlier rows come from development. The release is described in [`CHANGELOG.md`](CHANGELOG.md).

### Fuzzing

| Fuzzer | Where | From – to | Wall-clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzEncode` | Apple M4 laptop, checks after stages 2–9 | 2026-11-27 – 2026-11-28 | 30 to 60 s each | 2 | below 0.1 | not recorded | | none |
| `FuzzEncode` | Apple M4 laptop, `8ba6c09` | 2026-11-29 | 15 min | 4 | 1.00 | 907 002 | | none |
| `FuzzEncode` | Apple M4 laptop, `49267aa` (encoders as in `42c5a9e`) | 2026-11-30 | 15 min | 2 | 0.50 | 1 471 347 | 380 | none |
| `FuzzParse` | M5 Pro (Apple M5 Pro, 15 cores, 24 GB, darwin/arm64), `42c5a9e` | 2026-12-01 04:17 – 04:47 | 30 min | 12 | 6.0 | 1 101 026 090 | 257 | none |
| `FuzzEncode` | M5 Pro (Apple M5 Pro, 15 cores, 24 GB, darwin/arm64), `42c5a9e` | 2026-12-01 04:47 – 10:50 | 6 h 3 min | 12 | **72.6** | 1 753 570 589 | 1 222 | none |
| `FuzzParse` | Synology DS224+ (Celeron J4125, 4 cores, linux/amd64), `dec85f5` (encoders as in `42c5a9e`) | 2026-12-01 10:24 – 10:54 | 30 min | 3 | wall-clock | 66 847 521 | 248 | none |
| `FuzzEncode` | Synology DS224+ (Celeron J4125, 4 cores, linux/amd64), `dec85f5` (encoders as in `42c5a9e`) | started 2026-12-01 10:54 | 24 h 10 min planned, **wall-clock** | 3 | wall-clock | | | |
| `FuzzEncode` | Synology DS224+ (Celeron J4125, 4 cores, linux/amd64), `dec85f5` (encoders as in `42c5a9e`) | 2026-12-01 10:54 – 2026-12-02 11:04 | **24 h 10 min, wall-clock** | 3 | wall-clock | 344 090 336 | 1 269 | none |
| `FuzzEncode` | M6 (Apple M6, 12 cores, 16 GB, darwin/arm64), `42c5a9e` | 2026-12-01 10:01 – 2026-12-02 04:11 | 18 h 10 min | 6 | 109.0 | 3 148 980 994 | 1 257 | none |

A job for `42c5a9e` queued on the Synology NAS on 2026-11-29 did not fuzz: its `FuzzEncode` stopped in the
first second because the job script called the test binary by a relative path while the test changes its
working directory. It is not counted; the job `dec85f5` replaces it.

### Test corpora

All runs use seed 1, PNG at 4 pixels per module, and the external programs listed in
[`methodology.md`](methodology.md). "Read" means decoded to exactly the input data by both decoders; inputs
too long for the symbology are refused with `too-large` and not counted.

| Date | Commit | Corpus | Result | Raw result |
|---|---|---|---|---|
| 2026-11-27 | `0741851` | read through PDF: SVG placed in a page by gopdfgo, rasterised at 300 dpi, 1 000 inputs per symbology | QR 956 / 956, every other symbology 1 000 / 1 000 | [`pdf-read-1000.json`](measurements/pdf-read-1000.json) |
| 2026-11-28 | `154a1f0` | read rate, 100 000 inputs per symbology, eight symbologies | QR 96 437 / 96 437, Data Matrix 99 997 / 99 998, Code 128 99 999 / 100 000, GS1-128, EAN-13, EAN-8, UPC-A, ITF-14 100 000 / 100 000 each; both misses were false reports of a decoder (`differences.md`) | [`full-154a1f0/`](measurements/full-154a1f0/) |
| 2026-11-28 | `154a1f0` | size against libqrencode, zxing-cpp and libdmtx, 100 000 inputs | QR version not larger for 99.33% of the reference symbols carrying the same bytes; Data Matrix 100% | [`full-154a1f0/`](measurements/full-154a1f0/) |
| 2026-11-28 | `5483600` (encoders as in `154a1f0`) | read rate of Data Matrix and Code 128 repeated with a second decoder setting on a miss | Data Matrix 99 998 / 99 998 (115 libdmtx reads on the second setting), Code 128 100 000 / 100 000 (1 zxing-cpp read on the second setting) | [`full-5483600/`](measurements/full-5483600/) |
| 2026-11-28 | `7da738e` | PDF417 read rate (18 000 inputs) and data codewords (9 000 inputs); one external decoder | 16 768 / 16 768 read by zxing-cpp and the module's own decoder | [`pdf417-7da738e/`](measurements/pdf417-7da738e/) |
| 2026-11-29 | `213479c` | PDF417 read through PDF, 1 000 inputs | 931 / 931 | [`pdf-read-pdf417-1000.json`](measurements/pdf-read-pdf417-1000.json) |
| 2026-11-29 | `8ba6c09` | PDF417 read rate (18 000 inputs) with zxing-cpp and pdf417decoder, data codewords (9 000 inputs) | 16 768 / 16 768; codewords not more than zxing-cpp for 100% of the same bytes | [`pdf417-8ba6c09/`](measurements/pdf417-8ba6c09/) |
| 2026-11-29 | `42c5a9e` | comparison with five other Go libraries, 2 000 inputs per symbology | tables in [`comparison.md`](comparison.md) | [`rivals.json`](measurements/rivals.json) |
| 2026-12-01 | `218fb1e` (encoders as in `42c5a9e`) | PDF417 read rate, 100 000 inputs, zxing-cpp and pdf417decoder | 93 138 / 93 138 | [`pdf417-218fb1e/`](measurements/pdf417-218fb1e/) |
| 2026-12-01 | `218fb1e` (encoders as in `42c5a9e`) | PDF417 data codewords against ZXingWriter, 100 000 inputs | not more for 100% of the 98 444 reference symbols carrying the same bytes | [`pdf417-218fb1e/`](measurements/pdf417-218fb1e/) |
| 2026-12-05 | sheet from `213479c` | print and scan: the 20 symbols of the sample sheet printed at 100% and read by a phone | 20 / 20 | [`print-test/README.md`](print-test/README.md) |
