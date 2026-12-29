//go:build integration

package mensal

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

func novoBancoTroca(t *testing.T, sufixo string) (*pgx.Conn, sink.PostgresConfig) {
	t.Helper()
	ctx := context.Background()
	cfg := sink.PostgresConfigFromEnv()
	admin, err := pgx.Connect(ctx, cfg.DSN())
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	dbName := cfg.DBName + sufixo
	drop := func() { _, _ = admin.Exec(ctx, "DROP DATABASE IF EXISTS "+dbName) }
	drop()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+dbName); err != nil {
		t.Fatalf("create db: %v", err)
	}
	cfg.DBName = dbName
	conn, err := pgx.Connect(ctx, cfg.DSN())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	t.Cleanup(func() {
		conn.Close(ctx)
		drop()
		admin.Close(ctx)
	})

	_, err = conn.Exec(ctx, `
		CREATE SCHEMA raw;
		CREATE TABLE raw.contratos (id int primary key, valor text);
		INSERT INTO raw.contratos VALUES (1, 'v1'), (2, 'v1');
		CREATE SCHEMA control;
		CREATE TABLE control.pipeline_metadata (chave text primary key, valor text);
		INSERT INTO control.pipeline_metadata VALUES ('carga_sigef', '2026-12-27');
		CREATE SCHEMA staging;
		CREATE TABLE staging.s1 (v text);
		INSERT INTO staging.s1 VALUES ('antes');
		CREATE SCHEMA intermediate;
		CREATE TABLE intermediate.i1 (v text);
		INSERT INTO intermediate.i1 VALUES ('antes');
		CREATE SCHEMA marts;
		CREATE TABLE marts.mart_corte (v text);
		INSERT INTO marts.mart_corte VALUES ('antes');
	`)
	if err != nil {
		t.Fatalf("seed troca db: %v", err)
	}
	return conn, cfg
}

func TestVerificarEspacoLivre(t *testing.T) {
	if err := VerificarEspacoLivre(t.TempDir(), 1024); err != nil {
		t.Fatalf("espaço pequeno deveria passar: %v", err)
	}
	if err := VerificarEspacoLivre(t.TempDir(), math.MaxUint64/4); err == nil {
		t.Fatal("esperava falha com espaço estimado absurdo")
	}
}

func TestTrocaEsquemasFalhaAntesETravaOcupada(t *testing.T) {
	ctx := context.Background()
	conn, cfg := novoBancoTroca(t, "_troca")

	hashAntes, nAntes, err := HashTabela(ctx, conn, "raw", "contratos")
	if err != nil || nAntes != 2 {
		t.Fatalf("HashTabela antes: %v n=%d", err, nAntes)
	}

	// 1. Guarda raw/control antes de escrever.
	if _, err := GuardarTabelasBrutas(ctx, conn, "exec-1"); err != nil {
		t.Fatalf("GuardarTabelasBrutas: %v", err)
	}

	// Simula escrita em raw + falha antes da troca -> restaura raw com hash idêntico (R44).
	if _, err := conn.Exec(ctx, `UPDATE raw.contratos SET valor = 'quebrado'`); err != nil {
		t.Fatal(err)
	}
	if _, err := RestaurarTabelasBrutas(ctx, conn); err != nil {
		t.Fatalf("RestaurarTabelasBrutas: %v", err)
	}
	hashRest, nRest, err := HashTabela(ctx, conn, "raw", "contratos")
	if err != nil || hashRest != hashAntes || nRest != nAntes {
		t.Fatalf("hash divergiu após restauração: antes=%s depois=%s", hashAntes, hashRest)
	}

	// 2. Cria esquemas *_novo.
	_, err = conn.Exec(ctx, `
		CREATE SCHEMA staging_novo; CREATE TABLE staging_novo.s1 (v text); INSERT INTO staging_novo.s1 VALUES ('depois');
		CREATE SCHEMA intermediate_novo; CREATE TABLE intermediate_novo.i1 (v text); INSERT INTO intermediate_novo.i1 VALUES ('depois');
		CREATE SCHEMA marts_novo; CREATE TABLE marts_novo.mart_corte (v text); INSERT INTO marts_novo.mart_corte VALUES ('depois');
	`)
	if err != nil {
		t.Fatal(err)
	}

	// 3. Trava ocupada em marts.mart_corte -> troca desiste sem mudar nada (R43).
	blocker, err := pgx.Connect(ctx, cfg.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Close(ctx)
	btx, err := blocker.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := btx.Exec(ctx, `ALTER SCHEMA marts RENAME TO marts_lock_test`); err != nil {
		t.Fatal(err)
	}
	if err := TrocarEsquemas(ctx, conn, "exec-1", "", 150*time.Millisecond); err == nil {
		t.Fatal("esperava falha por lock_timeout com tabela travada")
	}
	_ = btx.Rollback(ctx)

	var vAntes string
	_ = conn.QueryRow(ctx, `SELECT v FROM marts.mart_corte`).Scan(&vAntes)
	if vAntes != "antes" {
		t.Fatalf("marts mudou apesar do lock_timeout: %q", vAntes)
	}

	// 4. Sem trava -> troca atômica ativa *_novo e preserva *_anterior.
	if err := TrocarEsquemas(ctx, conn, "exec-1", "", 2*time.Second); err != nil {
		t.Fatalf("TrocarEsquemas: %v", err)
	}
	var vDepois, vAnt string
	_ = conn.QueryRow(ctx, `SELECT v FROM marts.mart_corte`).Scan(&vDepois)
	_ = conn.QueryRow(ctx, `SELECT v FROM marts_anterior.mart_corte`).Scan(&vAnt)
	if vDepois != "depois" || vAnt != "antes" {
		t.Fatalf("após troca: marts=%q marts_anterior=%q", vDepois, vAnt)
	}
}
