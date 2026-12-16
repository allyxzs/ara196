// ARA 196 — Impressão 3D Básica
// Modelagem, fatiamento e primeiros objetos: estimador local de tempo,
// filamento e custo, com catálogo de primeiros objetos. Só stdlib.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"strings"
)

const versao = "1.0.0"
const porta = 1960

type Material struct {
	Nome      string  `json:"nome"`
	Densidade float64 `json:"densidade_g_cm3"`
	TempBico  int     `json:"temp_bico_c"`
	TempMesa  int     `json:"temp_mesa_c"`
	PrecoKg   float64 `json:"preco_kg_reais_referencia"`
	Descricao string  `json:"descricao"`
}

var materiais = map[string]Material{
	"PLA":  {"PLA", 1.24, 200, 60, 110, "O filamento de estreia: fácil, pouco cheiro, ideal para objetos decorativos e protótipos."},
	"PETG": {"PETG", 1.27, 240, 80, 130, "Mais resistente e flexível que o PLA; bom para peças funcionais que apanham sol e umidade."},
	"ABS":  {"ABS", 1.04, 250, 100, 120, "Resistente ao calor, mas empena e solta cheiro forte: peça caixa fechada e ventilação."},
	"TPU":  {"TPU", 1.21, 220, 50, 180, "Borrachudo e flexível: capas, amortecedores e peças que precisam dobrar sem quebrar."},
}

type Objeto struct {
	Nome        string `json:"nome"`
	Nivel       string `json:"nivel"`
	TempoRefMin int    `json:"tempo_ref_min"`
	Aprende     string `json:"o_que_voce_aprende"`
	Dica        string `json:"dica"`
}

var primeirosObjetos = []Objeto{
	{"Cubo de calibração 20×20×20", "primeiro dia", 25, "Conferir medidas reais com paquímetro e ajustar o fluxo.", "Se sair 20,4 mm, sua impressora está generosa demais no fluxo."},
	{"Chaveiro com seu nome", "primeiro dia", 30, "Texto em relevo, troca de cor por pausa e aderência da primeira camada.", "Fonte grossa e sem serifa imprime sem virar macarrão."},
	{"Suporte de celular", "primeira semana", 95, "Ângulos, paredes e resistência: peça funcional de verdade.", "Deite a peça para as camadas trabalharem a seu favor."},
	{"Vaso espiral (modo vaso)", "primeira semana", 70, "Parede única contínua: o fatiador em modo espiral.", "PLA translúcido + luz dentro = luminária de estreia."},
	{"Organizador de cabos", "primeira semana", 55, "Medir o mundo real e modelar para encaixar nele.", "Meça o cabo com folga de 0,4 mm, senão não entra."},
	{"Engrenagem simples", "segundo mês", 80, "Tolerâncias e encaixes móveis: a arte dos 0,2 mm.", "Imprima duas e teste o giro antes de escalar o projeto."},
}

type Pedido struct {
	Objeto         string  `json:"objeto"`
	LarguraMM      float64 `json:"largura_mm"`
	ProfundidadeMM float64 `json:"profundidade_mm"`
	AlturaMM       float64 `json:"altura_mm"`
	ParedeMM       float64 `json:"parede_mm"`
	Preenchimento  float64 `json:"preenchimento_pct"`
	CamadaMM       float64 `json:"camada_mm"`
	Velocidade     float64 `json:"velocidade_mm_s"`
	Material       string  `json:"material"`
}

type Estimativa struct {
	Objeto         string   `json:"objeto"`
	Material       Material `json:"material"`
	Camadas        int      `json:"camadas"`
	VolumePlastico float64  `json:"volume_plastico_cm3"`
	MassaG         float64  `json:"massa_g"`
	FilamentoM     float64  `json:"filamento_m"`
	TempoMin       float64  `json:"tempo_min"`
	TempoTexto     string   `json:"tempo_texto"`
	CustoMaterial  float64  `json:"custo_material_reais"`
	CustoEnergia   float64  `json:"custo_energia_reais"`
	CustoTotal     float64  `json:"custo_total_reais"`
	Alertas        []string `json:"alertas"`
	Passos         []string `json:"passos_fatiamento"`
}

func arred(x float64, casas int) float64 {
	p := math.Pow(10, float64(casas))
	return math.Round(x*p) / p
}

