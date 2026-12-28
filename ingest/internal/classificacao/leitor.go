// Package classificacao lê, na lista de contratos do portal de transparência, o
// código da classificação oficial de cada contrato do SIGEF (spec 056).
//
// A resposta da lista traz nome de fiscal e de credor. Ela é lida em memória e
// descartada: nem o arquivo, nem os logs, nem as mensagens de erro levam trecho
// dela. Só ficam a chave do contrato, o código e a data da leitura.
package classificacao

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	tentativasPorPedido = 3
	leiturasPorMes      = 3
	maximoDaResposta    = 32 << 20
	formatoDoMes        = "2006-01"
)

// ErrParar indica que a fonte recusou o acesso ou pediu verificação humana. A
// leitura inteira para e não tenta de novo.
var ErrParar = errors.New("a fonte recusou o acesso ou pediu verificação humana")

// ErrFormato indica resposta fora do formato conhecido.
var ErrFormato = errors.New("resposta em formato inesperado")

var errNaoBate = errors.New("contratos únicos diferentes do total informado")

// Leitor faz um pedido por vez e espera Pausa depois de cada resposta.
type Leitor struct {
	Base   string // endereço da API, sem barra no fim
	Agente string
	Pasta  string // um CSV por mês; arquivo pronto é mês conferido
	Pausa  time.Duration
	HTTP   *http.Client
	Log    *slog.Logger
	Agora  func() time.Time
}

// Contrato é tudo o que se guarda de cada linha da lista.
type Contrato struct {
	UnidadeGestora, Gestao, Numero, Codigo string
}

type chave struct{ ug, gestao, numero string }

// Resumo diz o que aconteceu em cada mês do período pedido.
type Resumo struct {
	Lidos, JaProntos, Pendentes []string
	Contratos, SemCodigo        int
}

// texto aceita os códigos como texto, número ou nulo.
type texto string

func (t *texto) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*t = ""
		return nil
	}
	var s string
	if json.Unmarshal(b, &s) == nil {
		*t = texto(strings.TrimSpace(s))
		return nil
	}
	var n json.Number
	if json.Unmarshal(b, &n) == nil {
		*t = texto(n.String())
		return nil
	}
	return ErrFormato
}

type resposta struct {
	Lista *struct {
		Pagina *int `json:"current_page"`
		Ultima *int `json:"last_page"`
		Total  *int `json:"total"`
		Linhas []struct {
			UnidadeGestora texto  `json:"cdunidadegestora"`
			Gestao         texto  `json:"cdgestao"`
			Numero         texto  `json:"nucontrato"`
			Codigo         *texto `json:"cdcontratoclassificacao"`
		} `json:"data"`
	} `json:"lista"`
}

var (
	soDigitos      = regexp.MustCompile(`^[0-9]+$`)
	numeroValido   = regexp.MustCompile(`^[0-9A-Za-z./-]{1,30}$`)
	verificaHumano = regexp.MustCompile(`(?i)captcha|cf-chl|challenge|verifica[^ ]* humana`)
)

// LerPeriodo lê os meses de de até ate. Mês com arquivo pronto é pulado. Mês que
// não bate com o total depois de relido fica pendente, sem arquivo.
func (l *Leitor) LerPeriodo(ctx context.Context, de, ate time.Time) (Resumo, error) {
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

	for mes := de; !mes.After(ate); mes = mes.AddDate(0, 1, 0) {
		nome := mes.Format(formatoDoMes)
		if _, err := os.Stat(l.arquivo(nome)); err == nil {
			r.JaProntos = append(r.JaProntos, nome)
			continue
		}
		contratos, err := l.lerMesConferido(ctx, mes)
		if errors.Is(err, errNaoBate) {
			r.Pendentes = append(r.Pendentes, nome)
			continue
		}
		if err != nil {
			return r, fmt.Errorf("mês %s: %w", nome, err)
		}
		if err := l.gravar(nome, contratos); err != nil {
			return r, fmt.Errorf("mês %s: gravar: %w", nome, err)
		}
		r.Lidos = append(r.Lidos, nome)
		r.Contratos += len(contratos)
		for _, c := range contratos {
			if c.Codigo == "" {
				r.SemCodigo++
			}
		}
	}
	return r, nil
}

func (l *Leitor) arquivo(mes string) string { return filepath.Join(l.Pasta, mes+".csv") }

func (l *Leitor) lerMesConferido(ctx context.Context, mes time.Time) ([]Contrato, error) {
	for leitura := 1; leitura <= leiturasPorMes; leitura++ {
		contratos, linhas, total, err := l.lerMes(ctx, mes)
		if err != nil && !errors.Is(err, errNaoBate) {
			return nil, err
		}
		l.Log.Info("mês lido", "mes", mes.Format(formatoDoMes), "leitura", leitura,
			"total_informado", total, "linhas", linhas, "contratos_unicos", len(contratos), "bate", err == nil)
		if err == nil {
			return contratos, nil
		}
	}
	return nil, errNaoBate
}

