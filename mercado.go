package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

// FatorAnualizacao é o número de pregões por ano usado para anualizar a
// volatilidade diária: vol_anual = vol_diária × √252. É uma convenção
// declarada, não uma promessa sobre o futuro.
const FatorAnualizacao = 252

// Ponto é um fechamento diário da série.
type Ponto struct {
	Data       string  `json:"data"`
	Fechamento float64 `json:"fechamento"`
}

// Cruzamento registra o dia em que a média curta cruzou a longa.
type Cruzamento struct {
	Data       string  `json:"data"`
	Tipo       string  `json:"tipo"` // "alta" (curta sobe acima da longa) ou "baixa"
	MediaCurta float64 `json:"media_curta"`
	MediaLonga float64 `json:"media_longa"`
}

// DiaExtremo é o melhor ou o pior dia da série (retorno simples).
type DiaExtremo struct {
	Data    string  `json:"data"`
	Retorno float64 `json:"retorno"`
}

// PontoAnalisado junta fechamento e médias móveis (nil quando a janela
// ainda não encheu).
type PontoAnalisado struct {
	Data       string   `json:"data"`
	Fechamento float64  `json:"fechamento"`
	MediaCurta *float64 `json:"media_curta"`
	MediaLonga *float64 `json:"media_longa"`
}

// Analise é o retrato completo de uma série de fechamentos.
type Analise struct {
	Pontos                 int              `json:"pontos"`
	Inicio                 string           `json:"inicio"`
	Fim                    string           `json:"fim"`
	Primeiro               float64          `json:"primeiro_fechamento"`
	Ultimo                 float64          `json:"ultimo_fechamento"`
	Minimo                 float64          `json:"minimo"`
	Maximo                 float64          `json:"maximo"`
	RetornoTotal           float64          `json:"retorno_total"`
	RetornoLogTotal        float64          `json:"retorno_log_total"`
	VolatilidadeDiaria     float64          `json:"volatilidade_diaria"`
	VolatilidadeAnualizada float64          `json:"volatilidade_anualizada"`
	FatorAnualizacao       int              `json:"fator_anualizacao"`
	JanelaCurta            int              `json:"janela_curta"`
	JanelaLonga            int              `json:"janela_longa"`
	MediaCurta             float64          `json:"media_curta"`
	MediaLonga             float64          `json:"media_longa"`
	Cruzamentos            []Cruzamento     `json:"cruzamentos"`
	DrawdownMaximo         float64          `json:"drawdown_maximo"`
	DrawdownAtual          float64          `json:"drawdown_atual"`
	PicoData               string           `json:"pico_data"`
	ValeData               string           `json:"vale_data"`
	MelhorDia              DiaExtremo       `json:"melhor_dia"`
	PiorDia                DiaExtremo       `json:"pior_dia"`
	Serie                  []PontoAnalisado `json:"serie"`
}

