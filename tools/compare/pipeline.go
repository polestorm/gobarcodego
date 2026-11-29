package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"

	"github.com/polestorm/gobarcodego/internal/gen"
)

// maxListed ogranicza listy przypadków w raporcie; liczniki obejmują wszystkie.
const maxListed = 50

// failure to próbka, której nie odczytały identycznie oba dekodery, albo błąd kodera inny niż „za dużo danych”.
// Próbkę odtwarza `compare gen -symbology S -seed N -index I`.
type failure struct {
	Index  int    `json:"index"`
	Class  string `json:"class"`
	Length int    `json:"length"`
	Level  string `json:"level,omitempty"`
	Rect   bool   `json:"rect,omitempty"`
	Detail string `json:"detail"`
}

// readReport to wynik pomiaru K1 dla jednej symboliki.
type readReport struct {
	Symbology    gen.Symbology  `json:"symbology"`
	Decoders     [2]string      `json:"decoders"`
	Samples      int            `json:"samples"`
	Unsupported  int            `json:"unsupported"`  // kandydat nie obsługuje takiej próbki
	TooLarge     int            `json:"tooLarge"`     // jawna odmowa: dane nie mieszczą się w symbolu
	EncodeErrors int            `json:"encodeErrors"` // każdy inny błąd kodera
	Encoded      int            `json:"encoded"`
	ReadBy       map[string]int `json:"readBy"`     // dekoder → liczba odczytów identycznych
	ReadByText   map[string]int `json:"readByText"` // z tego: zgodnych treścią, nie bajtami
	ReadByBoth   int            `json:"readByBoth"`
	// Retried: dekoder → liczba odczytów identycznych dopiero po powtórce z innym ustawieniem szukania symbolu
	// (zxing: tylko oczekiwana symbolika; dmtx: opcje lokalizatora). Wliczone w ReadBy.
	Retried      map[string]int `json:"retried"`
	Classes      map[string]int `json:"classes"` // klasa danych → zakodowane
	Sizes        map[string]int `json:"sizes"`   // wersja albo rozmiar według zxing-cpp → zakodowane
	Levels       map[string]int `json:"levels,omitempty"`
	FailureCount int            `json:"failureCount"`
	Failures     []failure      `json:"failures,omitempty"`
	// readVersion: numer próbki odczytanej identycznie przez oba dekodery → wersja albo rozmiar symbolu według
	// zxing-cpp (pusty, gdy zxing-cpp go nie podaje). Do porównań między koderami, poza raportem.
	readVersion map[int]string
}

func (r *readReport) ok() bool {
	return r.Encoded > 0 && r.EncodeErrors == 0 && r.ReadByBoth == r.Encoded
}

func (r *readReport) fail(s gen.Sample, detail string) {
	r.FailureCount++
	if len(r.Failures) < maxListed {
		r.Failures = append(r.Failures, failure{s.Index, s.Class, len(s.Data), s.Level, s.Rect, detail})
	}
}

// parallel wykonuje f(i) dla i = 0..n-1 na tylu wątkach, ile jest procesorów.
func parallel(n int, f func(i int)) {
	var wg sync.WaitGroup
	ch := make(chan int)
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range ch {
				f(i)
			}
		}()
	}
	for i := 0; i < n; i++ {
		ch <- i
	}
	close(ch)
	wg.Wait()
}

const batchSize = 200

// encodeBatch koduje próbki do plików PNG w katalogu dir; errs[i] to wynik kodera dla próbki i.
func encodeBatch(enc *encoder, samples []gen.Sample, dir string, scale int) (paths []string, errs []error) {
	paths = make([]string, len(samples))
	errs = make([]error, len(samples))
	parallel(len(samples), func(i int) {
		paths[i] = filepath.Join(dir, fmt.Sprintf("%s-%s-%d.png", enc.name, samples[i].Symbology, samples[i].Index))
		errs[i] = enc.encode(samples[i], paths[i], scale)
	})
	return paths, errs
}

