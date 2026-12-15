package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, paginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]string{
			"status": "ok", "agente": "ara920", "versao": versao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{
			"ficticio": true,
			"aviso":    "Série fictícia de demonstração. Não é cotação real nem recomendação de investimento.",
			"analise":  analiseDemo(),
		})
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST com {\"csv\": \"...\", \"curta\": 5, \"longa\": 20}"})
			return
		}
		var pedido struct {
			CSV   string `json:"csv"`
			Curta int    `json:"curta"`
			Longa int    `json:"longa"`
		}
		dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
		if err := dec.Decode(&pedido); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		if pedido.Curta == 0 {
			pedido.Curta = janelaCurtaPadrao
		}
		if pedido.Longa == 0 {
			pedido.Longa = janelaLongaPadrao
		}
		pontos, err := LerCSV(strings.NewReader(pedido.CSV))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		a, err := Analisar(pontos, pedido.Curta, pedido.Longa)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"aviso":   "Leitura descritiva de série local. Não é recomendação de investimento.",
			"analise": a,
		})
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(valor)
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 920 — pregão aberto em http://%s (só nesta máquina; Ctrl+C encerra)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
