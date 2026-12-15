package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 920 — Economia & Mercados
O pregão antigo lê a fita: sinais, ciclos e drawdown da sua série, 100% local.

Uso:
  ara920 demo                          quadro do pregão com a série FICTÍCIA
                                       de demonstração (determinística, offline)
  ara920 analisar arquivo.csv          lê a série local (data,fechamento) e
             [--curta N] [--longa M]   imprime retorno, volatilidade, médias,
             [--json]                  cruzamentos e drawdown
  ara920 medias arquivo.csv            médias móveis curta/longa de hoje e os
             [--curta N] [--longa M]   cruzamentos do período
  ara920 retornos arquivo.csv          retornos diários simples e log, dia a dia
  ara920 grafico [saida.svg]           gera o SVG da série da demo com as médias
             [--csv arquivo.csv]       (ou da sua série, com --csv)
             [--curta N] [--longa M]   padrão: assets/grafico.svg
  ara920 serve [porta]                 pregão web em http://127.0.0.1:9200 (só local)
  ara920 --version                     mostra a versão
  ara920 --help                        esta ajuda

Padrões: média curta de 5 pregões, longa de 20; volatilidade anualizada com
fator √252 (pregões/ano), declarado na saída.
Honestidade: os dados de exemplo são fictícios, não há dados ao vivo nem rede,
e nada aqui é recomendação de investimento — é leitura descritiva do passado.
Exemplo:  ./bin/ara920 analisar exemplo/serie-ficticia.csv
`

func main() {
	os.Exit(executar(os.Args[1:], os.Stdout, os.Stderr))
}

type opcoes struct {
	posicionais []string
	curta       int
	longa       int
	json        bool
	csv         string
}

func analisarOpcoes(args []string) (opcoes, error) {
	o := opcoes{curta: janelaCurtaPadrao, longa: janelaLongaPadrao}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		pegarValor := func() (string, error) {
			if j := strings.Index(arg, "="); j >= 0 {
				return arg[j+1:], nil
			}
			if i+1 >= len(args) {
				return "", fmt.Errorf("opção %s precisa de um valor", arg)
			}
			i++
			return args[i], nil
		}
		switch {
		case arg == "--json":
			o.json = true
		case arg == "--curta" || strings.HasPrefix(arg, "--curta="):
			v, err := pegarValor()
			if err != nil {
				return o, err
			}
			n, err := strconv.Atoi(v)
			if err != nil {
				return o, fmt.Errorf("--curta precisa de um inteiro, veio %q", v)
			}
			o.curta = n
		case arg == "--longa" || strings.HasPrefix(arg, "--longa="):
			v, err := pegarValor()
			if err != nil {
				return o, err
			}
			n, err := strconv.Atoi(v)
			if err != nil {
				return o, fmt.Errorf("--longa precisa de um inteiro, veio %q", v)
			}
			o.longa = n
		case arg == "--csv" || strings.HasPrefix(arg, "--csv="):
			v, err := pegarValor()
			if err != nil {
				return o, err
			}
			o.csv = v
		case strings.HasPrefix(arg, "--"):
			return o, fmt.Errorf("opção desconhecida: %s", arg)
		default:
			o.posicionais = append(o.posicionais, arg)
		}
	}
	return o, nil
}

func lerArquivoCSV(caminho string) ([]Ponto, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return LerCSV(f)
}

func executar(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		io.WriteString(stdout, ajuda)
		return 0
	}
	erro := func(err error) int {
		fmt.Fprintln(stderr, "erro:", err)
		return 1
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(stdout, ajuda)
		return 0
	case "versao", "--version", "-v":
		fmt.Fprintf(stdout, "ARA 920 Economia & Mercados %s\n", versao)
		return 0
	case "demo":
		io.WriteString(stdout, rodarDemo())
		return 0
	case "analisar", "analise":
		o, err := analisarOpcoes(args[1:])
		if err != nil {
			return erro(err)
		}
		if len(o.posicionais) != 1 {
			fmt.Fprintln(stderr, "uso: ara920 analisar arquivo.csv [--curta N] [--longa M] [--json]")
			return 2
		}
		pontos, err := lerArquivoCSV(o.posicionais[0])
		if err != nil {
			return erro(err)
		}
		a, err := Analisar(pontos, o.curta, o.longa)
		if err != nil {
			return erro(err)
		}
		if o.json {
			enc := json.NewEncoder(stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(a); err != nil {
				return erro(err)
			}
			return 0
		}
		io.WriteString(stdout, relatorio(a, o.posicionais[0]))
		return 0
	case "medias":
		o, err := analisarOpcoes(args[1:])
		if err != nil {
			return erro(err)
		}
		if len(o.posicionais) != 1 {
			fmt.Fprintln(stderr, "uso: ara920 medias arquivo.csv [--curta N] [--longa M]")
			return 2
		}
		pontos, err := lerArquivoCSV(o.posicionais[0])
		if err != nil {
			return erro(err)
		}
		a, err := Analisar(pontos, o.curta, o.longa)
		if err != nil {
			return erro(err)
		}
		fmt.Fprintf(stdout, "Médias móveis de %s (último pregão %s, fechamento %s)\n",
			o.posicionais[0], a.Fim, numero(a.Ultimo))
		fmt.Fprintf(stdout, "  curta (%d pregões): %s\n", a.JanelaCurta, numero(a.MediaCurta))
		fmt.Fprintf(stdout, "  longa (%d pregões): %s\n", a.JanelaLonga, numero(a.MediaLonga))
		posicao := "curta acima da longa"
		if a.MediaCurta < a.MediaLonga {
			posicao = "curta abaixo da longa"
		}
		fmt.Fprintf(stdout, "  posição: %s (diferença %s)\n", posicao, percentual(a.MediaCurta/a.MediaLonga-1))
		fmt.Fprintf(stdout, "Cruzamentos no período (%d):\n", len(a.Cruzamentos))
		for _, c := range a.Cruzamentos {
			fmt.Fprintf(stdout, "  %s  cruzamento de %s (curta %s · longa %s)\n",
				c.Data, c.Tipo, numero(c.MediaCurta), numero(c.MediaLonga))
		}
		io.WriteString(stdout, "Descrição do passado — não é recomendação de investimento.\n")
		return 0
	case "retornos":
		o, err := analisarOpcoes(args[1:])
		if err != nil {
			return erro(err)
		}
		if len(o.posicionais) != 1 {
			fmt.Fprintln(stderr, "uso: ara920 retornos arquivo.csv")
			return 2
		}
		pontos, err := lerArquivoCSV(o.posicionais[0])
		if err != nil {
			return erro(err)
		}
		simples := RetornosSimples(pontos)
		logs := RetornosLog(pontos)
		fmt.Fprintf(stdout, "%-12s %12s %12s %12s\n", "data", "fechamento", "ret. simples", "ret. log")
		for i, p := range pontos {
			if i == 0 {
				fmt.Fprintf(stdout, "%-12s %12s %12s %12s\n", p.Data, numero(p.Fechamento), "—", "—")
			} else {
				fmt.Fprintf(stdout, "%-12s %12s %12s %12s\n", p.Data, numero(p.Fechamento),
					percentual(simples[i-1]), percentual(logs[i-1]))
			}
		}
		return 0
	case "grafico":
		o, err := analisarOpcoes(args[1:])
		if err != nil {
			return erro(err)
		}
		destino := "assets/grafico.svg"
		if len(o.posicionais) > 0 {
			destino = o.posicionais[0]
		}
		pontos := pontosDemo()
		titulo := "ARA 920 — série fictícia da demo (não é cotação real)"
		if o.csv != "" {
			pontos, err = lerArquivoCSV(o.csv)
			if err != nil {
				return erro(err)
			}
			titulo = "ARA 920 — " + o.csv
		}
		svg, err := graficoSVG(pontos, o.curta, o.longa, titulo)
		if err != nil {
			return erro(err)
		}
		if err := os.WriteFile(destino, []byte(svg), 0o644); err != nil {
			return erro(err)
		}
		fmt.Fprintf(stdout, "gráfico gravado em %s\n", destino)
		return 0
	case "serve", "servir":
		porta := 9200
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(stderr, "erro: porta inválida:", args[1])
				return 2
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			return erro(err)
		}
		return 0
	default:
		fmt.Fprintln(stderr, "comando desconhecido:", args[0])
		io.WriteString(stderr, ajuda)
		return 2
	}
}
