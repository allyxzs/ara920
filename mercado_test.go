package main

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, veio, esperado, tol float64) {
	t.Helper()
	if math.Abs(veio-esperado) > tol {
		t.Errorf("%s: veio %v, esperado %v (±%v)", nome, veio, esperado, tol)
	}
}

func serieDe(valores ...float64) []Ponto {
	pontos := make([]Ponto, len(valores))
	for i, v := range valores {
		pontos[i] = Ponto{Data: "2026-01-" + string(rune('0'+(i+1)/10)) + string(rune('0'+(i+1)%10)), Fechamento: v}
	}
	return pontos
}

func TestLerCSVValido(t *testing.T) {
	pontos, err := LerCSV(strings.NewReader("data,fechamento\n2026-01-05,100.00\n2026-01-06,102.65\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(pontos) != 2 || pontos[1].Fechamento != 102.65 {
		t.Fatalf("pontos inesperados: %+v", pontos)
	}
}

func TestLerCSVPlanilhaBrasileira(t *testing.T) {
	pontos, err := LerCSV(strings.NewReader("data;fechamento\n2026-01-05;1.234,56\n2026-01-06;1.250,00\n"))
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "fechamento", pontos[0].Fechamento, 1234.56, 1e-9)
}

func TestLerCSVEerros(t *testing.T) {
	casos := map[string]string{
		"cabecalho":   "dia,preco\n2026-01-05,100\n2026-01-06,101\n",
		"data ruim":   "data,fechamento\n05/01/2026,100\n2026-01-06,101\n",
		"fora ordem":  "data,fechamento\n2026-01-06,100\n2026-01-05,101\n",
		"repetida":    "data,fechamento\n2026-01-05,100\n2026-01-05,101\n",
		"zero":        "data,fechamento\n2026-01-05,0\n2026-01-06,101\n",
		"negativo":    "data,fechamento\n2026-01-05,-3\n2026-01-06,101\n",
		"nao numero":  "data,fechamento\n2026-01-05,abc\n2026-01-06,101\n",
		"um ponto so": "data,fechamento\n2026-01-05,100\n",
		"vazio":       "",
	}
	for nome, csv := range casos {
		if _, err := LerCSV(strings.NewReader(csv)); err == nil {
			t.Errorf("%s: esperava erro", nome)
		}
	}
}

func TestRetornos(t *testing.T) {
	pontos := serieDe(100, 110, 99)
	simples := RetornosSimples(pontos)
	perto(t, "simples[0]", simples[0], 0.10, 1e-12)
	perto(t, "simples[1]", simples[1], -0.10, 1e-12)
	logs := RetornosLog(pontos)
	perto(t, "log[0]", logs[0], math.Log(1.1), 1e-12)
	perto(t, "log soma", logs[0]+logs[1], math.Log(0.99), 1e-12)
}

func TestVolatilidadeAnualizada(t *testing.T) {
	// retornos log de +1% e -1% alternados: desvio amostral conhecido
	pontos := []Ponto{{Data: "2026-01-01", Fechamento: 100}}
	for i := 1; i <= 10; i++ {
		fator := math.Exp(0.01)
		if i%2 == 0 {
			fator = math.Exp(-0.01)
		}
		pontos = append(pontos, Ponto{
			Data:       "2026-01-" + string(rune('0'+(i+1)/10)) + string(rune('0'+(i+1)%10)),
			Fechamento: pontos[i-1].Fechamento * fator,
		})
	}
	a, err := Analisar(pontos, 2, 5)
	if err != nil {
		t.Fatal(err)
	}
	// 10 retornos ±0.01, média 0, desvio amostral = 0.01*sqrt(10/9)
	esperadaDiaria := 0.01 * math.Sqrt(10.0/9.0)
	perto(t, "vol diária", a.VolatilidadeDiaria, esperadaDiaria, 1e-12)
	perto(t, "vol anual", a.VolatilidadeAnualizada, esperadaDiaria*math.Sqrt(252), 1e-12)
	if a.FatorAnualizacao != 252 {
		t.Errorf("fator declarado: %d", a.FatorAnualizacao)
	}
}

func TestMediasMoveis(t *testing.T) {
	pontos := serieDe(10, 20, 30, 40, 50)
	m := MediasMoveis(pontos, 3)
	if !math.IsNaN(m[0]) || !math.IsNaN(m[1]) {
		t.Errorf("janela não cheia devia ser NaN: %v", m)
	}
	perto(t, "m[2]", m[2], 20, 1e-12)
	perto(t, "m[4]", m[4], 40, 1e-12)
}

func TestCruzamentos(t *testing.T) {
	// sobe, cai forte, sobe forte: curta(2) cruza longa(4) p/ baixa e p/ alta
	pontos := serieDe(100, 104, 108, 112, 116, 100, 88, 76, 92, 112, 136)
	cruz := CruzamentosMedias(pontos, 2, 4)
	if len(cruz) != 2 {
		t.Fatalf("esperava 2 cruzamentos, veio %+v", cruz)
	}
	if cruz[0].Tipo != "baixa" || cruz[1].Tipo != "alta" {
		t.Errorf("tipos inesperados: %+v", cruz)
	}
}

func TestDrawdown(t *testing.T) {
	pontos := serieDe(100, 120, 90, 110, 60, 130)
	a, err := Analisar(pontos, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "drawdown máximo", a.DrawdownMaximo, 60.0/120.0-1, 1e-12)
	if a.PicoData != pontos[1].Data || a.ValeData != pontos[4].Data {
		t.Errorf("pico/vale: %s -> %s", a.PicoData, a.ValeData)
	}
	perto(t, "drawdown atual (no topo)", a.DrawdownAtual, 0, 1e-12)
	perto(t, "retorno total", a.RetornoTotal, 0.30, 1e-12)
	perto(t, "melhor dia", a.MelhorDia.Retorno, 130.0/60.0-1, 1e-12)
	perto(t, "pior dia", a.PiorDia.Retorno, 60.0/110.0-1, 1e-12)
}

