//go:build integration

package sink

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/normalizer"
)

func TestPostgresSinkUpsertIdempotenteEDryRun(t *testing.T) {
	ctx := context.Background()
	cfg := PostgresConfigFromEnv()

	s, err := NewPostgresSink(ctx, cfg)
	if err != nil {
		t.Fatalf("NewPostgresSink: %v", err)
	}
	defer s.Close(ctx)

	// Limpeza garantida dos registros sintéticos de teste ao final.
	const testUG = "999999"
	const testCT = "TEST-GO-INGEST-001"
	cleanup := func() {
		_, _ = s.conn.Exec(ctx, `DELETE FROM raw.contratos WHERE cdunidadegestora = $1 AND nucontrato = $2`, testUG, testCT)
	}
	cleanup()
	defer cleanup()

	makeTestRow := func(vlAtual string) normalizer.Row {
		raw := make([]string, len(normalizer.ExpectedColumns))
		raw[normalizer.ColumnIndex("cdunidadegestora")] = testUG
		raw[normalizer.ColumnIndex("nmunidadegestora")] = "UG Teste Go"
		raw[normalizer.ColumnIndex("nucontrato")] = testCT
		raw[normalizer.ColumnIndex("contratado")] = "Fornecedor Teste Go"
		raw[normalizer.ColumnIndex("objeto")] = "Teste de integração CopyFrom"
		raw[normalizer.ColumnIndex("dtassinatura")] = "2026-10-15 00:00:00"
		raw[normalizer.ColumnIndex("vloriginal")] = "1000,00"
		raw[normalizer.ColumnIndex("vlatual")] = vlAtual
		raw[normalizer.ColumnIndex("diasoriginais")] = "30"
		row, err := normalizer.ConvertRow(raw, 2)
		if err != nil {
			t.Fatalf("ConvertRow: %v", err)
		}
		return row
	}

	// 1. Dry-run não deve gravar nada.
	dryRes, err := s.Upsert(ctx, []normalizer.Row{makeTestRow("1000,00")}, UpsertOptions{DryRun: true})
	if err != nil {
		t.Fatalf("dry-run upsert: %v", err)
	}
	if dryRes.Applied || dryRes.Preview.Novas != 1 {
		t.Fatalf("unexpected dry-run result: %+v", dryRes)
	}

	// 2. Primeira gravação deve inserir 1 registro.
	insRes, err := s.Upsert(ctx, []normalizer.Row{makeTestRow("1000,00")}, UpsertOptions{})
	if err != nil {
		t.Fatalf("first upsert: %v", err)
	}
	if !insRes.Applied || insRes.Inseridas != 1 || insRes.Atualizadas != 0 {
		t.Fatalf("unexpected first upsert result: %+v", insRes)
	}

	// 3. Reexecução com valor atualizado deve atualizar 1 registro (0 duplicatas).
	updRes, err := s.Upsert(ctx, []normalizer.Row{makeTestRow("2500,00")}, UpsertOptions{})
	if err != nil {
		t.Fatalf("second upsert: %v", err)
	}
	if !updRes.Applied || updRes.Inseridas != 0 || updRes.Atualizadas != 1 {
		t.Fatalf("unexpected second upsert result: %+v", updRes)
	}
}

// novaBase cria um banco só para o teste, com raw.contratos de datas em text, e
// o apaga no fim.
func novaBase(t *testing.T, sufixo string) *PostgresSink {
	t.Helper()
	ctx := context.Background()
	cfg := PostgresConfigFromEnv()
	admin, err := NewPostgresSink(ctx, cfg)
	if err != nil {
		t.Fatalf("NewPostgresSink: %v", err)
	}
	dbName := cfg.DBName + sufixo
	drop := func() { _, _ = admin.conn.Exec(ctx, "DROP DATABASE IF EXISTS "+dbName) }
	drop()
	if _, err := admin.conn.Exec(ctx, "CREATE DATABASE "+dbName); err != nil {
		t.Fatalf("create database: %v", err)
	}

	cfg.DBName = dbName
	s, err := NewPostgresSink(ctx, cfg)
	if err != nil {
		t.Fatalf("NewPostgresSink: %v", err)
	}
	t.Cleanup(func() {
		s.Close(ctx)
		drop()
		admin.Close(ctx)
	})

	defs := make([]string, len(normalizer.ExpectedColumns))
	for i, col := range normalizer.ExpectedColumns {
		tipo := "text"
		if normalizer.NumericColumns[col] {
			tipo = "numeric"
		} else if normalizer.IntegerColumns[col] {
			tipo = "integer"
		}
		defs[i] = col + " " + tipo
	}
	ddl := fmt.Sprintf("CREATE SCHEMA raw; CREATE TABLE raw.contratos (%s)", strings.Join(defs, ", "))
	if _, err := s.conn.Exec(ctx, ddl); err != nil {
		t.Fatalf("ddl: %v", err)
	}
	return s
}

