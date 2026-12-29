package site

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
)

const (
	linhasDoCSV    = 50000
	csvSimultaneos = 3
	prazoCSV       = 90 * time.Second
	descargaCada   = 500
)

// filaCSV limita as exportações ao mesmo tempo: cada uma segura uma conexão do
// pool enquanto o arquivo desce.
var filaCSV = make(chan struct{}, csvSimultaneos)

type escritorCSV struct {
	w    *bufio.Writer
	erro error
}

// linha escreve no formato que o Excel em português abre direto: ponto e
// vírgula, vírgula decimal e BOM no começo do arquivo.
func (e *escritorCSV) linha(campos ...string) {
	for i, c := range campos {
		if i > 0 {
			e.texto(";")
		}
		e.texto(campoCSV(c))
	}
	e.texto("\r\n")
}

func (e *escritorCSV) texto(s string) {
	if e.erro == nil {
		_, e.erro = e.w.WriteString(s)
	}
}

func campoCSV(c string) string {
	c = strings.ReplaceAll(limparTexto(c), "\x00", "")
	// Planilha executa célula que começa com estes sinais; número negativo não.
	if c != "" && strings.ContainsRune("=+@-", rune(c[0])) && !numeroCSV(c) {
		c = "'" + c
	}
	if strings.ContainsAny(c, "\";") {
		return `"` + strings.ReplaceAll(c, `"`, `""`) + `"`
	}
	return c
}

func numeroCSV(c string) bool {
	return strings.Trim(c, "-0123456789,") == ""
}

func dinheiroCSV(v *string) string {
	if v == nil {
		return ""
	}
	return strings.Replace(*v, ".", ",", 1)
}

func respostaCSV(id, caminho, resumo string) huma.Operation {
	op := operacao(id, caminho, resumo)
	op.Responses = map[string]*huma.Response{"200": {
		Description: "Arquivo CSV em UTF-8, separado por ponto e vírgula",
		Content:     map[string]*huma.MediaType{"text/csv": {Schema: &huma.Schema{Type: "string"}}},
	}}
	return op
}

// transmitir abre a consulta antes do cabeçalho, para um erro virar 500 e não um
// arquivo cortado, e escreve linha a linha, sem juntar nada em memória.
func (s *Store) transmitir(nome string, abrir func(context.Context) (pgx.Rows, error), cabecalho []string, ler func(pgx.Rows, *escritorCSV) error) *huma.StreamResponse {
	return &huma.StreamResponse{Body: func(hc huma.Context) {
		ctx, cancel := context.WithTimeout(hc.Context(), prazoCSV)
		defer cancel()
		falhar := func(status int, msg string) {
			hc.SetHeader("Content-Type", "application/problem+json")
			hc.SetStatus(status)
			_, _ = fmt.Fprintf(hc.BodyWriter(), `{"status":%d,"detail":%q}`, status, msg)
		}
		select {
		case filaCSV <- struct{}{}:
			defer func() { <-filaCSV }()
		case <-ctx.Done():
			hc.SetHeader("Retry-After", "30")
			falhar(http.StatusServiceUnavailable, "muitas exportações ao mesmo tempo; tente em instantes")
			return
		}
		rows, err := abrir(ctx)
		if err != nil {
			s.logger.Error("falha ao abrir exportação", "erro", err)
			falhar(http.StatusInternalServerError, "não foi possível exportar agora")
			return
		}
		defer rows.Close()

		hc.SetHeader("Content-Type", "text/csv; charset=utf-8")
		hc.SetHeader("Content-Disposition", `attachment; filename="`+nome+`"`)
		saida := hc.BodyWriter()
		if w, ok := saida.(http.ResponseWriter); ok {
			// Sem prazo de escrita, quem para de ler seguraria a conexão do banco.
			rc := http.NewResponseController(w)
			_ = rc.SetWriteDeadline(time.Now().Add(prazoCSV))
			defer func() { _ = rc.SetWriteDeadline(time.Time{}) }()
		}
		e := &escritorCSV{w: bufio.NewWriterSize(saida, 32<<10)}
		e.texto("\uFEFF")
		e.linha(cabecalho...)
		for n := 1; rows.Next() && e.erro == nil; n++ {
			if err := ler(rows, e); err != nil {
				e.erro = err
				break
			}
			if n%descargaCada == 0 {
				e.descarregar(saida)
			}
		}
		e.descarregar(saida)
		if err := errors.Join(e.erro, rows.Err()); err != nil && hc.Context().Err() == nil {
			s.logger.Error("exportação interrompida", "erro", err)
			// Fecha a conexão sem terminar o corpo: o navegador mostra a falha em
			// vez de guardar um arquivo cortado como se estivesse inteiro.
			panic(http.ErrAbortHandler)
		}
	}}
}

