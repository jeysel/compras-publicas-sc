package mensal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/portal"
)

// ArquivoRegistroPortal fica na pasta da execução: uma linha JSON por pedido
// feito ao portal, por item reaproveitado sem pedido e por arquivo de contratos lido.
const ArquivoRegistroPortal = "pedidos-portal.jsonl"

// Tipos de linha do registro.
const (
	RegistroPedido        = "pedido"
	RegistroReaproveitado = "reaproveitado"
	RegistroInformado     = "informado" // arquivo dado por quem rodou, sem pedido
	RegistroArquivo       = "arquivo"
)

// LinhaRegistroPortal é o que de fato aconteceu, com a hora. Não leva trecho de resposta.
type LinhaRegistroPortal struct {
	Tipo      string      `json:"tipo"`
	Hora      string      `json:"hora"`
	Item      string      `json:"item,omitempty"` // contratos, classificacao, fichas ou documentos
	Endereco  string      `json:"endereco,omitempty"`
	Resultado string      `json:"resultado,omitempty"`
	Bytes     int64       `json:"bytes,omitempty"`
	SHA256    string      `json:"sha256,omitempty"`
	Detalhe   string      `json:"detalhe,omitempty"`
	Arquivo   *RetratoCSV `json:"arquivo,omitempty"`
}

// RetratoCSV descreve um arquivo de contratos já validado.
type RetratoCSV struct {
	Qual             string `json:"qual"` // novo ou anterior
	Bytes            int64  `json:"bytes"`
	SHA256           string `json:"sha256"`
	Linhas           int    `json:"linhas"`
	Contratos        int    `json:"contratos"`
	InclusaoRecente  string `json:"inclusao_recente"`
	AssinaturaAteDia string `json:"assinatura_ate_o_dia"` // a mais recente até o dia do download
	AssinaturaMaxima string `json:"assinatura_maxima"`    // pode ser futura
}

// RegistroPortal acrescenta linhas ao arquivo. O primeiro erro de gravação fica
// guardado: sem o registro inteiro, o comprovante da execução não seria verdadeiro.
type RegistroPortal struct {
	mu   sync.Mutex
	f    *os.File
	erro error
}

// AbrirRegistroPortal abre o registro da pasta; uma retomada continua o mesmo arquivo.
func AbrirRegistroPortal(pasta string) (*RegistroPortal, error) {
	f, err := os.OpenFile(filepath.Join(pasta, ArquivoRegistroPortal), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir o registro de pedidos ao portal: %w", err)
	}
	return &RegistroPortal{f: f}, nil
}

// Anotar grava uma linha com a hora de agora.
func (r *RegistroPortal) Anotar(l LinhaRegistroPortal) {
	r.mu.Lock()
	defer r.mu.Unlock()
	l.Hora = time.Now().Format(time.RFC3339)
	b, err := json.Marshal(l)
	if err == nil {
		_, err = r.f.Write(append(b, '\n'))
	}
	if err != nil && r.erro == nil {
		r.erro = fmt.Errorf("erro ao gravar o registro de pedidos ao portal: %w", err)
	}
}

// Pedidos devolve a função que o cliente do portal chama a cada pedido do item.
func (r *RegistroPortal) Pedidos(item string) func(portal.Pedido) {
	return func(p portal.Pedido) {
		r.Anotar(LinhaRegistroPortal{Tipo: RegistroPedido, Item: item, Endereco: p.Endereco,
			Resultado: p.Resultado, Bytes: p.Bytes, SHA256: p.SHA256})
	}
}

// Erro devolve a primeira falha de gravação.
func (r *RegistroPortal) Erro() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.erro
}

// Fechar fecha o arquivo.
func (r *RegistroPortal) Fechar() { _ = r.f.Close() }
