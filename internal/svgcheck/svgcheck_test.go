package svgcheck

import (
	"strings"
	"testing"
)

// good to symbol 3 × 3 moduły ze strefą ciszy 4 (viewBox 11 × 11), moduł 0,5 mm, z tłem.
const good = `<svg xmlns="http://www.w3.org/2000/svg" width="5.5mm" height="5.5mm" viewBox="0 0 11 11">` +
	`<rect width="11" height="11" fill="#fff"/>` +
	`<path fill="#000" d="M4 4h3v1h-3zM4 6h1v1h-1zm2 0h1v1h-1z"/></svg>`

var goodExpect = Expect{Width: 11, Height: 11, ModuleMM: 0.5, QuietLeft: 4, QuietRight: 4, QuietTop: 4, QuietBottom: 4}

func TestCheckAccepts(t *testing.T) {
	for name, svg := range map[string]string{
		"with background":    good,
		"without background": strings.Replace(good, `<rect width="11" height="11" fill="#fff"/>`, "", 1),
		"xml declaration":    `<?xml version="1.0" encoding="UTF-8"?>` + "\n" + good,
		"absolute commands":  strings.Replace(good, `d="M4 4h3v1h-3zM4 6h1v1h-1zm2 0h1v1h-1z"`, `d="M4,4 H7 V7 H4 Z"`, 1),
	} {
		if v := Check([]byte(svg), goodExpect); len(v) != 0 {
			t.Errorf("%s: unexpected violations %q", name, v)
		}
	}
}

func TestCheckRejects(t *testing.T) {
	edit := func(old, new string) string {
		if !strings.Contains(good, old) {
			t.Fatalf("fixture does not contain %q", old)
		}
		return strings.Replace(good, old, new, 1)
	}
	path := `<path fill="#000" d="M4 4h3v1h-3zM4 6h1v1h-1zm2 0h1v1h-1z"/>`
	for name, tc := range map[string]struct{ svg, want string }{
		"id":                {edit(`<path `, `<path id="a" `), "id attribute"},
		"defs":              {edit(path, `<defs/>`+path), "<defs> is not allowed"},
		"url reference":     {edit(`fill="#000"`, `fill="url(#g)"`), "url(#"},
		"script":            {edit(path, path+`<script>1</script>`), "<script> is not allowed"},
		"text":              {edit(path, path+`<text>123</text>`), "<text> is not allowed"},
		"stray characters":  {edit(path, path+`123`), "text content"},
		"group":             {edit(path, `<g>`+path+`</g>`), "<g> is not allowed"},
		"two paths":         {edit(path, path+path), "2 <path> element(s)"},
		"no path":           {edit(path, ``), "0 <path> element(s)"},
		"two rects":         {edit(path, path+`<rect width="1" height="1"/>`), "2 <rect> element(s)"},
		"pixels":            {edit(`width="5.5mm"`, `width="5.5"`), "must be positive numbers in mm"},
		"no viewBox":        {edit(` viewBox="0 0 11 11"`, ``), "viewBox"},
		"shifted viewBox":   {edit(`viewBox="0 0 11 11"`, `viewBox="1 0 11 11"`), "viewBox"},
		"non-square module": {edit(`height="5.5mm"`, `height="6mm"`), "must be square"},
		"wrong module size": {edit(`width="5.5mm" height="5.5mm"`, `width="11mm" height="11mm"`), "want 0.5 mm"},
		"wrong size":        {edit(`viewBox="0 0 11 11"`, `viewBox="0 0 12 12"`), "want 11 × 11"},
		"quiet zone left":   {edit(`M4 4h3`, `M3 4h4`), "quiet zone"},
		"quiet zone bottom": {edit(`m2 0h1v1h-1z`, `m2 0h1v2h-1z`), "quiet zone"},
		"curve":             {edit(`M4 4h3v1h-3z`, `M4 4c1 1 2 2 3 3z`), "outside the subset"},
		"diagonal":          {edit(`M4 4h3v1h-3z`, `M4 4l3 1z`), "outside the subset"},
		"missing number":    {edit(`M4 4h3v1h-3z`, `M4 h3v1h-3z`), "missing a number"},
		"namespace":         {edit(` xmlns="http://www.w3.org/2000/svg"`, ``), "not in the SVG namespace"},
		"style":             {edit(`<path `, `<path style="fill:red" `), "style attribute"},
		"event handler":     {edit(`<path `, `<path onclick="x()" `), "onclick attribute"},
		"doctype":           {`<!DOCTYPE svg>` + good, "directive"},
		"malformed":         {good[:len(good)-3], "not well-formed"},
	} {
		v := Check([]byte(tc.svg), goodExpect)
		if !strings.Contains(strings.Join(v, "\n"), tc.want) {
			t.Errorf("%s: violations %q, want one containing %q", name, v, tc.want)
		}
	}
}

func TestPathBounds(t *testing.T) {
	b, err := pathBounds("M1 2h3v4h-3zm10 10h1v1h-1z M0.5 30 H2 V31")
	if err != nil {
		t.Fatal(err)
	}
	if b.minX != 0.5 || b.maxX != 12 || b.minY != 2 || b.maxY != 31 {
		t.Errorf("bounds = %+v", b)
	}
	// Po Z bieżący punkt wraca na początek podścieżki, więc względne m liczy się od niego.
	b, _ = pathBounds("M5 5h1v1h-1zm-2 0h1")
	if b.minX != 3 || b.maxX != 6 {
		t.Errorf("bounds after closepath = %+v", b)
	}
}
