package main

import (
	"regexp"
	"strings"
	"testing"
)

func TestDemoRanking(t *testing.T) {
	r := Demo()
	if r.Summary.Count != 5 || r.Cards[0].Name != "Pousada do Farol" || r.Summary.Best != "Pousada do Farol" {
		t.Fatalf("unexpected demo: %+v", r.Summary)
	}
}

func TestQuietWrap(t *testing.T) {
	if QuietLength(22, 7) != 9 || QuietLength(0, 6) != 6 || QuietLength(23, 5) != 6 {
		t.Fatal("quiet wrap wrong")
	}
}

func TestScoreBoundsAndFlags(t *testing.T) {
	bad := Hostel{Name: "X", Beds: 16, Locker: false, QuietFrom: 23, QuietTo: 5, Curfew: 22, Rating: 1, DistanceKm: 9}
	f := Flags(bad)
	if len(f) != 4 {
		t.Fatalf("flags %v", f)
	}
	good := Hostel{Name: "Y", Beds: 4, Locker: true, QuietFrom: 21, QuietTo: 7, Rating: 5, DistanceKm: 0, Kitchen: true}
	if Score(good) <= Score(bad) || Score(good) > 100 {
		t.Fatalf("scores %v %v", Score(good), Score(bad))
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG(Demo()) != GraficoSVG(Demo()) || !strings.Contains(GraficoSVG(Demo()), "Pousada do Farol") {
		t.Fatal("grafico not deterministic")
	}
}

func TestI18nParity(t *testing.T) {
	keys := func(lang string) map[string]bool {
		block := regexp.MustCompile(lang + `:\{([^}]*)\}`).FindStringSubmatch(paginaHTML)[1]
		out := map[string]bool{}
		for _, m := range regexp.MustCompile(`'([A-Za-z_]+)':`).FindAllStringSubmatch(block, -1) {
			out[m[1]] = true
		}
		return out
	}
	en, pt, es := keys("en"), keys("pt"), keys("es")
	if len(en) < 20 || len(en) != len(pt) || len(en) != len(es) {
		t.Fatalf("key counts %d %d %d", len(en), len(pt), len(es))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("missing key %s", k)
		}
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1820-lang"} {
		if !strings.Contains(paginaHTML, s) {
			t.Fatalf("page missing %s", s)
		}
	}
}
