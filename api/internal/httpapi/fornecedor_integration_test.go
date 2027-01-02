//go:build integration

package httpapi

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/api/internal/site"
	"github.com/jeysel/compras-publicas-sc/api/internal/sqlc"
)

// Spec 070: a página da empresa sai pronta do servidor, com os números da API.

const paginaX = "/fornecedores/99999999"

// empresaX tem n contratos na soma, de R$ 1.000,01 a R$ n.000,01, no órgão X, e um nome que quebraria o HTML.
func empresaX(n int) []string {
	total := float64(n*(n+1)/2*1000) + float64(n)/100
	out := []string{
		`insert into marts.mart_orgao (cod_unidade_gestora, nm_orgao, nm_orgao_lista, slug_orgao, fl_ativo, qt_contratos, vl_original, qt_registros)
values ('X1', 'Órgão X', 'Órgão <X>', 'orgao-x', true, 1, 100, 1)`,
		fmt.Sprintf(`insert into marts.mart_fornecedor (cod_fornecedor, raiz_cnpj, nm_fornecedor, qt_registros, qt_estabelecimentos, qt_contratos, vl_original, qt_orgaos, dt_primeira_assinatura)
values ('99999999', '99999999', 'Silva & "Filhos" <b>D''Ávila</b>', %[1]d, 1, %[1]d, %.2[2]f, 1, '2024-02-01')`, n, total),
		fmt.Sprintf(`insert into marts.mart_fornecedor_assinado_pago_ano (cod_fornecedor, ano, qt_contratos, vl_bens_e_servicos, vl_obras, qt_em_vigencia, vl_pago, fl_incompleto)
values ('99999999', 2024, %d, %.2f, 0, 1, null, false), ('99999999', 2025, 0, 0, 0, 1, 7.5, false)`, n, total),
	}
	for i := 1; i <= n; i++ {
		out = append(out, contratoTeste(fmt.Sprintf("X-%02d", i), "vl_original, vl_atual", fmt.Sprintf("%d000.01, %d000.01", i, i)))
	}
	return out
}

var marca = regexp.MustCompile(`<[^>]*>`)

// textoDe devolve o que se lê de um trecho do HTML, sem as marcas.
func textoDe(s string) string {
	s = html.UnescapeString(marca.ReplaceAllString(s, " "))
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "\u00a0", " ")), " ")
}

func secao(corpo, id string) string {
	_, s, _ := strings.Cut(corpo, `id="`+id+`"`)
	s, _, _ = strings.Cut(s, "</section>")
	return s
}

func reaisBR(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	inteiro, cents := s[:len(s)-3], s[len(s)-2:]
	for i := len(inteiro) - 3; i > 0; i -= 3 {
		inteiro = inteiro[:i] + "." + inteiro[i:]
	}
	return inteiro + "," + cents
}

