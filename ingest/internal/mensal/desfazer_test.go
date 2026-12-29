//go:build integration

package mensal

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDesfazerAtualizacaoCompletaECasosDeBorda(t *testing.T) {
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

	// CASO 1: Gravação SEM troca -> desfazer volta só tabelas brutas e NÃO toca em marts (Item 1.3).
	if _, err := GuardarTabelasBrutas(ctx, conn, "2026-12-28-sem-troca"); err != nil {
		t.Fatal(err)
	}
	// Simula marts_anterior velho de outro mês: NÃO pode ser restaurado quando a troca não ocorreu!
	if _, err := conn.Exec(ctx, `
		CREATE SCHEMA marts_anterior;
		CREATE TABLE marts_anterior.mart_corte (v text);
		INSERT INTO marts_anterior.mart_corte VALUES ('mes-passado-errado');
		INSERT INTO raw.contratos VALUES (99, 'parcial');
	`); err != nil {
		t.Fatal(err)
	}
	res1, err := DesfazerAtualizacao(ctx, conn, "", acervoDir, 2*time.Second)
	if err != nil {
		t.Fatalf("Desfazer sem troca: %v", err)
	}
	if res1.EsquemasVoltaram != 0 || res1.TabelasBrutasVoltaram != 2 {
		t.Fatalf("esperava 0 esquemas e 2 tabelas brutas, deu %+v", res1)
	}
	var vMarts string
	_ = conn.QueryRow(ctx, `SELECT v FROM marts.mart_corte`).Scan(&vMarts)
	if vMarts != "antes" {
		t.Fatalf("marts foi trocado indevidamente por versão velha: %q", vMarts)
	}
	h1, _, _ := HashTabela(ctx, conn, "raw", "contratos")
	if h1 != hashRawAntes {
		t.Fatalf("raw.contratos não voltou no caso sem troca")
	}

	// CASO 2: Segunda chamada seguida -> avisa que já foi desfeita e não faz nada.
	res2, err := DesfazerAtualizacao(ctx, conn, "", acervoDir, 2*time.Second)
	if err != nil || !res2.JaEstavaDesfeita {
		t.Fatalf("esperava JaEstavaDesfeita=true, deu res=%+v err=%v", res2, err)
	}

	// CASO 3: Atualização completa (grava + troca) + conferência aceita no meio -> InspecionarDesfazer avisa!
	if _, err := GuardarTabelasBrutas(ctx, conn, "2026-12-28-completa"); err != nil {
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
	if err := TrocarEsquemas(ctx, conn, "2026-12-28-completa", "", 2*time.Second); err != nil {
		t.Fatal(err)
	}
	v2File := filepath.Join(t.TempDir(), "contratos-v2.csv")
	_ = os.WriteFile(v2File, []byte("csv-v2"), 0o600)
	if err := PromoverParaAcervo(v2File, acervoDir, "contratos.csv"); err != nil {
		t.Fatal(err)
	}
	// Insere uma conferência aceita DEPOIS da atualização (simula aceite humano entre troca e desfazer).
	if _, err := conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS control.conferencia_aceita (
			id bigserial primary key, tipo text, cod_unidade_gestora varchar, nu_contrato varchar,
			chave text, dt_conferencia date default current_date, criado_em timestamp default now()
		);
		INSERT INTO control.conferencia_aceita (tipo, chave, criado_em)
		VALUES ('maior_aumento', '530001|CT-00033/2024', now() + interval '1 second');
	`); err != nil {
		t.Fatal(err)
	}

	plano, err := InspecionarDesfazer(ctx, conn)
	if err != nil {
		t.Fatalf("InspecionarDesfazer: %v", err)
	}
	if !plano.VoltaEsquemas || !plano.VoltaBrutas || len(plano.ConferenciasPosteriores) != 1 {
		t.Fatalf("plano inesperado (esperava 1 conferência posterior): %+v", plano)
	}

	// Desfaz tudo em uma transação única (R46).
	res3, err := DesfazerAtualizacao(ctx, conn, "", acervoDir, 2*time.Second)
	if err != nil {
		t.Fatalf("DesfazerAtualizacao: %v", err)
	}
	if res3.EsquemasVoltaram != 3 || res3.TabelasBrutasVoltaram != 2 || res3.ArquivosAcervoVoltaram != 1 {
		t.Fatalf("ResultadoDesfazer inesperado: %+v", res3)
	}

	hashRawDepois, _, _ := HashTabela(ctx, conn, "raw", "contratos")
	hashCtrlDepois, _, _ := HashTabela(ctx, conn, "control", "pipeline_metadata")
	if hashRawDepois != hashRawAntes {
		t.Fatalf("raw.contratos divergiu: antes=%s depois=%s", hashRawAntes, hashRawDepois)
	}
	if hashCtrlDepois != hashCtrlAntes {
		t.Fatalf("control.pipeline_metadata divergiu: antes=%s depois=%s", hashCtrlAntes, hashCtrlDepois)
	}
	_ = conn.QueryRow(ctx, `SELECT v FROM marts.mart_corte`).Scan(&vMarts)
	if vMarts != "antes" {
		t.Fatalf("marts não voltou: %q", vMarts)
	}
	bAcervo, _ := os.ReadFile(filepath.Join(acervoDir, "contratos.csv"))
	if string(bAcervo) != "csv-v1" {
		t.Fatalf("acervo não voltou: %q", string(bAcervo))
	}
}
