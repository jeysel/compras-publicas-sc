//go:build integration

package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jeysel/compras-publicas-sc/api/internal/config"
	"github.com/jeysel/compras-publicas-sc/api/internal/db"
	"github.com/jeysel/compras-publicas-sc/api/internal/site"
	"github.com/jeysel/compras-publicas-sc/api/internal/sqlc"
)

// Spec 072: as páginas de órgão, ramo e ano saem prontas do servidor, com os números da API.

// paginasX acrescenta a empresaX o ramo e as tabelas por ano, para as três páginas terem todas as seções.
func paginasX(n int) []string {
	const ramo = `Ramo & <i>X</i>`
	total := float64(n*(n+1)/2*1000) + float64(n)/100
	return append(empresaX(n),
		fmt.Sprintf(`update marts.mart_orgao set qt_contratos = %d, vl_original = %.2f, dt_primeiro_contrato = '2024-02-01', dt_ultimo_contrato = '2024-02-01'
where cod_unidade_gestora = 'X1'`, n, total),
		fmt.Sprintf(`insert into marts.mart_ramo (ramo, slug_ramo, dt_primeiro_contrato, dt_ultimo_contrato, qt_registros, qt_contratos, vl_original)
values ('%s', 'ramo-x', '2024-02-01', '2024-02-01', %[2]d, %[2]d, %.2[3]f)`, ramo, n, total),
		`insert into marts.mart_orgao_assinado_pago_ano (cod_unidade_gestora, ano, qt_contratos, vl_bens_e_servicos, vl_obras, qt_em_vigencia, vl_pago, fl_incompleto)
values ('X1', 2024, 3, 77.77, 0, 1, null, false)`,
		`insert into marts.mart_orgao_forma_contratacao (cod_unidade_gestora, ano, forma_contratacao, slug_forma_contratacao, qt_contratos, vl_original)
values ('X1', 2024, 'Pregão', 'pregao', 1, 100)`,
		`insert into marts.mart_ramo_forma_contratacao (slug_ramo, ano, forma_contratacao, slug_forma_contratacao, qt_contratos, vl_original)
values ('ramo-x', 2024, 'Pregão', 'pregao', 1, 100)`,
		// No topo do ano, para o resumo de /anos/2024 citar os três.
		`insert into marts.mart_orgao_ano (cod_unidade_gestora, ano, fl_incompleto, qt_contratos, vl_original) values ('X1', 2024, false, 1, 9e12)`,
		`insert into marts.mart_fornecedor_ano (cod_fornecedor, ano, fl_incompleto, qt_contratos, vl_original) values ('99999999', 2024, false, 1, 9e12)`,
		fmt.Sprintf(`insert into marts.mart_ramo_ano (ramo, slug_ramo, ano, fl_incompleto, qt_contratos, vl_original) values ('%s', 'ramo-x', 2024, false, 1, 9e12)`, ramo),
	)
}

var paginas072 = []string{"/orgaos/orgao-x", "/ramos/ramo-x", "/anos/2024"}

// temTudo confere textos no que se lê e endereços no HTML.
func temTudo(t *testing.T, pagina, corpo string, textos, links []string) {
	t.Helper()
	lido := textoDe(corpo)
	for _, x := range textos {
		if !strings.Contains(lido, x) {
			t.Errorf("%s sem o texto %q", pagina, x)
		}
	}
	for _, x := range links {
		if !strings.Contains(corpo, `href="`+x+`"`) {
			t.Errorf("%s sem link para %s", pagina, x)
		}
	}
}

