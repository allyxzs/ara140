// web.go — HTTP local do ARA 140, só em 127.0.0.1:1400.

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	portaPadrao = 1400
	versao      = "1.0.0"
)

func responderJSON(w http.ResponseWriter, status int, dados any) {
	corpo, _ := json.Marshal(dados)
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.Header().Set("cache-control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(corpo)
}

func criarManipulador() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			responderJSON(w, http.StatusNotFound, map[string]any{"ok": false, "erro": "rota não encontrada"})
			return
		}
		if r.Method != http.MethodGet {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "erro": "método não permitido"})
			return
		}
		w.Header().Set("content-type", "text/html; charset=utf-8")
		w.Header().Set("cache-control", "no-store")
		_, _ = io.WriteString(w, paginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara140", "porta": portaPadrao})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, executarDemo())
	})
	mux.HandleFunc("/api/planetas", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, map[string]any{"ok": true, "planetas": Planetas()})
	})
	mux.HandleFunc("/api/comparar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "erro": "use POST"})
			return
		}
		var entrada struct {
			Planeta   string  `json:"planeta"`
			MassaKg   float64 `json:"massaKg"`
			IdadeAnos float64 `json:"idadeAnos"`
		}
		decodificador := json.NewDecoder(io.LimitReader(r.Body, 64*1024))
		if err := decodificador.Decode(&entrada); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "erro": "corpo não é JSON válido"})
			return
		}
		resultado, err := Comparar(entrada.Planeta, entrada.MassaKg, entrada.IdadeAnos)
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, map[string]any{"ok": true, "resultado": resultado})
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 140 · Astronomia Básica em http://%s (só local)\n", endereco)
	return http.ListenAndServe(endereco, criarManipulador())
}