func TestAnalisarErrosDeJanela(t *testing.T) {
	pontos := serieDe(100, 101, 102)
	for _, j := range [][2]int{{0, 2}, {2, 2}, {3, 2}, {1, 4}} {
		if _, err := Analisar(pontos, j[0], j[1]); err == nil {
			t.Errorf("janelas %v: esperava erro", j)
		}
	}
}

func TestDemoValoresFixos(t *testing.T) {
	a := analiseDemo()
	if a.Pontos != 60 || a.Inicio != "2026-01-05" || a.Fim != "2026-03-27" {
		t.Fatalf("período inesperado: %+v", a)
	}
	perto(t, "retorno total demo", a.RetornoTotal, 0.2157, 1e-9)
	perto(t, "vol anual demo", a.VolatilidadeAnualizada, 0.1530, 0.001)
	perto(t, "drawdown máximo demo", a.DrawdownMaximo, -0.0714, 0.001)
	perto(t, "média curta demo", a.MediaCurta, 117.81, 0.01)
	perto(t, "média longa demo", a.MediaLonga, 113.29, 0.01)
	if len(a.Cruzamentos) != 3 {
		t.Errorf("cruzamentos da demo: %+v", a.Cruzamentos)
	}
	demo := rodarDemo()
	for _, trecho := range []string{"FICTÍCIA", "+21,57%", "NÃO é recomendação de investimento", "2026-02-11"} {
		if !strings.Contains(demo, trecho) {
			t.Errorf("demo sem %q:\n%s", trecho, demo)
		}
	}
	if rodarDemo() != demo {
		t.Error("demo não é determinística")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	svg1, err := graficoSVG(pontosDemo(), 5, 20, "teste")
	if err != nil {
		t.Fatal(err)
	}
	svg2, _ := graficoSVG(pontosDemo(), 5, 20, "teste")
	if svg1 != svg2 {
		t.Error("grafico não é byte a byte determinístico")
	}
	if strings.Count(svg1, "<polyline") != 3 {
		t.Errorf("esperava 3 linhas (série + 2 médias):\n%s", svg1)
	}
	for _, trecho := range []string{"média curta (5)", "média longa (20)", "sem recomendação"} {
		if !strings.Contains(svg1, trecho) {
			t.Errorf("grafico sem %q", trecho)
		}
	}
}

func TestCLI(t *testing.T) {
	var saida, erros bytes.Buffer
	if codigo := executar([]string{"demo"}, &saida, &erros); codigo != 0 {
		t.Fatalf("demo: código %d, erros %s", codigo, erros.String())
	}
	if !strings.Contains(saida.String(), "+21,57%") {
		t.Errorf("demo CLI sem o retorno esperado:\n%s", saida.String())
	}

	saida.Reset()
	if codigo := executar([]string{"--version"}, &saida, &erros); codigo != 0 ||
		!strings.Contains(saida.String(), "ARA 920") {
		t.Errorf("--version: código %d saída %q", codigo, saida.String())
	}
	saida.Reset()
	if codigo := executar([]string{"--help"}, &saida, &erros); codigo != 0 ||
		!strings.Contains(saida.String(), "analisar arquivo.csv") {
		t.Errorf("--help: código %d", codigo)
	}
	if codigo := executar([]string{"inexistente"}, &saida, &erros); codigo == 0 {
		t.Error("comando desconhecido devia falhar")
	}

	dir := t.TempDir()
	csvPath := filepath.Join(dir, "serie.csv")
	os.WriteFile(csvPath, []byte(serieDemoCSV), 0o644)
	saida.Reset()
	if codigo := executar([]string{"analisar", csvPath, "--curta", "5", "--longa", "20"}, &saida, &erros); codigo != 0 {
		t.Fatalf("analisar: código %d, erros %s", codigo, erros.String())
	}
	if !strings.Contains(saida.String(), "Drawdown máximo") {
		t.Errorf("analisar sem drawdown:\n%s", saida.String())
	}
	saida.Reset()
	if codigo := executar([]string{"analisar", csvPath, "--json"}, &saida, &erros); codigo != 0 ||
		!strings.Contains(saida.String(), `"retorno_total"`) {
		t.Errorf("analisar --json: código %d", codigo)
	}
	saida.Reset()
	if codigo := executar([]string{"medias", csvPath, "--curta=3", "--longa=10"}, &saida, &erros); codigo != 0 ||
		!strings.Contains(saida.String(), "Cruzamentos") {
		t.Errorf("medias: código %d saída %q", codigo, saida.String())
	}
	saida.Reset()
	if codigo := executar([]string{"retornos", csvPath}, &saida, &erros); codigo != 0 ||
		!strings.Contains(saida.String(), "2026-03-27") {
		t.Errorf("retornos: código %d", codigo)
	}
	svgPath := filepath.Join(dir, "grafico.svg")
	saida.Reset()
	if codigo := executar([]string{"grafico", svgPath}, &saida, &erros); codigo != 0 {
		t.Fatalf("grafico: código %d, erros %s", codigo, erros.String())
	}
	conteudo, err := os.ReadFile(svgPath)
	if err != nil || !strings.Contains(string(conteudo), "<svg") {
		t.Errorf("grafico não gravou SVG: %v", err)
	}
	if codigo := executar([]string{"analisar", filepath.Join(dir, "nada.csv")}, &saida, &erros); codigo == 0 {
		t.Error("analisar arquivo inexistente devia falhar")
	}
}
