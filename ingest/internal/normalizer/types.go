package normalizer

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/csvproc"
)

// ExpectedColumns define a lista canônica e ordenada das 51 colunas de raw.contratos.
var ExpectedColumns = []string{
	"cdunidadegestora",
	"nmunidadegestora",
	"cdgestao",
	"nmgestao",
	"nucontrato",
	"idcontratado",
	"contratado",
	"resumo",
	"objeto",
	"dtinicio",
	"dtfim",
	"dtfimatual",
	"dtassinatura",
	"situacao",
	"nuprocesso",
	"vloriginal",
	"vlatual",
	"nmfiscal",
	"nuedital",
	"nmbempublico",
	"nmregimeexecucao",
	"detipocontrato",
	"detipodocumentolegal",
	"nudocumentolegal",
	"demulta",
	"nuautorizacaoorgao",
	"nuprazo",
	"nminterveniente",
	"nmlocalexecucao",
	"nmmodalidade",
	"nmrepcredor",
	"nmrepinterveniente",
	"nmrepug",
	"dtautorizacao",
	"dtinclusao",
	"dtlimiteproposta",
	"vlgarantia",
	"vlpercgarantia",
	"vlpercmulta",
	"nutitulo",
	"vladitado",
	"cdugfiscalizador",
	"ugfiscalizador",
	"cdgestaofiscalizador",
	"gestaofiscalizador",
	"bempublico",
	"deesptitulo",
	"dataproposta",
	"diasoriginais",
	"diasaditados",
	"diasatuais",
}

var KeyColumns = []string{"cdunidadegestora", "cdgestao", "nucontrato"}

var NumericColumns = map[string]bool{
	"vloriginal":     true,
	"vlatual":        true,
	"vladitado":      true,
	"vlgarantia":     true,
	"vlpercgarantia": true,
	"vlpercmulta":    true,
}

var IntegerColumns = map[string]bool{
	"diasoriginais":        true,
	"diasaditados":         true,
	"diasatuais":           true,
	"cdugfiscalizador":     true,
	"cdgestaofiscalizador": true,
}

var TimestampColumns = map[string]bool{
	"dtinicio":         true,
	"dtfim":            true,
	"dtfimatual":       true,
	"dtassinatura":     true,
	"dtautorizacao":    true,
	"dtinclusao":       true,
	"dtlimiteproposta": true,
	"dataproposta":     true,
}

var timestampLayouts = []string{
	"2006-01-02 15:04:05",
	"2006-01-02",
	"02/01/2006 15:04:05",
	"02/01/2006",
}

// ParseStats resume o resultado da leitura e deduplicação do CSV para upsert.
type ParseStats struct {
	TotalLidas            int
	Reparadas             int
	DuplicadasDescartadas int
	Prontas               int
	ColunasExtras         []string
}

// Row representa uma linha normalizada pronta para pgx.CopyFrom (51 valores tipados).
type Row []any

// ParseNumeric valida e converte um valor decimal (aceitando vírgula pt-BR) em pgtype.Numeric exato.
func ParseNumeric(raw, col string, lineNum int) (pgtype.Numeric, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return pgtype.Numeric{Valid: false}, nil
	}
	normalized := strings.ReplaceAll(text, ",", ".")
	var num pgtype.Numeric
	if err := num.Scan(normalized); err != nil || !num.Valid || num.NaN || num.InfinityModifier != pgtype.Finite {
		return pgtype.Numeric{}, fmt.Errorf("linha %d, coluna %q: valor numérico inválido", lineNum, col)
	}
	return num, nil
}

// ParseInteger valida e converte um inteiro opcional.
func ParseInteger(raw, col string, lineNum int) (*int64, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil, nil
	}
	v, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("linha %d, coluna %q: valor inteiro inválido", lineNum, col)
	}
	return &v, nil
}

// ParseTimestamp valida e converte datas/timestamps nos formatos aceitos pelo portal.
func ParseTimestamp(raw, col string, lineNum int) (*time.Time, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil, nil
	}
	for _, layout := range timestampLayouts {
		if t, err := time.Parse(layout, text); err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("linha %d, coluna %q: data/timestamp inválido", lineNum, col)
}

// ConvertRow converte um registro CSV bruto (51 campos) em uma Row tipada para o Postgres.
func ConvertRow(rawRow []string, lineNum int) (Row, error) {
	if len(rawRow) != len(ExpectedColumns) {
		return nil, fmt.Errorf("linha %d: contagem de campos inválida (esperado %d, obtido %d)", lineNum, len(ExpectedColumns), len(rawRow))
	}
	out := make(Row, len(ExpectedColumns))
	for i, col := range ExpectedColumns {
		val := rawRow[i]
		switch {
		case NumericColumns[col]:
			num, err := ParseNumeric(val, col, lineNum)
			if err != nil {
				return nil, err
			}
			out[i] = num
		case IntegerColumns[col]:
			iv, err := ParseInteger(val, col, lineNum)
			if err != nil {
				return nil, err
			}
			out[i] = iv
		case TimestampColumns[col]:
			tv, err := ParseTimestamp(val, col, lineNum)
			if err != nil {
				return nil, err
			}
			out[i] = tv
		default:
			s := strings.TrimSpace(val)
			if s == "" {
				out[i] = nil
			} else {
				out[i] = s
			}
		}
	}
	return out, nil
}