func TestIntegrationPaginasProntasNoServidor(t *testing.T) {
	h, _ := servidor(t, paginasX(11)...)
	corpos := map[string]string{}
	for _, p := range paginas072 {
		rec := pedir(t, h, p)
		corpo := rec.Body.String()
		if rec.Code != http.StatusOK || strings.Contains(corpo, "<noscript>") || strings.Contains(corpo, "data-dados") || strings.Contains(corpo, `as="fetch"`) {
			t.Fatalf("%s = %d, com <noscript> ou pedido à API", p, rec.Code)
		}
		if strings.Contains(corpo, "<i>X") || strings.Contains(corpo, "Órgão <X>") || strings.Contains(corpo, "<b>D") {
			t.Errorf("%s: nome sem escape no HTML", p)
		}
		corpos[p] = corpo
	}

	const resumoX = "11 contratos, assinados em 2024. Somam R$ 66.000,11, pelo valor na assinatura."
	o := ler[site.OrgaoResumo](t, h, "/api/v1/orgaos/orgao-x/resumo")
	corpo := corpos["/orgaos/orgao-x"]
	temTudo(t, "órgão", corpo, []string{"Órgão <X> tem " + resumoX, "A empresa contratada é " + o.Fornecedores[0].Nome, "O ramo é " + o.Ramos[0].Nome, "O último contrato foi assinado em 01/02/2024."},
		[]string{"/fornecedores/99999999", "/ramos/ramo-x", "/anos/2024", "/contratos?orgao=orgao-x&amp;forma=pregao", o.Maior.Href, "/contratos?orgao=orgao-x"})
	if s := secao(corpo, "recentes"); strings.Count(s, "<tr><td") != len(o.Recentes) || len(o.Recentes) != site.ContratosRecentes || !strings.Contains(s, "<caption>Os 10 contratos assinados por último</caption>") {
		t.Errorf("recentes do órgão: %d linhas, a API tem %d", strings.Count(s, "<tr><td"), len(o.Recentes))
	}
	if !strings.Contains(secao(corpo, "por-ano"), ">"+reaisBR(o.PorAno[0].Bens)+"<") {
		t.Error("tabela por ano do órgão sem o número da API")
	}

	r := ler[site.RamoPagina](t, h, "/api/v1/ramos/ramo-x/resumo")
	corpo = corpos["/ramos/ramo-x"]
	temTudo(t, "ramo", corpo, []string{r.Nome + " reúne 11 contratos do Governo de Santa Catarina, assinados em 2024. Somam R$ 66.000,11", "O órgão comprador é Órgão <X>", "A empresa contratada é " + r.Fornecedores[0].Nome},
		[]string{"/orgaos/orgao-x", "/fornecedores/99999999", "/anos/2024", "/contratos?ramo=ramo-x&amp;forma=pregao", "/contratos?ramo=ramo-x"})

	a := ler[site.AnoResumo](t, h, "/api/v1/anos/2024/resumo")
	total := a.Grupos[len(a.Grupos)-1]
	temTudo(t, "ano", corpos["/anos/2024"], []string{
		fmt.Sprintf("Em 2024, o Governo de Santa Catarina assinou %d contratos. Somam R$ %s, pelo valor na assinatura.", total.Contratos, reaisBR(total.Contratado)),
		"Os órgãos com maior valor são Órgão <X>", "As empresas com maior valor são " + a.Fornecedores[0].Nome, "Os ramos com maior valor são " + a.Ramos[0].Nome,
	}, []string{"/orgaos/orgao-x", "/fornecedores/99999999", "/ramos/ramo-x", "/contratos?ano=2024"})
	if len(a.Orgaos) > 3 || len(a.Fornecedores) > 3 || len(a.Ramos) > 3 {
		t.Errorf("principais do ano acima de 3: %d, %d, %d", len(a.Orgaos), len(a.Fornecedores), len(a.Ramos))
	}
	temTudo(t, "fornecedor", pedir(t, h, paginaX).Body.String(), []string{"O ramo é " + o.Ramos[0].Nome}, []string{"/ramos/ramo-x", "/anos/2024"})
}

func TestIntegrationLegendaDosRecentesDoOrgao(t *testing.T) {
	for n, legenda := range map[int]string{1: "1 contrato", 10: "Os 10 contratos, do mais recente ao mais antigo", 11: "Os 10 contratos assinados por último"} {
		t.Run(fmt.Sprint(n, " contratos"), func(t *testing.T) {
			h, _ := servidor(t, paginasX(n)...)
			if s := secao(pedir(t, h, "/orgaos/orgao-x").Body.String(), "recentes"); !strings.Contains(s, "<caption>"+legenda+"</caption>") {
				t.Errorf("com %d contratos, falta a legenda %q", n, legenda)
			}
		})
	}
}