// measureRead mierzy K1: próbki 0..n-1 symboliki sym zakodowane przez enc i odczytane przez dwa dekodery.
func measureRead(enc *encoder, sym gen.Symbology, seed uint64, n, scale int, dir string, progress func(done int)) readReport {
	rep := readReport{
		Symbology: sym, Decoders: decodersFor(sym), Samples: n,
		ReadBy: map[string]int{}, ReadByText: map[string]int{}, Retried: map[string]int{}, Classes: map[string]int{}, Sizes: map[string]int{}, Levels: map[string]int{},
		readVersion: map[int]string{},
	}
	second := rep.Decoders[1]
	for start := 0; start < n; start += batchSize {
		var samples []gen.Sample
		for i := start; i < min(start+batchSize, n); i++ {
			s := gen.One(sym, seed, i)
			if !enc.supports(s) {
				rep.Unsupported++
				continue
			}
			samples = append(samples, s)
		}
		paths, errs := encodeBatch(enc, samples, dir, scale)
		var okSamples []gen.Sample
		var okPaths []string
		for i, s := range samples {
			switch {
			case errs[i] == nil:
				okSamples, okPaths = append(okSamples, s), append(okPaths, paths[i])
			case errors.Is(errs[i], errTooLarge):
				rep.TooLarge++
			default:
				rep.EncodeErrors++
				rep.fail(s, "encode: "+errs[i].Error())
			}
		}
		first := zxingRead(okPaths, "")
		// ZXingReader szuka domyślnie wszystkich symbolik i w długim symbolu Code 128 z samych cyfr znajduje
		// czasem fałszywy EAN-13 (pomiar 2026-11-28: 1 ze 100 000; tak samo w symbolu z własnego kodera
		// zxing-cpp). Odczyt niezgodny powtarzamy z szukaniem ograniczonym do oczekiwanej symboliki.
		var again []string
		for i, p := range okPaths {
			if how, _ := match(okSamples[i], "zxing", first[p]); how == "" {
				again = append(again, p)
			}
		}
		zxingRetried := map[string]bool{}
		if len(again) > 0 {
			for p, r := range zxingRead(again, zxingFormatName[sym]) {
				if !r.Found {
					continue
				}
				first[p] = r // zgodność oceni match niżej
				zxingRetried[p] = true
			}
		}
		others := make([]reading, len(okPaths))
		otherRetried := make([]bool, len(okPaths))
		how := make([][2]string, len(okPaths))
		diff := make([][2]string, len(okPaths))
		parallel(len(okPaths), func(i int) {
			s, p := okSamples[i], okPaths[i]
			how[i][0], diff[i][0] = match(s, "zxing", first[p])
			if second == "dmtx" {
				others[i], otherRetried[i] = dmtxRead(p, s, func(r reading) bool {
					how, _ := match(s, second, r)
					return how != ""
				})
			} else if second == "verify" {
				others[i] = verifyRead(p, scale)
			} else if second == "pdf417decoder" {
				others[i] = pdf417DecoderRead(p)
			} else {
				others[i] = zbarRead(sym, p)
			}
			how[i][1], diff[i][1] = match(s, second, others[i])
			if how[i][1] == "" && others[i].Found && second == "zbar" && s.Class != "binary" {
				others[i].Text = zbarText(sym, p)
				how[i][1], diff[i][1] = match(s, second, others[i])
			}
		})
		for i, s := range okSamples {
			rep.Encoded++
			rep.Classes[s.Class]++
			if v := first[okPaths[i]].Version; v != "" {
				rep.Sizes[v]++
			}
			if s.Level != "" {
				rep.Levels[s.Level]++
			}
			both := true
			for d, dec := range rep.Decoders {
				switch how[i][d] {
				case "":
					both = false
					rep.fail(s, dec+": "+diff[i][d])
				case "text":
					rep.ReadByText[dec]++
					fallthrough
				default:
					rep.ReadBy[dec]++
				}
			}
			if both {
				rep.ReadByBoth++
				rep.readVersion[s.Index] = first[okPaths[i]].Version
			}
			if how[i][0] != "" && zxingRetried[okPaths[i]] {
				rep.Retried["zxing"]++
			}
			if how[i][1] != "" && otherRetried[i] {
				rep.Retried[second]++
			}
			os.Remove(okPaths[i])
		}
		if progress != nil {
			progress(min(start+batchSize, n))
		}
	}
	return rep
}

