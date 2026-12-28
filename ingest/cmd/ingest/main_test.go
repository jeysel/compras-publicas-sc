package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

func TestCLIHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--help"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if !strings.Contains(stdout.String(), "gen-seed") || !strings.Contains(stdout.String(), "upsert") {
		t.Fatalf("unexpected help output: %s", stdout.String())
	}
}

func TestCLISubcomandoDesconhecido(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"process"}, strings.NewReader(""), &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
}

func TestPreviewAvisaSistemaAusente(t *testing.T) {
	var w bytes.Buffer
	printPreview(&w, sink.UpsertPreview{Ausentes: []sink.SistemaAusente{{Nome: "SICOP (obras)", UltimaCarga: "2026-12-06"}, {Nome: "SIGEF (bens e serviços)"}}})
	for _, quero := range []string{
		"AVISO: o arquivo não traz registros do SICOP (obras); a última carga dele é de 06/12/2026.",
		"AVISO: o arquivo não traz registros do SIGEF (bens e serviços); não há data de carga anterior dele.",
	} {
		if !strings.Contains(w.String(), quero) {
			t.Errorf("faltou %q em:\n%s", quero, w.String())
		}
	}
	w.Reset()
	printPreview(&w, sink.UpsertPreview{})
	if strings.Contains(w.String(), "AVISO") {
		t.Errorf("avisou sem sistema ausente: %s", w.String())
	}
}