// raw.contratos com as datas em text: o valor gravado tem de continuar legível
// como data.
func TestUpsertPreservaFormatoDeDataEmColunaText(t *testing.T) {
	ctx := context.Background()
	s := novaBase(t, "_datas_text")

	raw := make([]string, len(normalizer.ExpectedColumns))
	raw[normalizer.ColumnIndex("cdunidadegestora")] = "999999"
	raw[normalizer.ColumnIndex("nucontrato")] = "TEST-GO-INGEST-002"
	raw[normalizer.ColumnIndex("dtassinatura")] = "2026-10-15 00:00:00"
	row, err := normalizer.ConvertRow(raw, 2)
	if err != nil {
		t.Fatalf("ConvertRow: %v", err)
	}
	for _, passo := range []string{"inserção", "atualização"} {
		if _, err := s.Upsert(ctx, []normalizer.Row{row}, UpsertOptions{}); err != nil {
			t.Fatalf("%s: %v", passo, err)
		}
		var assinatura string
		var fimNulo bool
		if err := s.conn.QueryRow(ctx, "SELECT dtassinatura, dtfim IS NULL FROM raw.contratos").Scan(&assinatura, &fimNulo); err != nil {
			t.Fatalf("%s: %v", passo, err)
		}
		if assinatura != "2026-10-15 00:00:00" || !fimNulo {
			t.Fatalf("%s: dtassinatura = %q, dtfim nulo = %v", passo, assinatura, fimNulo)
		}
	}
}

// A data da carga é gravada por sistema de origem, e só a do que veio no arquivo.
func TestUpsertGravaDataDaCargaPorSistema(t *testing.T) {
	ctx := context.Background()
	s := novaBase(t, "_carga_por_sistema")

	linha := func(numero string) normalizer.Row {
		raw := make([]string, len(normalizer.ExpectedColumns))
		raw[normalizer.ColumnIndex("cdunidadegestora")] = "999999"
		raw[normalizer.ColumnIndex("nucontrato")] = numero
		row, err := normalizer.ConvertRow(raw, 2)
		if err != nil {
			t.Fatalf("ConvertRow: %v", err)
		}
		return row
	}
	cargas := func() (chaves string) {
		t.Helper()
		if err := s.conn.QueryRow(ctx, `
			SELECT coalesce(string_agg(chave || '=' || (valor = to_char(now() AT TIME ZONE 'America/Sao_Paulo', 'YYYY-MM-DD')), ',' ORDER BY chave), '')
			FROM control.pipeline_metadata WHERE chave LIKE 'carga_%'
		`).Scan(&chaves); err != nil {
			t.Fatalf("cargas: %v", err)
		}
		return chaves
	}

	if _, err := s.Upsert(ctx, []normalizer.Row{linha("2026CT000001")}, UpsertOptions{}); err != nil {
		t.Fatalf("carga do SIGEF: %v", err)
	}
	if got := cargas(); got != "carga_sigef=true" {
		t.Fatalf("depois da carga só do SIGEF: %q", got)
	}

	if _, err := s.conn.Exec(ctx, `UPDATE control.pipeline_metadata SET valor = '2020-01-01' WHERE chave = 'carga_sigef'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Upsert(ctx, []normalizer.Row{linha("CT-00001/2026/XYZ")}, UpsertOptions{}); err != nil {
		t.Fatalf("carga do SICOP: %v", err)
	}
	if got := cargas(); got != "carga_sicop=true,carga_sigef=false" {
		t.Fatalf("a carga do SICOP mexeu na data do SIGEF: %q", got)
	}
}

// O aviso sai já no preview, com a data da última carga do sistema que faltou, e
// o dry-run não grava nada.
func TestUpsertAvisaSistemaAusente(t *testing.T) {
	ctx := context.Background()
	s := novaBase(t, "_sistema_ausente")
	linha := func(numero string) normalizer.Row {
		raw := make([]string, len(normalizer.ExpectedColumns))
		raw[normalizer.ColumnIndex("cdunidadegestora")] = "999999"
		raw[normalizer.ColumnIndex("nucontrato")] = numero
		row, err := normalizer.ConvertRow(raw, 2)
		if err != nil {
			t.Fatalf("ConvertRow: %v", err)
		}
		return row
	}
	ausentes := func(opts UpsertOptions, numeros ...string) string {
		t.Helper()
		rows := make([]normalizer.Row, len(numeros))
		for i, n := range numeros {
			rows[i] = linha(n)
		}
		res, err := s.Upsert(ctx, rows, opts)
		if err != nil {
			t.Fatalf("Upsert(%v): %v", numeros, err)
		}
		return fmt.Sprint(res.Preview.Ausentes)
	}

	if got := ausentes(UpsertOptions{DryRun: true}, "2026CT000001"); got != "[{SICOP (obras) }]" {
		t.Errorf("base nova, só SIGEF: %s", got)
	}
	if got := ausentes(UpsertOptions{}, "2026CT000001", "CT-00001/2026/XYZ"); got != "[]" {
		t.Errorf("os dois sistemas: %s", got)
	}
	if _, err := s.conn.Exec(ctx, `UPDATE control.pipeline_metadata SET valor = '2026-12-06' WHERE chave LIKE 'carga_%'`); err != nil {
		t.Fatal(err)
	}
	if got := ausentes(UpsertOptions{DryRun: true}, "2026CT000002"); got != "[{SICOP (obras) 2026-12-06}]" {
		t.Errorf("só SIGEF: %s", got)
	}
	if got := ausentes(UpsertOptions{DryRun: true}, "CT-00002/2026/XYZ"); got != "[{SIGEF (bens e serviços) 2026-12-06}]" {
		t.Errorf("só SICOP: %s", got)
	}
}
