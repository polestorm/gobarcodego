package gs1

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/gen"
)

func invalid(err error) bool { return errors.Is(err, &barcode.Error{Code: barcode.InvalidData}) }

// REQ: GS1-001
func TestTable(t *testing.T) {
	if len(dictionarySHA256) != 64 || len(table) < 200 {
		t.Fatalf("table has %d entries from dictionary %q", len(table), dictionarySHA256)
	}
	count := 0
	for i, e := range table {
		if len(e.lo) < 2 || len(e.lo) > 4 || len(e.hi) != len(e.lo) || e.hi < e.lo || strings.Trim(e.lo+e.hi, "0123456789") != "" {
			t.Errorf("entry %d: bad identifier range %s–%s", i, e.lo, e.hi)
		}
		// Słownik nie podaje tytułu dwóch identyfikatorów kuponów (8110, 8112).
		if len(e.parts) == 0 || e.title == "" && e.lo != "8110" && e.lo != "8112" {
			t.Errorf("(%s): no components or no title", e.lo)
		}
		for k, c := range e.parts {
			if !strings.ContainsRune("NXYZ", rune(c.kind)) || c.min < 1 || c.max < c.min {
				t.Errorf("(%s): bad component %+v", e.lo, c)
			}
			if c.min != c.max && k != len(e.parts)-1 {
				t.Errorf("(%s): a variable-length component is not the last one", e.lo)
			}
			if c.csum && (c.kind != 'N' || c.min != c.max) {
				t.Errorf("(%s): check digit in a component that is not fixed-length numeric", e.lo)
			}
		}
		// Żaden identyfikator nie jest początkiem innego: zakresy różnej długości nie mogą się zazębiać na
		// wspólnym początku.
		for _, o := range table {
			if len(o.lo) > len(e.lo) && o.lo[:len(e.lo)] <= e.hi && o.hi[:len(e.lo)] >= e.lo {
				t.Errorf("(%s–%s) is a prefix of (%s–%s)", e.lo, e.hi, o.lo, o.hi)
			}
		}
		count++
	}
	for _, tc := range []struct {
		code, title string
		fnc1        bool
		min, max    int
	}{
		{"00", "SSCC", false, 18, 18}, {"01", "GTIN", false, 14, 14}, {"10", "BATCH/LOT", true, 1, 20},
		{"17", "USE BY or EXPIRY", false, 6, 6}, {"21", "SERIAL", true, 1, 20}, {"3103", "NET WEIGHT (kg)", false, 6, 6},
		{"253", "GDTI", true, 13, 30}, {"414", "LOC No.", false, 13, 13}, {"8003", "GRAI", true, 14, 30},
	} {
		ai, ok := Lookup(tc.code)
		if !ok || ai.Code != tc.code || ai.Title != tc.title || ai.FNC1 != tc.fnc1 || ai.MinLength != tc.min || ai.MaxLength != tc.max {
			t.Errorf("Lookup(%s) = %+v, %v", tc.code, ai, ok)
		}
	}
	for _, code := range []string{"", "0", "05", "3106", "9999", "1", "1O", "010", "ab"} {
		if ai, ok := Lookup(code); ok {
			t.Errorf("Lookup(%q) = %+v, want no identifier", code, ai)
		}
	}
}

// REQ: GS1-002
func TestPredefinedLength(t *testing.T) {
	// GS1 General Specifications, tabela „Element strings with predefined length using GS1 Application
	// Identifiers”: dwie pierwsze cyfry identyfikatora → łączna długość elementu razem z identyfikatorem.
	predefined := map[string]int{
		"00": 20, "01": 16, "02": 16, "03": 16, "04": 18, "11": 8, "12": 8, "13": 8, "14": 8, "15": 8, "16": 8, "17": 8,
		"18": 8, "19": 8, "20": 4, "31": 10, "32": 10, "33": 10, "34": 10, "35": 10, "36": 10, "41": 16,
	}
	for _, e := range table {
		total, listed := predefined[e.lo[:2]]
		if listed == e.fnc1 {
			t.Errorf("(%s): FNC1 required %v, in the predefined length table %v", e.lo, e.fnc1, listed)
		}
		if lo, hi := e.lengths(); listed && (lo != hi || len(e.lo)+hi != total) {
			t.Errorf("(%s): value of %d–%d characters, the predefined length is %d with the identifier", e.lo, lo, hi, total)
		}
	}
}

