package gs1

//go:generate go run ../internal/gs1table

import (
	"fmt"
	"strings"

	"github.com/polestorm/gobarcodego/barcode"
)

// component to składnik wartości identyfikatora: typ znaków (N cyfry, X zestaw 82 znaków, Y zestaw 39 znaków,
// Z base64url), długość, opcjonalność i to, czy ostatnia cyfra jest cyfrą kontrolną.
type component struct {
	kind           byte
	min, max       int
	optional, csum bool
}

// entry to wiersz tabeli: identyfikator albo zakres identyfikatorów tej samej długości.
type entry struct {
	lo, hi string
	fnc1   bool
	parts  []component
	title  string
}

// Separator is the character that stands for FNC1 between elements in the data the encoders take: the ASCII
// group separator GS.
const Separator = 0x1D

// Element is one element string: an Application Identifier and its value.
type Element struct {
	// AI is the Application Identifier, two to four digits, for example "01" or "3103".
	AI string
	// Value is the data field without the identifier.
	Value string
}

// AI describes an Application Identifier of the GS1 system.
type AI struct {
	// Code is the identifier, two to four digits.
	Code string
	// Title is the data title from the GS1 General Specifications, for example "GTIN" or "BATCH/LOT".
	Title string
	// FNC1 reports whether an element with this identifier must be followed by the separator unless it is
	// the last one. It is false for the identifiers with a predefined length, such as 01, 11 or 17.
	FNC1 bool
	// MinLength and MaxLength bound the length of the value.
	MinLength, MaxLength int
}

func failf(format string, args ...any) error {
	return &barcode.Error{Code: barcode.InvalidData, Message: "gs1: " + fmt.Sprintf(format, args...)}
}

func find(ai string) *entry {
	for i := range table {
		e := &table[i]
		if len(e.lo) == len(ai) && e.lo <= ai && ai <= e.hi {
			return e
		}
	}
	return nil
}

func (e *entry) lengths() (min, max int) {
	for _, c := range e.parts {
		if !c.optional {
			min += c.min
		}
		max += c.max
	}
	return min, max
}

// Lookup returns the description of an Application Identifier, and false when the identifier is not in the
// GS1 system.
func Lookup(code string) (AI, bool) {
	e := find(code)
	if e == nil || strings.Trim(code, "0123456789") != "" {
		return AI{}, false
	}
	min, max := e.lengths()
	return AI{Code: code, Title: e.title, FNC1: e.fnc1, MinLength: min, MaxLength: max}, true
}

func inSet(kind, c byte) bool {
	digit := c >= '0' && c <= '9'
	upper := c >= 'A' && c <= 'Z'
	lower := c >= 'a' && c <= 'z'
	switch kind {
	case 'N':
		return digit
	case 'X': // GS1 AI encodable character set 82
		return digit || upper || lower || strings.IndexByte(`!"%&'()*+,-./:;<=>?_`, c) >= 0
	case 'Y': // GS1 AI encodable character set 39
		return digit || upper || c == '#' || c == '-' || c == '/'
	case 'Z': // base64url
		return digit || upper || lower || c == '-' || c == '_'
	}
	return false
}

var setName = map[byte]string{'N': "a digit", 'X': "in character set 82", 'Y': "in character set 39", 'Z': "a base64url character"}

// check sprawdza wartość elementu: składniki zużywają kolejne znaki; składnik opcjonalny może zniknąć tylko
// wtedy, gdy wartość już się skończyła.
func (e *entry) check(ai, value string) error {
	rest := value
	for _, c := range e.parts {
		if rest == "" && c.optional {
			break
		}
		n := min(len(rest), c.max)
		if n < c.min {
			lo, hi := e.lengths()
			if lo == hi {
				return failf("(%s) takes %d characters, got %d", ai, lo, len(value))
			}
			return failf("(%s) takes %d to %d characters, got %d", ai, lo, hi, len(value))
		}
		part := rest[:n]
		for i := 0; i < n; i++ {
			if !inSet(c.kind, part[i]) {
				return failf("(%s): character %q at position %d is not %s", ai, part[i], len(value)-len(rest)+i+1, setName[c.kind])
			}
		}
		if c.csum {
			if want := checkDigit(part[:n-1]); part[n-1] != want {
				return failf("(%s): check digit is %c, want %c", ai, part[n-1], want)
			}
		}
		rest = rest[n:]
	}
	if rest != "" {
		_, hi := e.lengths()
		return failf("(%s) takes at most %d characters, got %d", ai, hi, len(value))
	}
	return nil
}

// checkDigit liczy cyfrę kontrolną GS1 dla cyfr bez niej: wagi 3 i 1 na przemian od prawej (GS1 General
// Specifications, „Check digit calculations”).
func checkDigit(body string) byte {
	sum := 0
	for i := 0; i < len(body); i++ {
		d := int(body[len(body)-1-i] - '0')
		if i%2 == 0 {
			d *= 3
		}
		sum += d
	}
	return byte('0' + (10-sum%10)%10)
}

