package mensal

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/documentos"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/portal"
)

// URLDocumentos monta o endereço de download de um mês de empenhos ou pagamentos (R15).
func URLDocumentos(baseURL, etapa, mes string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	aaaamm := strings.ReplaceAll(strings.TrimSpace(mes), "-", "")
	return fmt.Sprintf("%s/documentos/exportcsv?anomesinifiltro=%s&anomesfimfiltro=%s&visao=%s",
		base, aaaamm, aaaamm, etapa)
}

// ReferenciaDocumento guarda linhas e valor já guardados (no banco ou no acervo)
// para detectar queda brusca em um arquivo recém-baixado.
type ReferenciaDocumento struct {
	Linhas int64
	Valor  float64
}

// AlertaDocumentoQueda descreve um mês baixado com bem menos linhas ou valor que o guardado.
type AlertaDocumentoQueda struct {
	Etapa         string
	Mes           string
	LinhasAntes   int64
	LinhasDepois  int64
	ValorAntes    float64
	ValorDepois   float64
	Mensagem      string
}

// CarregarReferenciasDocumentosBanco lê linhas e valor já carregados por (etapa, mes)
// em raw.documentos_mes / raw.documentos_contrato para comparação com o novo download.
func CarregarReferenciasDocumentosBanco(ctx context.Context, conn *pgx.Conn) (map[string]ReferenciaDocumento, error) {
	refs := map[string]ReferenciaDocumento{}
	var temTabela bool
	if err := conn.QueryRow(ctx, `SELECT to_regclass('raw.documentos_mes') IS NOT NULL`).Scan(&temTabela); err != nil {
		return refs, err
	}
	if !temTabela {
		return refs, nil
	}
	rows, err := conn.Query(ctx, `
		SELECT
			m.etapa,
			to_char(m.mes, 'YYYY-MM'),
			m.qt_linhas,
			coalesce(c.vl_total, 0)::float8
		FROM raw.documentos_mes m
		LEFT JOIN (
			SELECT etapa, mes, sum(vl_documentos) AS vl_total
			FROM raw.documentos_contrato
			GROUP BY etapa, mes
		) c ON c.etapa = m.etapa AND c.mes = m.mes
	`)
	if err != nil {
		return refs, fmt.Errorf("erro ao ler referências de documentos no banco: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var etapa, mes string
		var ref ReferenciaDocumento
		if err := rows.Scan(&etapa, &mes, &ref.Linhas, &ref.Valor); err != nil {
			return refs, err
		}
		refs[etapa+"|"+mes] = ref
	}
	return refs, rows.Err()
}

// BaixarEMontarManifestoDocumentos baixa os meses pedidos (empenho e pagamento),
// reaproveitando arquivos já validados na pasta (R19), valida cada CSV com o
// leitor de documentos, compara linhas e valor com as referências guardadas
// (banco/acervo) e grava manifesto.json na pastaDocs.
func BaixarEMontarManifestoDocumentos(
	ctx context.Context,
	cliente portal.Cliente,
	baseURL, pastaDocs string,
	meses []string,
	hoje time.Time,
	baseContratos documentos.Base,
	referencias map[string]ReferenciaDocumento,
	log *slog.Logger,
) (manifestoPath string, alertas []AlertaDocumentoQueda, baixados int, reaproveitados int, err error) {
	if err := os.MkdirAll(pastaDocs, 0o700); err != nil {
		return "", nil, 0, 0, err
	}
	if baseContratos == nil {
		baseContratos = documentos.Base{}
	}
	mesAtual := hoje.Format("2006-01")
	etapas := []string{documentos.Empenho, documentos.Pagamento}
	var manifest documentos.Manifesto

	for _, mes := range meses {
		aaaamm := strings.ReplaceAll(strings.TrimSpace(mes), "-", "")
		for _, etapa := range etapas {
			url := URLDocumentos(baseURL, etapa, mes)
			nomeArq := fmt.Sprintf("%s_%s.csv", etapa, aaaamm)
			dest := filepath.Join(pastaDocs, nomeArq)
			shaPath := dest + ".sha256"

			var hashHex string
			var tamanho int64
			reap := false
			if esperadoBytes, readErr := os.ReadFile(shaPath); readErr == nil {
				campos := strings.Fields(string(esperadoBytes))
				if len(campos) > 0 {
					if atual, tam, hErr := HashArquivo(dest); hErr == nil && atual == campos[0] && tam > 0 {
						hashHex, tamanho, reap = atual, tam, true
					}
				}
			}
			if !reap {
				hashHex, tamanho, err = cliente.Arquivo(ctx, url, dest, log)
				if err != nil {
					return "", alertas, baixados, reaproveitados, fmt.Errorf("download de %s %s: %w", etapa, mes, err)
				}
				if err := os.WriteFile(shaPath, []byte(hashHex+"\n"), 0o600); err != nil {
					return "", alertas, baixados, reaproveitados, fmt.Errorf("gravar sha256 de %s: %w", nomeArq, err)
				}
				baixados++
			} else {
				reaproveitados++
			}

			arq := documentos.Arquivo{
				Caminho:   dest,
				Etapa:     etapa,
				Mes:       mes,
				URL:       url,
				BaixadoEm: hoje.UTC(),
				Tamanho:   tamanho,
				SHA256:    hashHex,
				Completo:  mes < mesAtual,
			}
			res, err := documentos.Resumir(arq, baseContratos)
			if err != nil {
				return "", alertas, baixados, reaproveitados, fmt.Errorf("validação de %s %s: %w", etapa, mes, err)
			}

			var somaCentavos int64
			for _, s := range res.Contratos {
				somaCentavos += s.Centavos
			}
			vlNovo := float64(somaCentavos) / 100.0

			if ref, ok := referencias[etapa+"|"+mes]; ok {
				quedaLinhas := ref.Linhas >= 10 && float64(res.Linhas) < float64(ref.Linhas)*0.80
				quedaValor := ref.Valor >= 1000 && math.Abs(vlNovo) < math.Abs(ref.Valor)*0.80
				if quedaLinhas || quedaValor {
					msg := fmt.Sprintf("Documento %s %s veio bem menor que o guardado: linhas %d -> %d, valor em contratos %s -> %s.",
						etapa, mes, ref.Linhas, res.Linhas, fmtReais(ref.Valor), fmtReais(vlNovo))
					alertas = append(alertas, AlertaDocumentoQueda{
						Etapa:        etapa,
						Mes:          mes,
						LinhasAntes:  ref.Linhas,
						LinhasDepois: res.Linhas,
						ValorAntes:   ref.Valor,
						ValorDepois:  vlNovo,
						Mensagem:     msg,
					})
				}
			}

			arqRel := arq
			arqRel.Caminho = nomeArq
			manifest.Arquivos = append(manifest.Arquivos, arqRel)
		}
	}

	manifestoPath = filepath.Join(pastaDocs, "manifesto.json")
	b, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return "", alertas, baixados, reaproveitados, err
	}
	tmp := manifestoPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return "", alertas, baixados, reaproveitados, err
	}
	if err := os.Rename(tmp, manifestoPath); err != nil {
		return "", alertas, baixados, reaproveitados, err
	}
	if _, err := documentos.LerManifesto(manifestoPath); err != nil {
		return "", alertas, baixados, reaproveitados, fmt.Errorf("manifesto gerado inválido: %w", err)
	}
	return manifestoPath, alertas, baixados, reaproveitados, nil
}