// LerCSV lê uma série "data,fechamento" (também aceita ";" com decimal em
// vírgula, formato comum de planilha brasileira). Datas em AAAA-MM-DD,
// estritamente crescentes, fechamentos positivos, ao menos 2 pontos.
func LerCSV(r io.Reader) ([]Ponto, error) {
	bruto, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	texto := strings.TrimPrefix(string(bruto), "\ufeff")
	primeira := texto
	if i := strings.IndexByte(texto, '\n'); i >= 0 {
		primeira = texto[:i]
	}
	leitor := csv.NewReader(bytes.NewReader([]byte(texto)))
	leitor.TrimLeadingSpace = true
	decimalVirgula := false
	if strings.Contains(primeira, ";") {
		leitor.Comma = ';'
		decimalVirgula = true
	}
	registros, err := leitor.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV inválido: %w", err)
	}
	if len(registros) < 1 {
		return nil, fmt.Errorf("CSV vazio: esperado cabeçalho data,fechamento")
	}
	cab := registros[0]
	if len(cab) != 2 || !strings.EqualFold(strings.TrimSpace(cab[0]), "data") ||
		!strings.EqualFold(strings.TrimSpace(cab[1]), "fechamento") {
		return nil, fmt.Errorf("cabeçalho esperado \"data,fechamento\", veio %q", strings.Join(cab, ","))
	}
	var pontos []Ponto
	var anterior time.Time
	for i, reg := range registros[1:] {
		linha := i + 2
		if len(reg) != 2 {
			return nil, fmt.Errorf("linha %d: esperadas 2 colunas (data,fechamento)", linha)
		}
		data := strings.TrimSpace(reg[0])
		dia, err := time.Parse("2006-01-02", data)
		if err != nil {
			return nil, fmt.Errorf("linha %d: data %q fora do formato AAAA-MM-DD", linha, data)
		}
		if len(pontos) > 0 && !dia.After(anterior) {
			return nil, fmt.Errorf("linha %d: datas precisam ser estritamente crescentes (%s não vem depois da anterior)", linha, data)
		}
		anterior = dia
		valor := strings.TrimSpace(reg[1])
		if decimalVirgula {
			valor = strings.ReplaceAll(valor, ".", "")
			valor = strings.Replace(valor, ",", ".", 1)
		}
		fechamento, err := strconv.ParseFloat(valor, 64)
		if err != nil || math.IsNaN(fechamento) || math.IsInf(fechamento, 0) {
			return nil, fmt.Errorf("linha %d: fechamento %q não é um número", linha, reg[1])
		}
		if fechamento <= 0 {
			return nil, fmt.Errorf("linha %d: fechamento precisa ser positivo, veio %v", linha, fechamento)
		}
		pontos = append(pontos, Ponto{Data: data, Fechamento: fechamento})
	}
	if len(pontos) < 2 {
		return nil, fmt.Errorf("série curta demais: %d ponto(s), mínimo 2", len(pontos))
	}
	return pontos, nil
}

// RetornosSimples devolve p[i]/p[i-1]-1 para i>=1.
func RetornosSimples(pontos []Ponto) []float64 {
	out := make([]float64, 0, max(0, len(pontos)-1))
	for i := 1; i < len(pontos); i++ {
		out = append(out, pontos[i].Fechamento/pontos[i-1].Fechamento-1)
	}
	return out
}

// RetornosLog devolve ln(p[i]/p[i-1]) para i>=1.
func RetornosLog(pontos []Ponto) []float64 {
	out := make([]float64, 0, max(0, len(pontos)-1))
	for i := 1; i < len(pontos); i++ {
		out = append(out, math.Log(pontos[i].Fechamento/pontos[i-1].Fechamento))
	}
	return out
}

// DesvioPadraoAmostral é o desvio-padrão com denominador n-1.
func DesvioPadraoAmostral(valores []float64) float64 {
	if len(valores) < 2 {
		return 0
	}
	soma := 0.0
	for _, v := range valores {
		soma += v
	}
	media := soma / float64(len(valores))
	quadrados := 0.0
	for _, v := range valores {
		quadrados += (v - media) * (v - media)
	}
	return math.Sqrt(quadrados / float64(len(valores)-1))
}

// MediasMoveis devolve a média móvel simples de janela dada; as posições
// antes de a janela encher vêm como NaN.
func MediasMoveis(pontos []Ponto, janela int) []float64 {
	out := make([]float64, len(pontos))
	soma := 0.0
	for i, p := range pontos {
		soma += p.Fechamento
		if i >= janela {
			soma -= pontos[i-janela].Fechamento
		}
		if i >= janela-1 {
			out[i] = soma / float64(janela)
		} else {
			out[i] = math.NaN()
		}
	}
	return out
}

// CruzamentosMedias lista os dias em que a média curta cruzou a longa.
func CruzamentosMedias(pontos []Ponto, curta, longa int) []Cruzamento {
	mc := MediasMoveis(pontos, curta)
	ml := MediasMoveis(pontos, longa)
	cruzamentos := []Cruzamento{}
	for i := longa; i < len(pontos); i++ {
		antes := mc[i-1] - ml[i-1]
		agora := mc[i] - ml[i]
		tipo := ""
		switch {
		case antes < 0 && agora > 0:
			tipo = "alta"
		case antes > 0 && agora < 0:
			tipo = "baixa"
		}
		if tipo != "" {
			cruzamentos = append(cruzamentos, Cruzamento{
				Data: pontos[i].Data, Tipo: tipo,
				MediaCurta: mc[i], MediaLonga: ml[i],
			})
		}
	}
	return cruzamentos
}

