// Package svgcheck sprawdza umowę SVG z ADR 0001 (kryterium K6): dokument bez id, <defs>, url(#), <script>
// i <text>, z jedną ścieżką na symbol, wymiarami w milimetrach i pustą strefą ciszy. Korzystają z niego testy
// pakietu render i pomiar K8.
//
// Sprawdzian rozumie tylko ścieżki złożone z poleceń M, m, H, h, V, v, Z i z (prostokąty rysowane wzdłuż osi).
// Inne polecenie jest naruszeniem: dopóki zapis SVG trzyma się tego podzbioru, zasięg rysunku da się policzyć
// dokładnie i bez krzywych.
package svgcheck

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// Expect opisuje, czego oczekujemy od konkretnego symbolu. Pola zerowe nie są sprawdzane.
type Expect struct {
	// Width i Height to rozmiar symbolu w modułach razem ze strefą ciszy (viewBox).
	Width, Height float64
	// ModuleMM to rozmiar modułu w milimetrach: width = Width × ModuleMM.
	ModuleMM float64
	// QuietLeft, QuietRight, QuietTop, QuietBottom to wymagana strefa ciszy w modułach.
	QuietLeft, QuietRight, QuietTop, QuietBottom float64
}

const svgNamespace = "http://www.w3.org/2000/svg"

// allowed to jedyne elementy, które może zawierać symbol: korzeń, ścieżka i prostokąt tła.
var allowed = map[string]bool{"svg": true, "path": true, "rect": true}

// Check zwraca listę naruszeń umowy; pusta lista oznacza zgodność.
func Check(svg []byte, want Expect) []string {
	var v []string
	bad := func(format string, args ...any) { v = append(v, fmt.Sprintf(format, args...)) }

	if bytes.Contains(svg, []byte("url(#")) {
		bad("contains url(#")
	}
	dec := xml.NewDecoder(bytes.NewReader(svg))
	depth, paths, rects := 0, 0, 0
	var viewW, viewH float64
	var haveView bool
	var box bounds
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return append(v, "not well-formed XML: "+err.Error())
		}
		switch el := tok.(type) {
		case xml.StartElement:
			depth++
			name := el.Name.Local
			if el.Name.Space != svgNamespace {
				bad("element <%s> is not in the SVG namespace", name)
			}
			if !allowed[name] {
				bad("element <%s> is not allowed", name)
			}
			if depth == 1 && name != "svg" {
				bad("root element is <%s>, want <svg>", name)
			}
			if depth > 1 && name == "svg" {
				bad("nested <svg>")
			}
			attr := map[string]string{}
			for _, a := range el.Attr {
				attr[a.Name.Local] = a.Value
				if a.Name.Local == "id" {
					bad("element <%s> has an id attribute", name)
				}
				if a.Name.Local == "href" || a.Name.Local == "style" || strings.HasPrefix(a.Name.Local, "on") {
					bad("element <%s> has a %s attribute", name, a.Name.Local)
				}
			}
			switch name {
			case "svg":
				w, okW := millimetres(attr["width"])
				h, okH := millimetres(attr["height"])
				if !okW || !okH {
					bad("width %q and height %q must be positive numbers in mm", attr["width"], attr["height"])
				}
				var okV bool
				viewW, viewH, okV = viewBox(attr["viewBox"])
				if !okV {
					bad("viewBox %q must be \"0 0 W H\" with positive W and H", attr["viewBox"])
				}
				haveView = okV
				if okV && okW && okH && !close(w/viewW, h/viewH) {
					bad("module is %g mm wide and %g mm high; it must be square", w/viewW, h/viewH)
				}
				if okV && (want.Width != 0 && viewW != want.Width || want.Height != 0 && viewH != want.Height) {
					bad("viewBox is %g × %g modules, want %g × %g", viewW, viewH, want.Width, want.Height)
				}
				if okV && okW && want.ModuleMM != 0 && !close(w/viewW, want.ModuleMM) {
					bad("module is %g mm, want %g mm", w/viewW, want.ModuleMM)
				}
			case "path":
				paths++
				b, err := pathBounds(attr["d"])
				if err != nil {
					bad("path: %v", err)
				}
				box = b
			case "rect":
				rects++
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if len(bytes.TrimSpace(el)) > 0 {
				bad("text content %q", string(bytes.TrimSpace(el)))
			}
		case xml.ProcInst:
			if el.Target != "xml" {
				bad("processing instruction <?%s?>", el.Target)
			}
		case xml.Directive:
			bad("directive <!%s>", firstWord(string(el)))
		}
	}
	if paths != 1 {
		bad("%d <path> element(s), want exactly 1", paths)
	}
	if rects > 1 {
		bad("%d <rect> element(s), want at most 1 (background)", rects)
	}
	if paths == 1 && haveView && box.set {
		if box.minX < want.QuietLeft || box.maxX > viewW-want.QuietRight || box.minY < want.QuietTop || box.maxY > viewH-want.QuietBottom {
			bad("path covers x %g–%g, y %g–%g; with the quiet zone it must stay within x %g–%g, y %g–%g",
				box.minX, box.maxX, box.minY, box.maxY, want.QuietLeft, viewW-want.QuietRight, want.QuietTop, viewH-want.QuietBottom)
		}
	}
	return v
}