func TestIntegrationFornecedorProntoNoServidor(t *testing.T) {
	legendas := map[int]string{
		1: "1 contrato", 9: "Os 9 contratos, do mais recente ao mais antigo", 10: "Os 10 contratos, do mais recente ao mais antigo",
		11: "Os 10 contratos assinados por último", 30: "Os 10 contratos assinados por último",
	}
	for n, legenda := range legendas {
		t.Run(fmt.Sprint(n, " contratos"), func(t *testing.T) {
			h, _ := servidor(t, empresaX(n)...)
			rec := pedir(t, h, paginaX)
			corpo := rec.Body.String()
			if rec.Code != http.StatusOK || strings.Contains(corpo, "<noscript>") || strings.Contains(corpo, "data-dados") {
				t.Fatalf("página = %d, com <noscript> ou pedido à API", rec.Code)
			}
			if strings.Contains(corpo, "<b>D'") || strings.Contains(corpo, "<b>D&#39;") || strings.Contains(corpo, "Órgão <X>") {
				t.Error("nome sem escape no HTML")
			}
			d := ler[site.FornecedorResumo](t, h, "/api/v1"+paginaX+"/resumo")
			resumo, _, _ := strings.Cut(strings.SplitN(corpo, `id="resumo">`, 2)[1], "</p>")
			quantos := fmt.Sprintf("tem %d contratos com 1 órgão", d.Contratos)
			if n == 1 {
				quantos = "tem 1 contrato com 1 órgão"
			}
			for _, quero := range []string{d.Nome, quantos, "em 2024", "R$ " + reaisBR(d.Valor)} {
				if !strings.Contains(textoDe(resumo), quero) {
					t.Errorf("resumo sem %q: %s", quero, textoDe(resumo))
				}
			}
			porAno := secao(corpo, "por-ano")
			if !strings.Contains(porAno, "<caption") || !strings.Contains(porAno, `<th scope="col"`) {
				t.Error("tabela por ano sem caption ou scope")
			}
			for _, a := range d.PorAno {
				if a.Contratos > 0 && !strings.Contains(porAno, fmt.Sprintf(`<th scope="row"><a href="/anos/%[1]d">%[1]d</a></th><td class="valor">%[2]s<`, a.Ano, reaisBR(a.Bens+a.Obras))) {
					t.Errorf("tabela por ano sem %d com %s", a.Ano, reaisBR(a.Bens+a.Obras))
				}
			}
			for _, o := range d.Orgaos {
				if s := secao(corpo, "orgaos"); !strings.Contains(s, `href="/orgaos/`+o.Slug+`"`) || !strings.Contains(textoDe(s), o.Nome) {
					t.Errorf("órgão %s sem nome ou link", o.Nome)
				}
			}
			for id, itens := range map[string][]site.Contrato{"maiores": d.Maiores, "recentes": d.Recentes} {
				s := secao(corpo, id)
				if strings.Count(s, "<tr><td") != len(itens) {
					t.Errorf("%s = %d linhas, a API tem %d", id, strings.Count(s, "<tr><td"), len(itens))
				}
				for _, c := range itens {
					if !strings.Contains(s, `href="`+c.Href+`"`) {
						t.Errorf("%s sem link para %s", id, c.Href)
					}
				}
			}
			if !strings.Contains(secao(corpo, "recentes"), "<caption>"+legenda+"</caption>") {
				t.Errorf("com %d contratos, falta a legenda %q", n, legenda)
			}
			if len(d.Recentes) != min(n, site.ContratosRecentes) {
				t.Errorf("recentes na API = %d", len(d.Recentes))
			}
			if acima := n > site.ContratosRecentes; acima != (len(d.Maiores) == 5) || acima != strings.Contains(corpo, `id="maiores"`) {
				t.Errorf("com %d contratos, maiores = %d", n, len(d.Maiores))
			} else if acima && (*d.Maiores[0].ValorNaSoma != float64(n)*1000+0.01 || *d.Maiores[4].ValorNaSoma != float64(n-4)*1000+0.01) {
				t.Errorf("maiores fora de ordem: %v", *d.Maiores[0].ValorNaSoma)
			}
		})
	}
}

// falhaNa derruba a consulta de número `qual`, contada a partir de 1.
type falhaNa struct {
	sqlc.DBTX
	qual, feitas *int
}

var errBanco = errors.New("banco fora do ar")

type linhaComErro struct{}

func (linhaComErro) Scan(...any) error { return errBanco }

func (f falhaNa) cai() bool {
	*f.feitas++
	return *f.feitas == *f.qual
}

func (f falhaNa) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if f.cai() {
		return nil, errBanco
	}
	return f.DBTX.Query(ctx, sql, args...)
}

func (f falhaNa) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if f.cai() {
		return linhaComErro{}
	}
	return f.DBTX.QueryRow(ctx, sql, args...)
}

func TestIntegrationFornecedorComConsultaEmErro(t *testing.T) {
	qual, feitas := 0, 0
	h, _ := servidorSobre(t, func(b sqlc.DBTX) sqlc.DBTX { return falhaNa{b, &qual, &feitas} }, empresaX(site.ContratosRecentes+1)...)
	if rec := pedir(t, h, paginaX); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "" {
		t.Fatalf("sem falha = %d", rec.Code)
	}
	total := feitas
	if total < 10 {
		t.Fatalf("só %d consultas: o teste não cobre a página", total)
	}
	for qual = 1; qual <= total; qual++ {
		feitas = 0
		rec := pedir(t, h, paginaX)
		corpo := rec.Body.String()
		if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Retry-After") != "60" {
			t.Errorf("falha na consulta %d de %d = %d, %v", qual, total, rec.Code, rec.Header())
		}
		if strings.Contains(corpo, `id="corpo"`) || strings.Contains(corpo, "R$") || !strings.Contains(corpo, `content="noindex"`) {
			t.Errorf("falha na consulta %d: o erro traz conteúdo da empresa", qual)
		}
	}
}

func TestIntegrationFornecedorSemCorteNaoVira404(t *testing.T) {
	h, _ := servidor(t, append(empresaX(1), `delete from marts.mart_corte`)...)
	if rec := pedir(t, h, paginaX); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("página sem corte = %d, quero 503", rec.Code)
	}
	if rec := pedir(t, h, "/api/v1"+paginaX+"/resumo"); rec.Code != http.StatusInternalServerError {
		t.Errorf("API sem corte = %d, quero 500", rec.Code)
	}
}
