package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidor(t *testing.T) {
	if portaPadrao != 1400 {
		t.Fatalf("porta padrão precisa ser 1400, é %d", portaPadrao)
	}
	servidor := httptest.NewServer(criarManipulador())
	defer servidor.Close()

	resposta, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	corpo, _ := io.ReadAll(resposta.Body)
	resposta.Body.Close()
	var health map[string]any
	if err := json.Unmarshal(corpo, &health); err != nil {
		t.Fatal(err)
	}
	if health["ok"] != true || health["agente"] != "ara140" || health["porta"] != float64(1400) {
		t.Fatalf("health inesperado: %s", corpo)
	}

	resposta, err = http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	pagina, _ := io.ReadAll(resposta.Body)
	resposta.Body.Close()
	if !strings.Contains(string(pagina), "Astronomia Básica") ||
		!strings.Contains(string(pagina), `id="orbitas"`) {
		t.Fatal("página precisa trazer o título e as órbitas")
	}

	resposta, err = http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	demo, _ := io.ReadAll(resposta.Body)
	resposta.Body.Close()
	if !strings.Contains(string(demo), `"agente":"ara140"`) {
		t.Fatalf("demo inesperada: %s", demo)
	}

	resposta, err = http.Post(servidor.URL+"/api/comparar", "application/json",
		strings.NewReader(`{"planeta":"Marte","massaKg":70,"idadeAnos":30}`))
	if err != nil {
		t.Fatal(err)
	}
	comparacao, _ := io.ReadAll(resposta.Body)
	resposta.Body.Close()
	if resposta.StatusCode != http.StatusOK || !strings.Contains(string(comparacao), `"ok":true`) {
		t.Fatalf("comparar falhou: %d %s", resposta.StatusCode, comparacao)
	}

	resposta, err = http.Post(servidor.URL+"/api/comparar", "application/json",
		strings.NewReader(`{"planeta":"Plutão","massaKg":70,"idadeAnos":30}`))
	if err != nil {
		t.Fatal(err)
	}
	resposta.Body.Close()
	if resposta.StatusCode != http.StatusBadRequest {
		t.Fatalf("planeta inválido devia dar 400, deu %d", resposta.StatusCode)
	}

	resposta, err = http.Get(servidor.URL + "/api/nada")
	if err != nil {
		t.Fatal(err)
	}
	resposta.Body.Close()
	if resposta.StatusCode != http.StatusNotFound {
		t.Fatalf("rota desconhecida devia dar 404, deu %d", resposta.StatusCode)
	}
}
