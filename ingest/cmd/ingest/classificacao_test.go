package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestLerClassificacaoRecusaArgumentos(t *testing.T) {
	pedidos := 0
	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { pedidos++ }))
	defer s.Close()
	pasta := filepath.Join(t.TempDir(), "x")
	for _, args := range [][]string{
		{"--pasta", pasta, "--de", "2024-01"},
		{"--base", s.URL, "--de", "2024-01"},
		{"--base", s.URL, "--pasta", pasta},
		{"--base", s.URL, "--pasta", pasta, "--de", "2024-13"},
		{"--base", s.URL, "--pasta", pasta, "--de", "2024-02", "--ate", "2024-01"},
		{"--base", s.URL, "--pasta", pasta, "--de", "2024-01", "--pausa", "1s"},
	} {
		var out, err bytes.Buffer
		if c := run(append([]string{"ler-classificacao"}, args...), strings.NewReader(""), &out, &err); c != 1 {
			t.Errorf("%v: código %d", args, c)
		}
	}
	if pedidos != 0 {
		t.Fatalf("fez %d pedidos", pedidos)
	}
}

func TestLerClassificacaoDevolveCodigoProprioQuandoAFonteRecusa(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprint(w, "{}")
	}))
	defer s.Close()
	var out, err bytes.Buffer
	c := run([]string{"ler-classificacao", "--base", s.URL, "--pasta", filepath.Join(t.TempDir(), "x"), "--de", "2024-01"},
		strings.NewReader(""), &out, &err)
	if c != 2 || !strings.Contains(err.String(), "PARADO") {
		t.Fatalf("código %d: %s", c, err.String())
	}
}
