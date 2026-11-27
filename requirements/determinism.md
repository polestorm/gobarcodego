# Powtarzalność, odporność, wydajność

| Id | Wymaganie | Źródło |
|---|---|---|
| DET-001 | Te same dane i opcje dają ten sam symbol oraz te same bajty SVG i PNG. | ADR 0001, K6 |
| DET-002 | Koder na dowolnych danych i opcjach nie panikuje: zwraca symbol odczytywany przez `internal/verify` do tych samych danych albo błąd `*barcode.Error`. | ADR 0001, K5 |
