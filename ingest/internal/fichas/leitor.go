// Package fichas lê a ficha oficial de um contrato do SIGEF e calcula o valor na
// assinatura (spec 058).
//
// A ficha traz nome e CPF de fiscais e representantes. Ela é lida em memória e
// descartada: só ficam valores, datas, situação, a lista de alterações e o endereço do
// documento do contrato.
package fichas

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/portal"
)

// ErrFormato indica resposta fora do formato conhecido.
var ErrFormato = errors.New("ficha em formato inesperado")

// maximoSemFicha é quantas fichas vazias seguidas a leitura aceita antes de parar.
const maximoSemFicha = 3

// Chave identifica o contrato. O número se repete entre unidades gestoras.
type Chave struct {
	UnidadeGestora string `json:"ug"`
	Gestao         string `json:"gestao"`
	Numero         string `json:"numero"`
}

// Alteracao é uma linha da lista de alterações da ficha.
type Alteracao struct {
	Codigo   string   `json:"codigo"`
	Tipo     string   `json:"tipo"`
	Data     string   `json:"data"`
	Situacao string   `json:"situacao"`
	Item     string   `json:"item"`
	Valor    Centavos `json:"valor"`
	// Prorroga: a descrição da alteração ou do documento dela fala em prorrogação ou
	// renovação. A descrição não é guardada.
	Prorroga bool `json:"prorroga,omitempty"`
}

// Ficha é tudo o que se guarda de cada contrato.
type Ficha struct {
	Chave
	Lida       string      `json:"lida"`
	SemFicha   bool        `json:"sem_ficha,omitempty"`
	Original   Centavos    `json:"original"`
	Atual      Centavos    `json:"atual"`
	Situacao   string      `json:"situacao"`
	Documento  string      `json:"documento,omitempty"`
	Assinatura string      `json:"assinatura"`
	Inicio     string      `json:"inicio"`
	Fim        string      `json:"fim"`
	FimAtual   string      `json:"fim_atual"`
	Inclusao   string      `json:"inclusao"`
	Alteracoes []Alteracao `json:"alteracoes"`
	// Arquivos são os documentos do próprio contrato, sem os dos aditivos.
	Arquivos []string `json:"arquivos,omitempty"`
}

// texto aceita texto, número ou nulo.
type texto string

func (t *texto) UnmarshalJSON(b []byte) error {
	var s string
	var n json.Number
	switch {
	case string(b) == "null":
		*t = ""
	case json.Unmarshal(b, &s) == nil:
		*t = texto(strings.TrimSpace(s))
	case json.Unmarshal(b, &n) == nil:
		*t = texto(n.String())
	default:
		return ErrFormato
	}
	return nil
}

func (t texto) data() string {
	if len(t) < 10 {
		return ""
	}
	return string(t[:10])
}

type resposta struct {
	Contrato *struct {
		UG         texto `json:"cdunidadegestora"`
		Gestao     texto `json:"cdgestao"`
		Numero     texto `json:"nucontrato"`
		Original   texto `json:"vlcontratooriginal"`
		Atual      texto `json:"vlcontratooriginalatual"`
		Situacao   texto `json:"desituacaocontrato"`
		Documento  texto `json:"nudocumentolegal"`
		Assinatura texto `json:"dtassinatura"`
		Inicio     texto `json:"dtinivigencia"`
		Fim        texto `json:"dtfimvigencia"`
		FimAtual   texto `json:"dtfimvigenciaatual"`
		Inclusao   texto `json:"dtinclusao"`
	} `json:"contrato"`
	Alteracoes []struct {
		Codigo    texto `json:"cdalteracao"`
		Tipo      texto `json:"detipoalteracaocontratual"`
		Data      texto `json:"dtassinatura"`
		Situacao  texto `json:"desituacaoaltcontratual"`
		Item      texto `json:"tipoitemac"`
		Valor     texto `json:"vlalteracao"`
		Descricao texto `json:"nudocumentooriginal"`
	} `json:"contratoAlteracaoContratual"`
	Documentos []struct {
		Alteracao texto `json:"cdalteracao"`
		Tipo      texto `json:"detipoalteracaocontratual"`
		Descricao texto `json:"dearquivo"`
		Pasta     texto `json:"nmcaminho"`
		Arquivo   texto `json:"nmarquivo"`
	} `json:"contratoDocumento"`
}

var falaEmProrrogar = regexp.MustCompile(`(?i)prorrog|renova`)

// Leitor lê uma ficha por vez e acrescenta uma linha por contrato em fichas.jsonl.
// Contrato que já está lá não é pedido de novo.
type Leitor struct {
	portal.Cliente
	Base  string // endereço da API, sem barra no fim
	Pasta string
	Log   *slog.Logger
	Agora func() time.Time
}

// Resumo diz o que a leitura fez.
type Resumo struct{ Lidas, JaProntas, SemFicha int }

// Arquivo é onde ficam as fichas lidas.
const Arquivo = "fichas.jsonl"

