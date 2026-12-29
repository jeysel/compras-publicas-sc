// Package mensal implementa o fluxo da atualização mensal em um comando (spec 057).
package mensal

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/portal"
)

// URLContratos monta o endereço de download dos contratos (R14):
// início 01/01/2013 até 31/12 do segundo ano seguinte, com origem=todos (51 colunas).
func URLContratos(baseURL string, anoAtual int) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return fmt.Sprintf("%s/contratos/exportcsv?origem=todos&dtiniciofiltro=2013-01-01&dtfimfiltro=%d-12-31", base, anoAtual+2)
}

// MesesDocumentos retorna os meses AAAA-MM a baixar de empenhos e pagamentos (R15):
// - de abril a dezembro: ano corrente de janeiro ao mês atual;
// - de janeiro a março: também os 12 meses do ano anterior;
// - incluirAnoAnterior força a inclusão do ano anterior mesmo depois de março.
func MesesDocumentos(hoje time.Time, incluirAnoAnterior bool) []string {
	ano := hoje.Year()
	mes := int(hoje.Month())
	var meses []string
	if mes <= 3 || incluirAnoAnterior {
		for m := 1; m <= 12; m++ {
			meses = append(meses, fmt.Sprintf("%04d-%02d", ano-1, m))
		}
	}
	for m := 1; m <= mes; m++ {
		meses = append(meses, fmt.Sprintf("%04d-%02d", ano, m))
	}
	return meses
}

// EmJanelaEncerramentoContabil retorna true entre 20/12 e 15/01 (R16),
// período em que a contabilidade do Estado costuma estar fechada.
func EmJanelaEncerramentoContabil(hoje time.Time) bool {
	m, d := hoje.Month(), hoje.Day()
	return (m == time.December && d >= 20) || (m == time.January && d <= 15)
}

// HashArquivo calcula o SHA-256 hexadecimal de um arquivo em disco.
func HashArquivo(caminho string) (string, int64, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// BaixarContratos baixa o CSV completo de contratos para destPath com manifesto SHA-256.
// Se destPath e destPath+".sha256" já existirem e o hash bater, pula o download (R19).
func BaixarContratos(ctx context.Context, cliente portal.Cliente, baseURL, destPath string, anoAtual int, log *slog.Logger) (hashHex string, tamanho int64, reaproveitado bool, err error) {
	shaPath := destPath + ".sha256"
	if esperadoBytes, readErr := os.ReadFile(shaPath); readErr == nil {
		esperado := strings.Fields(string(esperadoBytes))
		if len(esperado) > 0 {
			if atual, tam, hashErr := HashArquivo(destPath); hashErr == nil && atual == esperado[0] {
				return atual, tam, true, nil
			}
		}
	}
	url := URLContratos(baseURL, anoAtual)
	hashHex, tamanho, err = cliente.Arquivo(ctx, url, destPath, log)
	if err != nil {
		return "", 0, false, err
	}
	if err := os.WriteFile(shaPath, []byte(hashHex+"\n"), 0o600); err != nil {
		return "", 0, false, fmt.Errorf("erro ao gravar manifesto SHA-256: %w", err)
	}
	return hashHex, tamanho, false, nil
}
