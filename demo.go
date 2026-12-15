package main

import (
	_ "embed"
	"fmt"
	"strings"
)

// A série da demo é FICTÍCIA: 60 fechamentos inventados para demonstração,
// embutidos do mesmo arquivo que vai em exemplo/serie-ficticia.csv.
// Não é cotação de nenhum ativo real.
//
//go:embed exemplo/serie-ficticia.csv
var serieDemoCSV string

const (
	janelaCurtaPadrao = 5
	janelaLongaPadrao = 20
)

func pontosDemo() []Ponto {
	pontos, err := LerCSV(strings.NewReader(serieDemoCSV))
	if err != nil {
		panic(err) // série embutida é fixa e testada
	}
	return pontos
}

func analiseDemo() Analise {
	a, err := Analisar(pontosDemo(), janelaCurtaPadrao, janelaLongaPadrao)
	if err != nil {
		panic(err)
	}
	return a
}

// rodarDemo imprime o quadro do pregão com a série fictícia. Determinística:
// mesmos valores em qualquer máquina ou clone, sem rede e sem relógio.
func rodarDemo() string {
	a := analiseDemo()
	var b strings.Builder
	b.WriteString("ARA 920 — Economia & Mercados · quadro do pregão (demo)\n")
	b.WriteString("Série FICTÍCIA de demonstração (60 fechamentos inventados, exemplo/serie-ficticia.csv).\n")
	b.WriteString("Não é cotação real, não é dado ao vivo e NÃO é recomendação de investimento.\n\n")
	fmt.Fprintf(&b, "Período ............ %s a %s (%d pregões)\n", a.Inicio, a.Fim, a.Pontos)
	fmt.Fprintf(&b, "Fechamento ......... %s -> %s (mín %s · máx %s)\n",
		numero(a.Primeiro), numero(a.Ultimo), numero(a.Minimo), numero(a.Maximo))
	fmt.Fprintf(&b, "Retorno total ...... %s (log %s)\n",
		percentual(a.RetornoTotal), percentual(a.RetornoLogTotal))
	fmt.Fprintf(&b, "Volatilidade ....... %s ao ano (diária %s × √%d pregões)\n",
		percentualSemSinal(a.VolatilidadeAnualizada),
		percentualSemSinal(a.VolatilidadeDiaria), a.FatorAnualizacao)
	fmt.Fprintf(&b, "Média curta (%d) .... %s\n", a.JanelaCurta, numero(a.MediaCurta))
	fmt.Fprintf(&b, "Média longa (%d) ... %s\n", a.JanelaLonga, numero(a.MediaLonga))
	fmt.Fprintf(&b, "Drawdown máximo .... %s (pico %s -> vale %s)\n",
		percentual(a.DrawdownMaximo), a.PicoData, a.ValeData)
	fmt.Fprintf(&b, "Drawdown atual ..... %s\n", percentual(a.DrawdownAtual))
	fmt.Fprintf(&b, "Melhor dia ......... %s em %s\n", percentual(a.MelhorDia.Retorno), a.MelhorDia.Data)
	fmt.Fprintf(&b, "Pior dia ........... %s em %s\n", percentual(a.PiorDia.Retorno), a.PiorDia.Data)
	b.WriteString("Cruzamentos de médias (curta × longa):\n")
	if len(a.Cruzamentos) == 0 {
		b.WriteString("  nenhum no período\n")
	}
	for _, c := range a.Cruzamentos {
		fmt.Fprintf(&b, "  %s  cruzamento de %s (curta %s · longa %s)\n",
			c.Data, c.Tipo, numero(c.MediaCurta), numero(c.MediaLonga))
	}
	b.WriteString("\nLeitura: a fita mostra o que a série fez — passado, não promessa.\n")
	b.WriteString("Para analisar a sua série: ./bin/ara920 analisar seu-arquivo.csv\n")
	return b.String()
}

// relatorio formata uma análise qualquer no mesmo quadro da demo.
func relatorio(a Analise, rotulo string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 920 — Economia & Mercados · %s\n", rotulo)
	b.WriteString("Leitura descritiva de série local. NÃO é recomendação de investimento.\n\n")
	fmt.Fprintf(&b, "Período ............ %s a %s (%d pregões)\n", a.Inicio, a.Fim, a.Pontos)
	fmt.Fprintf(&b, "Fechamento ......... %s -> %s (mín %s · máx %s)\n",
		numero(a.Primeiro), numero(a.Ultimo), numero(a.Minimo), numero(a.Maximo))
	fmt.Fprintf(&b, "Retorno total ...... %s (log %s)\n",
		percentual(a.RetornoTotal), percentual(a.RetornoLogTotal))
	fmt.Fprintf(&b, "Volatilidade ....... %s ao ano (diária %s × √%d pregões)\n",
		percentualSemSinal(a.VolatilidadeAnualizada),
		percentualSemSinal(a.VolatilidadeDiaria), a.FatorAnualizacao)
	fmt.Fprintf(&b, "Média curta (%d) .... %s\n", a.JanelaCurta, numero(a.MediaCurta))
	fmt.Fprintf(&b, "Média longa (%d) ... %s\n", a.JanelaLonga, numero(a.MediaLonga))
	fmt.Fprintf(&b, "Drawdown máximo .... %s (pico %s -> vale %s)\n",
		percentual(a.DrawdownMaximo), a.PicoData, a.ValeData)
	fmt.Fprintf(&b, "Drawdown atual ..... %s\n", percentual(a.DrawdownAtual))
	fmt.Fprintf(&b, "Melhor dia ......... %s em %s\n", percentual(a.MelhorDia.Retorno), a.MelhorDia.Data)
	fmt.Fprintf(&b, "Pior dia ........... %s em %s\n", percentual(a.PiorDia.Retorno), a.PiorDia.Data)
	b.WriteString("Cruzamentos de médias (curta × longa):\n")
	if len(a.Cruzamentos) == 0 {
		b.WriteString("  nenhum no período\n")
	}
	for _, c := range a.Cruzamentos {
		fmt.Fprintf(&b, "  %s  cruzamento de %s (curta %s · longa %s)\n",
			c.Data, c.Tipo, numero(c.MediaCurta), numero(c.MediaLonga))
	}
	return b.String()
}