// Ler lê as fichas da lista, na ordem.
func (l *Leitor) Ler(ctx context.Context, lista []Chave) (Resumo, error) {
	var r Resumo
	if err := os.MkdirAll(l.Pasta, 0o700); err != nil {
		return r, fmt.Errorf("criar a pasta de saída: %w", err)
	}
	trava, err := os.OpenFile(filepath.Join(l.Pasta, ".trava"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return r, fmt.Errorf("abrir a trava: %w", err)
	}
	defer trava.Close()
	if err := syscall.Flock(int(trava.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return r, errors.New("já há uma leitura em andamento nesta pasta")
	}

	caminho := filepath.Join(l.Pasta, Arquivo)
	prontas := map[Chave]bool{}
	if lidas, err := LerArquivo(caminho); err == nil {
		for _, f := range lidas {
			prontas[f.Chave] = true
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return r, err
	}
	saida, err := os.OpenFile(caminho, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return r, fmt.Errorf("abrir a saída: %w", err)
	}
	defer saida.Close()

	vazias := 0
	for i, k := range lista {
		if prontas[k] {
			r.JaProntas++
			continue
		}
		f, err := l.ficha(ctx, k)
		if err != nil {
			return r, fmt.Errorf("%s da unidade %s: %w", k.Numero, k.UnidadeGestora, err)
		}
		linha, err := json.Marshal(f)
		if err != nil {
			return r, err
		}
		if _, err := saida.Write(append(linha, '\n')); err != nil {
			return r, fmt.Errorf("gravar: %w", err)
		}
		prontas[k] = true
		r.Lidas++
		if vazias++; f.SemFicha {
			r.SemFicha++
			if vazias == maximoSemFicha {
				return r, fmt.Errorf("%d fichas vazias seguidas: %w", vazias, ErrFormato)
			}
		} else {
			vazias = 0
		}
		if r.Lidas%50 == 0 {
			l.Log.Info("fichas lidas", "lidas", r.Lidas, "posicao", i+1, "total", len(lista))
		}
	}
	return r, nil
}

func (l *Leitor) ficha(ctx context.Context, k Chave) (Ficha, error) {
	q := url.Values{}
	q.Set("unidadegestorafiltro[]", k.UnidadeGestora)
	q.Set("gestaofiltro[]", k.Gestao)
	q.Set("nucontratofiltro[]", k.Numero)
	corpo, err := l.JSON(ctx, l.Base+"/contratos/extratosigef?"+q.Encode(), l.Log.With("contrato", k.Numero))
	if err != nil {
		return Ficha{}, err
	}
	return interpretar(corpo, k, l.Agora().Format(time.DateOnly))
}

func interpretar(corpo []byte, k Chave, lida string) (Ficha, error) {
	var r resposta
	if json.Unmarshal(corpo, &r) != nil {
		return Ficha{}, ErrFormato
	}
	f := Ficha{Chave: k, Lida: lida}
	c := r.Contrato
	if c == nil || c.Numero == "" {
		f.SemFicha = true
		return f, nil
	}
	if string(c.Numero) != k.Numero || !mesmoCodigo(string(c.UG), k.UnidadeGestora) || !mesmoCodigo(string(c.Gestao), k.Gestao) {
		return Ficha{}, ErrFormato
	}
	var err1, err2 error
	f.Original, err1 = LerCentavos(string(c.Original))
	f.Atual, err2 = LerCentavos(string(c.Atual))
	if err1 != nil || err2 != nil {
		return Ficha{}, ErrFormato
	}
	f.Situacao, f.Documento = string(c.Situacao), string(c.Documento)
	f.Assinatura, f.Inicio, f.Inclusao = c.Assinatura.data(), c.Inicio.data(), c.Inclusao.data()
	f.Fim, f.FimAtual = c.Fim.data(), c.FimAtual.data()

	prorroga := map[string]bool{}
	for _, d := range r.Documentos {
		if d.Alteracao != "0" && d.Alteracao != "" {
			prorroga[string(d.Alteracao)] = prorroga[string(d.Alteracao)] || falaEmProrrogar.MatchString(string(d.Descricao))
		} else if d.Tipo == "Contrato" {
			f.Arquivos = append(f.Arquivos, string(d.Pasta)+"/"+string(d.Arquivo))
		}
	}
	for _, a := range r.Alteracoes {
		v, err := LerCentavos(string(a.Valor))
		if err != nil {
			return Ficha{}, ErrFormato
		}
		f.Alteracoes = append(f.Alteracoes, Alteracao{
			Codigo: string(a.Codigo), Tipo: string(a.Tipo), Data: a.Data.data(), Situacao: string(a.Situacao),
			Item: string(a.Item), Valor: v,
			Prorroga: prorroga[string(a.Codigo)] || falaEmProrrogar.MatchString(string(a.Descricao)),
		})
	}
	return f, nil
}

func mesmoCodigo(a, b string) bool { return strings.TrimLeft(a, "0") == strings.TrimLeft(b, "0") }

// LerArquivo lê as fichas já guardadas.
func LerArquivo(caminho string) ([]Ficha, error) {
	arq, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer arq.Close()
	var out []Ficha
	r := bufio.NewReader(arq)
	for n := 1; ; n++ {
		linha, err := r.ReadBytes('\n')
		if len(linha) > 0 {
			var f Ficha
			if json.Unmarshal(linha, &f) != nil {
				return nil, fmt.Errorf("%s: linha %d fora do formato", filepath.Base(caminho), n)
			}
			out = append(out, f)
		}
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// LerLista lê o CSV com cod_unidade_gestora, cod_gestao e nu_contrato.
func LerLista(caminho string) ([]Chave, error) {
	arq, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer arq.Close()
	linhas, err := csv.NewReader(arq).ReadAll()
	if err != nil {
		return nil, err
	}
	var out []Chave
	for i, x := range linhas {
		if i == 0 && x[0] == "cod_unidade_gestora" {
			continue
		}
		if len(x) < 3 || !soDigitos.MatchString(x[0]) || !soDigitos.MatchString(x[1]) || !numeroSIGEF.MatchString(x[2]) {
			return nil, fmt.Errorf("lista: linha %d fora do formato", i+1)
		}
		out = append(out, Chave{x[0], x[1], x[2]})
	}
	return out, nil
}

var (
	soDigitos   = regexp.MustCompile(`^[0-9]+$`)
	numeroSIGEF = regexp.MustCompile(`^[0-9]{4}CT[0-9]+$`)
)
