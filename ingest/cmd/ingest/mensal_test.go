package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/mensal"
)

func TestPrepararRecusaOrigemNaoLocal(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "db.remoto.exemplo")
	t.Setenv("LOCAL_POSTGRES_HOST", "")
	var out, errBuf bytes.Buffer
	code := run([]string{"preparar", "--ignorar-janela-contabil", "--copia-db", "copia"}, strings.NewReader(""), &out, &errBuf)
	if code == 0 {
		t.Fatalf("esperava recusa para origem não local, mas retornou código 0")
	}
	if !strings.Contains(errBuf.String(), "cópia local") {
		t.Fatalf("esperava mensagem mencionando cópia local, obteve: %s", errBuf.String())
	}
}

func TestInicializarAcervoELimparExecucoes(t *testing.T) {
	base := t.TempDir()
	raiz := filepath.Join(base, "raiz")
	if err := os.MkdirAll(raiz, 0o700); err != nil {
		t.Fatal(err)
	}
	orig := filepath.Join(base, "origem")
	if err := os.MkdirAll(orig, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(orig, "contratos.csv"), []byte("a;b\n1;2\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	if code := run([]string{"inicializar-acervo", "--raiz", raiz, "--origem", orig}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("inicializar-acervo falhou (%d): %s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(raiz, "acervo", "contratos.csv")); err != nil {
		t.Fatalf("arquivo não copiado para o acervo: %v", err)
	}

	// Cria 3 execuções concluídas
	for _, id := range []string{"2026-10-01", "2026-11-01", "2026-12-01"} {
		dir := filepath.Join(raiz, id)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := mensal.SalvarEstado(dir, mensal.EstadoExecucao{ID: id, Concluida: true, Etapa: "concluido"}); err != nil {
			t.Fatal(err)
		}
	}

	// Sem "sim", nada é apagado
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"limpar-execucoes", "--raiz", raiz}, strings.NewReader("nao\n"), &out, &errBuf); code != 0 {
		t.Fatalf("limpar-execucoes falhou (%d): %s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(raiz, "2026-10-01")); err != nil {
		t.Fatal("não deveria apagar sem 'sim'")
	}

	// Com "sim", apaga apenas a mais antiga
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"limpar-execucoes", "--raiz", raiz}, strings.NewReader("sim\n"), &out, &errBuf); code != 0 {
		t.Fatalf("limpar-execucoes com sim falhou (%d): %s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(raiz, "2026-10-01")); !os.IsNotExist(err) {
		t.Fatal("esperava remoção de 2026-10-01")
	}
	if _, err := os.Stat(filepath.Join(raiz, "2026-11-01")); err != nil {
		t.Fatal("2026-11-01 deveria permanecer")
	}
	if _, err := os.Stat(filepath.Join(raiz, "2026-12-01")); err != nil {
		t.Fatal("2026-12-01 deveria permanecer")
	}
}

func TestAplicarRecusaDestinoNaoLocalSemProducao(t *testing.T) {
	base := t.TempDir()
	raiz := filepath.Join(base, "raiz")
	pasta := filepath.Join(raiz, "2026-12-29")
	if err := os.MkdirAll(pasta, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(raiz, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := mensal.SalvarEstado(pasta, mensal.EstadoExecucao{ID: "2026-12-29", Etapa: "preparado"}); err != nil {
		t.Fatal(err)
	}
	if err := mensal.SalvarManifestoPreparar(pasta, mensal.ManifestoPreparar{ExecucaoID: "2026-12-29"}); err != nil {
		t.Fatal(err)
	}

	t.Setenv("POSTGRES_HOST", "db.remoto.exemplo")
	t.Setenv("LOCAL_POSTGRES_HOST", "")
	var out, errBuf bytes.Buffer
	code := run([]string{"aplicar", "--raiz", raiz, "--pasta", pasta}, strings.NewReader(""), &out, &errBuf)
	if code == 0 {
		t.Fatal("esperava recusa para destino não local sem --producao")
	}
	if !strings.Contains(errBuf.String(), "--producao") {
		t.Fatalf("esperava mensagem mencionando --producao, obteve: %s", errBuf.String())
	}
}