// CheckDigit returns the GS1 check digit for the digits of a key without it: 7, 11, 12 or 13 digits of a GTIN,
// 17 of an SSCC, 12 of a GLN, or any other numeric key that uses the standard modulo 10 algorithm.
func CheckDigit(body string) (byte, error) {
	if body == "" || strings.Trim(body, "0123456789") != "" {
		return 0, failf("a check digit is computed over digits; got %q", body)
	}
	return checkDigit(body), nil
}

// Join checks the elements against the Application Identifier table (identifier, length, character set, check
// digit) and returns them as the data the encoders take with their GS1 option: identifiers and values
// concatenated, with Separator after every element whose identifier requires FNC1, unless it is the last one.
func Join(elements []Element) ([]byte, error) {
	if len(elements) == 0 {
		return nil, failf("no elements")
	}
	var out []byte
	for i, el := range elements {
		e := find(el.AI)
		if e == nil || strings.Trim(el.AI, "0123456789") != "" {
			return nil, failf("(%s) is not a GS1 Application Identifier", el.AI)
		}
		if err := e.check(el.AI, el.Value); err != nil {
			return nil, err
		}
		out = append(out, el.AI...)
		out = append(out, el.Value...)
		if e.fnc1 && i < len(elements)-1 {
			out = append(out, Separator)
		}
	}
	return out, nil
}

// Split cuts data in the form the encoders take (and scanners return) into elements and checks each one. A
// separator is required after an element whose identifier requires FNC1 and is accepted after any element.
func Split(data []byte) ([]Element, error) {
	if len(data) == 0 {
		return nil, failf("no elements")
	}
	s := string(data)
	var out []Element
	for len(s) > 0 {
		var e *entry
		var ai string
		for n := 2; n <= 4 && n <= len(s) && e == nil; n++ {
			if strings.Trim(s[:n], "0123456789") == "" {
				ai, e = s[:n], find(s[:n])
			}
		}
		if e == nil {
			return nil, failf("%q does not start with a GS1 Application Identifier", clip(s))
		}
		s = s[len(ai):]
		end := strings.IndexByte(s, Separator)
		if !e.fnc1 {
			// Długość z góry określona: wartość ma stałą długość i może stykać się z następnym elementem.
			_, n := e.lengths()
			if end < 0 || end > n {
				end = min(n, len(s))
			}
		} else if end < 0 {
			end = len(s)
		}
		value := s[:end]
		if err := e.check(ai, value); err != nil {
			return nil, err
		}
		out = append(out, Element{ai, value})
		s = s[end:]
		if len(s) > 0 && s[0] == Separator {
			if s = s[1:]; s == "" {
				return nil, failf("the data ends with a separator")
			}
		}
	}
	return out, nil
}

func clip(s string) string {
	if len(s) > 12 {
		return s[:12] + "…"
	}
	return s
}

// ParseElements reads an element string in bracketed notation, for example
// "(01)09506000134352(17)261231(10)AB-12". A value may contain parentheses; an opening parenthesis inside a
// value is written as "\(".
func ParseElements(s string) ([]Element, error) {
	var out []Element
	for len(s) > 0 {
		if s[0] != '(' {
			return nil, failf("expected \"(\" before an Application Identifier at %q", clip(s))
		}
		end := strings.IndexByte(s, ')')
		if end < 0 {
			return nil, failf("missing \")\" after the Application Identifier at %q", clip(s))
		}
		el := Element{AI: s[1:end]}
		s = s[end+1:]
		var value []byte
		for len(s) > 0 && s[0] != '(' {
			if s[0] == '\\' && len(s) > 1 && s[1] == '(' {
				s = s[1:]
			}
			value = append(value, s[0])
			s = s[1:]
		}
		el.Value = string(value)
		out = append(out, el)
	}
	return out, nil
}

// Parse converts an element string in bracketed notation into the data for the encoders: it is ParseElements
// followed by Join.
//
//	data, err := gs1.Parse("(01)09506000134352(17)261231(10)AB-12")
//	sym, err := datamatrix.Encode(data, datamatrix.Options{GS1: true})
func Parse(s string) ([]byte, error) {
	elements, err := ParseElements(s)
	if err != nil {
		return nil, err
	}
	return Join(elements)
}

// Format returns data in bracketed notation, the human-readable interpretation printed next to a GS1 symbol.
// It is the inverse of Parse.
func Format(data []byte) (string, error) {
	elements, err := Split(data)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, el := range elements {
		b.WriteString("(" + el.AI + ")")
		b.WriteString(strings.ReplaceAll(el.Value, "(", `\(`))
	}
	return b.String(), nil
}
