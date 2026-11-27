# Arytmetyka: GF(256), Reed–Solomon, BCH

Pakiet `internal/rs`. Źródła publiczne: literatura o kodach Reeda–Solomona i BCH (np. Wikiversity, „Reed–Solomon codes
for coders”, https://en.wikiversity.org/wiki/Reed–Solomon_codes_for_coders — tylko opis matematyki), opis budowy QR
krok po kroku (https://www.thonky.com/qr-code-tutorial/: „Error Correction Coding”, „Format and Version Information”)
oraz opis Data Matrix w Wikipedii (https://en.wikipedia.org/wiki/Data_Matrix, przykład „123456”). Stałe (wielomiany
ciał, generatory BCH, maska) potwierdza dodatkowo odczyt dekoderami w K1.

| Id | Wymaganie | Źródło |
|---|---|---|
| RS-001 | Ciało QR to GF(256) z wielomianem x⁸+x⁴+x³+x²+1 (0x11D) i elementem pierwotnym α = 2; mnożenie spełnia aksjomaty ciała, a α ma rząd 255. | thonky, „Error Correction Coding” |
| RS-002 | Ciało Data Matrix to GF(256) z wielomianem x⁸+x⁵+x³+x²+1 (0x12D) i α = 2; te same własności. | Wikipedia, „Data Matrix” |
| RS-003 | Wielomian generujący dla n słów korekcji to iloczyn (x − α^(b+i)) dla i = 0…n−1; b = 0 dla QR, b = 1 dla Data Matrix. | thonky (tabela wielomianów generujących); Wikipedia |
| RS-004 | Słowa korekcji to reszta z dzielenia danych·xⁿ przez wielomian generujący: dane ze słowami korekcji mają zerowe syndromy we wszystkich n pierwiastkach, dla każdego n od 1 do 68 i każdej długości danych do 255 − n. | literatura RS |
| RS-005 | Publiczne przykłady są odtworzone co do bajta: QR 1-M „HELLO WORLD” (10 słów korekcji) i Data Matrix „123456” (5 słów korekcji). | thonky; Wikipedia |
| RS-006 | Informacja o formacie QR: 5 bitów danych, kod BCH(15,5) z generatorem 0x537, wynik po XOR z maską 0x5412; odległość Hamminga między dowolnymi dwoma z 32 słów co najmniej 7. | thonky, „Format and Version Information” |
| RS-007 | Informacja o wersji QR (wersje 7–40): 6 bitów numeru wersji, kod BCH(18,6) z generatorem 0x1F25, bez maski; odległość Hamminga między dowolnymi dwoma z 34 słów co najmniej 8. | thonky, „Format and Version Information” |
