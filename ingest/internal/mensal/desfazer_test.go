//go:build integration

package mensal

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDesfazerAtualizacaoCompleta(t *testing.T) {
	ctx := context.Background()
	conn, _ := novoBancoTroca(t, "_desfazer")

	// Prepara acervo com versão 1.
	acervoDir := filepath.Join(t.TempDir(), "acervo")
	origDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(origDir, "contratos.csv"), []byte("csv-v1"), 0o600)
	if _, err := InicializarAcervo(origDir, acervoDir); err != nil {
		t.Fatal(err)
	}

	hashRawAntes, _, err := HashTabela(ctx, conn, "raw", "contratos")
	if err != nil {
		t.Fatal(err)
	}
	hashCtrlAntes, _, err := HashTabela(ctx, conn, "control", "pipeline_metadata")
	if err != nil {
		t.Fatal(err)
	}

	// Executa uma atualização simulada completa (guarda -> grava -> monta _novo -> troca -> promove acervo).
	if _, err := GuardarTabelasBrutas(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `
		INSERT INTO raw.contratos VALUES (3, 'v2');
		UPDATE control.pipeline_metadata SET valor = '2026-12-28' WHERE chave = 'carga_sigef';
		CREATE SCHEMA staging_novo; CREATE TABLE staging_novo.s1 (v text); INSERT INTO staging_novo.s1 VALUES ('depois');
		CREATE SCHEMA intermediate_novo; CREATE TABLE intermediate_novo.i1 (v text); INSERT INTO intermediate_novo.i1 VALUES ('depois');
		CREATE SCHEMA marts_novo; CREATE TABLE marts_novo.mart_corte (v text); INSERT INTO marts_novo.mart_corte VALUES ('depois');
	`); err != nil {
		t.Fatal(err)
	}
	if err := TrocarEsquemas(ctx, conn, "", 2*time.Second); err != nil {
		t.Fatal(err)
	}
	v2File := filepath.Join(t.TempDir(), "contratos-v2.csv")
	_ = os.WriteFile(v2File, []byte("csv-v2"), 0o600)
	if err := PromoverParaAcervo(v2File, acervoDir, "contratos.csv"); err != nil {
		t.Fatal(err)
	}

	// Desfaz tudo em um comando só (R46).
	res, err := DesfazerAtualizacao(ctx, conn, "", acervoDir, 2*time.Second)
	if err != nil {
		t.Fatalf("DesfazerAtualizacao: %v", err)
	}
	if res.EsquemasVoltaram != 3 || res.TabelasBrutasVoltaram != 2 || res.ArquivosAcervoVoltaram != 1 {
		t.Fatalf("ResultadoDesfazer inesperado: %+v", res)
	}

	// Verifica igualdade exata dos hashes, marts e acervo.
	hashRawDepois, _, _ := HashTabela(ctx, conn, "raw", "contratos")
	hashCtrlDepois, _, _ := HashTabela(ctx, conn, "control", "pipeline_metadata")
	if hashRawDepois != hashRawAntes {
		t.Fatalf("raw.contratos divergiu: antes=%s depois=%s", hashRawAntes, hashRawDepois)
	}
	if hashCtrlDepois != hashCtrlAntes {
		t.Fatalf("control.pipeline_metadata divergiu: antes=%s depois=%s", hashCtrlAntes, hashCtrlDepois)
	}
	var vMarts string
	_ = conn.QueryRow(ctx, `SELECT v FROM marts.mart_corte`).Scan(&vMarts)
	if vMarts != "antes" {
		t.Fatalf("marts não voltou: %q", vMarts)
	}
	bAcervo, _ := os.ReadFile(filepath.Join(acervoDir, "contratos.csv"))
	if string(bAcervo) != "csv-v1" {
		t.Fatalf("acervo não voltou: %q", string(bAcervo))
	}

	// Segunda chamada sem *_anterior deve orientar volta pelo backup (R47).
	if _, err := DesfazerAtualizacao(ctx, conn, "", acervoDir, 2*time.Second); err == nil {
		t.Fatal("esperava erro orientando restauração pelo backup quando *_anterior não existe")
	}
}
