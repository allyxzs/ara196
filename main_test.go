package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEstimarDemo(t *testing.T) {
	e, err := Estimar(pedidoDemo())
	if err != nil {
		t.Fatal(err)
	}
	if e.Camadas != 350 {
		t.Errorf("camadas=%d, esperado 350", e.Camadas)
	}
	if e.MassaG <= 0 || e.FilamentoM <= 0 || e.TempoMin <= 0 || e.CustoTotal <= 0 {
		t.Errorf("estimativa vazia: %+v", e)
	}
	if e.Material.TempBico != 200 {
		t.Errorf("PLA deveria pedir bico a 200 °C")
	}
}

func TestPreenchimentoAumentaTempoEMassa(t *testing.T) {
	p := pedidoDemo()
	p.Preenchimento = 0
	a, _ := Estimar(p)
	p.Preenchimento = 100
	b, _ := Estimar(p)
	if !(b.MassaG > a.MassaG && b.TempoMin > a.TempoMin) {
		t.Errorf("100%% deveria pesar e demorar mais: %+v vs %+v", a, b)
	}
}

func TestCamadaFinaMaisCamadas(t *testing.T) {
	p := pedidoDemo()
	p.CamadaMM = 0.1
	e, _ := Estimar(p)
	if e.Camadas != 700 {
		t.Errorf("camadas=%d, esperado 700", e.Camadas)
	}
}

func TestErros(t *testing.T) {
	if _, err := Estimar(Pedido{Material: "CHOCOLATE", LarguraMM: 10, ProfundidadeMM: 10, AlturaMM: 10}); err == nil {
		t.Error("material desconhecido deveria falhar")
	}
	if _, err := Estimar(Pedido{Material: "PLA"}); err == nil {
		t.Error("dimensões zeradas deveriam falhar")
	}
	p := pedidoDemo()
	p.Preenchimento = 150
	if _, err := Estimar(p); err == nil {
		t.Error("preenchimento >100 deveria falhar")
	}
}

func TestAlertasABS(t *testing.T) {
	p := pedidoDemo()
	p.Material = "ABS"
	e, _ := Estimar(p)
	achou := false
	for _, a := range e.Alertas {
		if strings.Contains(a, "ventilação") {
			achou = true
		}
	}
	if !achou {
		t.Error("ABS deveria alertar sobre ventilação")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Error("grafico não determinístico")
	}
	if !strings.Contains(graficoSVG(), "Preenchimento") {
		t.Error("grafico sem título")
	}
}

func TestServidor(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()
	r, err := http.Get(srv.URL + "/api/health")
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("health: %v %v", r, err)
	}
	var h map[string]any
	_ = json.NewDecoder(r.Body).Decode(&h)
	if h["agente"] != "ara196" || h["ok"] != true {
		t.Errorf("health inesperado: %v", h)
	}
	r2, _ := http.Get(srv.URL + "/api/demo")
	var d map[string]any
	_ = json.NewDecoder(r2.Body).Decode(&d)
	if d["agente"] != "ara196" {
		t.Errorf("demo inesperada")
	}
	corpo, _ := json.Marshal(pedidoDemo())
	r3, _ := http.Post(srv.URL+"/api/estimar", "application/json", bytes.NewReader(corpo))
	if r3.StatusCode != 200 {
		t.Errorf("POST estimar: %d", r3.StatusCode)
	}
	r4, _ := http.Get(srv.URL + "/")
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(r4.Body)
	if !strings.Contains(buf.String(), "Impressão 3D") {
		t.Error("página sem título")
	}
}