func close(a, b float64) bool { return math.Abs(a-b) <= 1e-9*math.Max(math.Abs(a), math.Abs(b)) }

func firstWord(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

func millimetres(s string) (float64, bool) {
	num, ok := strings.CutSuffix(s, "mm")
	if !ok {
		return 0, false
	}
	f, err := strconv.ParseFloat(num, 64)
	return f, err == nil && f > 0 && !math.IsInf(f, 0)
}

func viewBox(s string) (w, h float64, ok bool) {
	f := strings.Fields(s)
	if len(f) != 4 || f[0] != "0" || f[1] != "0" {
		return 0, 0, false
	}
	w, err1 := strconv.ParseFloat(f[2], 64)
	h, err2 := strconv.ParseFloat(f[3], 64)
	return w, h, err1 == nil && err2 == nil && w > 0 && h > 0
}

type bounds struct {
	set                    bool
	minX, minY, maxX, maxY float64
}

func (b *bounds) add(x, y float64) {
	if !b.set {
		*b = bounds{true, x, y, x, y}
		return
	}
	b.minX, b.maxX = math.Min(b.minX, x), math.Max(b.maxX, x)
	b.minY, b.maxY = math.Min(b.minY, y), math.Max(b.maxY, y)
}

// pathBounds liczy zasięg ścieżki z poleceń M, m, H, h, V, v, Z, z.
func pathBounds(d string) (bounds, error) {
	var b bounds
	var x, y, startX, startY float64
	var cmd byte
	pending := 0 // ile liczb brakuje bieżącemu poleceniu
	var args []float64
	i := 0
	apply := func() {
		switch cmd {
		case 'M':
			x, y = args[0], args[1]
		case 'm':
			x, y = x+args[0], y+args[1]
		case 'H':
			x = args[0]
		case 'h':
			x += args[0]
		case 'V':
			y = args[0]
		case 'v':
			y += args[0]
		}
		if cmd == 'M' || cmd == 'm' {
			startX, startY = x, y
		}
		b.add(x, y)
		args = args[:0]
	}
	need := map[byte]int{'M': 2, 'm': 2, 'H': 1, 'h': 1, 'V': 1, 'v': 1}
	for i < len(d) {
		c := d[i]
		switch {
		case c == ' ' || c == ',' || c == '\n' || c == '\t' || c == '\r':
			i++
		case c == 'Z' || c == 'z':
			if pending != 0 {
				return b, fmt.Errorf("command %c is missing a number", cmd)
			}
			x, y = startX, startY
			cmd = 0
			i++
		case need[c] > 0:
			if pending != 0 {
				return b, fmt.Errorf("command %c is missing a number", cmd)
			}
			cmd, pending = c, need[c]
			i++
		case c == '-' || c == '+' || c == '.' || c >= '0' && c <= '9':
			j := i + 1
			for j < len(d) && (d[j] == '.' || d[j] >= '0' && d[j] <= '9') {
				j++
			}
			f, err := strconv.ParseFloat(d[i:j], 64)
			if err != nil {
				return b, fmt.Errorf("bad number %q", d[i:j])
			}
			if cmd == 0 {
				return b, fmt.Errorf("number %q without a command", d[i:j])
			}
			if pending == 0 { // powtórzenie polecenia z kolejnymi liczbami
				pending = need[cmd]
			}
			args = append(args, f)
			if pending--; pending == 0 {
				apply()
			}
			i = j
		default:
			return b, fmt.Errorf("command %q is outside the subset M m H h V v Z z", string(c))
		}
	}
	if pending != 0 {
		return b, fmt.Errorf("command %c is missing a number", cmd)
	}
	if !b.set {
		return b, fmt.Errorf("empty path")
	}
	return b, nil
}