// lerMes lê todas as páginas de um mês. Total que muda no meio da leitura ou
// contrato com dois códigos também contam como leitura que não bate.
func (l *Leitor) lerMes(ctx context.Context, mes time.Time) ([]Contrato, int, int, error) {
	vistos := map[chave]string{}
	linhas, total, ultima, estavel := 0, 0, 1, true
	for pagina := 1; pagina <= ultima; pagina++ {
		r, err := l.pagina(ctx, mes, pagina)
		if err != nil {
			return nil, linhas, total, fmt.Errorf("página %d: %w", pagina, err)
		}
		if pagina == 1 {
			total, ultima = *r.Lista.Total, *r.Lista.Ultima
		} else if *r.Lista.Total != total || *r.Lista.Ultima != ultima {
			estavel = false
			break
		}
		for _, x := range r.Lista.Linhas {
			linhas++
			k := chave{string(x.UnidadeGestora), string(x.Gestao), string(x.Numero)}
			if antes, ok := vistos[k]; ok && antes != string(*x.Codigo) {
				estavel = false
			}
			vistos[k] = string(*x.Codigo)
		}
	}
	contratos := make([]Contrato, 0, len(vistos))
	for k, codigo := range vistos {
		contratos = append(contratos, Contrato{k.ug, k.gestao, k.numero, codigo})
	}
	sort.Slice(contratos, func(i, j int) bool {
		a, b := contratos[i], contratos[j]
		return a.UnidadeGestora+"|"+a.Gestao+"|"+a.Numero < b.UnidadeGestora+"|"+b.Gestao+"|"+b.Numero
	})
	if !estavel || len(contratos) != total {
		return contratos, linhas, total, errNaoBate
	}
	return contratos, linhas, total, nil
}

func (l *Leitor) endereco(mes time.Time, pagina int) string {
	q := url.Values{}
	q.Set("origem", "sigef")
	q.Set("dtiniciofiltro", mes.Format("2006-1-2"))
	q.Set("dtfimfiltro", mes.AddDate(0, 1, -1).Format("2006-1-2"))
	q.Set("page", strconv.Itoa(pagina))
	return l.Base + "/contratos?" + q.Encode()
}

// pagina tenta de novo, com espera crescente, só em falha de rede e 5xx.
func (l *Leitor) pagina(ctx context.Context, mes time.Time, pagina int) (*resposta, error) {
	var ultimo error
	for tentativa := 1; tentativa <= tentativasPorPedido; tentativa++ {
		if tentativa > 1 {
			if err := esperar(ctx, l.Pausa*time.Duration(5*(tentativa-1))); err != nil {
				return nil, err
			}
		}
		r, repetir, err := l.pedir(ctx, l.endereco(mes, pagina), pagina)
		if errEspera := esperar(ctx, l.Pausa); errEspera != nil {
			return nil, errEspera
		}
		if err == nil {
			return r, nil
		}
		if !repetir {
			return nil, err
		}
		ultimo = err
		l.Log.Warn("pedido falhou", "mes", mes.Format(formatoDoMes), "pagina", pagina, "tentativa", tentativa, "erro", err)
	}
	return nil, ultimo
}

func (l *Leitor) pedir(ctx context.Context, endereco string, pagina int) (r *resposta, repetir bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco, nil)
	if err != nil {
		return nil, false, errors.New("endereço inválido")
	}
	req.Header.Set("User-Agent", l.Agente)
	req.Header.Set("Accept", "application/json")

	// Redirecionamento não é seguido: costuma levar a login ou verificação.
	cliente := *l.HTTP
	cliente.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := cliente.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, false, ctx.Err()
		}
		return nil, true, errors.New("sem resposta da fonte")
	}
	defer resp.Body.Close()

	switch s := resp.StatusCode; {
	case s >= 500:
		// Página de verificação também chega como 503.
		inicio, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		if verificaHumano.Match(inicio) {
			return nil, false, fmt.Errorf("HTTP %d: %w", s, ErrParar)
		}
		return nil, true, fmt.Errorf("HTTP %d", s)
	case s != http.StatusOK:
		return nil, false, fmt.Errorf("HTTP %d: %w", s, ErrParar)
	}

	corpo, err := io.ReadAll(io.LimitReader(resp.Body, maximoDaResposta))
	if err != nil {
		if ctx.Err() != nil {
			return nil, false, ctx.Err()
		}
		return nil, true, errors.New("resposta interrompida")
	}
	if inicio := bytes.TrimSpace(corpo); len(inicio) == 0 || inicio[0] != '{' {
		return nil, false, fmt.Errorf("a resposta não é JSON: %w", ErrParar)
	}
	r = &resposta{}
	if json.Unmarshal(corpo, r) != nil || !r.valida(pagina) {
		return nil, false, ErrFormato
	}
	return r, false, nil
}

func (r *resposta) valida(pagina int) bool {
	li := r.Lista
	if li == nil || li.Pagina == nil || li.Ultima == nil || li.Total == nil || li.Linhas == nil || *li.Pagina != pagina {
		return false
	}
	for _, x := range li.Linhas {
		if !soDigitos.MatchString(string(x.UnidadeGestora)) || !soDigitos.MatchString(string(x.Gestao)) ||
			!numeroValido.MatchString(string(x.Numero)) ||
			x.Codigo == nil || (*x.Codigo != "" && !soDigitos.MatchString(string(*x.Codigo))) {
			return false
		}
	}
	return true
}

// gravar escreve em arquivo temporário e renomeia: mês pela metade nunca parece pronto.
func (l *Leitor) gravar(mes string, contratos []Contrato) error {
	tmp, err := os.CreateTemp(l.Pasta, ".parcial-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	w := csv.NewWriter(tmp)
	linhas := [][]string{{"cod_unidade_gestora", "cod_gestao", "nu_contrato", "cod_classificacao", "dt_leitura"}}
	data := l.Agora().Format(time.DateOnly)
	for _, c := range contratos {
		linhas = append(linhas, []string{c.UnidadeGestora, c.Gestao, c.Numero, c.Codigo, data})
	}
	if err := errors.Join(w.WriteAll(linhas), tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), l.arquivo(mes))
}

func esperar(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
