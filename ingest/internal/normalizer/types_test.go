package normalizer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/text/encoding/charmap"
)

func makeRow(overrides map[string]string) []string {
	base := make(map[string]string, len(ExpectedColumns))
	for _, col := range ExpectedColumns {
		base[col] = ""
	}
	defaults := map[string]string{
		"cdunidadegestora": "150001",
		"nmunidadegestora": "Secretaria de Teste",
		"cdgestao":         "1",
		"nmgestao":         "Gestão Única",
		"nucontrato":       "2026CT0001",
		"idcontratado":     "11.111.111/0001-11",
		"contratado":       "Fornecedor Teste",
		"objeto":           "Serviço de manutenção",
		"dtassinatura":     "2026-10-15 00:00:00",
		"dtinicio":         "2026-10-20 00:00:00",
		"vloriginal":       "12345,67",
		"vlatual":          "15000,50",
		"vladitado":        "2654,83",
		"diasoriginais":    "365",
	}
	for k, v := range defaults {
		base[k] = v
	}
	for k, v := range overrides {
		base[k] = v
	}
	out := make([]string, len(ExpectedColumns))
	for i, col := range ExpectedColumns {
		out[i] = base[col]
	}
	return out
}

func writeISO8859CSV(t *testing.T, dir, name string, header []string, rows [][]string) string {
	t.Helper()
	if header == nil {
		header = ExpectedColumns
	}
	var sb strings.Builder
	sb.WriteString(strings.Join(header, ";"))
	sb.WriteString("\n")
	for _, r := range rows {
		sb.WriteString(strings.Join(r, ";"))
		sb.WriteString("\n")
	}
	encoded, err := charmap.ISO8859_1.NewEncoder().Bytes([]byte(sb.String()))
	if err != nil {
		t.Fatalf("encode iso-8859-1: %v", err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, encoded, 0o644); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
	return p
}

func TestConverteISO8859VirgulaDecimalECamposVazios(t *testing.T) {
	dir := t.TempDir()
	csvFile := writeISO8859CSV(t, dir, "ok.csv", nil, [][]string{
		makeRow(map[string]string{"objeto": "Aquisição de gêneros alimentícios"}),
	})

	rows, stats, err := LoadAndPrepareCSV(csvFile, "iso-8859-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.TotalLidas != 1 || stats.Prontas != 1 || stats.DuplicadasDescartadas != 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	row := rows[0]
	if got := row[ColumnIndex("objeto")]; got != "Aquisição de gêneros alimentícios" {
		t.Fatalf("objeto = %v", got)
	}

	vlOrig, ok := row[ColumnIndex("vloriginal")].(pgtype.Numeric)
	if !ok || !vlOrig.Valid {
		t.Fatalf("vloriginal not valid pgtype.Numeric: %#v", row[ColumnIndex("vloriginal")])
	}
	v, _ := vlOrig.Value()
	if v != "12345.67" {
		t.Fatalf("vloriginal = %v, want 12345.67", v)
	}

	diasOrig, ok := row[ColumnIndex("diasoriginais")].(*int64)
	if !ok || diasOrig == nil || *diasOrig != 365 {
		t.Fatalf("diasoriginais = %#v, want 365", row[ColumnIndex("diasoriginais")])
	}

	if diasAdit := row[ColumnIndex("diasaditados")].(*int64); diasAdit != nil {
		t.Fatalf("diasaditados = %v, want nil", *diasAdit)
	}
	if dtFim := row[ColumnIndex("dtfimatual")]; dtFim != nil {
		if ptr, ok := dtFim.(*int64); ok && ptr != nil {
			t.Fatalf("dtfimatual expected nil, got %v", dtFim)
		}
	}
}

func TestDeduplicaPorChaveMantendoUltimaOcorrencia(t *testing.T) {
	dir := t.TempDir()
	csvFile := writeISO8859CSV(t, dir, "dup.csv", nil, [][]string{
		makeRow(map[string]string{"nucontrato": "2026CT0001", "vlatual": "1000,00"}),
		makeRow(map[string]string{"nucontrato": "2026CT0001", "vlatual": "2500,00"}),
	})

	rows, stats, err := LoadAndPrepareCSV(csvFile, "iso-8859-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.TotalLidas != 2 || stats.DuplicadasDescartadas != 1 || stats.Prontas != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	vlAtual := rows[0][ColumnIndex("vlatual")].(pgtype.Numeric)
	v, _ := vlAtual.Value()
	if v != "2500.00" {
		t.Fatalf("vlatual = %v, want 2500.00", v)
	}
}

func TestRejeitaCabecalhoIncompativel(t *testing.T) {
	dir := t.TempDir()
	csvFile := writeISO8859CSV(t, dir, "bad_hdr.csv", []string{"cdunidadegestora", "nucontrato"}, [][]string{{"1", "2"}})

	_, _, err := LoadAndPrepareCSV(csvFile, "iso-8859-1")
	if err == nil || !strings.Contains(err.Error(), "cabeçalho incompatível") {
		t.Fatalf("expected cabeçalho incompatível error, got %v", err)
	}
}

func TestRejeitaValorNumericoMalformado(t *testing.T) {
	dir := t.TempDir()
	csvFile := writeISO8859CSV(t, dir, "bad_num.csv", nil, [][]string{
		makeRow(map[string]string{"vloriginal": "nao_numero"}),
	})

	_, _, err := LoadAndPrepareCSV(csvFile, "iso-8859-1")
	if err == nil || !strings.Contains(err.Error(), "valor numérico inválido") {
		t.Fatalf("expected valor numérico inválido error, got %v", err)
	}
}

// O portal exporta quebras de linha dentro de campos entre aspas.
func TestRegistroEmVariasLinhasFisicas(t *testing.T) {
	longo := "Item 1; com separador" + strings.Repeat("\r\nItem seguinte", 80)
	for nome, objeto := range map[string]string{
		"duas linhas":       "Primeira linha\r\nSegunda linha",
		"linha vazia":       "Primeira linha\r\n\r\nTerceira linha",
		"mais de 50 linhas": longo,
	} {
		t.Run(nome, func(t *testing.T) {
			csvFile := writeISO8859CSV(t, t.TempDir(), "multi.csv", nil, [][]string{
				makeRow(map[string]string{"nucontrato": "2026CT0001", "objeto": `"` + objeto + `"`}),
				makeRow(map[string]string{"nucontrato": "2026CT0002"}),
			})
			rows, stats, err := LoadAndPrepareCSV(csvFile, "iso-8859-1")
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if stats.TotalLidas != 2 || stats.Prontas != 2 || stats.Reparadas != 0 {
				t.Fatalf("stats = %+v", stats)
			}
			want := strings.ReplaceAll(objeto, "\r\n", "\n")
			if got := rows[0][ColumnIndex("objeto")]; got != want {
				t.Fatalf("objeto = %q, esperado %q", got, want)
			}
			if got := rows[1][ColumnIndex("nucontrato")]; got != "2026CT0002" {
				t.Fatalf("segundo registro = %v", got)
			}
		})
	}
}

func TestRejeitaAspaNuncaFechada(t *testing.T) {
	csvFile := writeISO8859CSV(t, t.TempDir(), "aberta.csv", nil, [][]string{
		makeRow(map[string]string{"nucontrato": "2026CT0001", "objeto": `"sem fechamento`}),
		makeRow(map[string]string{"nucontrato": "2026CT0002"}),
	})
	_, _, err := LoadAndPrepareCSV(csvFile, "iso-8859-1")
	if err == nil || !strings.Contains(err.Error(), "linha 2: contagem de campos inválida") {
		t.Fatalf("esperava erro na linha 2, veio %v", err)
	}
}
