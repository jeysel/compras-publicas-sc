//go:build integration

package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jeysel/compras-publicas-sc/api/internal/config"
	"github.com/jeysel/compras-publicas-sc/api/internal/db"
	"github.com/jeysel/compras-publicas-sc/api/internal/sqlc"
	"github.com/jeysel/compras-publicas-sc/api/internal/webpages"
)

const base = "https://exemplo.test"

// servidor sobe o roteador inteiro sobre as tabelas criadas pelo dbt, dentro de
// uma transação que nunca é gravada. Os registros de teste entram por `preparo`.
func servidor(t *testing.T, preparo ...string) (http.Handler, *bytes.Buffer) {
	t.Helper()
	return servidorSobre(t, func(b sqlc.DBTX) sqlc.DBTX { return b }, preparo...)
}

// servidorSobre deixa o teste pôr algo entre o roteador e o banco.
func servidorSobre(t *testing.T, envolver func(sqlc.DBTX) sqlc.DBTX, preparo ...string) (http.Handler, *bytes.Buffer) {
	t.Helper()
	return servidorComMemoria(t, 0, envolver, preparo...)
}

// servidorComMemoria guarda os dados em memória por ttl, como em produção.
func servidorComMemoria(t *testing.T, ttl time.Duration, envolver func(sqlc.DBTX) sqlc.DBTX, preparo ...string) (http.Handler, *bytes.Buffer) {
	t.Helper()
	cfg := config.Load()
	dir := cfg.StaticDir
	if dir == "" {
		dir = "../../webembed/static"
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("diretório estático %s não encontrado: %v", dir, err)
	}
	renderer, err := webpages.New(dir, base)
	if err != nil {
		t.Fatalf("webpages.New: %v", err)
	}
	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg)
	if err != nil {
		t.Fatalf("db.NewPool: %v", err)
	}
	t.Cleanup(pool.Close)
	var log bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&log, nil))
	if len(preparo) == 0 {
		return NewRouter(envolver(pool), renderer, ttl, logger), &log
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	// Registro de teste conta pelo original, como quase todos, se não disser outra coisa.
	contaPeloOriginal := `update marts.mart_contrato set vl_conta = coalesce(vl_conta, vl_original), origem_valor = coalesce(origem_valor, 'original')
where origem_valor is null`
	for _, sql := range slices.Concat([]string{`set local lock_timeout = '5s'`}, preparo, []string{contaPeloOriginal}) {
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatalf("preparo: %v\n%s", err, sql)
		}
	}
	return NewRouter(envolver(tx), renderer, ttl, logger), &log
}

func pedir(t *testing.T, h http.Handler, caminho string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, caminho, nil))
	return rec
}

func ler[T any](t *testing.T, h http.Handler, caminho string) (v T) {
	t.Helper()
	rec := pedir(t, h, caminho)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d: %s", caminho, rec.Code, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("GET %s: %v", caminho, err)
	}
	return v
}

func iguais[T comparable](t *testing.T, oque string, veio, quero []T) {
	t.Helper()
	if !slices.Equal(veio, quero) {
		t.Errorf("%s = %v, quero %v", oque, veio, quero)
	}
}

// contratoTeste é um registro mínimo de mart_contrato, no órgão "orgao-x".
func contratoTeste(numero, campos, valores string) string {
	return fmt.Sprintf(`insert into marts.mart_contrato (cod_unidade_gestora, nu_contrato, slug_contrato, nm_orgao, slug_orgao,
    nm_contratado, raiz_cnpj, cod_fornecedor, fl_pessoa_fisica, ds_objeto, ds_titulo, ramo, slug_ramo, tipo_instrumento, sistema_origem, ds_situacao,
    dt_assinatura, ano_assinatura, fl_conta_no_total, fl_depois_do_corte, fl_inativo, fl_repetido_outro_sistema, fl_em_dobro,
    fl_valor_suspeito, fl_texto_omitido, texto_busca, origem_ramo, %[2]s)
select 'X1', '%[1]s', lower('%[1]s'), 'Órgão X', 'orgao-x', 'EMPRESA X LTDA', '99999999', '99999999', false, 'objeto xisto', 'objeto xisto', 'Ramo X',
    'ramo-x', 'contrato', 'SIGEF', 'Ativo', date '2024-02-01', 2024, true, false, false, false, false, false, false, lower('%[1]s') || ' empresa x xisto', 'texto', %[3]s`,
		numero, campos, valores)
}

// Os três valores que, como texto, ficam fora de ordem.
var valoresDaOrdem = []string{
	contratoTeste("X-A", "vl_original, vl_atual, vl_diferenca", "99999.88, 199999.76, 99999.88"),
	contratoTeste("X-B", "vl_original, vl_atual, vl_diferenca", "9999.95, 19999.90, 9999.95"),
	contratoTeste("X-C", "vl_original, vl_atual, vl_diferenca", "100000.00, 200000.00, 100000.00"),
}

type listaContratos struct {
	Total struct {
		Registros, Contratos int
		Valor, Diferenca     float64
	}
	Itens []struct {
		Numero, Fornecedor string
		RaizCNPJ           string                                        `json:"raiz_cnpj"`
		ValorOriginal      *float64                                      `json:"valor_original"`
		LimiteAta          *float64                                      `json:"limite_ata"`
		Fora               *struct{ Codigo, Texto, Numero, Href string } `json:"fora_das_somas"`
	}
}

func (l listaContratos) numeros() (out []string) {
	for _, i := range l.Itens {
		out = append(out, i.Numero)
	}
	return out
}

func TestIntegrationSaudeEOpenAPI(t *testing.T) {
	h, _ := servidor(t)
	if rec := pedir(t, h, "/health"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Fatalf("/health = %d %s", rec.Code, rec.Body)
	}
	spec := ler[struct {
		Paths map[string]map[string]struct{ Deprecated bool }
	}](t, h, "/openapi.json")
	novos := []string{
		"/home/resumo", "/orgaos/lista", "/orgaos/{slug}/resumo", "/fornecedores/lista", "/fornecedores/{raiz}/resumo",
		"/ramos/lista", "/ramos/{slug}/resumo",
		"/contratos", "/contratos/filtros", "/contratos/{ug}/{slug}", "/busca", "/metodologia/resumo", "/anos/{ano}/resumo",
		"/contratos.csv", "/orgaos.csv", "/fornecedores.csv",
	}
	for _, n := range novos {
		if op, ok := spec.Paths["/api/v1"+n]["get"]; !ok || op.Deprecated {
			t.Errorf("%s: no OpenAPI = %v, deprecated = %v", n, ok, op.Deprecated)
		}
	}
	antigos := 0
	for caminho, ops := range spec.Paths {
		if slices.Contains(novos, strings.TrimPrefix(caminho, "/api/v1")) {
			continue
		}
		antigos++
		if !ops["get"].Deprecated {
			t.Errorf("%s deveria estar como deprecated", caminho)
		}
	}
	if antigos != 18 {
		t.Errorf("endpoints antigos = %d, quero 18", antigos)
	}
}

