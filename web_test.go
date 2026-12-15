package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, esperado := range []string{`"ok":true`, `"agente":"ara648"`, `"porta":6480`} {
		if !strings.Contains(corpo, esperado) {
			t.Fatalf("health sem %s: %s", esperado, corpo)
		}
	}
}

func TestPaginaQuadroDeCortica(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, esperado := range []string{"Sincronizador de Tarefas", "quadro de cortiça", "127.0.0.1:6480", "/api/espelhar"} {
		if !strings.Contains(corpo, esperado) {
			t.Fatalf("página sem %q", esperado)
		}
	}
}

func TestDemoEEspelharPost(t *testing.T) {
	mux := novoMux()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), `"total":5`) {
		t.Fatalf("demo: %s", rec.Body.String())
	}
	corpo := "=== fonte: planilha (csv)\ntitulo,status,prioridade,prazo\nTestar o quadro,em andamento,alta,20/12/2026\n"
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/espelhar", strings.NewReader(corpo)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Testar o quadro") {
		t.Fatalf("POST espelhar: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/espelhar", strings.NewReader("nada")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST inválido: status %d, esperado 400", rec.Code)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/espelhar", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET espelhar: status %d, esperado 405", rec.Code)
	}
}