// REQ: GS1-003
func TestParse(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		// Element o długości z góry określonej nie dostaje separatora, zmiennej długości dostaje, ostatni nie.
		{"(01)09506000134352", "0109506000134352"},
		{"(01)09506000134352(17)261231(10)AB-12", "01095060001343521726123110AB-12"},
		{"(01)09506000134352(10)AB-12(17)261231", "010950600013435210AB-12\x1d17261231"},
		{"(10)AB-12(21)S1(01)09506000134352", "10AB-12\x1d21S1\x1d0109506000134352"},
		{"(00)106141412345678908(3103)001750", "001061414123456789083103001750"},
		// Wartość o największej długości też dostaje separator.
		{"(10)ABCDEFGHIJKLMNOPQRST(21)1", "10ABCDEFGHIJKLMNOPQRST\x1d211"},
		// Nawiasy w wartości: otwierający ze znakiem ucieczki, zamykający wprost.
		{`(10)A\(1)B(21)X`, "10A(1)B\x1d21X"},
		{"(7003)2611271430(10)A", "70032611271430\x1d10A"},
	} {
		got, err := Parse(tc.in)
		if err != nil || string(got) != tc.want {
			t.Errorf("Parse(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
}

// REQ: GS1-004
func TestValueSyntax(t *testing.T) {
	good := []string{
		"(10)A", `(10)!"%&'*+,-./:;<=>?_`, `(10)az09AZ\()`, "(253)9506000134352", "(253)9506000134352ABC", "(253)950600013435212345678901234567",
		"(8003)09506000134352X", "(4330)001234", "(4330)001234-", "(423)276", "(423)276528056250040", "(8010)AB#-/09", "(242)123456",
		"(8030)AZaz09-_", "(20)07", "(8008)26112714", "(8008)2611271430", "(8008)261127143059",
	}
	for _, s := range good {
		if _, err := Parse(s); err != nil {
			t.Errorf("Parse(%q): %v", s, err)
		}
	}
	bad := []string{
		"(10)", "(10)ABCDEFGHIJKLMNOPQRSTU", "(10)A B", "(10)A#", "(10)\xc4\x85", "(01)0950600013435", "(01)095060001343521", "(01)0950600013435A",
		"(17)26123", "(253)950600013435", "(253)9506000134352ABCDEFGHIJKLMNOPQR", "(4330)001234--", "(423)27", "(423)2765",
		"(8010)ab", "(242)1234567", "(242)12A", "(8030)A.B", "(8008)261127143", "(20)7",
	}
	for _, s := range bad {
		if got, err := Parse(s); !invalid(err) || got != nil {
			t.Errorf("Parse(%q) = %q, %v; want invalid-data", s, got, err)
		}
	}
}

// REQ: GS1-005
func TestCheckDigit(t *testing.T) {
	for body, want := range map[string]byte{
		// GTIN-13, GTIN-8, GTIN-12, GTIN-14, SSCC: przykłady publiczne (GS1 General Specifications, Wikipedia);
		// ostatni wiersz (GLN) sprawdza tylko zgodność z niezależnym rachunkiem generatora.
		"590123412345": '7', "400638133393": '1', "7351353": '7', "03600029145": '2', "0950600013435": '2',
		"10614141234567890": '8', "950600000001": '5',
	} {
		got, err := CheckDigit(body)
		if err != nil || got != want || got != gen.CheckDigit([]byte(body)) {
			t.Errorf("CheckDigit(%s) = %c, %v; want %c", body, got, err, want)
		}
	}
	for _, bad := range []string{"", "12a", " 1"} {
		if _, err := CheckDigit(bad); !invalid(err) {
			t.Errorf("CheckDigit(%q): %v, want invalid-data", bad, err)
		}
	}
	// Każdy składnik z cyfrą kontrolną odrzuca wartość ze zmienioną cyfrą.
	checked := 0
	for _, e := range table {
		value, has := "", false
		for _, c := range e.parts {
			if c.optional {
				break
			}
			part := strings.Repeat("7", c.min)
			if c.kind != 'N' {
				part = strings.Repeat("A", c.min)
			}
			if c.csum {
				part = part[:c.min-1] + string(checkDigit(part[:c.min-1]))
				has = true
			}
			value += part
		}
		if _, err := Join([]Element{{e.lo, value}}); err != nil {
			t.Errorf("(%s)%s: %v", e.lo, value, err)
		}
		if !has {
			continue
		}
		checked++
		for i := range value {
			if value[i] < '0' || value[i] > '9' {
				continue
			}
			wrong := value[:i] + string('0'+(value[i]-'0'+1)%10) + value[i+1:]
			if _, err := Join([]Element{{e.lo, wrong}}); !invalid(err) {
				// Zmiana cyfry poza składnikiem z cyfrą kontrolną jest poprawna.
				if e.parts[0].csum && i < e.parts[0].min {
					t.Errorf("(%s)%s accepted with a wrong check digit", e.lo, wrong)
				}
			}
		}
	}
	if checked < 15 {
		t.Errorf("only %d identifiers carry a check digit", checked)
	}
}

// REQ: GS1-006
func TestFormat(t *testing.T) {
	for _, tc := range []struct{ data, want string }{
		{"01095060001343521726123110AB-12", "(01)09506000134352(17)261231(10)AB-12"},
		{"010950600013435210AB-12\x1d17261231", "(01)09506000134352(10)AB-12(17)261231"},
		// Separator po elemencie o długości z góry określonej jest dopuszczalny.
		{"0109506000134352\x1d17261231\x1d10A", "(01)09506000134352(17)261231(10)A"},
		{"10A(1)B\x1d21X", `(10)A\(1)B(21)X`},
		{"3103001750", "(3103)001750"},
		{"2539506000134352AB\x1d10X", "(253)9506000134352AB(10)X"},
	} {
		got, err := Format([]byte(tc.data))
		if err != nil || got != tc.want {
			t.Errorf("Format(%q) = %q, %v; want %q", tc.data, got, err, tc.want)
			continue
		}
		back, err := Parse(got)
		if want := strings.ReplaceAll(tc.data, "2\x1d17261231\x1d10A", "21726123110A"); err != nil || string(back) != want {
			t.Errorf("Parse(%q) = %q, %v; want %q", got, back, err, want)
		}
	}
	// Generator pomiarów buduje elementy niezależnie od tego pakietu (własna mała lista identyfikatorów):
	// oba zapisy muszą się zgadzać w obie strony.
	for i := 0; i < 2000; i++ {
		s := gen.One(gen.GS1128, 21, i)
		if i%2 == 1 {
			s = gen.One(gen.DataMatrix, 21, 8+9*i)
		}
		data, err := Parse(s.Elements)
		if err != nil || !bytes.Equal(data, s.Data) {
			t.Fatalf("Parse(%q) = %q, %v; want %q", s.Elements, data, err, s.Data)
		}
		text, err := Format(s.Data)
		if err != nil || text != s.Elements {
			t.Fatalf("Format(%q) = %q, %v; want %q", s.Data, text, err, s.Elements)
		}
	}
}

// REQ: GS1-007
func TestErrors(t *testing.T) {
	for _, s := range []string{
		"", "01", "(01", "01)09506000134352", "()1", "(05)1", "(1)1", "(0a)1", "(01)09506000134352x(10)A", "(01)09506000134352(", "(99999)1",
		"(01)09506000134353", " (10)A",
	} {
		got, err := Parse(s)
		var e *barcode.Error
		if !errors.As(err, &e) || e.Code != barcode.InvalidData || got != nil {
			t.Errorf("Parse(%q) = %q, %v; want invalid-data", s, got, err)
		}
	}
	for _, d := range []string{
		"", "0", "05", "0109506000134352\x1d", "\x1d0109506000134352", "10A\x1d\x1d21B", "01095060001343", "010950600013\x1d4352", "10A21B\x1d", "xx",
		"0109506000134353",
	} {
		if got, err := Format([]byte(d)); !invalid(err) || got != "" {
			t.Errorf("Format(%q) = %q, %v; want invalid-data", d, got, err)
		}
	}
	if _, err := Join(nil); !invalid(err) {
		t.Errorf("Join(nil): %v", err)
	}
}

func FuzzParse(f *testing.F) {
	f.Add("(01)09506000134352(17)261231(10)AB-12")
	f.Add(`(10)A\(1)B(21)X`)
	f.Fuzz(func(t *testing.T, s string) {
		data, err := Parse(s)
		if err != nil {
			return
		}
		text, err := Format(data)
		if err != nil {
			t.Fatalf("Parse(%q) = %q, which Format rejects: %v", s, data, err)
		}
		if back, err := Parse(text); err != nil || !bytes.Equal(back, data) {
			t.Fatalf("Parse(Format(%q)) = %q, %v", data, back, err)
		}
	})
}