func TestIntegrationPaginas(t *testing.T) {
	h, _ := servidor(t, append(slices.Clone(valoresDaOrdem),
		`insert into marts.mart_ramo (ramo, slug_ramo, dt_primeiro_contrato, dt_ultimo_contrato, qt_registros, qt_contratos, vl_original) values
('Desenvolvimento de software', 'desenvolvimento-de-software', '2024-01-01', '2024-01-01', 0, 0, 0),
('Alimentação', 'alimentacao', '2024-01-01', '2024-01-01', 0, 0, 0),
('Limpeza e higiene', 'limpeza-e-higiene', '2024-01-01', '2024-01-01', 0, 0, 0)
on conflict (slug_ramo) do nothing`)...)
	titulos := map[string]string{}
	paginas := []string{"/anos/2024", "/orgaos/secretaria-de-teste-a", "/fornecedores/11111111", "/contratos/orgao-x/x-a"}
	for _, p := range webpages.Fixas {
		paginas = append(paginas, p.Caminho)
	}
	links := regexp.MustCompile(`(?:href|src)="(/[^"#]*)`)
	antigos := map[string]bool{}
	for _, r := range webpages.Redirecionamentos {
		antigos[r.Antigo] = true
	}
	titulo := regexp.MustCompile(`<title>([^<]+)</title>`)
	for _, p := range paginas {
		rec := pedir(t, h, p)
		corpo := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(corpo, "/static/assets/") {
			t.Errorf("%s = %d, ou sem os arquivos do Vite", p, rec.Code)
			continue
		}
		if !strings.Contains(corpo, `<link rel="canonical" href="`+base+p+`"`) || !strings.Contains(corpo, `name="description" content="`) {
			t.Errorf("%s sem endereço canônico ou descrição", p)
		}
		nome := titulo.FindStringSubmatch(corpo)[1]
		if outra := titulos[nome]; outra != "" {
			t.Errorf("%s e %s têm o mesmo título %q", p, outra, nome)
		}
		titulos[nome] = p
		for _, l := range links.FindAllStringSubmatch(corpo, -1) {
			u, _ := url.Parse(l[1])
			if antigos[u.Path] {
				t.Errorf("%s aponta para %s, que redireciona", p, l[1])
			} else if r := pedir(t, h, l[1]); r.Code != http.StatusOK {
				t.Errorf("%s aponta para %s, que responde %d", p, l[1], r.Code)
			}
		}
	}
	for _, p := range []string{"/nao-existe", "/orgaos/nao-existe", "/fornecedores/00000000", "/fornecedores/abc", "/contratos/orgao-x/nao-existe", "/anos/1999", "/anos/abc"} {
		if rec := pedir(t, h, p); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Página não encontrada") ||
			!strings.Contains(rec.Body.String(), `content="noindex"`) {
			t.Errorf("%s = %d, quero a página 404", p, rec.Code)
		}
	}
	if rec := pedir(t, h, "/api/v1/nao-existe"); rec.Code != http.StatusNotFound || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") {
		t.Errorf("404 da API = %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
}

func TestIntegrationRedirecionamentos(t *testing.T) {
	h, _ := servidor(t)
	if n := len(webpages.Redirecionamentos); n != 15 {
		t.Errorf("redirecionamentos = %d, quero 15", n)
	}
	for _, r := range webpages.Redirecionamentos {
		rec := pedir(t, h, r.Antigo)
		if rec.Code != http.StatusPermanentRedirect || rec.Header().Get("Location") != r.Novo || rec.Header().Get("Cache-Control") != "max-age=3600" {
			t.Errorf("%s = %d para %q, cache %q", r.Antigo, rec.Code, rec.Header().Get("Location"), rec.Header().Get("Cache-Control"))
		}
		if destino := pedir(t, h, r.Novo); destino.Code != http.StatusOK {
			t.Errorf("%s termina em %s, que responde %d", r.Antigo, r.Novo, destino.Code)
		}
	}
}

// Os navegadores guardam um 308 sem Cache-Control por tempo indeterminado. Quem
// visitou a versão anterior segue estes destinos sem perguntar ao servidor.
func TestIntegrationRedirecionamentosGuardadosNoNavegador(t *testing.T) {
	h, _ := servidor(t)
	guardados := map[string]string{
		"/graficos/serie-temporal":              "/serie-temporal",
		"/graficos/escalada-custo":              "/aditivos",
		"/relatorios/variacao-custo-modalidade": "/aditivos#modalidade",
		"/relatorios/variacao-prazo-modalidade": "/aditivos",
		"/graficos/concentracao-fornecedor":     "/fornecedores",
		"/relatorios/perfil-fornecedores":       "/fornecedores#perfil",
		"/graficos/fornecedor-por-segmento":     "/segmentos",
		"/relatorios/fornecedor-por-segmento":   "/segmentos#contratos",
		"/graficos/diversidade-vencedores":      "/orgaos",
		"/relatorios/perfil-orgaos":             "/orgaos#perfil",
		"/relatorios/qualidade-dado-orgao":      "/qualidade",
		"/metodologia":                          "/qualidade#metodologia",
	}
	partidas := []string{"/qualidade", "/serie-temporal", "/aditivos", "/segmentos"}
	for p := range guardados {
		partidas = append(partidas, p)
	}
	for _, partida := range partidas {
		atual, status := partida, 0
		for range 5 {
			atual, _, _ = strings.Cut(atual, "#")
			if destino, ok := guardados[atual]; ok {
				atual = destino
				continue
			}
			rec := pedir(t, h, atual)
			if status = rec.Code; status != http.StatusPermanentRedirect {
				break
			}
			atual = rec.Header().Get("Location")
		}
		if status != http.StatusOK {
			t.Errorf("%s não chega a uma página: parou em %s com %d", partida, atual, status)
		}
	}
	corpo := pedir(t, h, "/metodologia?origem=qualidade").Body.String()
	if !strings.Contains(corpo, `<link rel="canonical" href="`+base+`/metodologia"`) {
		t.Error("/metodologia?origem=qualidade sem o endereço canônico /metodologia")
	}
}

func TestIntegrationSemHostInterno(t *testing.T) {
	h, _ := servidor(t)
	conferir := func(h http.Handler, c string, quero int) {
		req := httptest.NewRequest(http.MethodGet, c, nil)
		req.Host = "servidor.internal"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != quero {
			t.Errorf("%s = %d, quero %d", c, rec.Code, quero)
		}
		if tudo := fmt.Sprint(rec.Header()) + rec.Body.String(); strings.Contains(tudo, ".internal") || strings.Contains(tudo, "$schema") {
			t.Errorf("%s mostra o host interno ou $schema", c)
		}
	}
	for c, status := range map[string]int{
		"/openapi.json": 200, "/openapi.yaml": 200, "/openapi-3.0.json": 200, "/docs": 200, "/schemas/Busca.json": 200,
		"/api/v1/nao-existe": 404, "/api/v1/contratos?pagina=x": 422,
	} {
		conferir(h, c, status)
	}
	itens := strings.NewReplacer("/orgaos/{slug}", "/orgaos/secretaria-de-teste-a", "/ramos/{slug}", "/ramos/obras-e-construcao", "{raiz}", "11111111", "{ug}", "orgao-x", "{slug}", "x-a", "{ano}", "2024")
	for c := range ler[struct{ Paths map[string]any }](t, h, "/openapi.json").Paths {
		if strings.Contains(c, "{") {
			// Subteste: a transação com os registros de teste fecha antes da próxima.
			t.Run(c, func(t *testing.T) {
				comItens, _ := servidor(t, valoresDaOrdem...)
				conferir(comItens, itens.Replace(c), http.StatusOK)
			})
			continue
		}
		conferir(h, c, http.StatusOK)
	}
}

func TestIntegrationSitemapERobots(t *testing.T) {
	h, _ := servidor(t,
		`insert into marts.mart_orgao (cod_unidade_gestora, nm_orgao, nm_orgao_lista, slug_orgao, fl_ativo) values ('X1', 'Ativo X', 'Ativo X', 'ativo-x', true), ('X2', 'Parado X', 'Parado X', 'parado-x', false)`,
		`insert into marts.mart_fornecedor (cod_fornecedor, raiz_cnpj, nm_fornecedor, qt_contratos, vl_original) values
    ('99999995', '99999995', 'CINCO LTDA', 5, 1), ('99999994', '99999994', 'QUATRO LTDA', 4, 1), ('pf', null, 'Pessoa física', 50, 1)`)
	if rec := pedir(t, h, "/robots.txt"); !strings.Contains(rec.Body.String(), "Sitemap: "+base+"/sitemap.xml") {
		t.Errorf("robots.txt = %s", rec.Body)
	}
	if rec := pedir(t, h, "/api/v1/home/resumo"); rec.Code != http.StatusOK || rec.Header().Get("X-Robots-Tag") != "noindex" {
		t.Errorf("/api/v1/home/resumo = %d, X-Robots-Tag %q", rec.Code, rec.Header().Get("X-Robots-Tag"))
	}
	if rec := pedir(t, h, "/orgaos"); rec.Header().Get("X-Robots-Tag") != "" {
		t.Error("a página /orgaos não pode sair com noindex")
	}
	var mapa struct {
		URL []struct {
			Loc string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(pedir(t, h, "/sitemap.xml").Body.Bytes(), &mapa); err != nil {
		t.Fatal(err)
	}
	tem := map[string]bool{}
	for _, u := range mapa.URL {
		tem[strings.TrimPrefix(u.Loc, base)] = true
	}
	for caminho, quero := range map[string]bool{
		"/": true, "/metodologia": true, "/orgaos/ativo-x": true, "/orgaos/parado-x": false,
		"/fornecedores/99999995": true, "/fornecedores/99999994": false, "/fornecedores/pf": false, "/fornecedores/": false,
	} {
		if tem[caminho] != quero {
			t.Errorf("sitemap tem %s = %v, quero %v", caminho, tem[caminho], quero)
		}
	}
}

// O defeito: o ORDER BY usava o apelido em texto, e 99.999,88 vinha antes de 100.000,00.
func TestIntegrationOrdenaDinheiroComoNumero(t *testing.T) {
	h, _ := servidor(t, append(valoresDaOrdem,
		`delete from marts.mart_escalada_custo`,
		`insert into marts.mart_escalada_custo (cod_unidade_gestora, nu_contrato, nm_unidade_gestora, id_contratado, nm_contratado, ano_assinatura, mes_assinatura, dt_assinatura, vl_original, vl_atual, vl_variacao, fl_aditivo_inconsistente, fl_valor_suspeito)
select 'X1', n, 'Órgão X', '1', 'EMPRESA X', 2024, 2, date '2024-02-01', v, v * 2, v, false, false from (values ('X-A', 99999.88), ('X-B', 9999.95), ('X-C', 100000.00)) as t (n, v)`,
		`delete from marts.dim_ramos`,
		`insert into marts.dim_ramos (ramo_atividade, qt_contratos, vl_total_atual) values ('X-A', 1, 99999.88), ('X-B', 1, 9999.95), ('X-C', 1, 100000.00), ('Outros', 1, 999999)`,
		`insert into marts.fct_contratos_ramo (nu_contrato, nm_contratado, vl_atual, fl_valor_suspeito, ramo_atividade) values
    ('X-A', 'EMPRESA X', 99999.88, false, 'Ramo X'), ('X-B', 'EMPRESA X', 9999.95, false, 'Ramo X'), ('X-C', 'EMPRESA X', 100000.00, false, 'Ramo X')`,
	)...)
	for caminho, quero := range map[string][]string{
		"/api/v1/contratos?orgao=orgao-x&ordenar=maior":               {"X-C", "X-A", "X-B"},
		"/api/v1/contratos?orgao=orgao-x&ordenar=menor":               {"X-B", "X-A", "X-C"},
		"/api/v1/contratos?orgao=orgao-x&aba=aumentos":                {"X-C", "X-A", "X-B"},
		"/api/v1/contratos?q=xisto&fornecedor=99999999&ordenar=maior": {"X-C", "X-A", "X-B"},
	} {
		iguais(t, caminho, ler[listaContratos](t, h, caminho).numeros(), quero)
	}

	campo := func(caminho, chave string) (out []string) {
		corpo := pedir(t, h, caminho).Body.String()
		for _, m := range regexp.MustCompile(`"`+chave+`":"([^"]+)"`).FindAllStringSubmatch(corpo, -1) {
			out = append(out, m[1])
		}
		return out
	}
	iguais(t, "top-aditivos", campo("/api/v1/top-aditivos?top_n=5", "nu_contrato"), []string{"X-C", "X-A", "X-B"})
	iguais(t, "ramos", campo("/api/v1/ramos", "ramo_atividade"), []string{"X-C", "X-A", "X-B", "Outros"})
	iguais(t, "segmento", campo("/api/v1/fornecedor-por-segmento/contratos?ramo_atividade=Ramo%20X", "nu_contrato"), []string{"X-C", "X-A", "X-B"})
}

// O defeito: o filtro de ano escolhia quem aparecia, mas o valor era de todos os anos.
func TestIntegrationFiltroDeAnoMudaOsTotais(t *testing.T) {
	h, _ := servidor(t,
		`insert into marts.dim_orgaos (cod_unidade_gestora, nm_unidade_gestora, cod_gestao, qt_contratos, qt_fornecedores_distintos, vl_total_atual, rank_por_valor, rank_por_quantidade, ds_situacao_aditivo, ds_perfil_contratacao)
values ('X1', 'Órgão X', '1', 2, 1, 1100, 1, 1, 'Sem aditivo', 'x')`,
		`insert into marts.dim_fornecedores (id_contratado, nm_contratado, porte_fornecedor, vl_total_atual) values ('x', 'EMPRESA X', 'Porte X', 1100)`,
		`insert into marts.fct_contratos (nu_contrato, cod_unidade_gestora, cod_gestao, nm_unidade_gestora, id_contratado, ano_assinatura, dt_assinatura, vl_original, vl_atual, vl_aditado, vl_variacao, fl_valor_suspeito)
values ('X-A', 'X1', '1', 'Órgão X', 'x', 2023, date '2023-02-01', 100, 100, 0, 0, false), ('X-B', 'X1', '1', 'Órgão X', 'x', 2024, date '2024-02-01', 1000, 1000, 0, 0, false)`)
	type orgao struct {
		Cod   string `json:"cod_unidade_gestora"`
		Qt    int    `json:"qt_contratos"`
		Valor string `json:"vl_total_atual"`
	}
	type porte struct {
		Porte string `json:"porte_fornecedor"`
		Valor string `json:"valor_total"`
	}
	for filtro, quero := range map[string]string{"": "1100", "?ano_inicio=2023&ano_fim=2023": "100", "?ano_inicio=2024": "1000"} {
		orgaos := ler[[]orgao](t, h, "/api/v1/orgaos"+filtro)
		if i := slices.IndexFunc(orgaos, func(o orgao) bool { return o.Cod == "X1" }); i < 0 || strings.TrimSuffix(orgaos[i].Valor, ".00") != quero {
			t.Errorf("órgãos%s = %+v, quero %s", filtro, orgaos, quero)
		}
		portes := ler[[]porte](t, h, "/api/v1/perfil-fornecedores"+filtro)
		if i := slices.IndexFunc(portes, func(p porte) bool { return p.Porte == "Porte X" }); i < 0 || strings.TrimSuffix(portes[i].Valor, ".00") != quero {
			t.Errorf("fornecedores%s = %+v, quero %s", filtro, portes, quero)
		}
	}
}

func TestIntegrationForaDasSomas(t *testing.T) {
	h, _ := servidor(t, append(valoresDaOrdem,
		contratoTeste("X-R", "vl_original", "500"),
		`update marts.mart_contrato set fl_conta_no_total = false, motivo_fora = 'em_dobro', fl_em_dobro = true, nu_contrato_principal = 'X-A' where nu_contrato = 'X-R'`,
		contratoTeste("X-I", "vl_original", "500"),
		`update marts.mart_contrato set fl_conta_no_total = false, motivo_fora = 'inativo', fl_inativo = true where nu_contrato = 'X-I'`,
		contratoTeste("X-V", "vl_original, vl_atual", "500, -500"),
		`update marts.mart_contrato set fl_conta_no_total = false, motivo_fora = 'em_conferencia', fl_valor_suspeito = true where nu_contrato = 'X-V'`,
		contratoTeste("X-O", "vl_original", "500"),
		`update marts.mart_contrato set fl_conta_no_total = false, motivo_fora = 'repetido', fl_repetido_outro_sistema = true, nu_contrato_outro_sistema = 'X-C' where nu_contrato = 'X-O'`,
		contratoTeste("X-D", "vl_original", "500"),
		`update marts.mart_contrato set fl_depois_do_corte = true where nu_contrato = 'X-D'`,
		contratoTeste("X-T", "vl_limite_ata", "7000"),
		`update marts.mart_contrato set fl_conta_no_total = false, tipo_instrumento = 'ata' where nu_contrato = 'X-T'`,
	)...)
	l := ler[listaContratos](t, h, "/api/v1/contratos?orgao=orgao-x")
	if l.Total.Contratos != 3 || l.Total.Registros != 8 || l.Total.Valor != 209999.83 {
		t.Errorf("total = %+v, quero 3 contratos, 8 registros e 209999.83", l.Total)
	}
	motivos := map[string]string{}
	for _, i := range l.Itens {
		if i.Fora != nil {
			motivos[i.Numero] = i.Fora.Codigo + " " + i.Fora.Numero + " " + i.Fora.Href
		}
	}
	for numero, quero := range map[string]string{
		"X-R": "em_dobro X-A /contratos/orgao-x/x-a", "X-O": "repetido X-C /contratos/orgao-x/x-c",
		"X-I": "inativo  ", "X-V": "em_conferencia  ", "X-D": "depois_do_corte  ", "X-A": "",
	} {
		if motivos[numero] != quero {
			t.Errorf("motivo de %s = %q, quero %q", numero, motivos[numero], quero)
		}
	}
	atas := ler[listaContratos](t, h, "/api/v1/contratos?orgao=orgao-x&tipo=ata")
	if len(atas.Itens) != 1 || atas.Total.Valor != 7000 || atas.Itens[0].LimiteAta == nil {
		t.Errorf("atas = %+v", atas)
	}
}

// O encerrado que passou o saldo adiante conta pelo final em toda soma e em todo
// ranking, e a ficha liga os registros do mesmo contrato.
func TestIntegrationValorNaSoma(t *testing.T) {
	h, _ := servidor(t,
		contratoTeste("X-1", "vl_original, vl_atual, vl_conta, origem_valor, nu_contrato_seguinte, cod_grupo", "1000, 300, 300, 'final', 'X-2', 'g'"),
		contratoTeste("X-2", "vl_original, vl_atual, cod_grupo", "700, 700, 'g'"),
		contratoTeste("X-3", "vl_original, vl_atual", "50, 50"),
		`insert into marts.mart_conferencia (tipo, chave, texto, fonte, dt_conferencia) values ('empenhado', 'X1|X-1', 'Foram empenhados R$ 300,00', 'Fonte X', '2026-12-28')`)
	type registro struct {
		Numero string
		Soma   *float64 `json:"valor_na_soma"`
	}
	l := ler[struct {
		Total struct{ Valor float64 }
		Itens []registro
	}](t, h, "/api/v1/contratos?orgao=orgao-x&ordenar=maior")
	if l.Total.Valor != 1050 || len(l.Itens) != 3 || l.Itens[0].Numero != "X-1" || *l.Itens[0].Soma != 300 {
		t.Errorf("lista = %+v, quero 1050 e o maior publicado, X-1, contando 300", l)
	}
	r := ler[struct {
		Ramo struct {
			Maior registro `json:"maior_contrato"`
		}
	}](t, h, "/api/v1/contratos?orgao=orgao-x&ramo=ramo-x")
	if r.Ramo.Maior.Numero != "X-2" {
		t.Errorf("maior do ramo = %+v, quero X-2, pelo valor que conta", r.Ramo.Maior)
	}
	type ficha struct {
		registro
		Outros  []registro `json:"outros_registros"`
		Leitura *struct{ Texto, Fonte, Data string }
	}
	f := ler[ficha](t, h, "/api/v1/contratos/orgao-x/x-1")
	if len(f.Outros) != 1 || f.Outros[0].Numero != "X-2" || *f.Outros[0].Soma != 700 || f.Leitura == nil || f.Leitura.Data != "2026-12-28" {
		t.Errorf("ficha = %+v", f)
	}
	if f := ler[ficha](t, h, "/api/v1/contratos/orgao-x/x-3"); f.Outros == nil || len(f.Outros) != 0 || f.Leitura != nil {
		t.Errorf("ficha sem outros registros = %+v", f)
	}
}

// O motivo "recadastro" não existe mais; o endereço guardado mostra a aba inteira.
func TestIntegrationMotivoExtinto(t *testing.T) {
	h, _ := servidor(t, contratoTeste("X-E", "vl_original", "300"),
		`update marts.mart_contrato set fl_conta_no_total = false, motivo_fora = 'em_edicao' where nu_contrato = 'X-E'`)
	const aba = "/api/v1/contratos?orgao=orgao-x&aba=fora-da-soma&motivo=recadastro"
	iguais(t, "aba", ler[listaContratos](t, h, aba).numeros(), []string{"X-E"})
	if rec := pedir(t, h, strings.Replace(aba, "contratos?", "contratos.csv?", 1)); rec.Code != http.StatusOK {
		t.Errorf("CSV = %d", rec.Code)
	}
}

// A aba lista só o que tem motivo, com a contagem de cada um, e abre pelo maior
// valor publicado, mesmo em conferência.
func TestIntegrationAbaForaDaSoma(t *testing.T) {
	marcado := func(numero, motivo, valor string) []string {
		return []string{
			contratoTeste(numero, "vl_original", valor),
			`update marts.mart_contrato set fl_conta_no_total = false, motivo_fora = '` + motivo + `' where nu_contrato = '` + numero + `'`,
		}
	}
	h, _ := servidor(t, slices.Concat(valoresDaOrdem,
		marcado("X-E", "em_edicao", "300"), marcado("X-E2", "em_edicao", "400"), marcado("X-Z", "sem_execucao", "200"), marcado("X-T", "teste", "100"),
		marcado("X-V", "em_conferencia", "9000000000"), []string{
			`update marts.mart_contrato set fl_valor_suspeito = true where nu_contrato = 'X-V'`,
			`update marts.mart_contrato set ano_assinatura = 2023 where nu_contrato = 'X-E2'`,
			contratoTeste("X-G", "vl_limite_ata", "7000"),
			`update marts.mart_contrato set fl_conta_no_total = false, tipo_instrumento = 'ata' where nu_contrato = 'X-G'`,
			contratoTeste("X-D", "vl_original", "500"),
			`update marts.mart_contrato set fl_depois_do_corte = true where nu_contrato = 'X-D'`,
			contratoTeste("X-O", "vl_original", "150"),
			`update marts.mart_contrato set cod_unidade_gestora = 'X2', slug_orgao = 'orgao-y' where nu_contrato = 'X-C'`,
			`update marts.mart_contrato set fl_conta_no_total = false, motivo_fora = 'repetido', fl_repetido_outro_sistema = true,
    cod_unidade_gestora_outro_sistema = 'X2', nu_contrato_outro_sistema = 'X-C' where nu_contrato = 'X-O'`,
		})...)
	const aba = "/api/v1/contratos?orgao=orgao-x&aba=fora-da-soma"
	type motivo struct {
		Codigo    string
		Registros int
	}
	type lista struct {
		listaContratos
		Motivos []motivo
	}
	l := ler[lista](t, h, aba)
	iguais(t, "aba", l.numeros(), []string{"X-V", "X-E2", "X-E", "X-Z", "X-O", "X-T"})
	iguais(t, "motivos", l.Motivos, []motivo{{"em_edicao", 2}, {"em_conferencia", 1}, {"repetido", 1}, {"sem_execucao", 1}, {"teste", 1}})
	if l.Total.Contratos != 0 || l.Total.Valor != 0 {
		t.Errorf("a aba somou: %+v", l.Total)
	}
	textos := map[string]string{}
	for _, i := range l.Itens {
		textos[i.Numero] = i.Fora.Texto + " " + i.Fora.Href
	}
	for numero, quero := range map[string]string{
		"X-E": "Registro ainda em edição na fonte ", "X-Z": "Encerrado sem execução: a fonte zerou o valor ",
		"X-T": "Cadastro de teste na fonte ", "X-O": "Já contado na obra X-C /contratos/orgao-y/x-c",
	} {
		if textos[numero] != quero {
			t.Errorf("motivo de %s = %q, quero %q", numero, textos[numero], quero)
		}
	}
	um := ler[lista](t, h, aba+"&motivo=em_edicao&ano=2024")
	iguais(t, "filtro por motivo", um.numeros(), []string{"X-E"})
	iguais(t, "contagem com os outros filtros", um.Motivos, []motivo{{"em_conferencia", 1}, {"em_edicao", 1}, {"repetido", 1}, {"sem_execucao", 1}, {"teste", 1}})
	iguais(t, "menor valor", ler[lista](t, h, aba+"&ordenar=menor").numeros(), []string{"X-T", "X-O", "X-Z", "X-E", "X-E2", "X-V"})
	csv := pedir(t, h, "/api/v1/contratos.csv?orgao=orgao-x&aba=fora-da-soma&motivo=sem_execucao").Body.String()
	if linhas := strings.Split(strings.TrimSpace(csv), "\r\n"); len(linhas) != 2 || !strings.Contains(linhas[1], "não;Encerrado sem execução: a fonte zerou o valor") {
		t.Errorf("CSV da aba = %s", csv)
	}
	if rec := pedir(t, h, aba+"&motivo=invalido"); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("motivo inválido = %d, quero 422", rec.Code)
	}
}

// Conta quem ficou onde, na base inteira: ninguém some e ninguém conta duas vezes.
func TestIntegrationCadaRegistroEmUmLugar(t *testing.T) {
	h, _ := servidor(t)
	m := ler[struct {
		Registros     int
		NaSoma        int `json:"na_soma"`
		DepoisDoCorte int `json:"depois_do_corte"`
		Regras        []struct {
			Codigo    string
			Registros int
		}
	}](t, h, "/api/v1/metodologia/resumo")
	soma, fora := m.NaSoma+m.DepoisDoCorte, 0
	for _, r := range m.Regras {
		soma += r.Registros
		if r.Codigo != "ata" {
			fora += r.Registros
		}
	}
	if soma != m.Registros {
		t.Errorf("partes somam %d, quero %d", soma, m.Registros)
	}
	if n := ler[listaContratos](t, h, "/api/v1/contratos?aba=fora-da-soma").Total.Registros; n != fora {
		t.Errorf("aba tem %d registros, a Metodologia tem %d", n, fora)
	}
}

func TestIntegrationOutroNomeNoMesmoCNPJ(t *testing.T) {
	h, _ := servidor(t,
		`insert into marts.mart_fornecedor (cod_fornecedor, raiz_cnpj, nm_fornecedor, qt_estabelecimentos, qt_registros, qt_contratos, vl_original, qt_orgaos) values
    ('99999995', '99999995', 'ALFA LTDA', 1, 3, 3, 1, 1), ('99999994', '99999994', 'BETA LTDA', 1, 1, 1, 1, 1)`,
		`insert into marts.mart_fornecedor_outro_nome (cod_fornecedor, nm_contratado, qt_registros) values ('99999995', 'Gama Tintas', 1), ('99999995', 'DELTA', 2)`)
	type empresa struct {
		Outros []string `json:"outros_nomes"`
	}
	iguais(t, "outros nomes", ler[empresa](t, h, "/api/v1/fornecedores/99999995/resumo").Outros, []string{"DELTA", "Gama Tintas"})
	if v := ler[empresa](t, h, "/api/v1/fornecedores/99999994/resumo").Outros; v == nil || len(v) != 0 {
		t.Errorf("sem outro nome = %v, quero lista vazia", v)
	}
}

func TestIntegrationDestaqueSoComConferencia(t *testing.T) {
	type home struct {
		Destaques []struct{ Tipo string }
	}
	t.Run("sem conferência", func(t *testing.T) {
		h, log := servidor(t, `update marts.mart_home set dt_conferencia = null`)
		if v := ler[home](t, h, "/api/v1/home/resumo"); len(v.Destaques) != 0 {
			t.Errorf("destaques = %+v, quero nenhum", v.Destaques)
		}
		if n := strings.Count(log.String(), "level=WARN"); n != 3 {
			t.Errorf("avisos no log = %d, quero 3:\n%s", n, log)
		}
	})
	t.Run("um conferido", func(t *testing.T) {
		h, _ := servidor(t, `update marts.mart_home set dt_conferencia = case when tipo_destaque = 'maior_aumento' then date '2026-01-02' end`)
		if v := ler[home](t, h, "/api/v1/home/resumo"); len(v.Destaques) != 1 || v.Destaques[0].Tipo != "maior_aumento" {
			t.Errorf("destaques = %+v, quero só o maior aumento", v.Destaques)
		}
	})
}

func TestIntegrationPessoaFisicaEBusca(t *testing.T) {
	h, log := servidor(t, append(valoresDaOrdem,
		contratoTeste("X-P", "vl_original", "900000"),
		`update marts.mart_contrato set nm_contratado = 'Pessoa física', raiz_cnpj = null, cod_fornecedor = 'pessoa-fisica-x', fl_pessoa_fisica = true, texto_busca = 'x-p 12345678901 xisto' where nu_contrato = 'X-P'`,
		`insert into marts.mart_fornecedor (cod_fornecedor, raiz_cnpj, nm_fornecedor, qt_contratos, vl_original, qt_orgaos) values ('pessoa-fisica-x', null, 'Pessoa física', 9, 99999999999, 1)`,
	)...)
	type busca struct {
		Orgaos, Fornecedores, Contratos []struct{ Titulo, Apoio, Href string }
	}
	for _, q := range []string{"12345678901", "123.456.789-01", "123 456 789 01"} {
		if b := ler[busca](t, h, "/api/v1/busca?q="+url.QueryEscape(q)); len(b.Orgaos)+len(b.Fornecedores)+len(b.Contratos) != 0 {
			t.Errorf("busca com 11 dígitos trouxe %+v", b)
		}
		if l := ler[listaContratos](t, h, "/api/v1/contratos?q="+url.QueryEscape(q)); l.Total.Registros != 0 {
			t.Errorf("lista com 11 dígitos trouxe %d registros", l.Total.Registros)
		}
	}
	if b := ler[busca](t, h, "/api/v1/busca?q=xisto"); len(b.Contratos) != 4 {
		t.Errorf("busca por xisto = %+v, quero 4 contratos", b)
	}
	if corpo := pedir(t, h, "/api/v1/fornecedores/lista?todos=true").Body.String(); strings.Contains(strings.ToLower(corpo), "pessoa física") {
		t.Error("pessoa física aparece no ranking")
	}
	l := ler[listaContratos](t, h, "/api/v1/contratos?orgao=orgao-x&ordenar=maior")
	if l.Itens[0].Fornecedor != "Pessoa física" || l.Itens[0].RaizCNPJ != "" {
		t.Errorf("contrato com pessoa física = %+v", l.Itens[0])
	}
	if strings.Contains(log.String(), "xisto") || strings.Contains(log.String(), "12345678901") {
		t.Error("o texto buscado foi para o log")
	}
}

// O texto fixo vem pronto da mart; a API não pode levar ao detalhe da fonte.
func TestIntegrationTextoOmitido(t *testing.T) {
	const fixo = "Atendimento de saúde ou assistência a uma pessoa. O texto foi omitido para proteger a identidade dela."
	const geral = "https://www.transparencia.sc.gov.br/contratos"
	preparo := []string{
		contratoTeste("X-S", "cod_gestao, vl_original", "'1', 500"),
		contratoTeste("X-N", "cod_gestao, vl_original", "'1', 500"),
		`update marts.mart_contrato set fl_texto_omitido = true, ds_resumo = '` + fixo + `', ds_titulo = '` + fixo + `', ds_objeto = '` + fixo + `' where nu_contrato = 'X-S'`,
	}
	type ficha struct {
		Objeto  string `json:"objeto_completo"`
		Local   string `json:"local_execucao"`
		Link    string `json:"link_oficial"`
		Detalhe bool   `json:"detalhe_oficial"`
		Omitido bool   `json:"texto_omitido"`
	}
	h, _ := servidor(t, preparo...)
	if f := ler[ficha](t, h, "/api/v1/contratos/orgao-x/x-s"); f != (ficha{Objeto: fixo, Link: geral, Omitido: true}) {
		t.Errorf("ficha com texto omitido = %+v", f)
	}
	if f := ler[ficha](t, h, "/api/v1/contratos/orgao-x/x-n"); !f.Detalhe || f.Omitido || f.Link == geral {
		t.Errorf("ficha comum = %+v", f)
	}
	if pagina := pedir(t, h, "/contratos/orgao-x/x-s").Body.String(); strings.Contains(pagina, "extratosigef") {
		t.Error("a página do contrato leva ao detalhe da fonte")
	}
	for _, linha := range strings.Split(pedir(t, h, "/api/v1/contratos.csv?orgao=orgao-x").Body.String(), "\r\n") {
		if strings.HasPrefix(linha, "X-S;") && (!strings.Contains(linha, fixo) || strings.Contains(linha, "extratosigef")) {
			t.Errorf("linha do CSV com texto omitido = %s", linha)
		}
	}
	antes := ler[struct {
		Textos int `json:"textos_omitidos"`
	}](t, h, "/api/v1/metodologia/resumo")
	if antes.Textos < 1 {
		t.Errorf("textos omitidos na metodologia = %d, quero ao menos 1", antes.Textos)
	}
}

// Nome e objeto protegidos de pessoa física não podem aparecer no topo, no título,
// na descrição da página nem no JSON da ficha.
func TestIntegrationPessoaFisicaTopoTituloDescricaoJSON(t *testing.T) {
	const fixo = "Atendimento de saúde ou assistência a uma pessoa. O texto foi omitido para proteger a identidade dela."
	const nomeSensivel = "FULANO DE TAL PROTEGIDO"
	const raizSensivel = "87654321"
	preparo := []string{
		contratoTeste("X-PF", "cod_gestao, vl_original", "'1', 500"),
		`update marts.mart_contrato set fl_pessoa_fisica = true, fl_texto_omitido = true, ` +
			`nm_contratado = '` + nomeSensivel + `', raiz_cnpj = '` + raizSensivel + `', ` +
			`ds_resumo = '` + fixo + `', ds_titulo = '` + fixo + `', ds_objeto = '` + fixo + `' ` +
			`where nu_contrato = 'X-PF'`,
	}
	h, _ := servidor(t, preparo...)

	html := pedir(t, h, "/contratos/orgao-x/x-pf").Body.String()
	for _, proibido := range []string{nomeSensivel, raizSensivel, "extratosigef"} {
		if strings.Contains(html, proibido) {
			t.Errorf("HTML da página do contrato vazou %q", proibido)
		}
	}
	if !strings.Contains(html, `id="resumo-topo"`) {
		t.Error("HTML do contrato não tem #resumo-topo")
	}

	rawJSON := pedir(t, h, "/api/v1/contratos/orgao-x/x-pf").Body.String()
	for _, proibido := range []string{nomeSensivel, raizSensivel} {
		if strings.Contains(rawJSON, proibido) {
			t.Errorf("JSON da ficha vazou %q", proibido)
		}
	}
	type fichaPF struct {
		Fornecedor     string `json:"fornecedor"`
		RaizCNPJ       string `json:"raiz_cnpj"`
		PessoaFisica   bool   `json:"pessoa_fisica"`
		TextoOmitido   bool   `json:"texto_omitido"`
		Objeto         string `json:"objeto"`
		ObjetoCompleto string `json:"objeto_completo"`
	}
	f := ler[fichaPF](t, h, "/api/v1/contratos/orgao-x/x-pf")
	if f.Fornecedor != "Pessoa física" || f.RaizCNPJ != "" || !f.PessoaFisica || !f.TextoOmitido || f.Objeto != fixo || f.ObjetoCompleto != fixo {
		t.Errorf("ficha de pessoa física protegida = %+v", f)
	}
}

// A ficha diz de onde veio o ramo, e o CSV traz a classificação oficial. Um
// filtro de ramo que ficou sem contrato continua respondendo.
func TestIntegrationOrigemDoRamo(t *testing.T) {
	oficial := func(numero, origem, cod, nome string) string {
		return fmt.Sprintf(`update marts.mart_contrato set origem_ramo = '%s', cod_classificacao = nullif('%s', ''), nm_classificacao = nullif('%s', '')
where nu_contrato = '%s' and cod_unidade_gestora = 'X1'`, origem, cod, nome, numero)
	}
	h, _ := servidor(t, contratoTeste("X-1", "vl_original", "10"), contratoTeste("X-2", "vl_original", "10"), contratoTeste("X-3", "vl_original", "10"),
		oficial("X-1", "oficial", "187", "Gêneros Alimentícios"), oficial("X-2", "texto", "99999", ""))
	type ficha struct {
		Origem        string `json:"ramo_origem"`
		Classificacao *struct{ Codigo, Nome string }
	}
	if f := ler[ficha](t, h, "/api/v1/contratos/orgao-x/x-1"); f.Origem != "oficial" || f.Classificacao == nil || f.Classificacao.Nome != "Gêneros Alimentícios" {
		t.Errorf("ficha com código = %+v", f)
	}
	if f := ler[ficha](t, h, "/api/v1/contratos/orgao-x/x-2"); f.Origem != "texto" || f.Classificacao == nil || f.Classificacao.Codigo != "99999" || f.Classificacao.Nome != "" {
		t.Errorf("ficha com código fora da tabela = %+v", f)
	}
	if f := ler[ficha](t, h, "/api/v1/contratos/orgao-x/x-3"); f.Origem != "texto" || f.Classificacao != nil {
		t.Errorf("ficha sem código = %+v", f)
	}
	csv := pedir(t, h, "/api/v1/contratos.csv?orgao=orgao-x").Body.String()
	for _, fim := range []string{";187;Gêneros Alimentícios;10;;;\r\n", ";99999;;10;;;\r\n"} {
		if !strings.Contains(csv, fim) {
			t.Errorf("CSV sem %q: %s", fim, csv)
		}
	}
	if l := ler[listaContratos](t, h, "/api/v1/contratos?ramo=ramo-que-nao-existe-mais"); l.Total.Registros != 0 {
		t.Errorf("ramo sem contrato = %+v", l.Total)
	}
}

// Sem execução, em edição e em conferência ficam no fim da ordem por valor; na
// aba "Fora da soma", continuam na ordem do valor publicado.
func TestIntegrationOrdemPorValorForaDaSoma(t *testing.T) {
	fora := func(numero, motivo, valor string) string {
		return contratoTeste(numero, "vl_original, motivo_fora", valor+", '"+motivo+"'")
	}
	h, _ := servidor(t, contratoTeste("X-A", "vl_original", "10"), contratoTeste("X-B", "vl_original", "20"),
		fora("X-C", "sem_execucao", "900"), fora("X-D", "em_edicao", "800"), fora("X-E", "inativo", "15"),
		`update marts.mart_contrato set fl_conta_no_total = false where cod_unidade_gestora = 'X1' and motivo_fora is not null`)
	const lista = "/api/v1/contratos?orgao=orgao-x"
	iguais(t, "maior", ler[listaContratos](t, h, lista+"&ordenar=maior").numeros(), []string{"X-B", "X-E", "X-A", "X-C", "X-D"})
	iguais(t, "menor", ler[listaContratos](t, h, lista+"&ordenar=menor").numeros(), []string{"X-A", "X-E", "X-B", "X-C", "X-D"})
	iguais(t, "aba", ler[listaContratos](t, h, lista+"&aba=fora-da-soma").numeros(), []string{"X-C", "X-D", "X-E"})
}

func TestIntegrationPaginacaoECSV(t *testing.T) {
	h, _ := servidor(t, `insert into marts.mart_contrato (cod_unidade_gestora, nu_contrato, slug_contrato, nm_orgao, slug_orgao, nm_contratado, fl_pessoa_fisica,
    ds_objeto, ds_titulo, ramo, slug_ramo, tipo_instrumento, sistema_origem, dt_assinatura, ano_assinatura, vl_original, fl_conta_no_total, fl_depois_do_corte,
    fl_inativo, fl_repetido_outro_sistema, fl_em_dobro, fl_valor_suspeito, fl_texto_omitido, texto_busca)
select 'X1', 'X-' || n, 'x-' || n, 'Órgão X', 'orgao-x', '=SOMA(A1)', false, 'objeto; com "aspas"', 'objeto; com "aspas"', 'Ramo X', 'ramo-x', 'contrato', 'SIGEF',
    date '2024-02-01', 2024, 10.50, true, false, false, false, false, false, false, 'x' from generate_series(1, 120) as n`)
	um, tres := ler[listaContratos](t, h, "/api/v1/contratos?orgao=orgao-x"), ler[listaContratos](t, h, "/api/v1/contratos?orgao=orgao-x&pagina=3")
	if len(um.Itens) != 50 || len(tres.Itens) != 20 || um.Total.Registros != 120 || um.Total.Valor != 1260 {
		t.Errorf("páginas de %d e %d, total %+v", len(um.Itens), len(tres.Itens), um.Total)
	}
	rec := pedir(t, h, "/api/v1/contratos.csv?orgao=orgao-x")
	linhas := strings.Split(strings.TrimSpace(rec.Body.String()), "\r\n")
	if rec.Code != http.StatusOK || len(linhas) != 121 {
		t.Fatalf("CSV = %d, %d linhas, quero 121", rec.Code, len(linhas))
	}
	if !strings.Contains(linhas[1], "10,50") || !strings.Contains(linhas[1], `"objeto; com ""aspas"""`) || strings.Contains(linhas[1], ";=SOMA") {
		t.Errorf("linha do CSV = %s", linhas[1])
	}
	if nome := rec.Header().Get("Content-Disposition"); !regexp.MustCompile(`_(dados-ate-\d{4}-\d{2}-\d{2}|bens-ate-\d{4}-\d{2}-\d{2}_obras-ate-\d{4}-\d{2}-\d{2})\.csv`).MatchString(nome) || !strings.Contains(nome, "portal-transparencia-sc") {
		t.Errorf("nome do arquivo = %s", nome)
	}
}

func TestIntegrationEndpointsAntigosContinuam(t *testing.T) {
	h, _ := servidor(t)
	for _, ep := range []string{
		"anos-disponiveis", "kpis-resumo", "modalidades", "ramos", "orgaos", "orgaos?ano_inicio=2020&ano_fim=2025",
		"perfil-fornecedores", "qualidade-dado-orgao", "top-aditivos?top_n=5", "variacao-prazo-modalidade",
		"variacao-custo-modalidade?tipo_variacao=acrescimo", "concentracao-fornecedor?top_n=5", "contratos-temporal?tp_recorte=Geral",
		"diversidade-vencedores?limit=10", "diversidade-vencedores/resumo", "escalada-custo?limit=10",
		"escalada-custo/resumo?tipo_variacao=acrescimo", "fornecedor-por-segmento?top_n=5",
		"fornecedor-por-segmento/contratos", "fornecedor-por-segmento/contratos?limit=5000",
	} {
		ler[any](t, h, "/api/v1/"+ep)
	}
	for _, ruim := range []string{
		"contratos-temporal?tp_recorte=Invalido", "escalada-custo/resumo?tipo_variacao=invalido", "variacao-custo-modalidade?tipo_variacao=invalido",
		"fornecedor-por-segmento/contratos?limit=5001", "contratos?aba=invalida", "contratos?ordenar=invalida", "fornecedores/abc/resumo",
	} {
		if rec := pedir(t, h, "/api/v1/"+ruim); rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("GET %s = %d, quero 422", ruim, rec.Code)
		}
	}
}

// O rodapé e a Metodologia dizem as mesmas datas, tiradas do banco.
func TestIntegrationDatasDosDados(t *testing.T) {
	for corte, quero := range map[string]string{
		`dt_carga_sigef = '2026-12-27', dt_carga_sicop = '2026-12-06', dt_corte = '2026-12-06'`: "Bens e serviços até 27/12/2026. Obras até 06/12/2026. Cada sistema conta até a própria data.",
		`dt_carga_sigef = '2026-12-27', dt_carga_sicop = '2026-12-27', dt_corte = '2026-12-27'`: "Dados até 27/12/2026.",
	} {
		t.Run(quero, func(t *testing.T) {
			h, _ := servidor(t, `update marts.mart_corte set `+corte)
			if pagina := pedir(t, h, "/orgaos").Body.String(); !strings.Contains(pagina, quero) {
				t.Errorf("rodapé sem %q", quero)
			}
			// O texto já vem do servidor: a página não anda quando os dados chegam (spec 068).
			if pagina := pedir(t, h, "/metodologia").Body.String(); !strings.Contains(pagina, `<p id="datas">`+quero+`</p>`) {
				t.Errorf("#datas da Metodologia sem %q", quero)
			}
			m := ler[struct{ Corte struct{ Texto string } }](t, h, "/api/v1/metodologia/resumo")
			if m.Corte.Texto != quero {
				t.Errorf("metodologia = %q, quero %q", m.Corte.Texto, quero)
			}
		})
	}
}

// Virada de ano pela API (spec 057, R49-R51): cenários A, B (sem comparar jan/2027
// com 2026 inteiro), 31/03 e 01/04 (sistema_sem_ano).
func TestIntegrationViradaDeAnoCenariosABMarcoAbril(t *testing.T) {
	t.Run("cenario_A_ambos_em_dia", func(t *testing.T) {
		hA, _ := servidor(t, `update marts.mart_corte set dt_carga_sigef='2027-01-31', dt_carga_sicop='2027-01-31', dt_corte='2027-01-31', ano_corte=2027`)
		cA := ler[struct {
			Corte struct {
				Ano           int    `json:"ano"`
				SistemaSemAno string `json:"sistema_sem_ano"`
			} `json:"corte"`
		}](t, hA, "/api/v1/metodologia/resumo")
		if cA.Corte.Ano != 2027 || cA.Corte.SistemaSemAno != "" {
			t.Fatalf("cenário A = %+v", cA.Corte)
		}
	})

	t.Run("cenario_B_anos_2027_mesmo_periodo_sigef", func(t *testing.T) {
		hB, _ := servidor(t,
			`update marts.mart_corte set dt_carga_sigef='2027-01-31', dt_carga_sicop='2026-12-06', dt_corte='2026-12-06', ano_corte=2026`,
			`delete from marts.mart_contrato`,
			`delete from marts.mart_ano`,
			`delete from marts.mart_ano_equivalente`,
			contratoTeste("2026-JAN", "vl_original, vl_conta, fl_bens_servicos, vl_equivalente", "100, 100, true, 100"),
			contratoTeste("2026-JUN", "vl_original, vl_conta, fl_bens_servicos, vl_equivalente", "500, 500, true, 500"),
			contratoTeste("2027-JAN", "vl_original, vl_conta, fl_bens_servicos, vl_equivalente", "120, 120, true, 120"),
			`update marts.mart_contrato set dt_assinatura='2026-01-15', ano_assinatura=2026 where nu_contrato='2026-JAN'`,
			`update marts.mart_contrato set dt_assinatura='2026-06-15', ano_assinatura=2026 where nu_contrato='2026-JUN'`,
			`update marts.mart_contrato set dt_assinatura='2027-01-20', ano_assinatura=2027 where nu_contrato='2027-JAN'`,
			`update marts.mart_contrato set slug_ramo = (select min(slug_ramo) from marts.mart_ramo)`,
			`insert into marts.mart_ano (ano, tipo_instrumento, qt_contratos, vl_original, qt_mesmo_periodo, vl_original_mesmo_periodo, fl_incompleto) values
			 (2026, 'contrato', 2, 600, 2, 600, true),
			 (2027, 'contrato', 1, 120, 1, 120, true)`,
			`insert into marts.mart_ano_equivalente (ano, qt_contratos, vl_assinado, vl_equivalente, qt_prazo_nao_confirmado, vl_prazo_longo, vl_assinado_mesmo_periodo, vl_equivalente_mesmo_periodo, fl_incompleto) values
			 (2026, 2, 600, 600, 0, 0, 600, 600, true),
			 (2027, 1, 120, 120, 0, 0, 120, 120, true)`,
		)
		ano2027 := ler[struct {
			Comparacao *struct {
				Total         float64 `json:"total"`
				TotalAnterior float64 `json:"total_anterior"`
			} `json:"comparacao"`
		}](t, hB, "/api/v1/anos/2027/resumo")
		if ano2027.Comparacao == nil || ano2027.Comparacao.Total != 120 || ano2027.Comparacao.TotalAnterior != 100 {
			t.Fatalf("cenário B /anos/2027 comparou errado (esperava 120 vs 100 de jan/2026): %+v", ano2027.Comparacao)
		}
		ramos := ler[struct {
			Itens []struct {
				Slug     string  `json:"slug"`
				Anterior float64 `json:"valor_anterior"`
			} `json:"itens"`
		}](t, hB, "/api/v1/ramos/lista?ano=2027")
		var anterior float64
		for _, r := range ramos.Itens {
			anterior += r.Anterior
		}
		if anterior != 100 {
			t.Fatalf("cenário B /ramos?ano=2027 comparou com %v, quero 100 (só jan/2026)", anterior)
		}
	})

	t.Run("cenario_01_abril_sem_sicop", func(t *testing.T) {
		hAbr, _ := servidor(t, `update marts.mart_corte set dt_carga_sigef='2027-04-01', dt_carga_sicop='2026-12-06', dt_corte='2026-12-06', ano_corte=2027`)
		cAbr := ler[struct {
			Corte struct {
				Ano           int    `json:"ano"`
				SistemaSemAno string `json:"sistema_sem_ano"`
			} `json:"corte"`
		}](t, hAbr, "/api/v1/metodologia/resumo")
		if cAbr.Corte.Ano != 2027 || cAbr.Corte.SistemaSemAno != "obras" {
			t.Fatalf("01/04 sem SICOP = %+v", cAbr.Corte)
		}
	})
}

// O valor na assinatura conferido entra na soma e na diferença; a ficha mantém o
// original publicado e diz a fonte. O aviso sem troca não muda valor nenhum.
func TestIntegrationValorNaAssinatura(t *testing.T) {
	h, _ := servidor(t,
		contratoTeste("X-1", "vl_original, vl_atual, vl_conta, vl_diferenca, origem_valor", "1000, 1100, 600, 500, 'assinatura'"),
		contratoTeste("X-2", "vl_original, vl_atual, vl_diferenca", "700, 750, 50"),
		`insert into marts.mart_conferencia (tipo, chave, texto, fonte, dt_conferencia) values
('assinatura', 'X1|X-1', 'O valor original publicado já inclui R$ 400,00', 'Fonte X', '2026-12-28'),
('original_alterado', 'X1|X-2', 'O valor original publicado já inclui alterações', 'Fonte X', '2026-12-28')`)
	type item struct {
		Numero    string
		Original  float64 `json:"valor_original"`
		Soma      float64 `json:"valor_na_soma"`
		Diferenca float64
		Origem    string                        `json:"origem_valor"`
		Leitura   *struct{ Tipo, Fonte string } `json:"leitura"`
	}
	l := ler[struct {
		Total struct{ Valor, Diferenca float64 }
		Itens []item
	}](t, h, "/api/v1/contratos?orgao=orgao-x&aba=aumentos")
	if l.Total.Valor != 1300 || l.Total.Diferenca != 550 || len(l.Itens) != 2 || l.Itens[0].Numero != "X-1" {
		t.Errorf("aumentos = %+v, quero soma 1300, diferença 550 e X-1 primeiro", l)
	}
	f := ler[item](t, h, "/api/v1/contratos/orgao-x/x-1")
	if f.Original != 1000 || f.Soma != 600 || f.Diferenca != 500 || f.Origem != "assinatura" || f.Leitura == nil || f.Leitura.Tipo != "assinatura" {
		t.Errorf("ficha = %+v", f)
	}
	f = ler[item](t, h, "/api/v1/contratos/orgao-x/x-2")
	if f.Original != 700 || f.Soma != 700 || f.Leitura == nil || f.Leitura.Tipo != "original_alterado" {
		t.Errorf("ficha com aviso = %+v", f)
	}
}

// Contrato conferido que voltou à soma: um conta pelo final, porque o original
// publicado não serve, e outro pelo original. A ordem por valor usa o que conta.
func TestIntegrationConferidoVoltaParaASoma(t *testing.T) {
	h, _ := servidor(t,
		contratoTeste("X-1", "vl_original, vl_atual, vl_conta, origem_valor", "9000000, 80, 80, 'final'"),
		contratoTeste("X-2", "vl_original, vl_atual", "100, 900000"),
		contratoTeste("X-3", "vl_original, vl_atual, vl_conta, origem_valor, nu_contrato_seguinte", "300, 20, 20, 'final', 'X-2'"),
		contratoTeste("X-4", "vl_original, vl_atual, vl_conta, origem_valor", "8000000, 7000000, 70, 'assinatura'"),
		`insert into marts.mart_conferencia (tipo, chave, texto, fonte, dt_conferencia) values
('final', 'X1|X-1', 'Nas somas, entra o valor final', 'Fonte X', '2026-12-28'),
('original_sem_final', 'X1|X-2', 'Nas somas, entra o valor original', 'Fonte X', '2026-12-28'),
('assinatura_sem_final', 'X1|X-4', 'Nas somas, entra o valor na assinatura', 'Fonte X', '2026-12-28')`)
	type item struct {
		Numero    string
		Soma      float64 `json:"valor_na_soma"`
		Diferenca *float64
		Leitura   *struct{ Tipo string } `json:"leitura"`
	}
	l := ler[struct {
		Total struct{ Valor float64 }
		Itens []item
	}](t, h, "/api/v1/contratos?orgao=orgao-x&ordenar=maior")
	if l.Total.Valor != 270 || len(l.Itens) != 4 || l.Itens[0].Numero != "X-3" || l.Itens[1].Numero != "X-2" || l.Itens[2].Numero != "X-1" || l.Itens[3].Numero != "X-4" {
		t.Errorf("lista = %+v, quero soma 270 e a ordem X-3, X-2, X-1, X-4", l)
	}
	for numero, tipo := range map[string]string{"x-1": "final", "x-2": "original_sem_final", "x-4": "assinatura_sem_final"} {
		if f := ler[item](t, h, "/api/v1/contratos/orgao-x/"+numero); f.Diferenca != nil || f.Leitura == nil || f.Leitura.Tipo != tipo {
			t.Errorf("ficha %s = %+v, quero leitura %s e diferença vazia", numero, f, tipo)
		}
	}
}

type fichaComExecucao struct {
	Execucao *struct {
		Desde, Ate string
		Completa   bool
		Pago       *float64
		OutraUG    float64 `json:"pago_por_outra_unidade"`
		Anos       []struct {
			Ano       int
			Empenhado *float64 `json:"empenhado_no_ano"`
			Pago      float64  `json:"pago_no_ano"`
		}
	}
}

type anoComPago struct {
	PagoAte string `json:"pago_ate"`
	Fora    bool   `json:"obras_fora_da_base"`
	Grupos  []struct {
		Grupo      string
		Contratos  int64
		Contratado float64
		Pago       *float64
	}
}

var semDocumentos = []string{
	`delete from marts.mart_documentos_corte`, `delete from marts.mart_documentos_mes`, `delete from marts.mart_documentos_cobertura`,
	`delete from marts.mart_contrato_execucao_ano`, `delete from marts.mart_contrato_pagamento`, `delete from marts.mart_ano_pagamento`,
	`delete from marts.mart_ano where ano = 2024`,
	`insert into marts.mart_ano (ano, tipo_instrumento, qt_contratos, vl_original, fl_incompleto) values
    (2024, 'contrato', 2, 300, false), (2024, 'autorizacao', 1, 30, false), (2024, 'obra', 1, 1000, false), (2024, 'ata', 9, null, false)`,
	contratoTeste("X-1", "vl_original, vl_atual, vl_diferenca", "100, 100, 0"),
	contratoTeste("X-2", "vl_original, vl_atual, vl_diferenca", "200, 200, 0"),
	contratoTeste("X-3", "vl_original, vl_atual, vl_diferenca", "300, 300, 0"),
	`update marts.mart_contrato set dt_assinatura = '2017-05-02', ano_assinatura = 2017 where nu_contrato = 'X-3' and cod_unidade_gestora = 'X1'`,
}

// colunasDoPago devolve valor_pago e pago_ate de cada contrato do CSV.
func colunasDoPago(t *testing.T, h http.Handler) map[string]string {
	t.Helper()
	out := map[string]string{}
	for i, l := range strings.Split(strings.TrimSpace(pedir(t, h, "/api/v1/contratos.csv?orgao=orgao-x").Body.String()), "\r\n") {
		c := strings.Split(l, ";")
		if i == 0 && !strings.HasSuffix(l, ";valor_pago;pago_ate;codigo_classificacao_oficial;classificacao_oficial;valor_na_assinatura;equivalente_12_meses;forma_contratacao;data_fim") {
			t.Errorf("cabeçalho do CSV = %s", l)
		}
		out[c[0]] = strings.Join(c[len(c)-8:len(c)-6], ";")
	}
	return out
}

func TestIntegrationSemPagamentosCarregados(t *testing.T) {
	h, _ := servidor(t, semDocumentos...)
	if f := ler[fichaComExecucao](t, h, "/api/v1/contratos/orgao-x/x-1"); f.Execucao != nil {
		t.Errorf("ficha sem carga traz execução: %+v", f.Execucao)
	}
	a := ler[anoComPago](t, h, "/api/v1/anos/2024/resumo")
	if a.PagoAte != "" || len(a.Grupos) != 3 || a.Grupos[2].Pago != nil || a.Grupos[2].Contratado != 1330 || a.Grupos[2].Contratos != 4 {
		t.Errorf("ano sem carga = %+v", a)
	}
	if c := colunasDoPago(t, h)["X-1"]; c != ";" {
		t.Errorf("CSV sem carga = %q", c)
	}
}

// O pago tem total; o empenhado só sai com o ano. Contrato anterior aos dados não
// tem total, e nada disso muda as somas do site.
func TestIntegrationEmpenhadoEPago(t *testing.T) {
	h, _ := servidor(t, slices.Concat(semDocumentos, []string{
		`insert into marts.mart_documentos_corte values ('2018-01-01', '2026-12-24')`,
		`insert into marts.mart_documentos_mes (etapa, mes) select e, m from unnest(array['empenho', 'pagamento']) as e,
    generate_series(date '2018-01-01', date '2026-12-01', interval '1 month') as m where not (e = 'empenho' and m = date '2026-07-01')`,
		`insert into marts.mart_contrato_execucao_ano (cod_unidade_gestora, nu_contrato, ano, vl_empenhado_ano, vl_pago) values
    ('X1', 'X-1', 2024, 90, 60), ('X1', 'X-1', 2026, 40, 50.5), ('X1', 'X-3', 2018, 10, 10), ('X2', 'X-2', 2024, 7, 7)`,
		`insert into marts.mart_contrato_pagamento (cod_unidade_gestora, nu_contrato, vl_pago_unidade, vl_pago_outra_unidade, vl_pago) values
    ('X1', 'X-1', 90.5, 20, 110.5), ('X1', 'X-3', 10, 0, 10), ('X2', 'X-2', 7, 0, 7)`,
		`insert into marts.mart_ano_pagamento (ano, tipo_instrumento, qt_contratos, vl_contratado, qt_com_pagamento, vl_pago) values
    (2024, 'contrato', 2, 300, 1, 110.5), (2024, 'autorizacao', 1, 30, 1, 9), (2024, 'obra', 1, 1000, 1, 400)`,
		`insert into marts.mart_documentos_cobertura (etapa, ano, sistema_origem, regra) values ('pagamento', 2024, 'SICOP', 'fora_da_base')`,
	})...)

	e := ler[fichaComExecucao](t, h, "/api/v1/contratos/orgao-x/x-1").Execucao
	if e == nil || !e.Completa || e.Pago == nil || *e.Pago != 110.5 || e.OutraUG != 20 || e.Ate != "2026-12-24" || len(e.Anos) != 3 {
		t.Fatalf("ficha = %+v", e)
	}
	if a := e.Anos[0]; a.Ano != 2024 || a.Empenhado == nil || *a.Empenhado != 90 || a.Pago != 60 {
		t.Errorf("2024 = %+v", a)
	}
	if a := e.Anos[1]; a.Ano != 2025 || a.Empenhado == nil || *a.Empenhado != 0 || a.Pago != 0 {
		t.Errorf("ano sem documento = %+v, quero zero", a)
	}
	if a := e.Anos[2]; a.Empenhado != nil || a.Pago != 50.5 {
		t.Errorf("ano com mês de empenho faltando = %+v, quero empenhado nulo", a)
	}
	// 90 + 40 não pode aparecer em lugar nenhum.
	if corpo := pedir(t, h, "/api/v1/contratos/orgao-x/x-1").Body.String(); strings.Contains(corpo, "130") {
		t.Errorf("a ficha soma o empenhado: %s", corpo)
	}
	// O mesmo número em outra unidade gestora não é o mesmo contrato.
	if e := ler[fichaComExecucao](t, h, "/api/v1/contratos/orgao-x/x-2").Execucao; e == nil || e.Pago != nil || len(e.Anos) != 0 {
		t.Errorf("sem pagamento = %+v", e)
	}
	if e := ler[fichaComExecucao](t, h, "/api/v1/contratos/orgao-x/x-3").Execucao; e == nil || e.Completa || e.Desde != "2018-01-01" {
		t.Errorf("contrato anterior aos dados = %+v", e)
	}

	a := ler[anoComPago](t, h, "/api/v1/anos/2024/resumo")
	if a.PagoAte != "2026-12-24" || !a.Fora || len(a.Grupos) != 3 || a.Grupos[0].Grupo != "bens_e_servicos" || a.Grupos[0].Contratado != 330 ||
		*a.Grupos[0].Pago != 119.5 || a.Grupos[1].Grupo != "obras" || *a.Grupos[1].Pago != 400 || *a.Grupos[2].Pago != 519.5 {
		t.Errorf("ano = %+v", a)
	}

	csv := colunasDoPago(t, h)
	for numero, quero := range map[string]string{"X-1": "110,5;2026-12-24", "X-2": ";2026-12-24", "X-3": ";"} {
		if csv[numero] != quero {
			t.Errorf("CSV de %s = %q, quero %q", numero, csv[numero], quero)
		}
	}
	if l := ler[listaContratos](t, h, "/api/v1/contratos?orgao=orgao-x"); l.Total.Valor != 600 {
		t.Errorf("o pago mudou a soma: %v", l.Total.Valor)
	}
}

// A conta da assinatura só sai quando fecha; prazo não confirmado e obra não têm
// equivalente; e quem passou o saldo adiante mostra o valor na assinatura conferido.
func TestIntegrationContaDaAssinaturaEEquivalente(t *testing.T) {
	const campos = "vl_original, vl_atual, vl_conta, origem_valor, vl_assinatura, fl_bens_servicos, vl_equivalente, qt_meses_assinatura, fl_prazo_confirmado, dt_fim_assinatura, nm_modalidade"
	leitura := func(n string) string {
		return `insert into marts.mart_conferencia (tipo, chave, texto, fonte, dt_conferencia) values ('assinatura', 'X1|` + n + `', 'T', 'Fonte X', '2026-12-28')`
	}
	conta := func(n, fecha, corrigido string) string {
		return `insert into marts.mart_contrato_assinatura (cod_unidade_gestora, nu_contrato, vl_original_publicado, vl_atual_conferido, vl_alteracoes, vl_assinatura, fl_conta_fecha, fonte, dt_leitura, alteracoes, fl_corrigido)
values ('X1', '` + n + `', 900, 1000, 400, 600, ` + fecha + `, 'Fonte X', '2026-12-28', '2025-01-01;Aditivo;Prazo;400.00', ` + corrigido + `)`
	}
	h, _ := servidor(t,
		contratoTeste("X-1", campos, "900, 1000, 600, 'assinatura', 600, true, 300, 24, true, '2026-01-31', 'Pregão Eletrônico Lei 14.133'"), leitura("X-1"), conta("X-1", "true", "true"),
		`insert into marts.mart_contrato_alteracao_ano (cod_unidade_gestora, nu_contrato, ano, datas_prazo, vl_alteracoes)
values ('X1', 'X-1', 2026, '', -100), ('X1', 'X-1', 2025, '2025-01-01;2025-12-02', 500)`,
		contratoTeste("X-2", campos, "900, 1000, 600, 'assinatura', 600, true, 600, null, false, null, 'Pregão Eletrônico Lei 14.133'"), leitura("X-2"), conta("X-2", "false", "true"),
		contratoTeste("X-3", campos, "900, 500, 500, 'final', 600, true, 500, 24, true, '2026-01-31', 'Pregão - Lei 8.666'"),
		contratoTeste("X-4", campos, "900, 900, 900, 'original', 900, false, null, 24, true, '2026-01-31', 'Concorrência - Lei 14.133'"),
		contratoTeste("X-5", campos, "600, 1000, 600, 'original', 600, true, 600, 12, true, '2026-01-31', 'Pregão'"), conta("X-5", "true", "false"),
		`insert into marts.mart_contrato_alteracao_ano (cod_unidade_gestora, nu_contrato, ano, datas_prazo, vl_alteracoes)
values ('X1', 'X-5', 2025, '2025-01-01', 400)`,
		contratoTeste("X-6", campos, "600, 1100, 600, 'original', 600, true, 600, 12, true, '2026-01-31', 'Pregão'"), conta("X-6", "false", "false"),
	)
	type item struct {
		Assinado    float64  `json:"valor_na_assinatura"`
		Equivalente *float64 `json:"equivalente_12_meses"`
		Fim         string   `json:"fim_na_assinatura"`
		NovaLei     bool     `json:"nova_lei"`
		Conta       *struct {
			Atualizado float64 `json:"valor_atualizado"`
			Mudancas   float64 `json:"soma_das_alteracoes"`
			Assinatura float64 `json:"valor_na_assinatura"`
			Alteracoes []struct{ Data, Tipo string }
			PorAno     []struct {
				Ano   int
				Datas []string `json:"datas_das_alteracoes_de_prazo"`
				Valor float64
			} `json:"alteracoes_por_ano"`
		} `json:"conta_da_assinatura"`
		Alteracoes *struct {
			Mudancas   float64 `json:"soma_das_alteracoes"`
			Fonte      string  `json:"fonte"`
			Data       string  `json:"data"`
			Alteracoes []struct{ Data, Tipo string }
			PorAno     []struct {
				Ano   int
				Datas []string `json:"datas_das_alteracoes_de_prazo"`
				Valor float64
			} `json:"alteracoes_por_ano"`
		} `json:"alteracoes_da_ficha"`
	}
	for _, k := range []struct {
		numero      string
		assinado    float64
		equivalente float64
		novaLei     bool
		conta       bool
		alteracoes  bool
	}{{"x-1", 600, 300, true, true, false}, {"x-2", 600, 0, false, false, false}, {"x-3", 600, 0, false, false, false}, {"x-4", 900, 0, false, false, false}, {"x-5", 600, 0, false, false, true}, {"x-6", 600, 0, false, false, false}} {
		f := ler[item](t, h, "/api/v1/contratos/orgao-x/"+k.numero)
		eq := 0.0
		if f.Equivalente != nil {
			eq = *f.Equivalente
		}
		if f.Assinado != k.assinado || eq != k.equivalente || f.NovaLei != k.novaLei || (f.Conta != nil) != k.conta || (f.Alteracoes != nil) != k.alteracoes {
			t.Errorf("%s = %+v", k.numero, f)
		}
		if k.conta && (f.Conta.Atualizado-f.Conta.Mudancas != f.Conta.Assinatura || len(f.Conta.Alteracoes) != 1) {
			t.Errorf("conta de %s = %+v", k.numero, f.Conta)
		}
		if k.conta {
			a := f.Conta.PorAno
			if len(a) != 2 || a[0].Ano != 2025 || len(a[0].Datas) != 2 || a[1].Datas == nil || len(a[1].Datas) != 0 || a[0].Valor+a[1].Valor != f.Conta.Mudancas {
				t.Errorf("alterações por ano de %s = %+v", k.numero, a)
			}
		}
		if k.alteracoes {
			af := f.Alteracoes
			if af.Mudancas != 400 || af.Fonte != "Fonte X" || af.Data != "2026-12-28" || len(af.Alteracoes) != 1 || len(af.PorAno) != 1 || af.PorAno[0].Ano != 2025 {
				t.Errorf("alteracoes_da_ficha de %s = %+v", k.numero, af)
			}
		}
	}
}

// Cadastro de teste sai dos recentes, mas segue na busca; o pago por ano soma o total e
// o equivalente do ano vem pronto da tabela.
func TestIntegrationPagoPorAnoERecentesSemTeste(t *testing.T) {
	h, _ := servidor(t,
		contratoTeste("X-1", "vl_original, vl_atual", "100, 100"),
		contratoTeste("X-2", "vl_original, vl_atual, motivo_fora", "100, 100, 'teste'"),
		`update marts.mart_contrato set fl_conta_no_total = false where nu_contrato = 'X-2' and cod_unidade_gestora = 'X1'`,
		`insert into marts.mart_orgao (cod_unidade_gestora, nm_orgao, nm_orgao_lista, slug_orgao, fl_ativo, qt_contratos, vl_original, qt_registros)
values ('X1', 'Órgão X', 'Órgão X', 'orgao-x', true, 1, 100, 2)`,
		`insert into marts.mart_fornecedor (cod_fornecedor, raiz_cnpj, nm_fornecedor, qt_registros, qt_estabelecimentos, qt_contratos, vl_original, qt_orgaos)
values ('99999999', '99999999', 'EMPRESA X LTDA', 2, 1, 1, 100, 1)`,
		`delete from marts.mart_documentos_corte`,
		`insert into marts.mart_documentos_corte (mes_pago_inicio, dt_pago_ate) values ('2016-01-01', '2026-12-24')`,
		`insert into marts.mart_orgao_pagamento_ano (cod_unidade_gestora, ano, vl_pago) values ('X1', 2026, 5.5), ('X1', 2024, 10)`,
		`insert into marts.mart_fornecedor_pagamento_ano (cod_fornecedor, ano, vl_pago) values ('99999999', 2025, 7)`,
	)
	type resumo struct {
		Recentes []struct{ Numero string }
		Pago     *struct {
			Ate   string
			Total float64
			Anos  []struct {
				Ano  int
				Pago float64
			}
		}
	}
	o := ler[resumo](t, h, "/api/v1/orgaos/orgao-x/resumo")
	if len(o.Recentes) != 1 || o.Recentes[0].Numero != "X-1" || o.Pago == nil || o.Pago.Total != 15.5 || o.Pago.Ate != "2026-12-24" || len(o.Pago.Anos) != 2 || o.Pago.Anos[0].Ano != 2024 {
		t.Errorf("órgão = %+v", o)
	}
	f := ler[resumo](t, h, "/api/v1/fornecedores/99999999/resumo")
	if len(f.Recentes) != 1 || f.Pago == nil || f.Pago.Total != 7 {
		t.Errorf("empresa = %+v", f)
	}
	l := ler[listaContratos](t, h, "/api/v1/contratos?q=x-2&orgao=orgao-x")
	if len(l.Itens) != 1 {
		t.Errorf("o cadastro de teste sumiu da busca: %v", l.numeros())
	}
}

// Ano sem contrato novo aparece com a vigência e o pago; sem pagamento é nulo, e não zero.
func TestIntegrationAssinadoEPagoPorAno(t *testing.T) {
	h, _ := servidor(t,
		contratoTeste("X-1", "vl_original, vl_atual", "100, 100"),
		`insert into marts.mart_orgao (cod_unidade_gestora, nm_orgao, nm_orgao_lista, slug_orgao, fl_ativo, qt_contratos, vl_original, qt_registros)
values ('X1', 'Órgão X', 'Órgão X', 'orgao-x', true, 1, 100, 1)`,
		`insert into marts.mart_fornecedor (cod_fornecedor, raiz_cnpj, nm_fornecedor, qt_registros, qt_estabelecimentos, qt_contratos, vl_original, qt_orgaos)
values ('99999999', '99999999', 'EMPRESA X LTDA', 1, 1, 1, 100, 1)`,
		`insert into marts.mart_orgao_assinado_pago_ano (cod_unidade_gestora, ano, qt_contratos, vl_bens_e_servicos, vl_obras, qt_em_vigencia, vl_pago, fl_incompleto)
values ('X1', 2025, 0, 0, 0, 1, -5.5, false), ('X1', 2024, 1, 60, 40, 1, 10, false), ('X1', 2026, 0, 0, 0, 0, null, true)`,
		`insert into marts.mart_fornecedor_assinado_pago_ano (cod_fornecedor, ano, qt_contratos, vl_bens_e_servicos, vl_obras, qt_em_vigencia, vl_pago, fl_incompleto)
values ('99999999', 2024, 1, 100, 0, 1, null, false)`,
	)
	type resumo struct {
		PorAno []struct {
			Ano, Contratos int
			Bens           float64 `json:"bens_e_servicos"`
			Obras          float64
			EmVigencia     int `json:"em_vigencia"`
			Pago           *float64
			Incompleto     bool
		} `json:"assinado_e_pago_por_ano"`
	}
	o := ler[resumo](t, h, "/api/v1/orgaos/orgao-x/resumo").PorAno
	if len(o) != 3 || o[0].Ano != 2024 || o[0].Bens != 60 || o[0].Obras != 40 || o[0].Contratos != 1 || o[0].Pago == nil || *o[0].Pago != 10 {
		t.Fatalf("órgão = %+v", o)
	}
	if o[1].Contratos != 0 || o[1].EmVigencia != 1 || o[1].Pago == nil || *o[1].Pago != -5.5 {
		t.Errorf("ano sem contrato novo, com vigência e estorno = %+v", o[1])
	}
	if o[2].Pago != nil || o[2].EmVigencia != 0 || !o[2].Incompleto {
		t.Errorf("ano sem pagamento nem vigência = %+v", o[2])
	}
	if f := ler[resumo](t, h, "/api/v1/fornecedores/99999999/resumo").PorAno; len(f) != 1 || f[0].Bens != 100 || f[0].Pago != nil {
		t.Errorf("empresa = %+v", f)
	}
}

// Spec 063: ramos, prazos ("Terminam em breve"), forma de contratação e diferença em cadastros reunidos.
func TestIntegrationSpec063(t *testing.T) {
	h, _ := servidor(t,
		`insert into marts.mart_orgao (cod_unidade_gestora, nm_orgao, nm_orgao_lista, slug_orgao, fl_ativo, qt_contratos, vl_original, qt_registros)
values ('X1', 'Órgão X', 'Órgão X', 'orgao-x', true, 5, 500, 5)`,
		`insert into marts.mart_ramo (ramo, slug_ramo, dt_primeiro_contrato, dt_ultimo_contrato, qt_registros, qt_contratos, vl_original)
values ('Ramo Teste 63', 'ramo-teste-63', '2024-01-01', '2026-01-01', 2, 2, 200)`,
		`insert into marts.mart_ramo_ano (ramo, slug_ramo, ano, fl_incompleto, qt_contratos, vl_original, vl_mediana, qt_mesmo_periodo, vl_original_mesmo_periodo, nu_maior_contrato, slug_orgao_maior_contrato, slug_maior_contrato, vl_maior_contrato, qt_bens_servicos, vl_bens_servicos, vl_equivalente, qt_prazo_nao_confirmado)
values ('Ramo Teste 63', 'ramo-teste-63', 2024, false, 2, 200, 100, 2, 200, 'X-PF', 'orgao-x', 'x-pf', 100, 2, 200, 200, 0)`,
		`insert into marts.mart_ramo_forma_contratacao (slug_ramo, ano, forma_contratacao, slug_forma_contratacao, qt_contratos, vl_original)
values ('ramo-teste-63', 2024, 'Não informado', 'nao-informado', 1, 100), ('ramo-teste-63', 2024, 'Outras formas', 'outras-formas', 1, 100)`,
		// Ramo com pessoa física (não entra em fornecedores) + forma vazia e desconhecida
		contratoTeste("X-PF", "forma_contratacao, slug_forma_contratacao", "'Não informado', 'nao-informado'"),
		`update marts.mart_contrato set ramo = 'Ramo Teste 63', slug_ramo = 'ramo-teste-63', fl_pessoa_fisica = true, cod_fornecedor = null, raiz_cnpj = null, nm_contratado = 'PESSOA FISICA' where nu_contrato = 'X-PF'`,
		// Termina exatamente no dia da carga (ENTRA em terminam-em-breve)
		contratoTeste("X-HOJE", "fl_bens_servicos, dt_fim_atual, forma_contratacao, slug_forma_contratacao",
			"true, (select coalesce(dt_carga_sigef, dt_corte) from marts.mart_corte), 'Outras formas', 'outras-formas'"),
		`update marts.mart_contrato set ramo = 'Ramo Teste 63', slug_ramo = 'ramo-teste-63', ds_situacao = 'Em Execução Especial' where nu_contrato = 'X-HOJE'`,
		// Sem data de fim (NÃO entra em terminam-em-breve)
		contratoTeste("X-SEMFIM", "fl_bens_servicos, dt_fim, dt_fim_atual", "true, null, null"),
		`update marts.mart_contrato set ds_situacao = 'Em Execução' where nu_contrato = 'X-SEMFIM'`,
		// Fim passado (NÃO entra em terminam-em-breve)
		contratoTeste("X-PASSADO", "fl_bens_servicos, dt_fim_atual", "true, (select coalesce(dt_carga_sigef, dt_corte) - interval '1 day' from marts.mart_corte)"),
		`update marts.mart_contrato set ds_situacao = 'Em Execução' where nu_contrato = 'X-PASSADO'`,
		// Cadastros juntados: diferença omitida
		contratoTeste("X-JUNTO", "vl_original, vl_atual, vl_diferenca, fl_juntou_cadastros",
			"100, 250, null, true"),
	)

	// 1. Ramo inexistente -> 404 (HTML e API)
	if rec := pedir(t, h, "/ramos/ramo-que-nao-existe"); rec.Code != http.StatusNotFound {
		t.Errorf("/ramos/inexistente = %d, esperava 404", rec.Code)
	}
	if rec := pedir(t, h, "/api/v1/ramos/ramo-que-nao-existe/resumo"); rec.Code != http.StatusNotFound {
		t.Errorf("/api/v1/ramos/inexistente/resumo = %d, esperava 404", rec.Code)
	}

	// 2. Ano sem dados
	if rec := pedir(t, h, "/api/v1/anos/2010/resumo"); rec.Code != http.StatusNotFound {
		t.Errorf("/api/v1/anos/2010/resumo = %d, esperava 404", rec.Code)
	}
	type listaRamos struct {
		Total     float64 `json:"total"`
		Contratos int64   `json:"contratos"`
		Itens     []struct {
			Slug string `json:"slug"`
		} `json:"itens"`
	}
	lr := ler[listaRamos](t, h, "/api/v1/ramos/lista?ano=1999")
	if lr.Total != 0 || lr.Contratos != 0 || len(lr.Itens) == 0 {
		t.Errorf("ramos ano sem dados = %+v", lr)
	}

	// 3. Ramo com pessoa física: não entra no ranking de fornecedores
	type ramoRes struct {
		Fornecedores []struct {
			Nome string `json:"nome"`
		} `json:"fornecedores"`
		Formas []struct {
			Slug  string  `json:"slug"`
			Valor float64 `json:"valor"`
		} `json:"formas_contratacao"`
	}
	rr := ler[ramoRes](t, h, "/api/v1/ramos/ramo-teste-63/resumo")
	for _, f := range rr.Fornecedores {
		if strings.Contains(strings.ToLower(f.Nome), "pessoa") {
			t.Errorf("pessoa física apareceu no ranking de fornecedores do ramo: %+v", f)
		}
	}
	if len(rr.Formas) != 2 {
		t.Errorf("formas do ramo = %+v, esperava 2", rr.Formas)
	}

	// 4. Terminam em breve: inclui dia da carga, exclui sem fim e fim passado
	lt := ler[listaContratos](t, h, "/api/v1/contratos?aba=terminam-em-breve&orgao=orgao-x")
	nums := lt.numeros()
	if !slices.Contains(nums, "X-HOJE") {
		t.Errorf("contrato que termina no dia da carga faltou em terminam-em-breve: %v", nums)
	}
	if slices.Contains(nums, "X-SEMFIM") || slices.Contains(nums, "X-PASSADO") {
		t.Errorf("contrato sem fim ou com fim passado entrou em terminam-em-breve: %v", nums)
	}

	// 5. Filtro por forma vazia (nao-informado) e desconhecida (outras-formas)
	lVazia := ler[listaContratos](t, h, "/api/v1/contratos?orgao=orgao-x&forma=nao-informado")
	if !slices.Contains(lVazia.numeros(), "X-PF") {
		t.Errorf("filtro forma=nao-informado = %v", lVazia.numeros())
	}
	lDesc := ler[listaContratos](t, h, "/api/v1/contratos?orgao=orgao-x&forma=outras-formas")
	if !slices.Contains(lDesc.numeros(), "X-HOJE") {
		t.Errorf("filtro forma=outras-formas = %v", lDesc.numeros())
	}

	// 6. Contrato com cadastros juntados: diferença nula e flag ativa
	type fichaResp struct {
		Diferenca                 *float64 `json:"diferenca"`
		DiferencaOmitidaCadastros bool     `json:"diferenca_omitida_cadastros"`
	}
	fj := ler[fichaResp](t, h, "/api/v1/contratos/orgao-x/x-junto")
	if fj.Diferenca != nil || !fj.DiferencaOmitidaCadastros {
		t.Errorf("contrato com cadastros juntados = %+v", fj)
	}

	// 7. Redirect de /segmentos -> /ramos e sitemap inclui /ramos
	if rec := pedir(t, h, "/segmentos"); rec.Code != http.StatusPermanentRedirect || rec.Header().Get("Location") != "/ramos" {
		t.Errorf("/segmentos = %d para %q, esperava 308 para /ramos", rec.Code, rec.Header().Get("Location"))
	}
	sm := pedir(t, h, "/sitemap.xml").Body.String()
	if !strings.Contains(sm, "/ramos</loc>") || !strings.Contains(sm, "/ramos/ramo-teste-63</loc>") {
		t.Errorf("sitemap sem /ramos ou /ramos/ramo-teste-63")
	}
}

func TestIntegrationParcelasPorAnoEDistribuicao(t *testing.T) {
	const campos = "vl_original, vl_atual, vl_conta, origem_valor, vl_assinatura, fl_bens_servicos, qt_meses_assinatura, fl_prazo_confirmado, dt_inicio_assinatura, dt_fim_assinatura"
	h, _ := servidor(t,
		`delete from marts.mart_contrato_parcela_ano where cod_unidade_gestora = 'X1'`,
		contratoTeste("P-LONGO", campos, "600, 600, 600, 'original', 600, true, 24, true, '2024-07-01', '2026-06-30'"),
		contratoTeste("P-TRINTA", campos, "300, 300, 300, 'original', 300, true, 360, true, '2024-01-01', '2054-01-01'"),
		contratoTeste("P-CURTO", campos, "120, 120, 120, 'original', 120, true, 12, true, '2024-01-01', '2024-12-31'"),
		`insert into marts.mart_contrato_parcela_ano (cod_unidade_gestora, nu_contrato, ano_assinatura, ano, qt_dias_ano, qt_dias_total, vl_parcela, fl_depois_do_corte) values
			('X1', 'P-LONGO', 2024, 2024, 184, 730, 151.23, false),
			('X1', 'P-LONGO', 2024, 2025, 365, 730, 300.00, false),
			('X1', 'P-LONGO', 2024, 2026, 181, 730, 148.77, false),
			('X1', 'P-CURTO', 2024, 2024, 366, 366, 120.00, false)`,
	)
	type fichaP struct {
		Parcelas []struct {
			Ano     int     `json:"ano"`
			Parcela float64 `json:"parcela"`
		} `json:"parcelas_por_ano"`
		PrazoAcimaLimite bool `json:"prazo_acima_limite"`
	}
	fl := ler[fichaP](t, h, "/api/v1/contratos/orgao-x/p-longo")
	if len(fl.Parcelas) != 3 || fl.PrazoAcimaLimite || fl.Parcelas[0].Parcela != 151.23 {
		t.Errorf("p-longo = %+v", fl)
	}
	ft := ler[fichaP](t, h, "/api/v1/contratos/orgao-x/p-trinta")
	if len(ft.Parcelas) != 0 || !ft.PrazoAcimaLimite {
		t.Errorf("p-trinta = %+v", ft)
	}
	fc := ler[fichaP](t, h, "/api/v1/contratos/orgao-x/p-curto")
	if len(fc.Parcelas) != 0 || fc.PrazoAcimaLimite {
		t.Errorf("p-curto = %+v", fc)
	}

	type anoP struct {
		Distribuicao *struct {
			TotalDividido      float64 `json:"total_dividido"`
			ValorAnosSeguintes float64 `json:"valor_anos_seguintes"`
			Linhas             []struct {
				Chave string  `json:"chave"`
				Valor float64 `json:"valor"`
			} `json:"linhas"`
			SemDivisao []struct {
				Motivo    string  `json:"motivo"`
				Contratos int64   `json:"contratos"`
				Valor     float64 `json:"valor"`
			} `json:"sem_divisao"`
		} `json:"distribuicao_prazo"`
	}
	a := ler[anoP](t, h, "/api/v1/anos/2024/resumo")
	if a.Distribuicao == nil || a.Distribuicao.TotalDividido <= 0 || a.Distribuicao.ValorAnosSeguintes <= 0 {
		t.Errorf("distribuicao 2024 = %+v", a.Distribuicao)
	}
	temAcima := false
	for _, s := range a.Distribuicao.SemDivisao {
		if s.Motivo == "prazo acima de 10 anos" && s.Contratos >= 1 && s.Valor >= 300 {
			temAcima = true
		}
	}
	if !temAcima {
		t.Errorf("p-trinta não apareceu em sem_divisao: %+v", a.Distribuicao.SemDivisao)
	}
}

func TestIntegrationNomeDaEmpresaNoFiltro(t *testing.T) {
	h, _ := servidor(t, contratoTeste("X-A", "vl_original", "100"),
		`insert into marts.mart_fornecedor (cod_fornecedor, raiz_cnpj, nm_fornecedor, qt_registros, qt_contratos, qt_orgaos, qt_estabelecimentos)
values ('99999999', '99999999', 'EMPRESA X LTDA', 1, 1, 1, 1)`)
	type lista struct {
		Empresa string
		Total   struct{ Registros int }
	}
	pagina := ler[struct{ Nome string }](t, h, "/api/v1/fornecedores/99999999/resumo").Nome
	for caminho, registros := range map[string]int{
		"?fornecedor=99999999":                  1,
		"?fornecedor=99999999&ano=2001":         0,
		"?fornecedor=99999999&q=123.456.789-09": 0,
	} {
		v := ler[lista](t, h, "/api/v1/contratos"+caminho)
		if v.Empresa != pagina || v.Empresa == "" || v.Total.Registros != registros {
			t.Errorf("%s = %+v, quero %q e %d registros", caminho, v, pagina, registros)
		}
	}
	for _, caminho := range []string{"", "?fornecedor=00000001"} {
		if corpo := pedir(t, h, "/api/v1/contratos"+caminho); corpo.Code != http.StatusOK || strings.Contains(corpo.Body.String(), `"empresa"`) {
			t.Errorf("%q não devia trazer o nome da empresa (%d)", caminho, corpo.Code)
		}
	}
}

func TestIntegrationFaixaDeValor(t *testing.T) {
	const faixas = "ate-100-mil,de-100-mil-a-1-milhao,de-1-a-10-milhoes,a-partir-de-10-milhoes"
	h, _ := servidor(t,
		contratoTeste("X-1", "vl_original", "100000"), contratoTeste("X-2", "vl_original", "100000.01"),
		contratoTeste("X-3", "vl_original", "999999.99"), contratoTeste("X-4", "vl_original", "1000000"),
		contratoTeste("X-5", "vl_original", "9999999.99"), contratoTeste("X-6", "vl_original", "10000000"),
		// Conta outro valor: vale o que entra na soma, e não o publicado.
		contratoTeste("X-7", "vl_original, vl_conta, origem_valor", "50000000, 300000, 'empenhado'"),
		// Fora da soma, depois do corte e ata: nenhum entra em faixa.
		contratoTeste("X-F", "vl_original, motivo_fora", "500, 'teste'"), `update marts.mart_contrato set fl_conta_no_total = false where cod_unidade_gestora = 'X1' and nu_contrato = 'X-F'`,
		contratoTeste("X-D", "vl_original", "500"), `update marts.mart_contrato set fl_depois_do_corte = true where cod_unidade_gestora = 'X1' and nu_contrato = 'X-D'`,
		contratoTeste("X-T", "vl_limite_ata", "500"), `update marts.mart_contrato set tipo_instrumento = 'ata', fl_conta_no_total = false where cod_unidade_gestora = 'X1' and nu_contrato = 'X-T'`)
	quero := map[string][]string{
		"ate-100-mil": {"X-1"}, "de-100-mil-a-1-milhao": {"X-2", "X-3", "X-7"}, "de-1-a-10-milhoes": {"X-4", "X-5"}, "a-partir-de-10-milhoes": {"X-6"},
	}
	const lista = "/api/v1/contratos?orgao=orgao-x&faixa="
	for _, f := range strings.Split(faixas, ",") {
		v := ler[listaContratos](t, h, lista+f)
		veio := v.numeros()
		slices.Sort(veio)
		iguais(t, f, veio, quero[f])
		if v.Total.Contratos != v.Total.Registros {
			t.Errorf("%s traz registro fora da soma: %+v", f, v.Total)
		}
		linhas := strings.Split(strings.TrimSpace(pedir(t, h, strings.Replace(lista, "contratos?", "contratos.csv?", 1)+f).Body.String()), "\r\n")[1:]
		var csv []string
		for _, l := range linhas {
			csv = append(csv, strings.SplitN(l, ";", 2)[0])
		}
		slices.Sort(csv)
		iguais(t, f+" no CSV", csv, quero[f])
	}
	for filtro, quantos := range map[string]int{
		"&ano=2024": 3, "&ano=2023": 0, "&q=x-3": 1, "&tipo=contrato&fornecedor=99999999&ramo=ramo-x": 3, "&tipo=obra": 0,
	} {
		if v := ler[listaContratos](t, h, lista+"de-100-mil-a-1-milhao"+filtro); v.Total.Registros != quantos {
			t.Errorf("faixa com %s = %d registros, quero %d", filtro, v.Total.Registros, quantos)
		}
	}
	// Fora da aba "Todos" e nas atas a faixa não vale.
	for _, outro := range []string{"&aba=fora-da-soma", "&tipo=ata", "&aba=aumentos"} {
		sem, com := ler[listaContratos](t, h, "/api/v1/contratos?orgao=orgao-x"+outro), ler[listaContratos](t, h, lista+"a-partir-de-10-milhoes"+outro)
		iguais(t, "faixa ignorada em "+outro, com.numeros(), sem.numeros())
	}
	if rec := pedir(t, h, "/api/v1/contratos?faixa=outra"); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("faixa inexistente = %d, quero 422", rec.Code)
	}
}

