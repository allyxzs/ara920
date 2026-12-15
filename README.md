<p align="center">
  <img src="assets/logo.svg" width="96" alt="Máquina ticker antiga de latão com a fita de papel saindo">
</p>

<h1 align="center">ARA 920 — Economia &amp; Mercados</h1>

<p align="center"><em>O pregão antigo lê a fita: sinais, ciclos e drawdown da sua série, sem sair da sua máquina.</em></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="Pregão antigo com a fita ticker de papel correndo e o quadro de cotações da série fictícia">
</p>

O **Economia &amp; Mercados** é um pregão antigo que lê uma série de
fechamentos **local** (um CSV seu, `data,fechamento`) e devolve a leitura
clássica da fita: retornos simples e log, volatilidade anualizada, médias
móveis curta/longa com os cruzamentos, drawdown máximo e atual, melhor e
pior dia. Tudo calculado na hora, **100% na sua máquina**: Go só com a
biblioteca padrão, sem rede, sem nuvem, sem conta, sem telemetria.

> ⚠️ **Honestidade primeiro:** os dados de exemplo são **fictícios**
> (60 fechamentos inventados, rotulados na interface e aqui), **não há
> dados ao vivo** e nada neste agente é **recomendação de investimento**.
> Ele descreve o passado de uma série que você entrega — não prevê preços,
> não sugere compra ou venda e não conhece nenhum ativo real.

É o agente **920** da família ARA (9xx — Inteligência &amp; Pesquisa):
ferramenta local e privada de leitura de mercados.

<p align="center">
  <img src="assets/print.png" width="820" alt="Quadro de cotações verde com moldura de latão, fita ticker de papel e os números da série fictícia">
</p>

## O quadro da demo

`./bin/ara920 demo` abre o pregão com a série **fictícia** de
[`exemplo/serie-ficticia.csv`](exemplo/serie-ficticia.csv) — os mesmos
valores em qualquer máquina ou clone, sem rede e sem relógio:

| Leitura | Valor |
|---|---|
| Período | 2026-01-05 a 2026-03-27 (60 pregões fictícios) |
| Fechamento | 100,00 → 121,57 (mín 100,00 · máx 121,57) |
| Retorno total | **+21,57%** (log +19,53%) |
| Volatilidade | **15,30% ao ano** (diária 0,96% × √252 pregões) |
| Média curta (5) | 117,81 |
| Média longa (20) | 113,29 |
| Drawdown máximo | **−7,14%** (pico 2026-01-23 → vale 2026-02-03) |
| Drawdown atual | +0,00% (a série fictícia fecha no topo) |
| Melhor dia | +2,65% em 2026-01-06 |
| Pior dia | −1,63% em 2026-01-29 |
| Cruzamentos 5×20 | alta em 2026-02-11 · baixa em 2026-02-24 · alta em 2026-03-05 |

A lição da fita: retorno total bonito esconde o caminho — no meio do
período a série fictícia caiu 7,14% do pico ao vale, e a média curta
cruzou a longa três vezes. É esse caminho que o pregão mostra.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Linha da série fictícia com as médias móveis curta e longa e os cruzamentos marcados">
</p>

O `assets/grafico.svg` acima é gerado pelo próprio agente
(`./bin/ara920 grafico`), byte a byte determinístico.

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).
O lançador compila o binário na primeira chamada.

```sh
./bin/ara920 demo                                   # quadro com a série fictícia
./bin/ara920 analisar exemplo/serie-ficticia.csv    # leitura completa de um CSV
./bin/ara920 analisar meu.csv --curta 9 --longa 21  # janelas de média suas
./bin/ara920 analisar meu.csv --json                # a mesma leitura em JSON
./bin/ara920 medias meu.csv --curta 5 --longa 20    # médias de hoje + cruzamentos
./bin/ara920 retornos meu.csv                       # retornos dia a dia (simples e log)
./bin/ara920 grafico saida.svg                      # SVG da demo com as médias
./bin/ara920 grafico saida.svg --csv meu.csv        # SVG da sua série
./bin/ara920 serve                                  # pregão web em http://127.0.0.1:9200
./bin/ara920 --version
./bin/ara920 --help
```

### O formato da série

CSV com cabeçalho `data,fechamento`, datas `AAAA-MM-DD` estritamente
crescentes e fechamentos positivos (mínimo 2 pontos). Também aceita o
formato de planilha brasileira: `data;fechamento` com decimal em vírgula
(`1.234,56`).

```csv
data,fechamento
2026-01-05,100.00
2026-01-06,102.65
2026-01-07,104.94
```

### O que cada número significa

- **Retorno simples** do dia: `fechamento/ontem − 1`. **Retorno log**:
  `ln(fechamento/ontem)` — soma ao longo do tempo, por isso é a base da
  volatilidade.
- **Volatilidade**: desvio-padrão amostral (denominador `n−1`) dos
  retornos log diários, anualizado multiplicando por **√252** (pregões
  por ano, convenção declarada na saída — não é promessa sobre o futuro).
- **Médias móveis** simples curta/longa (padrão 5 e 20 pregões) e os
  **cruzamentos** entre elas, com data e valores do dia.
- **Drawdown máximo**: a maior queda do pico ao vale no período, com as
  datas dos dois; **drawdown atual**: a distância do último fechamento
  até o topo histórico da série.
- **Melhor/pior dia**: maior e menor retorno simples diário.

## Interface web

`./bin/ara920 serve` sobe o pregão em **http://127.0.0.1:9200** (só
localhost): placa de latão, fita ticker de papel correndo com os últimos
pregões da série fictícia, quadro de cotações verde com a linha da série
e as médias, e a **boleta de análise** — cole o seu CSV ou escolha o
arquivo, ajuste as janelas e leia a fita. O aviso de dados fictícios e
de que não é recomendação de investimento fica pendurado no pregão.
HTML/CSS/JS inline, sem CDN e sem fonte externa.

## API JSON

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"status":"ok","agente":"ara920","versao":"1.0.0"}` |
| `GET /api/demo` | análise da série fictícia, com `"ficticio": true` e aviso |
| `POST /api/analisar` | `{"csv":"data,fechamento\n…","curta":5,"longa":20}` → análise completa (retornos, volatilidade, médias, cruzamentos, drawdown, série ponto a ponto) |

Erros de CSV/janela voltam como `400` com `{"erro": "…"}` legível.

## Testes

```sh
make test    # go vet + go test
make check   # testes + grafico byte a byte + demo
make demo    # o quadro da série fictícia
make assets  # regenera print.png e demo.gif (Python + PIL)
```

Os testes cobrem o núcleo (CSV válido/planilha brasileira/erros,
retornos, volatilidade com valor conhecido, médias, cruzamentos,
drawdown), os valores fixos da demo, o gráfico determinístico, a CLI
(`demo`, `analisar`, `medias`, `retornos`, `grafico`, `--version`,
`--help`) e o servidor (`/api/health`, `/api/demo`, `POST /api/analisar`
e a página do pregão).

## Privacidade

Local e privado por construção: a série que você analisa é lida do seu
disco (ou colada na boleta) e calculada na sua máquina; nada é enviado
para rede alguma, nada é gravado além do SVG que você pedir, e o
servidor escuta só em `127.0.0.1`. Sem dados ao vivo, sem cotações de
terceiros, sem conta, sem telemetria.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.

---

*ARA 920 · família 9xx Inteligência &amp; Pesquisa · leitura descritiva de
série local, com dados de exemplo fictícios. Não é recomendação de
investimento.*