// sizeDiff to próbka, dla której kandydat dał większy symbol niż najlepszy koder odniesienia (K2).
type sizeDiff struct {
	Index     int               `json:"index"`
	Class     string            `json:"class"`
	Length    int               `json:"length"`
	Level     string            `json:"level,omitempty"`
	Rect      bool              `json:"rect,omitempty"`
	Candidate string            `json:"candidate"` // wersja albo rozmiar; "too large", gdy kandydat odmówił
	Reference map[string]string `json:"reference"`
}

// sizeReport to wynik pomiaru K2 dla jednej symboliki. Miarą jest numer wersji QR albo liczba modułów Data Matrix
// odczytana z obrazu przez zxing-cpp, tak samo dla kandydata i koderów odniesienia.
type sizeReport struct {
	Symbology     gen.Symbology  `json:"symbology"`
	References    []string       `json:"references"`
	Samples       int            `json:"samples"`
	Unsupported   int            `json:"unsupported"`
	NoReference   int            `json:"noReference"` // żaden koder odniesienia nie zakodował próbki
	BothRefuse    int            `json:"bothRefuse"`  // z tego: kandydat też odmówił
	Unreadable    int            `json:"unreadable"`  // nie dało się odczytać rozmiaru symbolu kandydata
	Compared      int            `json:"compared"`
	Smaller       int            `json:"smaller"`
	Equal         int            `json:"equal"`
	Larger        int            `json:"larger"`
	LargerByClass map[string]int `json:"largerByClass,omitempty"`
	LargerList    []sizeDiff     `json:"largerList,omitempty"`
	// SameBytes powtarza porównanie tylko z tymi symbolami odniesienia, które niosą dokładnie bajty próbki
	// (odczyt zxing-cpp równy co do bajta). Koder odniesienia, który zamienia tekst na inne kodowanie
	// (np. UTF-8 na Shift JIS w trybie kanji), daje mniejszy symbol z innymi danymi; tu się go nie liczy.
	SameBytes sizeTally `json:"sameBytes"`
}

// sizeTally to liczniki jednego porównania rozmiarów.
type sizeTally struct {
	Compared int `json:"compared"`
	Smaller  int `json:"smaller"`
	Equal    int `json:"equal"`
	Larger   int `json:"larger"`
}

// notLargerShare to miara K2: udział próbek, dla których symbol kandydata nie jest większy od najlepszego.
func (r *sizeReport) notLargerShare() float64 {
	if r.Compared == 0 {
		return 0
	}
	return float64(r.Smaller+r.Equal) / float64(r.Compared)
}

