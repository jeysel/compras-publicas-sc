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

// raw.contratos com as datas em text: o valor gravado tem de continuar legível
// como data. Usa um banco próprio para não mexer nos tipos do banco de teste.
func TestUpsertPreservaFormatoDeDataEmColunaText(t *testing.T) {
	ctx := context.Background()
	cfg := PostgresConfigFromEnv()
	admin, err := NewPostgresSink(ctx, cfg)
	if err != nil {
		t.Fatalf("NewPostgresSink: %v", err)
	}
	defer admin.Close(ctx)

	dbName := cfg.DBName + "_datas_text"
	drop := func() { _, _ = admin.conn.Exec(ctx, "DROP DATABASE IF EXISTS "+dbName) }
	drop()
	if _, err := admin.conn.Exec(ctx, "CREATE DATABASE "+dbName); err != nil {
		t.Fatalf("create database: %v", err)
	}
	defer drop()

	cfg.DBName = dbName
	s, err := NewPostgresSink(ctx, cfg)
	if err != nil {
		t.Fatalf("NewPostgresSink: %v", err)
	}
	defer s.Close(ctx)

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
