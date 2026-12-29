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

func TestUpsertOriginalTrocadoEOutraGestao(t *testing.T) {
	ctx := context.Background()
	s := novaBase(t, "_orig_gestao")

	makeRow := func(gestao, orig, atual, dtAss, dtFim, dtInc string) normalizer.Row {
		raw := make([]string, len(normalizer.ExpectedColumns))
		raw[normalizer.ColumnIndex("cdunidadegestora")] = "150001"
		raw[normalizer.ColumnIndex("cdgestao")] = gestao
		raw[normalizer.ColumnIndex("nucontrato")] = "2026CT000100"
		raw[normalizer.ColumnIndex("vloriginal")] = orig
		raw[normalizer.ColumnIndex("vlatual")] = atual
		raw[normalizer.ColumnIndex("dtassinatura")] = dtAss
		raw[normalizer.ColumnIndex("dtfim")] = dtFim
		raw[normalizer.ColumnIndex("dtinclusao")] = dtInc
		row, err := normalizer.ConvertRow(raw, 2)
		if err != nil {
			t.Fatalf("ConvertRow: %v", err)
		}
		return row
	}

	// Carga inicial
	if _, err := s.Upsert(ctx, []normalizer.Row{
		makeRow("1", "1000,00", "1000,00", "2026-01-10 00:00:00", "2026-12-31 00:00:00", "2026-01-11 00:00:00"),
	}, UpsertOptions{}); err != nil {
		t.Fatalf("carga inicial: %v", err)
	}

	// Carga 2: fonte troca o valor original para 1500,00
	r2, err := s.Upsert(ctx, []normalizer.Row{
		makeRow("1", "1500,00", "1500,00", "2026-01-10 00:00:00", "2026-12-31 00:00:00", "2026-02-01 00:00:00"),
	}, UpsertOptions{})
	if err != nil {
		t.Fatalf("carga 2: %v", err)
	}
	if len(r2.Preview.OriginaisTrocados) != 1 || r2.Preview.OriginaisTrocados[0].VlMantido != "1000.00" {
		t.Fatalf("esperava 1 original trocado mantendo 1000.00, deu %+v", r2.Preview.OriginaisTrocados)
	}

	// Carga 3: fonte troca de novo para 2000,00 -> mantém o primeiro mantido (1000,00)
	r3, err := s.Upsert(ctx, []normalizer.Row{
		makeRow("1", "2000,00", "2000,00", "2026-01-10 00:00:00", "2026-12-31 00:00:00", "2026-03-01 00:00:00"),
	}, UpsertOptions{})
	if err != nil {
		t.Fatalf("carga 3: %v", err)
	}
	if len(r3.Preview.OriginaisTrocados) != 1 || r3.Preview.OriginaisTrocados[0].VlMantido != "1000.00" {
		t.Fatalf("esperava manter o primeiro original 1000.00, deu %+v", r3.Preview.OriginaisTrocados)
	}

	// Carga 4: fonte volta para 1000,00 -> sai da pendência
	r4, err := s.Upsert(ctx, []normalizer.Row{
		makeRow("1", "1000,00", "2000,00", "2026-01-10 00:00:00", "2026-12-31 00:00:00", "2026-03-01 00:00:00"),
	}, UpsertOptions{})
	if err != nil {
		t.Fatalf("carga 4: %v", err)
	}
	if r4.Preview.VoltaramOriginal != 1 || len(r4.Preview.OriginaisTrocados) != 0 {
		t.Fatalf("esperava 1 retorno ao original, deu voltaram=%d trocados=%d", r4.Preview.VoltaramOriginal, len(r4.Preview.OriginaisTrocados))
	}

	// Carga 5: mesmo UG e número com outra gestão (R35) -> não sobrescreve
	r5, err := s.Upsert(ctx, []normalizer.Row{
		makeRow("2", "500,00", "500,00", "2026-01-10 00:00:00", "2026-12-31 00:00:00", "2026-01-11 00:00:00"),
	}, UpsertOptions{})
	if err != nil {
		t.Fatalf("carga 5: %v", err)
	}
	if len(r5.Preview.OutraGestao) != 1 || r5.TotalFinal != 2 {
		t.Fatalf("esperava 1 outra gestão e 2 linhas, deu outra=%+v total=%d", r5.Preview.OutraGestao, r5.TotalFinal)
	}
}