func Estimar(p Pedido) (Estimativa, error) {
	mat, ok := materiais[strings.ToUpper(p.Material)]
	if !ok {
		return Estimativa{}, fmt.Errorf("material %q desconhecido (use PLA, PETG, ABS ou TPU)", p.Material)
	}
	if p.LarguraMM <= 0 || p.ProfundidadeMM <= 0 || p.AlturaMM <= 0 {
		return Estimativa{}, fmt.Errorf("dimensões precisam ser positivas")
	}
	if p.ParedeMM <= 0 {
		p.ParedeMM = 1.2
	}
	if p.CamadaMM <= 0 {
		p.CamadaMM = 0.2
	}
	if p.Velocidade <= 0 {
		p.Velocidade = 50
	}
	if p.Preenchimento < 0 || p.Preenchimento > 100 {
		return Estimativa{}, fmt.Errorf("preenchimento deve ficar entre 0 e 100%%")
	}
	volTotal := p.LarguraMM * p.ProfundidadeMM * p.AlturaMM // mm3
	iw := math.Max(0, p.LarguraMM-2*p.ParedeMM)
	id := math.Max(0, p.ProfundidadeMM-2*p.ParedeMM)
	ih := math.Max(0, p.AlturaMM-2*p.ParedeMM)
	volInterno := iw * id * ih
	// peças reais não são a caixa cheia: fator de forma típico de 0,25
	volPlastico := ((volTotal - volInterno) + volInterno*p.Preenchimento/100) * 0.25
	massa := volPlastico / 1000 * mat.Densidade
	// filamento 1,75 mm: área da seção em mm2
	area := math.Pi * math.Pow(1.75/2, 2)
	filamentoM := volPlastico / area / 1000
	camadas := int(math.Ceil(p.AlturaMM / p.CamadaMM))
	// vazão volumétrica ≈ velocidade × camada × largura da linha (0,45 mm)
	vazao := p.Velocidade * p.CamadaMM * 0.45   // mm3/s
	tempoMin := volPlastico / vazao / 60 * 1.25 // +25% deslocamentos/retrações
	custoMat := massa / 1000 * mat.PrecoKg
	custoEnergia := 0.12 * (tempoMin / 60) * 0.85 // 120 W, R$ 0,85/kWh (referência)
	h := int(tempoMin) / 60
	m := int(math.Round(tempoMin)) % 60
	tempoTexto := fmt.Sprintf("%d min", int(math.Round(tempoMin)))
	if h > 0 {
		tempoTexto = fmt.Sprintf("%dh%02d", h, m)
	}
	alertas := []string{}
	if p.CamadaMM > 0.32 {
		alertas = append(alertas, "Camada acima de 0,32 mm num bico de 0,4 mm perde adesão entre camadas.")
	}
	if p.CamadaMM < 0.08 {
		alertas = append(alertas, "Camada abaixo de 0,08 mm multiplica o tempo sem ganho visível para iniciantes.")
	}
	if p.Preenchimento > 60 {
		alertas = append(alertas, "Preenchimento acima de 60% gasta filamento: paredes extras costumam dar mais resistência.")
	}
	if p.Preenchimento < 10 && p.AlturaMM > 40 {
		alertas = append(alertas, "Peça alta com menos de 10% de preenchimento pode tombar ou rachar ao tirar da mesa.")
	}
	if strings.ToUpper(p.Material) == "ABS" {
		alertas = append(alertas, "ABS pede caixa fechada e ventilação: empena com corrente de ar e o cheiro é forte.")
	}
	if p.AlturaMM > 200 {
		alertas = append(alertas, "Altura acima de 200 mm: confira o limite Z da sua impressora antes de fatiar.")
	}
	if len(alertas) == 0 {
		alertas = append(alertas, "Configuração tranquila para uma primeira impressão.")
	}
	passos := []string{
		"Modele ou baixe o objeto (STL/3MF) e confira a escala em milímetros.",
		fmt.Sprintf("No fatiador: %s, bico a %d °C, mesa a %d °C, camada de %.2f mm.", mat.Nome, mat.TempBico, mat.TempMesa, p.CamadaMM),
		fmt.Sprintf("Paredes de %.1f mm e preenchimento de %.0f%% (giroide é um bom padrão).", p.ParedeMM, p.Preenchimento),
		"Pré-visualize camada a camada: procure ilhas no ar que pedem suporte.",
		"Nivele a mesa, limpe com álcool isopropílico e vigie a primeira camada inteira.",
	}
	nome := p.Objeto
	if nome == "" {
		nome = "objeto sem nome"
	}
	return Estimativa{
		Objeto: nome, Material: mat, Camadas: camadas,
		VolumePlastico: arred(volPlastico/1000, 1), MassaG: arred(massa, 1),
		FilamentoM: arred(filamentoM, 2), TempoMin: arred(tempoMin, 0),
		TempoTexto: tempoTexto, CustoMaterial: arred(custoMat, 2),
		CustoEnergia: arred(custoEnergia, 2), CustoTotal: arred(custoMat+custoEnergia, 2),
		Alertas: alertas, Passos: passos,
	}, nil
}

func pedidoDemo() Pedido {
	return Pedido{"Suporte de celular", 80, 90, 70, 1.6, 20, 0.2, 50, "PLA"}
}

