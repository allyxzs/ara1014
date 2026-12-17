package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	r := simular(demoEntrada())
	if r.Agente != "ara1014" || len(r.Serie) != 11 { t.Fatalf("demo: %+v", r) }
	if math.Abs(r.PHFinal-7.71) > 0.001 { t.Fatalf("pH final %v", r.PHFinal) }
	if math.Abs(r.MarFinalMm-295) > 0.001 { t.Fatalf("mar %v", r.MarFinalMm) }
}
func TestNormalizar(t *testing.T) {
	e := normalizar(Entrada{CO2: 99999, Temperatura: 99, Anos: 999})
	if e.CO2 != 1200 || e.Temperatura != 6 || e.Anos != 200 { t.Fatalf("%+v", e) }
}
func TestGrafico(t *testing.T) {
	s := graficoSVG()
	if !strings.HasPrefix(s, "<svg") || s != graficoSVG() { t.Fatal("grafico") }
}
func TestTrilingue(t *testing.T) {
	for _, k := range KEYS {
		if strings.Count(pagina, "\""+k+"\":") < 3 { t.Fatalf("key %s", k) }
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1014-lang"} {
		if !strings.Contains(pagina, s) { t.Fatalf("missing %s", s) }
	}
}
func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil { t.Fatal(err) }
		for _, l := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), l) { t.Fatalf("%s missing %s", f, l) }
		}
	}
}
var KEYS = []string{"title", "slogan", "run", "co2", "temp", "years", "ph", "sea", "curve", "local", "limits", "demo", "tank"}