func measureSize(cand *encoder, sym gen.Symbology, seed uint64, n, scale int, dir string, progress func(done int)) sizeReport {
	rep := sizeReport{Symbology: sym, Samples: n}
	var refs []*encoder
	for i := range encoders {
		if e := &encoders[i]; e.name != cand.name && e.name != candidateName && e.name != pdfCandidateName && e.supports(gen.Sample{Symbology: sym, Level: "M"}) {
			refs = append(refs, e)
			rep.References = append(rep.References, e.name)
		}
	}
	for start := 0; start < n; start += batchSize {
		var samples []gen.Sample
		for i := start; i < min(start+batchSize, n); i++ {
			s := gen.One(sym, seed, i)
			// Sprawność PDF417 mierzymy liczbą słów danych, która nie zależy od kształtu; wymuszona liczba
			// kolumn tylko dodawałaby odmowy (ZXingWriter zwiększa liczbę kolumn, gdy dane się nie mieszczą,
			// a biblioteka odmawia).
			s.Columns = 0
			if !cand.supports(s) {
				rep.Unsupported++
				continue
			}
			samples = append(samples, s)
		}
		// sizes[e][i]: wersja albo rozmiar symbolu kodera e dla próbki i; "" gdy koder nie obsługuje próbki albo
		// odmówił.
		sizeOf := func(e *encoder) (versions []string, same []bool, errs []error) {
			var sub []gen.Sample
			var at []int
			for i, s := range samples {
				if e.supports(s) {
					sub, at = append(sub, s), append(at, i)
				}
			}
			paths, subErrs := encodeBatch(e, sub, dir, scale)
			var okPaths []string
			for i, p := range paths {
				if subErrs[i] == nil {
					okPaths = append(okPaths, p)
				}
			}
			read := zxingRead(okPaths, "")
			versions, same, errs = make([]string, len(samples)), make([]bool, len(samples)), make([]error, len(samples))
			for i := range errs {
				errs[i] = errors.New("unsupported")
			}
			for i, p := range paths {
				errs[at[i]] = subErrs[i]
				if subErrs[i] == nil {
					versions[at[i]] = read[p].Version
					if sym == gen.PDF417 {
						// ZXingReader nie podaje rozmiaru PDF417, a pole symbolu zależy od wybranego
						// kształtu i poziomu korekcji. Miarą jest liczba słów danych przed wypełnieniem,
						// odczytana z obrazu własnym dekoderem macierzy, tak samo dla każdego kodera.
						versions[at[i]] = verifyRead(p, scale).Version
					}
					how, _ := match(sub[i], "zxing", read[p])
					same[at[i]] = how == "bytes"
					os.Remove(p)
				}
			}
			return versions, same, errs
		}
		candV, _, candErr := sizeOf(cand)
		refV := make([][]string, len(refs))
		refSame := make([][]bool, len(refs))
		for k, e := range refs {
			refV[k], refSame[k], _ = sizeOf(e)
		}
		for i, s := range samples {
			best, bestSame, refSizes := 0, 0, map[string]string{}
			for k, e := range refs {
				if v := refV[k][i]; symbolSize(v) > 0 {
					refSizes[e.name] = v
					sz := symbolSize(v)
					if best == 0 || sz < best {
						best = sz
					}
					if refSame[k][i] && (bestSame == 0 || sz < bestSame) {
						bestSame = sz
					}
				}
			}
			refused := errors.Is(candErr[i], errTooLarge)
			if best == 0 {
				rep.NoReference++
				if refused {
					rep.BothRefuse++
				}
				continue
			}
			mine := symbolSize(candV[i])
			if mine == 0 && !refused {
				rep.Unreadable++
				continue
			}
			rep.Compared++
			if bestSame > 0 {
				rep.SameBytes.Compared++
				switch {
				case refused || mine > bestSame:
					rep.SameBytes.Larger++
				case mine == bestSame:
					rep.SameBytes.Equal++
				default:
					rep.SameBytes.Smaller++
				}
			}
			switch {
			case refused || mine > best:
				rep.Larger++
				if rep.LargerByClass == nil {
					rep.LargerByClass = map[string]int{}
				}
				rep.LargerByClass[s.Class]++
				if len(rep.LargerList) < maxListed {
					v := candV[i]
					if refused {
						v = "too large"
					}
					rep.LargerList = append(rep.LargerList, sizeDiff{s.Index, s.Class, len(s.Data), s.Level, s.Rect, v, refSizes})
				}
			case mine == best:
				rep.Equal++
			default:
				rep.Smaller++
			}
		}
		if progress != nil {
			progress(min(start+batchSize, n))
		}
	}
	sort.Strings(rep.References)
	return rep
}