// Analisar calcula o retrato completo da série com as janelas dadas.
func Analisar(pontos []Ponto, curta, longa int) (Analise, error) {
	if len(pontos) < 2 {
		return Analise{}, fmt.Errorf("série curta demais: %d ponto(s), mínimo 2", len(pontos))
	}
	if curta < 1 || longa <= curta {
		return Analise{}, fmt.Errorf("janelas inválidas: curta=%d longa=%d (precisa 1 <= curta < longa)", curta, longa)
	}
	if longa > len(pontos) {
		return Analise{}, fmt.Errorf("janela longa (%d) maior que a série (%d pontos)", longa, len(pontos))
	}
	a := Analise{
		Pontos: len(pontos), Inicio: pontos[0].Data, Fim: pontos[len(pontos)-1].Data,
		Primeiro: pontos[0].Fechamento, Ultimo: pontos[len(pontos)-1].Fechamento,
		FatorAnualizacao: FatorAnualizacao, JanelaCurta: curta, JanelaLonga: longa,
		Minimo: pontos[0].Fechamento, Maximo: pontos[0].Fechamento,
		PicoData: pontos[0].Data, ValeData: pontos[0].Data,
	}
	a.RetornoTotal = a.Ultimo/a.Primeiro - 1
	a.RetornoLogTotal = math.Log(a.Ultimo / a.Primeiro)
	a.VolatilidadeDiaria = DesvioPadraoAmostral(RetornosLog(pontos))
	a.VolatilidadeAnualizada = a.VolatilidadeDiaria * math.Sqrt(FatorAnualizacao)

	simples := RetornosSimples(pontos)
	a.MelhorDia = DiaExtremo{Data: pontos[1].Data, Retorno: simples[0]}
	a.PiorDia = a.MelhorDia
	for i, r := range simples {
		if r > a.MelhorDia.Retorno {
			a.MelhorDia = DiaExtremo{Data: pontos[i+1].Data, Retorno: r}
		}
		if r < a.PiorDia.Retorno {
			a.PiorDia = DiaExtremo{Data: pontos[i+1].Data, Retorno: r}
		}
	}

	pico := pontos[0].Fechamento
	picoData := pontos[0].Data
	for _, p := range pontos {
		if p.Fechamento < a.Minimo {
			a.Minimo = p.Fechamento
		}
		if p.Fechamento > a.Maximo {
			a.Maximo = p.Fechamento
		}
		if p.Fechamento > pico {
			pico = p.Fechamento
			picoData = p.Data
		}
		if dd := p.Fechamento/pico - 1; dd < a.DrawdownMaximo {
			a.DrawdownMaximo = dd
			a.PicoData = picoData
			a.ValeData = p.Data
		}
	}
	a.DrawdownAtual = a.Ultimo/a.Maximo - 1

	mc := MediasMoveis(pontos, curta)
	ml := MediasMoveis(pontos, longa)
	a.MediaCurta = mc[len(mc)-1]
	a.MediaLonga = ml[len(ml)-1]
	a.Cruzamentos = CruzamentosMedias(pontos, curta, longa)
	a.Serie = make([]PontoAnalisado, len(pontos))
	for i, p := range pontos {
		pa := PontoAnalisado{Data: p.Data, Fechamento: p.Fechamento}
		if !math.IsNaN(mc[i]) {
			v := mc[i]
			pa.MediaCurta = &v
		}
		if !math.IsNaN(ml[i]) {
			v := ml[i]
			pa.MediaLonga = &v
		}
		a.Serie[i] = pa
	}
	return a, nil
}

// --- formatação pt-BR ---

func numero(v float64) string {
	return strings.Replace(fmt.Sprintf("%.2f", v), ".", ",", 1)
}

func percentual(v float64) string {
	sinal := "+"
	if v < 0 {
		sinal = "-"
		v = -v
	}
	return sinal + strings.Replace(fmt.Sprintf("%.2f%%", v*100), ".", ",", 1)
}

func percentualSemSinal(v float64) string {
	return strings.Replace(fmt.Sprintf("%.2f%%", v*100), ".", ",", 1)
}