// Sobre os dados que o dbt montou, cada faixa da lista bate com a da página inicial.
func TestIntegrationFaixasIguaisAsDaPaginaInicial(t *testing.T) {
	h, _ := servidor(t)
	home := ler[struct {
		Corte  struct{ Ano int }
		Total  struct{ Contratos int }
		Faixas []struct {
			Chave     string
			Contratos int
			Valor     float64
		}
	}](t, h, "/api/v1/home/resumo")
	soma := 0
	for _, f := range home.Faixas {
		v := ler[listaContratos](t, h, fmt.Sprintf("/api/v1/contratos?ano=%d&faixa=%s", home.Corte.Ano, f.Chave)).Total
		if v.Contratos != f.Contratos || v.Registros != f.Contratos || math.Abs(v.Valor-f.Valor) > 0.005 {
			t.Errorf("%s: a lista tem %d contratos e %.2f; a página inicial, %d e %.2f", f.Chave, v.Contratos, v.Valor, f.Contratos, f.Valor)
		}
		soma += v.Contratos
	}
	if len(home.Faixas) != 4 || soma != home.Total.Contratos || soma == 0 {
		t.Errorf("%d faixas somam %d contratos, quero 4 e %d", len(home.Faixas), soma, home.Total.Contratos)
	}
}