func TestIntegrationPaginasComConsultaEmErro(t *testing.T) {
	qual, feitas := 0, 0
	h, _ := servidorSobre(t, func(b sqlc.DBTX) sqlc.DBTX { return falhaNa{b, &qual, &feitas} }, paginasX(11)...)
	for _, p := range paginas072 {
		qual, feitas = 0, 0
		if rec := pedir(t, h, p); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "" {
			t.Fatalf("%s sem falha = %d", p, rec.Code)
		}
		total := feitas
		if total < 9 {
			t.Fatalf("%s: só %d consultas, o teste não cobre a página", p, total)
		}
		for qual = 1; qual <= total; qual++ {
			feitas = 0
			rec := pedir(t, h, p)
			corpo := rec.Body.String()
			if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Retry-After") != "60" {
				t.Errorf("%s, falha na consulta %d de %d = %d, %v", p, qual, total, rec.Code, rec.Header())
			}
			if strings.Contains(corpo, `id="corpo"`) || strings.Contains(corpo, "R$") || !strings.Contains(corpo, `content="noindex"`) {
				t.Errorf("%s, falha na consulta %d: o erro traz conteúdo da página", p, qual)
			}
		}
	}
}

func TestIntegrationPaginasSemCorteNaoViram404(t *testing.T) {
	h, _ := servidor(t, append(paginasX(1), `delete from marts.mart_corte`)...)
	for _, p := range paginas072 {
		if rec := pedir(t, h, p); rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s sem corte = %d, quero 503", p, rec.Code)
		}
		if rec := pedir(t, h, "/api/v1"+p+"/resumo"); rec.Code != http.StatusInternalServerError {
			t.Errorf("API de %s sem corte = %d, quero 500", p, rec.Code)
		}
	}
}

// Anos e ramos ficam em memória até a carga seguinte, que troca as tabelas. A data de corte que já
// estava guardada para as outras páginas não pode entrar na página nova.
func TestIntegrationPaginasGuardadasAteACarga(t *testing.T) {
	ctx := context.Background()
	pool, err := db.NewPool(ctx, config.Load())
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	executar := func(comandos ...string) {
		for _, sql := range comandos {
			if _, err := tx.Exec(ctx, sql); err != nil {
				t.Fatalf("%s: %v", sql, err)
			}
		}
	}
	executar(paginasX(1)...)
	nenhuma, feitas := 0, 0
	st := site.NewStore(falhaNa{tx, &nenhuma, &feitas}, time.Minute, nil)
	if _, err := st.Corte(ctx); err != nil {
		t.Fatal(err)
	}
	ler := func() (datas [2]string, consultas int) {
		feitas = 0
		ramo, err := st.RamoPagina(ctx, "ramo-x")
		if err != nil {
			t.Fatal(err)
		}
		ano, err := st.AnoResumo(ctx, ramo.Corte.Ano)
		if err != nil {
			t.Fatal(err)
		}
		return [2]string{ramo.Corte.Data, ano.Corte.Data}, feitas
	}
	antes, _ := ler()
	if de, n := ler(); de != antes || n != 2 {
		t.Errorf("segunda leitura = %v com %d consultas, quero %v com 2, as da versão da carga", de, n, antes)
	}
	executar(
		`create table marts.corte_novo as select * from marts.mart_corte`,
		`update marts.corte_novo set dt_corte = dt_corte - 1`,
		`drop table marts.mart_corte cascade`,
		`alter table marts.corte_novo rename to mart_corte`,
	)
	if depois, _ := ler(); depois[0] == antes[0] || depois[0] != depois[1] {
		t.Errorf("depois da carga = %v, antes era %v: a página ficou com os dados velhos", depois, antes)
	}
}
