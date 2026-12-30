//go:build integration

package mensal

import (
	"context"
	"math"
	"strings"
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

// Uma tabela de outro dono em marts_novo: o GRANT só avisa, e o site ficaria sem
// ler. A troca precisa desistir inteira.
func TestTrocaDesisteSeOPapelNaoLeTudo(t *testing.T) {
	ctx := context.Background()
	adm, cfg := novoBancoTroca(t, "_papel")
	exec := func(sqls ...string) {
		t.Helper()
		for _, q := range sqls {
			if _, err := adm.Exec(ctx, q); err != nil {
				t.Fatalf("%s: %v", q, err)
			}
		}
	}
	limpar := func() {
		_, _ = adm.Exec(ctx, `DROP OWNED BY papel_dono, papel_le CASCADE`)
		_, _ = adm.Exec(ctx, `DROP ROLE IF EXISTS papel_dono, papel_le`)
	}
	limpar()
	defer limpar()
	exec(`CREATE ROLE papel_dono LOGIN PASSWORD 'dono'`, `CREATE ROLE papel_le`,
		`GRANT CREATE ON DATABASE `+cfg.DBName+` TO papel_dono`,
		`ALTER SCHEMA staging OWNER TO papel_dono`, `ALTER SCHEMA intermediate OWNER TO papel_dono`,
		`ALTER SCHEMA marts OWNER TO papel_dono`, `ALTER SCHEMA control OWNER TO papel_dono`)
	cfg.User, cfg.Password = "papel_dono", "dono"
	conn, err := pgx.Connect(ctx, cfg.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, `CREATE SCHEMA staging_novo; CREATE SCHEMA intermediate_novo; CREATE SCHEMA marts_novo;
		CREATE TABLE marts_novo.mart_corte (v text); GRANT CREATE ON SCHEMA marts_novo TO PUBLIC`); err != nil {
		t.Fatal(err)
	}
	exec(`CREATE TABLE marts_novo.de_outro_dono (v text)`, `GRANT SELECT ON marts_novo.de_outro_dono TO papel_dono`)

	err = TrocarEsquemas(ctx, conn, "", "papel_le", time.Second)
	if err == nil || !strings.Contains(err.Error(), "não lê todas as tabelas") {
		t.Fatalf("esperava a troca desistir, obteve: %v", err)
	}
	var v string
	if err := adm.QueryRow(ctx, `SELECT v FROM marts.mart_corte`).Scan(&v); err != nil || v != "antes" {
		t.Fatalf("marts mudou apesar do erro: %q, %v", v, err)
	}
	if err := TrocarEsquemas(ctx, conn, "", "papel_que_nao_existe", time.Second); err == nil {
		t.Fatal("um papel que não existe deveria impedir a troca")
	}
}

// Classificação e documentos também podem nascer na gravação, com chave
// estrangeira entre elas.
func TestVoltaRemoveClassificacaoEDocumentos(t *testing.T) {
	ctx := context.Background()
	conn, _ := novoBancoTroca(t, "_novas")
	antes, err := CalcularImpressaoDigital(ctx, conn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := GuardarTabelasBrutas(ctx, conn, "exec-novas"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `
		CREATE TABLE raw.contratos_classificacao (v text); INSERT INTO raw.contratos_classificacao VALUES ('x');
		CREATE TABLE raw.documentos_mes (mes int primary key); INSERT INTO raw.documentos_mes VALUES (1);
		CREATE TABLE raw.documentos_contrato (mes int references raw.documentos_mes); INSERT INTO raw.documentos_contrato VALUES (1);
		CREATE SCHEMA staging_novo;
		CREATE VIEW staging_novo.v AS SELECT * FROM raw.documentos_contrato CROSS JOIN raw.contratos_classificacao`); err != nil {
		t.Fatal(err)
	}
	if _, err := RestaurarTabelasBrutas(ctx, conn); err != nil {
		t.Fatal(err)
	}
	depois, err := CalcularImpressaoDigital(ctx, conn)
	if err != nil {
		t.Fatal(err)
	}
	if !depois.Igual(antes) {
		t.Fatalf("a volta deixou diferenças: %v -> %v", antes.Tabelas, depois.Tabelas)
	}

	// Uma view em uso fora dos *_novo nunca é apagada: a volta falha e avisa.
	if _, err := conn.Exec(ctx, `CREATE TABLE raw.em_uso (v text); CREATE VIEW marts.usa AS SELECT * FROM raw.em_uso`); err != nil {
		t.Fatal(err)
	}
	if _, err := RestaurarTabelasBrutas(ctx, conn); err == nil {
		t.Fatal("esperava falha com uma view em uso")
	}
}