func demo() map[string]any {
	est, _ := Estimar(pedidoDemo())
	return map[string]any{
		"agente": "ara196", "data_referencia": "2026-12-16",
		"estimativa": est, "primeiros_objetos": primeirosObjetos,
		"materiais": listaMateriais(),
		"ressalva":  "Estimativa educacional com modelo simplificado (caixa envolvente); o fatiador da sua impressora dá o número fino. Preços são referência fictícia.",
	}
}

func listaMateriais() []Material {
	nomes := []string{"PLA", "PETG", "ABS", "TPU"}
	out := make([]Material, 0, 4)
	for _, n := range nomes {
		out = append(out, materiais[n])
	}
	return out
}

func graficoSVG() string {
	// tempo estimado do suporte demo variando o preenchimento
	var barras strings.Builder
	maxT := 0.0
	tempos := []float64{}
	for _, inf := range []float64{0, 10, 20, 40, 60, 100} {
		p := pedidoDemo()
		p.Preenchimento = inf
		e, _ := Estimar(p)
		tempos = append(tempos, e.TempoMin)
		if e.TempoMin > maxT {
			maxT = e.TempoMin
		}
	}
	rotulos := []string{"0%", "10%", "20%", "40%", "60%", "100%"}
	for i, t := range tempos {
		alt := t / maxT * 220
		x := 90 + i*105
		cor := "#8b5cf6"
		if i == 2 {
			cor = "#c084fc"
		}
		fmt.Fprintf(&barras, `<rect x="%d" y="%.1f" width="64" height="%.1f" rx="8" fill="%s"/><text x="%d" y="%.1f" fill="#e9e4ff" font-size="15" text-anchor="middle">%.0f min</text><text x="%d" y="330" fill="#a79fc7" font-size="14" text-anchor="middle">%s</text>`,
			x, 300-alt, alt, cor, x+32, 288-alt, t, x+32, rotulos[i])
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="760" height="380" viewBox="0 0 760 380">
<rect width="760" height="380" rx="18" fill="#14101f"/>
<text x="40" y="48" fill="#f3efff" font-family="sans-serif" font-size="22" font-weight="bold">Preenchimento × tempo — suporte de celular em PLA</text>
<text x="40" y="74" fill="#a79fc7" font-family="sans-serif" font-size="14">camada 0,20 mm · 50 mm/s · estimativa do ARA 196 (modelo simplificado)</text>
%s
<line x1="60" y1="300" x2="720" y2="300" stroke="#3b3358" stroke-width="2"/>
<text x="40" y="362" fill="#a79fc7" font-family="sans-serif" font-size="13">20%% resolve quase tudo: dobrar o preenchimento raramente dobra a resistência.</text>
</svg>
`, barras.String())
}

func imprimirDemo() {
	d := demo()
	est := d["estimativa"].(Estimativa)
	fmt.Println("ARA 196 — Impressão 3D Básica (demo determinística, 2026-12-16)")
	fmt.Printf("Objeto: %s em %s (bico %d °C, mesa %d °C)\n", est.Objeto, est.Material.Nome, est.Material.TempBico, est.Material.TempMesa)
	fmt.Printf("Camadas: %d · massa %.1f g · filamento %.2f m · tempo ~%s\n", est.Camadas, est.MassaG, est.FilamentoM, est.TempoTexto)
	fmt.Printf("Custo estimado: R$ %.2f (material R$ %.2f + energia R$ %.2f)\n", est.CustoTotal, est.CustoMaterial, est.CustoEnergia)
	for _, a := range est.Alertas {
		fmt.Println("Alerta:", a)
	}
	fmt.Println("Primeiros objetos sugeridos:")
	for _, o := range primeirosObjetos {
		fmt.Printf("  - %s (%s, ~%d min): %s\n", o.Nome, o.Nivel, o.TempoRefMin, o.Aprende)
	}
}

func jsonResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonResp(w, map[string]any{"ok": true, "agente": "ara196", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) { jsonResp(w, demo()) })
	mux.HandleFunc("/api/estimar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var p Pedido
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, "JSON inválido", http.StatusBadRequest)
			return
		}
		est, err := Estimar(p)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			jsonResp(w, map[string]any{"erro": err.Error()})
			return
		}
		jsonResp(w, est)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina)
	})
	return mux
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara196", versao)
	case "demo":
		imprimirDemo()
	case "estimar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara196 estimar exemplo/pedido.json")
			os.Exit(2)
		}
		b, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var p Pedido
		if err := json.Unmarshal(b, &p); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(1)
		}
		est, err := Estimar(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(est, "", "  ")
		fmt.Println(string(out))
	case "grafico":
		dest := "assets/grafico.svg"
		if len(args) > 1 {
			dest = args[1]
		}
		if err := os.WriteFile(dest, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("grafico escrito em", dest)
	case "serve":
		fmt.Printf("ARA 196 em http://127.0.0.1:%d (só nesta máquina)\n", porta)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), rotas()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comandos: demo | estimar <arquivo.json> | grafico [destino] | serve | --version")
		os.Exit(2)
	}
}