func (e *escritorCSV) descarregar(w io.Writer) {
	if e.erro == nil {
		e.erro = e.w.Flush()
	}
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func sufixoAno(ano int) string {
	if ano == 0 {
		return "todos-os-anos"
	}
	return fmt.Sprint(ano)
}

func (s *Store) registrarCSV(api huma.API) {
	huma.Register(api, respostaCSV("export_contratos", "/contratos.csv", "Exporta a lista de contratos, com os mesmos filtros e no máximo 50 mil linhas"),
		func(ctx context.Context, in *struct{ Recorte }) (*huma.StreamResponse, error) {
			corte, err := s.Corte(ctx)
			if err != nil {
				_, err = responder(s, "contratos.csv", 0, err)
				return nil, err
			}
			onde, args := in.onde()
			if buscaBloqueada(in.Q) {
				onde, args = "false", nil
			}
			cabecalho := []string{
				"numero", "orgao", "codigo_unidade_gestora", "fornecedor", "raiz_cnpj", "objeto", "ramo", "tipo", "situacao",
				"data_assinatura", "valor_original", "valor_atual", "diferenca", "limite_ata", "entra_na_soma", "motivo_fora_da_soma",
				"sistema", "link_oficial", "valor_na_soma", "origem_do_valor", "valor_pago", "pago_ate",
				"codigo_classificacao_oficial", "classificacao_oficial", "valor_na_assinatura", "equivalente_12_meses",
				"forma_contratacao", "data_fim",
			}
			sql := `select ` + strings.NewReplacer(
				"c.vl_original::float8", "c.vl_original::text",
				"c.vl_atual::float8", "c.vl_atual::text",
				"c.vl_conta::float8", "c.vl_conta::text",
				"c.vl_diferenca::float8", "c.vl_diferenca::text",
				"c.vl_limite_ata::float8", "c.vl_limite_ata::text",
				"coalesce(c.vl_assinatura, c.vl_original)::float8", "coalesce(c.vl_assinatura, c.vl_original)::text",
				"pago_c.vl_pago::float8", "pago_c.vl_pago::text",
			).Replace(colunasContrato) + `, coalesce(c.ds_situacao, ''), c.sistema_origem, ` + pagoNoCSV + `,
    coalesce(c.cod_classificacao, ''), coalesce(c.nm_classificacao, ''),
    case when c.fl_prazo_confirmado and not c.fl_valor_suspeito then c.vl_equivalente end::text,
    coalesce(c.forma_contratacao, '')
from (select * from marts.mart_contrato as c where ` + onde + ` order by ` + in.ordem() + ` limit ` + fmt.Sprint(linhasDoCSV) + `) as c` +
				juntasContrato + juntasPago + ` order by ` + in.ordem()
			nome := "contratos-sc_portal-transparencia-sc_corte-" + corte.Data + ".csv"
			return s.transmitir(nome, func(ctx context.Context) (pgx.Rows, error) { return s.pool.Query(ctx, sql, args...) },
				cabecalho, linhaContrato), nil
		})

	huma.Register(api, respostaCSV("export_orgaos", "/orgaos.csv", "Exporta a lista de órgãos de um ano, ou de todos"),
		func(ctx context.Context, in *struct {
			Ano   int  `query:"ano" minimum:"0" maximum:"2100"`
			Todos bool `query:"todos_os_anos"`
		}) (*huma.StreamResponse, error) {
			ano, err := s.anoPedido(ctx, in.Ano, in.Todos)
			if err != nil {
				_, err = responder(s, "orgaos.csv", 0, err)
				return nil, err
			}
			corte, err := s.Corte(ctx)
			if err != nil {
				_, err = responder(s, "orgaos.csv", 0, err)
				return nil, err
			}
			nome := "orgaos-sc_portal-transparencia-sc_" + sufixoAno(ano) + "_corte-" + corte.Data + ".csv"
			return s.transmitir(nome, func(ctx context.Context) (pgx.Rows, error) {
				return s.pool.Query(ctx, `select max(c.nm_orgao), coalesce(max(c.sigla_orgao), ''), c.cod_unidade_gestora, count(*),
    sum(c.vl_conta)::text, round((percentile_cont(0.5) within group (order by c.vl_conta))::numeric, 2)::text,
    max(c.vl_conta)::text
from marts.mart_contrato as c
where `+naSoma+` and ($1 = 0 or c.ano_assinatura = $1)
group by c.cod_unidade_gestora
order by sum(c.vl_conta) desc nulls last, c.cod_unidade_gestora`, ano)
			}, []string{"orgao", "sigla", "codigo_unidade_gestora", "contratos", "valor_na_soma", "contrato_tipico_mediana", "maior_contrato"},
				func(rows pgx.Rows, e *escritorCSV) error {
					var nome, sigla, cod string
					var qt int64
					var valor, mediana, maior *string
					if err := rows.Scan(&nome, &sigla, &cod, &qt, &valor, &mediana, &maior); err != nil {
						return err
					}
					e.linha(nome, sigla, cod, fmt.Sprint(qt), dinheiroCSV(valor), dinheiroCSV(mediana), dinheiroCSV(maior))
					return nil
				}), nil
		})

	huma.Register(api, respostaCSV("export_fornecedores", "/fornecedores.csv", "Exporta o ranking de empresas de um ano, ou de todos"),
		func(ctx context.Context, in *struct {
			Q     string `query:"q" maxLength:"100"`
			Ano   int    `query:"ano" minimum:"0" maximum:"2100"`
			Todos bool   `query:"todos_os_anos"`
		}) (*huma.StreamResponse, error) {
			ano, err := s.anoPedido(ctx, in.Ano, in.Todos)
			if err != nil {
				_, err = responder(s, "fornecedores.csv", 0, err)
				return nil, err
			}
			corte, err := s.Corte(ctx)
			if err != nil {
				_, err = responder(s, "fornecedores.csv", 0, err)
				return nil, err
			}
			cte, cond, args := s.sqlFornecedores(in.Q, ano)
			if buscaBloqueada(in.Q) {
				cte, _, args = s.sqlFornecedores("", ano)
				cond = "false"
			}
			sql := cte + ` select r.posicao, r.nm_fornecedor, coalesce(r.raiz_cnpj, ''), r.qt_contratos, r.qt_orgaos, r.vl_original::text
from r where ` + cond + ` order by r.posicao limit ` + fmt.Sprint(linhasDoCSV)
			nome := "fornecedores-sc_portal-transparencia-sc_" + sufixoAno(ano) + "_corte-" + corte.Data + ".csv"
			return s.transmitir(nome, func(ctx context.Context) (pgx.Rows, error) { return s.pool.Query(ctx, sql, args...) },
				[]string{"posicao", "fornecedor", "raiz_cnpj", "empresa_publica_estadual", "contratos", "orgaos", "valor_na_soma"},
				func(rows pgx.Rows, e *escritorCSV) error {
					var nome, raiz string
					var pos, qt, orgaos int64
					var valor *string
					if err := rows.Scan(&pos, &nome, &raiz, &qt, &orgaos, &valor); err != nil {
						return err
					}
					marca := "não"
					if _, ok := empresasEstaduais[raiz]; ok {
						marca = "sim"
					}
					e.linha(fmt.Sprint(pos), nome, raiz, marca, fmt.Sprint(qt), fmt.Sprint(orgaos), dinheiroCSV(valor))
					return nil
				}), nil
		})
}

func linhaContrato(rows pgx.Rows, e *escritorCSV) error {
	var (
		m                                                           marcas
		slugO, slugC, numero, ug, gestao, orgao, fornecedor, raiz   string
		objeto, ramo, slugRamo, tipo, assinatura, situacao, sistema string
		original, atual, diferenca, limite, conta                   *string
		origem, pagoAte, codigo, classificacao, fimEfetivo, forma   string
		pago, pagoLista                                             *string
		assinado, equivalente                                       *string
		pessoa, omitido, prorrogado                                 bool
	)
	if err := rows.Scan(&slugO, &slugC, &numero, &ug, &gestao, &orgao, &fornecedor, &raiz, &pessoa, &objeto, &ramo, &slugRamo,
		&tipo, &assinatura, &original, &atual, &diferenca, &limite, &conta, &origem,
		&m.codigo, &m.outroNumero, &m.outroOrgao, &m.outroSlug, &m.conferencia, &m.regra, &omitido, &assinado, &prorrogado,
		&fimEfetivo, &pagoLista,
		&situacao, &sistema, &pago, &pagoAte, &codigo, &classificacao, &equivalente, &forma); err != nil {
		return err
	}
	_ = pagoLista
	if pessoa {
		fornecedor, raiz = "Pessoa física", ""
	}
	entra, texto := "sim", ""
	if fora := m.motivo(); fora != nil {
		entra, texto = "não", fora.Texto
		conta, origem = nil, ""
	}
	link, _ := linkOficial(omitido, tipo, numero, ug, gestao)
	e.linha(numero, orgao, ug, fornecedor, raiz, objeto, ramo, tipo, situacao, assinatura,
		dinheiroCSV(original), dinheiroCSV(atual), dinheiroCSV(diferenca), dinheiroCSV(limite), entra, texto, sistema, link,
		dinheiroCSV(conta), origem, dinheiroCSV(pago), pagoAte, codigo, classificacao,
		dinheiroCSV(assinado), dinheiroCSV(equivalente), forma, fimEfetivo)
	return nil
}
