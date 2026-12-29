package csvproc

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

const (
	Delimiter = ';'
	// Maior registro visto em um export real: 62 linhas físicas.
	maxMultiline = 500
	utf8BOM      = "\xef\xbb\xbf"
)

// ReadTextDecoded lê um arquivo aplicando decodificação UTF-8 ou ISO-8859-1 e remove BOM UTF-8.
func ReadTextDecoded(path string, encoding string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("erro ao ler %s: %w", path, err)
	}
	if len(raw) == 0 {
		return "", fmt.Errorf("%s: arquivo vazio", path)
	}

	enc := strings.ToLower(strings.TrimSpace(encoding))
	var text string
	switch enc {
	case "", "utf-8", "utf8":
		text = string(bytes.ToValidUTF8(raw, []byte("\uFFFD")))
	case "iso-8859-1", "latin1", "latin-1":
		decoded, err := charmap.ISO8859_1.NewDecoder().Bytes(raw)
		if err != nil {
			return "", fmt.Errorf("erro ao decodificar %s como %s: %w", path, encoding, err)
		}
		text = string(decoded)
	case "windows-1252", "cp1252", "win1252":
		decoded, err := charmap.Windows1252.NewDecoder().Bytes(raw)
		if err != nil {
			return "", fmt.Errorf("erro ao decodificar %s como %s: %w", path, encoding, err)
		}
		text = string(decoded)
	default:
		return "", fmt.Errorf("encoding não suportado: %q (use utf-8, windows-1252 ou iso-8859-1)", encoding)
	}

	text = strings.TrimPrefix(text, utf8BOM)
	return text, nil
}

// SplitPhysicalLines divide o conteúdo em linhas físicas preservando o terminador '\n'
// e normalizando '\r\n' para '\n'.
func SplitPhysicalLines(text string) []string {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	if normalized == "" {
		return nil
	}
	parts := strings.SplitAfter(normalized, "\n")
	if len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}

// ParseCSVHeader lê a primeira linha do CSV como cabeçalho.
func ParseCSVHeader(line string) ([]string, error) {
	r := csv.NewReader(strings.NewReader(line))
	r.Comma = Delimiter
	r.FieldsPerRecord = -1
	hdr, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("erro ao ler header: %w", err)
	}
	if len(hdr) == 0 {
		return nil, errors.New("header vazio")
	}
	for i := range hdr {
		hdr[i] = strings.TrimSuffix(hdr[i], "\r")
	}
	return hdr, nil
}

// RepairEscapedQuotes substitui aspas escapadas fora da RFC 4180 (\" -> "").
func RepairEscapedQuotes(raw string) string {
	return strings.ReplaceAll(raw, `\"`, `""`)
}

// ParseSingleRecord tenta fazer parse de um trecho bruto como exatamente 1 registro CSV.
func ParseSingleRecord(raw string) ([]string, error) {
	r := csv.NewReader(strings.NewReader(raw))
	r.Comma = Delimiter
	r.FieldsPerRecord = -1
	rec, err := r.Read()
	if err != nil {
		return nil, err
	}
	// Verifica se há um segundo registro inesperado no mesmo trecho.
	if _, err2 := r.Read(); !errors.Is(err2, io.EOF) {
		return nil, errors.New("múltiplos registros no mesmo bloco")
	}
	return rec, nil
}

// NextRecord lê o registro que começa em lines[start]. Um registro pode ocupar
// várias linhas físicas, porque o portal exporta quebras de linha dentro de
// campos entre aspas. Aspas escapadas fora da RFC 4180 são reparadas quando a
// leitura direta falha (repaired = true). next é o índice da linha seguinte ao
// registro. Se nada fechar com nExpected campos, devolve o resultado da
// primeira linha isolada, com next = start+1.
func NextRecord(lines []string, start, nExpected int) (rec []string, repaired bool, next int, err error) {
	first, firstErr := ParseSingleRecord(lines[start])
	if firstErr == nil && len(first) == nExpected {
		return first, false, start + 1, nil
	}
	r, repErr := ParseSingleRecord(RepairEscapedQuotes(lines[start]))
	if repErr == nil && len(r) == nExpected {
		return r, true, start + 1, nil
	}
	// Só uma aspa aberta, antes ou depois do reparo, justifica juntar a linha seguinte.
	if firstErr != nil || repErr != nil {
		buf := lines[start]
		for j := start + 1; j < len(lines) && j-start < maxMultiline; j++ {
			buf += lines[j]
			if r, rErr := ParseSingleRecord(buf); rErr == nil && len(r) == nExpected {
				return r, false, j + 1, nil
			}
			if r, rErr := ParseSingleRecord(RepairEscapedQuotes(buf)); rErr == nil && len(r) == nExpected {
				return r, true, j + 1, nil
			}
		}
	}
	return first, false, start + 1, firstErr
}
