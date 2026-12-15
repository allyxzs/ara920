package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health: %d", rec.Code)
	}
	var corpo map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["status"] != "ok" || corpo["agente"] != "ara920" {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestPaginaPregao(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("página: %d", rec.Code)
	}
	pagina := rec.Body.String()
	for _, trecho := range []string{
		"PREGÃO", "QUADRO DE COTAÇÕES", "SÉRIE FICTÍCIA", "BOLETA DE ANÁLISE",
		"não é recomendação de investimento", "+21,57%", "FICT 03-27",
		"/api/analisar",
	} {
		if !strings.Contains(pagina, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if strings.Contains(pagina, "http://") || strings.Contains(pagina, "https://") {
		t.Error("página não devia referenciar rede externa (CDN/fonte)")
	}
}

func TestAPIDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("demo: %d", rec.Code)
	}
	var corpo struct {
		Ficticio bool    `json:"ficticio"`
		Analise  Analise `json:"analise"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if !corpo.Ficticio {
		t.Error("demo devia se declarar fictícia")
	}
	perto(t, "retorno demo API", corpo.Analise.RetornoTotal, 0.2157, 1e-9)
	if len(corpo.Analise.Serie) != 60 {
		t.Errorf("série da API: %d pontos", len(corpo.Analise.Serie))
	}
	if corpo.Analise.Serie[0].MediaLonga != nil {
		t.Error("média longa do 1º ponto devia ser null")
	}
}

func TestAPIAnalisar(t *testing.T) {
	corpo := `{"csv":"data,fechamento\n2026-01-05,100\n2026-01-06,110\n2026-01-07,99\n2026-01-08,108.9\n","curta":2,"longa":3}`
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/analisar", strings.NewReader(corpo)))
	if rec.Code != http.StatusOK {
		t.Fatalf("analisar: %d %s", rec.Code, rec.Body.String())
	}
	var resposta struct {
		Analise Analise `json:"analise"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil {
		t.Fatal(err)
	}
	perto(t, "retorno", resposta.Analise.RetornoTotal, 0.089, 1e-9)
}

func TestAPIAnalisarErros(t *testing.T) {
	// CSV inválido -> 400 com erro legível
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/analisar",
		strings.NewReader(`{"csv":"data,fechamento\n2026-01-05,-1\n"}`)))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "erro") {
		t.Errorf("CSV inválido: %d %s", rec.Code, rec.Body.String())
	}
	// GET não analisa
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/analisar", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/analisar: %d", rec.Code)
	}
	// rota desconhecida
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("rota desconhecida: %d", rec.Code)
	}
}