type compositeKey struct {
	ug       string
	gestao   string
	contrato string
}

// LoadAndPrepareCSV lê, valida cabeçalho, repara aspas, converte tipos e deduplica por (cdunidadegestora, cdgestao, nucontrato).
// Coluna ausente impede a leitura; coluna extra é aceita e devolvida em ParseStats.ColunasExtras (R20).
func LoadAndPrepareCSV(csvPath, encoding string) ([]Row, ParseStats, error) {
	if encoding == "" {
		encoding = "windows-1252"
	}
	text, err := csvproc.ReadTextDecoded(csvPath, encoding)
	if err != nil {
		return nil, ParseStats{}, err
	}
	lines := csvproc.SplitPhysicalLines(text)
	if len(lines) == 0 {
		return nil, ParseStats{}, fmt.Errorf("arquivo vazio: %s", csvPath)
	}

	header, err := csvproc.ParseCSVHeader(lines[0])
	if err != nil {
		return nil, ParseStats{}, fmt.Errorf("arquivo sem cabeçalho (%s): %w", csvPath, err)
	}
	colMap, extras, err := mapHeaderColumns(header)
	if err != nil {
		return nil, ParseStats{}, err
	}

	idxUG := ColumnIndex("cdunidadegestora")
	idxGestao := ColumnIndex("cdgestao")
	idxCT := ColumnIndex("nucontrato")

	dedup := make(map[compositeKey]Row)
	order := make([]compositeKey, 0, max(0, len(lines)-1))
	stats := ParseStats{ColunasExtras: extras}

	nColsHeader := len(header)
	nExpected := len(ExpectedColumns)
	for i := 1; i < len(lines); {
		lineNum := i + 1
		stats.TotalLidas++

		rec, repaired, next, parseErr := csvproc.NextRecord(lines, i, nColsHeader)
		if parseErr != nil || len(rec) != nColsHeader {
			return nil, ParseStats{}, fmt.Errorf(
				"linha %d: contagem de campos inválida (esperado %d, obtido %d)",
				lineNum, nColsHeader, len(rec),
			)
		}
		if repaired {
			stats.Reparadas++
		}

		mapped := make([]string, nExpected)
		for j, srcIdx := range colMap {
			mapped[j] = rec[srcIdx]
		}

		converted, err := ConvertRow(mapped, lineNum)
		if err != nil {
			return nil, ParseStats{}, err
		}

		ug, _ := converted[idxUG].(string)
		gestao, _ := converted[idxGestao].(string)
		ct, _ := converted[idxCT].(string)
		if ug == "" || ct == "" {
			return nil, ParseStats{}, fmt.Errorf(
				"linha %d: chave composta (cdunidadegestora, nucontrato) vazia",
				lineNum,
			)
		}

		k := compositeKey{ug: ug, gestao: gestao, contrato: ct}
		if _, exists := dedup[k]; exists {
			stats.DuplicadasDescartadas++
		} else {
			order = append(order, k)
		}
		// Última ocorrência prevalece (spec 030 REQ-9)
		dedup[k] = converted
		i = next
	}

	if stats.TotalLidas == 0 {
		return nil, ParseStats{}, fmt.Errorf("CSV sem linhas de dados: %s", csvPath)
	}

	rows := make([]Row, 0, len(order))
	for _, k := range order {
		rows = append(rows, dedup[k])
	}
	stats.Prontas = len(rows)
	return rows, stats, nil
}

func mapHeaderColumns(header []string) ([]int, []string, error) {
	headerIdx := make(map[string]int, len(header))
	headerLower := make([]string, len(header))
	for i, c := range header {
		norm := strings.ToLower(strings.TrimSpace(c))
		headerLower[i] = norm
		if _, dup := headerIdx[norm]; !dup {
			headerIdx[norm] = i
		}
	}

	expectedSet := make(map[string]bool, len(ExpectedColumns))
	colMap := make([]int, len(ExpectedColumns))
	var missing []string
	for i, c := range ExpectedColumns {
		expectedSet[c] = true
		idx, ok := headerIdx[c]
		if !ok {
			missing = append(missing, c)
		} else {
			colMap[i] = idx
		}
	}
	var extras []string
	for _, c := range headerLower {
		if !expectedSet[c] {
			extras = append(extras, c)
		}
	}
	if len(missing) > 0 {
		if len(missing) > 10 {
			missing = missing[:10]
		}
		return nil, nil, fmt.Errorf(
			"cabeçalho incompatível (%d colunas; esperado ao menos %d). Faltando=%v",
			len(headerLower), len(ExpectedColumns), missing,
		)
	}
	return colMap, extras, nil
}

// ColumnIndex retorna o índice de uma coluna em ExpectedColumns (-1 se não existir).
func ColumnIndex(name string) int {
	for i, c := range ExpectedColumns {
		if c == name {
			return i
		}
	}
	return -1
}
