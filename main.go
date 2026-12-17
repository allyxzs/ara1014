package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"strings"
)

const porta = 10140
const versao = "1.0.0"

type Entrada struct {
	CO2         float64 `json:"co2"`
	Temperatura float64 `json:"temperatura"`
	Anos        int     `json:"anos"`
}
type Ponto struct {
	Ano   int     `json:"ano"`
	PH    float64 `json:"ph"`
	MarMm float64 `json:"marMm"`
}
type Resultado struct {
	Agente     string  `json:"agente"`
	Referencia string  `json:"referencia"`
	Entrada    Entrada `json:"entrada"`
	Serie      []Ponto `json:"serie"`
	PHFinal    float64 `json:"phFinal"`
	MarFinalMm float64 `json:"marFinalMm"`
}

func demoEntrada() Entrada { return Entrada{CO2: 560, Temperatura: 2.0, Anos: 50} }

func normalizar(e Entrada) Entrada {
	if e.CO2 <= 0 { e.CO2 = 560 }
	if e.CO2 < 280 { e.CO2 = 280 }
	if e.CO2 > 1200 { e.CO2 = 1200 }
	if e.Temperatura < 0 { e.Temperatura = 0 }
	if e.Temperatura > 6 { e.Temperatura = 6 }
	if e.Anos <= 0 { e.Anos = 50 }
	if e.Anos > 200 { e.Anos = 200 }
	return e
}

func simular(e Entrada) Resultado {
	e = normalizar(e)
	passo := e.Anos / 10
	if passo < 1 { passo = 1 }
	var serie []Ponto
	for ano := 0; ano <= e.Anos; ano += passo {
		f := float64(ano) / float64(e.Anos)
		ph := math.Round((8.1-0.35*math.Log2(e.CO2/280)*f-0.02*e.Temperatura*f)*1000) / 1000
		mar := math.Round(float64(ano)*(1.5+2.2*e.Temperatura)*10) / 10
		serie = append(serie, Ponto{Ano: ano, PH: ph, MarMm: mar})
	}
	last := serie[len(serie)-1]
	return Resultado{Agente: "ara1014", Referencia: "2026-12-17", Entrada: e, Serie: serie, PHFinal: last.PH, MarFinalMm: last.MarMm}
}

func graficoSVG() string {
	res := simular(demoEntrada())
	var pts []string
	for i, p := range res.Serie {
		pts = append(pts, fmt.Sprintf("%d,%.0f", 60+i*52, 300-(p.PH-7.4)*320))
	}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 640 350\"><rect width=\"640\" height=\"350\" fill=\"#041210\"/><text x=\"60\" y=\"40\" fill=\"#eef2ff\" font-family=\"sans-serif\" font-size=\"22\" font-weight=\"bold\">Ocean pH curve (CO2 560 ppm, +2C, 50y)</text><polyline points=\"%s\" fill=\"none\" stroke=\"#2dd4bf\" stroke-width=\"4\"/><text x=\"60\" y=\"330\" fill=\"#99f6e4\" font-family=\"sans-serif\" font-size=\"15\">final pH %.3f · sea-level rise %.1f mm</text></svg>\n",
		strings.Join(pts, " "), res.PHFinal, res.MarFinalMm)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func serve() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { http.NotFound(w, r); return }
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(pagina))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "agente": "ara1014", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, simular(demoEntrada())) })
	mux.HandleFunc("/api/simular", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "method", 405); return }
		var e Entrada
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil { http.Error(w, "invalid json", 400); return }
		writeJSON(w, simular(e))
	})
	fmt.Printf("ara1014 http://127.0.0.1:%d\n", porta)
	_ = http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), mux)
}

func main() {
	raw := os.Args[1:]
	var args []string
	for i := 0; i < len(raw); i++ {
		if raw[i] == "--lang" { i++; continue }
		args = append(args, raw[i])
	}
	cmd := "demo"
	if len(args) > 0 { cmd = args[0] }
	switch cmd {
	case "--version":
		fmt.Println("ara1014", versao)
	case "demo":
		b, _ := json.MarshalIndent(simular(demoEntrada()), "", "  ")
		fmt.Println(string(b))
	case "simular":
		e := demoEntrada()
		if len(args) > 1 {
			data, err := os.ReadFile(args[1])
			if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
			if err := json.Unmarshal(data, &e); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		}
		b, _ := json.MarshalIndent(simular(e), "", "  ")
		fmt.Println(string(b))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(graficoSVG()), 0o644); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		} else { fmt.Print(graficoSVG()) }
	case "serve":
		serve()
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1014 demo|simular <file>|grafico [file]|serve|--version")
		os.Exit(2)
	}
}
