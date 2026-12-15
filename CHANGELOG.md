# Changelog

## 1.0.0 — 2026-12-15

- Primeira versão do ARA 920 — Economia & Mercados: pregão antigo com fita
  ticker de papel, 100% local (Go, só biblioteca padrão).
- Núcleo: série CSV local (`data,fechamento`, também `;` com decimal em
  vírgula), retornos simples e log, volatilidade (desvio-padrão amostral dos
  retornos log, anualizada com fator √252 declarado), médias móveis
  curta/longa com cruzamentos, drawdown máximo e atual, melhor/pior dia.
- CLI: `demo` (série fictícia determinística), `analisar`, `medias`,
  `retornos`, `grafico`, `serve`, `--version`/`--help`.
- Interface web em `127.0.0.1:9200` e API JSON (`/api/health`, `/api/demo`,
  `POST /api/analisar`).
- Honestidade: dados de exemplo fictícios e rotulados; sem dados ao vivo,
  sem rede e sem recomendação de investimento.