func TestDataDeCadaSistemaR21aR25(t *testing.T) {
	ctx := context.Background()

	// Repete os cinco casos em data comum e em 31 de janeiro (T3).
	for _, dataDL := range []string{"2026-12-28", "2027-01-31"} {
		t.Run("download_"+dataDL, func(t *testing.T) {
			sufixo := "_t3_" + strings.ReplaceAll(dataDL, "-", "")
			s := novaBase(t, sufixo)

			linha := func(numero, dtAss string) normalizer.Row {
				raw := make([]string, len(normalizer.ExpectedColumns))
				raw[normalizer.ColumnIndex("cdunidadegestora")] = "150001"
				raw[normalizer.ColumnIndex("cdgestao")] = "1"
				raw[normalizer.ColumnIndex("nucontrato")] = numero
				raw[normalizer.ColumnIndex("dtassinatura")] = dtAss + " 00:00:00"
				raw[normalizer.ColumnIndex("vloriginal")] = "1000,00"
				raw[normalizer.ColumnIndex("vlatual")] = "1000,00"
				row, err := normalizer.ConvertRow(raw, 2)
				if err != nil {
					t.Fatalf("ConvertRow: %v", err)
				}
				return row
			}
			lerData := func(chave string) string {
				var v string
				_ = s.conn.QueryRow(ctx, `SELECT valor FROM control.pipeline_metadata WHERE chave = $1`, chave).Scan(&v)
				return v
			}

			// 1. Carga inicial com os dois sistemas até o dia do download -> ambos avançam para dataDL (R21, R24)
			if _, err := s.Upsert(ctx, []normalizer.Row{
				linha("2026CT000001", "2026-06-01"),
				linha("CT-00001/2026/SIE", "2026-06-01"),
			}, UpsertOptions{DataDownload: dataDL, PeriodoAte: dataDL}); err != nil {
				t.Fatalf("carga 1: %v", err)
			}
			if got := lerData("carga_sigef"); got != dataDL {
				t.Fatalf("carga_sigef = %q, quer %q", got, dataDL)
			}
			if got := lerData("carga_sicop"); got != dataDL {
				t.Fatalf("carga_sicop = %q, quer %q", got, dataDL)
			}

			// 2. Sistema vazio (só SIGEF no dia seguinte) -> SICOP não avança e obra continua na base (R22, R26)
			proxDia := "2026-12-29"
			if dataDL == "2027-01-31" {
				proxDia = "2027-02-01"
			}
			if _, err := s.Upsert(ctx, []normalizer.Row{
				linha("2026CT000002", "2026-06-02"),
			}, UpsertOptions{DataDownload: proxDia, PeriodoAte: proxDia}); err != nil {
				t.Fatalf("carga 2: %v", err)
			}
			if got := lerData("carga_sigef"); got != proxDia {
				t.Fatalf("carga_sigef = %q, quer %q", got, proxDia)
			}
			if got := lerData("carga_sicop"); got != dataDL {
				t.Fatalf("carga_sicop avançou sem obras: %q, quer %q", got, dataDL)
			}
			var obras int
			_ = s.conn.QueryRow(ctx, `SELECT count(*) FROM raw.contratos WHERE nucontrato = 'CT-00001/2026/SIE'`).Scan(&obras)
			if obras != 1 {
				t.Fatalf("obra sumiu: count=%d", obras)
			}

			// 3. Arquivo só de anos anteriores (PeriodoAte < DataDownload) -> atualiza contratos, não avança data (R23)
			if _, err := s.Upsert(ctx, []normalizer.Row{
				linha("2024CT000001", "2024-05-01"),
				linha("CT-00001/2024/SIE", "2024-05-01"),
			}, UpsertOptions{DataDownload: "2027-03-10", PeriodoAte: "2024-12-31"}); err != nil {
				t.Fatalf("carga 3: %v", err)
			}
			if got := lerData("carga_sigef"); got != proxDia {
				t.Fatalf("arquivo antigo avançou carga_sigef para %q", got)
			}
			if got := lerData("carga_sicop"); got != dataDL {
				t.Fatalf("arquivo antigo avançou carga_sicop para %q", got)
			}
			var antigos int
			_ = s.conn.QueryRow(ctx, `SELECT count(*) FROM raw.contratos WHERE nucontrato IN ('2024CT000001', 'CT-00001/2024/SIE')`).Scan(&antigos)
			if antigos != 2 {
				t.Fatalf("contratos antigos não gravados: %d", antigos)
			}
		})
	}
}
