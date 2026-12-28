// Package documentos lê os arquivos de empenho e de pagamento e soma o que tem
// número de contrato (spec 055).
//
// Os arquivos trazem nome e documento do credor, histórico e observação. Nada
// disso sai daqui: o documento do credor só é comparado em memória com o do
// contratado, e as mensagens de erro não levam trecho de linha.
package documentos

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

const (
	Empenho   = "empenho"
	Pagamento = "pagamento"
)

// Manifesto lista os arquivos já baixados e validados.
type Manifesto struct {
	Arquivos []Arquivo `json:"arquivos"`
}

// Arquivo é o arquivo original de um mês, baixado do portal. Tamanho e SHA256 são do conteúdo sem compressão.
type Arquivo struct {
	Caminho   string    `json:"caminho"` // relativo ao manifesto, ou absoluto
	Etapa     string    `json:"etapa"`
	Mes       string    `json:"mes"` // AAAA-MM
	URL       string    `json:"url"`
	BaixadoEm time.Time `json:"baixado_em"`
	Tamanho   int64     `json:"tamanho"`
	SHA256    string    `json:"sha256"`
	Completo  bool      `json:"completo"` // falso quando o mês ainda não tinha terminado
	Reparo    *Reparo   `json:"reparo,omitempty"`
}

// Reparo troca registros malformados do original pelas linhas reconstituídas. O
// arquivo não muda. Registros são contados a partir de 1, sem o cabeçalho.
type Reparo struct {
	Motivo    string     `json:"motivo"`
	Registros []int      `json:"registros"`
	Linhas    [][]string `json:"linhas"`
}

var hashValido = regexp.MustCompile(`^[0-9a-f]{64}$`)

// LerManifesto valida o manifesto inteiro antes de qualquer carga. O mesmo mês
// em dois arquivos da mesma etapa é erro.
func LerManifesto(caminho string) (*Manifesto, error) {
	b, err := os.ReadFile(caminho)
	if err != nil {
		return nil, fmt.Errorf("ler o manifesto: %w", err)
	}
	var m Manifesto
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("manifesto inválido: %w", err)
	}
	if len(m.Arquivos) == 0 {
		return nil, errors.New("manifesto sem arquivos")
	}
	vistos := map[string]string{}
	for i := range m.Arquivos {
		a := &m.Arquivos[i]
		if err := a.valida(); err != nil {
			return nil, fmt.Errorf("manifesto, %s: %w", filepath.Base(a.Caminho), err)
		}
		k := a.Etapa + " " + a.Mes
		if outro, ok := vistos[k]; ok {
			return nil, fmt.Errorf("manifesto: %s está em dois arquivos, %s e %s", k, outro, filepath.Base(a.Caminho))
		}
		vistos[k] = filepath.Base(a.Caminho)
		if !filepath.IsAbs(a.Caminho) {
			a.Caminho = filepath.Join(filepath.Dir(caminho), a.Caminho)
		}
	}
	return &m, nil
}

func (a *Arquivo) valida() error {
	if a.Caminho == "" || a.URL == "" || a.BaixadoEm.IsZero() || a.Tamanho <= 0 || !hashValido.MatchString(a.SHA256) {
		return errors.New("faltam caminho, endereço, data, tamanho ou hash")
	}
	if a.Etapa != Empenho && a.Etapa != Pagamento {
		return fmt.Errorf("etapa desconhecida: %q", a.Etapa)
	}
	if _, err := time.Parse("2006-01", a.Mes); err != nil {
		return errors.New("mês inválido")
	}
	if a.Reparo != nil && (a.Reparo.Motivo == "" || len(a.Reparo.Registros) == 0 || len(a.Reparo.Linhas) == 0) {
		return errors.New("reparo sem motivo, registros ou linhas")
	}
	return nil
}
