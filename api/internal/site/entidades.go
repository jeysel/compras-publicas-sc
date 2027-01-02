package site

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
)

// nomeSemAcento é a mesma normalização de texto_busca, para o nome da empresa.
const nomeSemAcento = `translate(lower(r.nm_fornecedor), 'áàâãäéèêëíìîïóòôõöúùûüçñºª', 'aaaaaeeeeiiiiooooouuuucnoa')`

// semTeste tira os cadastros de teste dos contratos recentes. Eles continuam na busca e
// na aba "Fora da soma".
const semTeste = "c.tipo_instrumento <> 'ata' and c.motivo_fora is distinct from 'teste' and "

var raizValida = regexp.MustCompile(`^\d{8}$`)

func (s *Store) orgaosDoAno(ctx context.Context, ano int) ([]OrgaoLinha, error) {
	return guardado(ctx, s, fmt.Sprintf("orgaos-%d", ano), func(ctx context.Context) ([]OrgaoLinha, error) {
		sql := `select o.nm_orgao_lista, o.nm_orgao, coalesce(o.sigla_orgao, ''), o.slug_orgao, coalesce(o.fl_ativo, false),
    coalesce(to_char(o.dt_ultimo_contrato, 'YYYY-MM-DD'), ''),
    coalesce(a.qt_contratos, 0), coalesce(a.vl_original, 0)::float8, a.vl_mediana::float8, a.vl_maior_contrato::float8,
    coalesce(a.nu_maior_contrato, ''), coalesce(a.slug_maior_contrato, '')
from marts.mart_orgao as o
left join marts.mart_orgao_ano as a on a.cod_unidade_gestora = o.cod_unidade_gestora and a.ano = $1
order by a.vl_original desc nulls last, o.nm_orgao_lista`
		args := []any{ano}
		if ano == 0 {
			args = nil
			sql = `with t as (
    select c.cod_unidade_gestora, count(*) as qt, sum(c.vl_conta) as vl,
        percentile_cont(0.5) within group (order by c.vl_conta) as mediana
    from marts.mart_contrato as c where ` + naSoma + ` group by c.cod_unidade_gestora
), maiores as (
    select distinct on (c.cod_unidade_gestora) c.cod_unidade_gestora, c.nu_contrato, c.slug_contrato, c.vl_conta
    from marts.mart_contrato as c where ` + naSoma + `
    order by c.cod_unidade_gestora, c.vl_conta desc nulls last, c.nu_contrato
)
select o.nm_orgao_lista, o.nm_orgao, coalesce(o.sigla_orgao, ''), o.slug_orgao, coalesce(o.fl_ativo, false),
    coalesce(to_char(o.dt_ultimo_contrato, 'YYYY-MM-DD'), ''),
    coalesce(t.qt, 0), coalesce(t.vl, 0)::float8, t.mediana::float8, m.vl_conta::float8,
    coalesce(m.nu_contrato, ''), coalesce(m.slug_contrato, '')
from marts.mart_orgao as o
left join t on t.cod_unidade_gestora = o.cod_unidade_gestora
left join maiores as m on m.cod_unidade_gestora = o.cod_unidade_gestora
order by t.vl desc nulls last, o.nm_orgao_lista`
		}
		rows, err := s.pool.Query(ctx, sql, args...)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, func(row pgx.CollectableRow) (OrgaoLinha, error) {
			var o OrgaoLinha
			var nome, slug string
			err := row.Scan(&o.Nome, &nome, &o.Sigla, &o.Slug, &o.Ativo, &o.Ultimo, &o.Contratos, &o.Valor, &o.Mediana, &o.Maior, &o.MaiorNum, &slug)
			if slug != "" {
				o.MaiorHref = hrefContrato(o.Slug, slug)
			}
			_, o.Frase = NomeOrgao(nome)
			return o, err
		})
	})
}

func casaOrgao(o OrgaoLinha, partes []string) bool {
	alvo := normalizar(o.Nome + " " + o.Sigla)
	for _, p := range partes {
		if !strings.Contains(alvo, p) {
			return false
		}
	}
	return true
}

// Orgaos devolve a lista de um ano; ano 0 soma todos. Sem "todos", ficam de
// fora os órgãos sem contrato há 24 meses que também não contrataram no ano.
func (s *Store) Orgaos(ctx context.Context, q string, ano int, todos bool, pagina int) (ListaOrgaos, error) {
	corte, err := s.Corte(ctx)
	if err != nil {
		return ListaOrgaos{}, err
	}
	out := ListaOrgaos{Corte: corte, Ano: ano, Pagina: pagina, PorPagina: orgaosPorPagina, Itens: []OrgaoLinha{}}
	if out.Anos, err = s.listaDeAnos(ctx); err != nil {
		return out, err
	}
	lista, err := s.orgaosDoAno(ctx, ano)
	if err != nil {
		return out, err
	}
	for _, o := range lista {
		out.Total += o.Valor
		out.Contratos += o.Contratos
	}
	if buscaBloqueada(q) {
		return out, nil
	}
	partes := strings.Fields(normalizar(q))
	filtrada := []OrgaoLinha{}
	for _, o := range lista {
		if !casaOrgao(o, partes) {
			continue
		}
		if !o.Ativo && !todos && (ano == 0 || o.Contratos == 0) {
			out.Inativos++
			continue
		}
		filtrada = append(filtrada, o)
	}
	out.Registros = len(filtrada)
	if ini := (pagina - 1) * orgaosPorPagina; ini < len(filtrada) {
		out.Itens = filtrada[ini:min(ini+orgaosPorPagina, len(filtrada))]
	}
	return out, nil
}

func (s *Store) periodo(ctx context.Context, tabela, coluna string, ano int, chave string) (Periodo, *float64, error) {
	var p Periodo
	var mediana *float64
	campo := "null::float8"
	if tabela == "marts.mart_orgao_ano" {
		campo = "max(vl_mediana) filter (where ano = $1)::float8"
	}
	err := s.pool.QueryRow(ctx, fmt.Sprintf(`select
    coalesce(sum(qt_contratos) filter (where ano = $1), 0)::bigint, coalesce(sum(vl_original) filter (where ano = $1), 0)::float8,
    %s
from %s where %s = $2 and ano = $1`, campo, tabela, coluna), ano, chave).Scan(&p.Contratos, &p.Valor, &mediana)
	if err != nil {
		return p, nil, err
	}
	// O mesmo período do ano anterior respeita a data de cada sistema (spec 057, R49).
	err = s.pool.QueryRow(ctx, fmt.Sprintf(`select count(*), coalesce(sum(c.vl_conta), 0)::float8
from marts.mart_contrato as c
cross join marts.mart_corte as corte
where %s and c.%s = $2 and c.ano_assinatura = $1 - 1
    and case
        when c.sistema_origem = 'SICOP' then
            case
                when extract(year from corte.dt_carga_sicop)::int > $1 then true
                when extract(year from corte.dt_carga_sicop)::int < $1 then false
                else to_char(c.dt_assinatura, 'MMDD') <= to_char(corte.dt_carga_sicop, 'MMDD')
            end
        else
            case
                when extract(year from corte.dt_carga_sigef)::int > $1 then true
                when extract(year from corte.dt_carga_sigef)::int < $1 then false
                else to_char(c.dt_assinatura, 'MMDD') <= to_char(corte.dt_carga_sigef, 'MMDD')
            end
    end`, naSoma, coluna), ano, chave).
		Scan(&p.ContratosAnterior, &p.ValorAnterior)
	return p, mediana, err
}

// OrgaoResumo alimenta a API e a página do órgão (spec 072), com a mesma regra de erro de FornecedorResumo.
func (s *Store) OrgaoResumo(ctx context.Context, slug string) (OrgaoResumo, error) {
	corte, err := s.corteDaPagina(ctx)
	if err != nil {
		return OrgaoResumo{}, err
	}
	out := OrgaoResumo{Corte: corte, Slug: slug}
	var cod string
	err = s.pool.QueryRow(ctx, `select cod_unidade_gestora, nm_orgao_lista, coalesce(sigla_orgao, ''), coalesce(fl_ativo, false),
    coalesce(to_char(dt_primeiro_contrato, 'YYYY-MM-DD'), ''), coalesce(to_char(dt_ultimo_contrato, 'YYYY-MM-DD'), ''),
    qt_contratos, coalesce(vl_original, 0)::float8,
    (select count(*) from marts.mart_contrato as c where c.cod_unidade_gestora = o.cod_unidade_gestora and `+foraDaSoma+`)
from marts.mart_orgao as o where slug_orgao = $1`, slug).
		Scan(&cod, &out.Nome, &out.Sigla, &out.Ativo, &out.Primeiro, &out.Ultimo, &out.Contratos, &out.Valor, &out.Fora)
	if err != nil {
		return out, err
	}
	if out.NoAno, out.Mediana, err = s.periodo(ctx, "marts.mart_orgao_ano", "cod_unidade_gestora", corte.Ano, cod); err != nil {
		return out, err
	}
	if out.BensNoAno, err = s.bensNoAno(ctx, "mart_orgao_ano", "cod_unidade_gestora", corte.Ano, cod); err != nil {
		return out, err
	}
	if out.Pago, err = s.pagoPorAno(ctx, "mart_orgao_pagamento_ano", "cod_unidade_gestora", cod); err != nil {
		return out, err
	}
	if out.PorAno, err = s.assinadoPagoPorAno(ctx, "mart_orgao_assinado_pago_ano", "cod_unidade_gestora", cod); err != nil {
		return out, err
	}
	out.AvisoPagamento = avisoPagamentoOrgao(cod)
	const doOrgao = "c.cod_unidade_gestora = $1"
	if out.Anos, err = s.anosDe(ctx, doOrgao, cod); err != nil {
		return out, err
	}
	maior, err := s.contratos(ctx, naSoma+" and "+doOrgao, ordens["soma"], 1, 0, cod)
	if err != nil {
		return out, err
	}
	if len(maior) == 1 {
		out.Maior = &maior[0]
	}
	if out.Fornecedores, err = s.maioresFornecedores(ctx, naSoma+" and "+doOrgao, 10, cod); err != nil {
		return out, err
	}
	if out.Formas, err = s.formasDoOrgao(ctx, cod); err != nil {
		return out, err
	}
	if out.Ramos, err = s.principaisRamos(ctx, doOrgao, cod); err != nil {
		return out, err
	}
	out.Recentes, out.RecentesCortados, err = s.contratosRecentes(ctx, doOrgao, cod)
	return out, err
}

func (s *Store) fonteFornecedores(ano int) (string, []any) {
	if ano == 0 {
		return `select f.cod_fornecedor, f.nm_fornecedor, f.raiz_cnpj, f.qt_contratos, f.vl_original, f.qt_orgaos
    from marts.mart_fornecedor as f where f.qt_contratos > 0`, nil
	}
	return `select f.cod_fornecedor, f.nm_fornecedor, f.raiz_cnpj, a.qt_contratos, a.vl_original, a.qt_orgaos
    from marts.mart_fornecedor_ano as a
    inner join marts.mart_fornecedor as f on f.cod_fornecedor = a.cod_fornecedor
    where a.ano = $1`, []any{ano}
}

func (s *Store) sqlFornecedores(q string, ano int) (string, string, []any) {
	fonte, args := s.fonteFornecedores(ano)
	cte := `with t as (` + fonte + `), r as (
    select t.*, row_number() over (order by t.vl_original desc nulls last, t.cod_fornecedor) as posicao from t
)`
	cond := []string{"true"}
	raiz := raizDaBusca(q)
	if raiz == "" {
		raiz = raizEstadual(q)
	}
	if raiz != "" {
		args = append(args, raiz)
		cond = append(cond, fmt.Sprintf("r.raiz_cnpj = $%d", len(args)))
	} else {
		for _, t := range termos(q) {
			args = append(args, t)
			cond = append(cond, fmt.Sprintf("%s like $%d", nomeSemAcento, len(args)))
		}
	}
	return cte, strings.Join(cond, " and "), args
}

func lerFornecedor(row pgx.CollectableRow) (Fornecedor, error) {
	var f Fornecedor
	err := row.Scan(&f.Posicao, &f.Nome, &f.RaizCNPJ, &f.Contratos, &f.Orgaos, &f.Valor)
	f.Nome = NomeEmpresa(f.Nome)
	_, f.Estadual = empresasEstaduais[f.RaizCNPJ]
	return f, err
}

const colunasFornecedor = `select r.posicao, r.nm_fornecedor, coalesce(r.raiz_cnpj, ''), r.qt_contratos, r.qt_orgaos,
    coalesce(r.vl_original, 0)::float8
from r where `

func (s *Store) Fornecedores(ctx context.Context, q string, ano, pagina int) (ListaFornecedores, error) {
	if strings.TrimSpace(q) != "" {
		return s.lerFornecedores(ctx, q, ano, pagina)
	}
	if pagina > 1 {
		return s.lerFornecedores(ctx, "", ano, pagina)
	}
	return guardado(ctx, s, fmt.Sprintf("fornecedores-%d", ano), func(ctx context.Context) (ListaFornecedores, error) {
		return s.lerFornecedores(ctx, "", ano, 1)
	})
}

func (s *Store) lerFornecedores(ctx context.Context, q string, ano, pagina int) (ListaFornecedores, error) {
	corte, err := s.Corte(ctx)
	if err != nil {
		return ListaFornecedores{}, err
	}
	out := ListaFornecedores{Corte: corte, Ano: ano, Pagina: pagina, PorPagina: fornecedoresPorPagina, Itens: []Fornecedor{}}
	if out.Anos, err = s.listaDeAnos(ctx); err != nil {
		return out, err
	}
	fonte, args := s.fonteFornecedores(ano)
	err = s.pool.QueryRow(ctx, fmt.Sprintf(`with t as (%s)
select count(*),
    coalesce((select sum(d.vl_original) from (select t.vl_original from t order by t.vl_original desc nulls last limit 10) as d), 0)::float8,
    (select coalesce(sum(vl_original), 0)::float8 from marts.mart_ano where tipo_instrumento <> 'ata' and (%d = 0 or ano = %d))
from t`, fonte, ano, ano), args...).Scan(&out.Empresas, &out.Dez, &out.Total)
	if err != nil || buscaBloqueada(q) {
		return out, err
	}
	cte, cond, args := s.sqlFornecedores(q, ano)
	if err = s.pool.QueryRow(ctx, cte+` select count(*) from r where `+cond, args...).Scan(&out.Registros); err != nil {
		return out, err
	}
	rows, err := s.pool.Query(ctx, cte+` `+colunasFornecedor+cond+
		fmt.Sprintf(` order by r.posicao limit %d offset %d`, fornecedoresPorPagina, (pagina-1)*fornecedoresPorPagina), args...)
	if err != nil {
		return out, err
	}
	out.Itens, err = pgx.CollectRows(rows, lerFornecedor)
	return out, err
}

const (
	// ContratosRecentes é quantos contratos a seção "Contratos recentes" mostra. Na empresa,
	// "Maiores contratos" só aparece acima desse número: até ele, a lista seria a mesma.
	ContratosRecentes = 10
	maioresContratos  = 5
	// principais é quantos nomes o resumo de uma página cita (spec 072).
	principais = 3
)

// corteDaPagina não devolve pgx.ErrNoRows: a base sem corte é falha, e não página inexistente.
func (s *Store) corteDaPagina(ctx context.Context) (Corte, error) {
	c, err := s.Corte(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		err = errors.New("marts.mart_corte está vazia")
	}
	return c, err
}

// contratosRecentes lê um a mais do que mostra, só para a legenda saber se a lista está completa.
func (s *Store) contratosRecentes(ctx context.Context, onde, chave string) (itens []Contrato, cortados bool, err error) {
	itens, err = s.contratos(ctx, semTeste+onde, ordens["recentes"], ContratosRecentes+1, 0, chave)
	if len(itens) > ContratosRecentes {
		itens, cortados = itens[:ContratosRecentes], true
	}
	return itens, cortados, err
}

// principaisRamos são os de maior valor nos contratos que entram na soma (spec 072).
func (s *Store) principaisRamos(ctx context.Context, onde string, arg any) ([]RamoValor, error) {
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`select r.ramo, r.slug_ramo, t.qt, coalesce(t.vl, 0)::float8
from (
    select c.slug_ramo, count(*) as qt, sum(c.vl_conta) as vl
    from marts.mart_contrato as c
    where %s and %s
    group by c.slug_ramo
) as t
inner join marts.mart_ramo as r on r.slug_ramo = t.slug_ramo
order by t.vl desc nulls last, r.slug_ramo
limit %d`, naSoma, onde, principais), arg)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[RamoValor])
}

// FornecedorResumo alimenta a API e a página da empresa. Só devolve pgx.ErrNoRows quando a
// empresa não existe; qualquer outra falta é erro, para a página nunca sair pela metade.
func (s *Store) FornecedorResumo(ctx context.Context, raiz string) (FornecedorResumo, error) {
	if !raizValida.MatchString(raiz) {
		return FornecedorResumo{}, pgx.ErrNoRows
	}
	corte, err := s.corteDaPagina(ctx)
	if err != nil {
		return FornecedorResumo{}, err
	}
	out := FornecedorResumo{Maiores: []Contrato{}, Corte: corte, RaizCNPJ: raiz}
	err = s.pool.QueryRow(ctx, `select nm_fornecedor, qt_estabelecimentos, qt_registros, qt_contratos, coalesce(vl_original, 0)::float8,
    coalesce(to_char(dt_primeira_assinatura, 'YYYY-MM-DD'), ''), coalesce(to_char(dt_ultima_assinatura, 'YYYY-MM-DD'), ''), qt_orgaos,
    (select count(*) from marts.mart_contrato as c where c.cod_fornecedor = $1 and `+foraDaSoma+`),
    array(select n.nm_contratado from marts.mart_fornecedor_outro_nome as n where n.cod_fornecedor = $1
        order by n.qt_registros desc, n.nm_contratado)
from marts.mart_fornecedor where raiz_cnpj = $1 and cod_fornecedor = $1`, raiz).
		Scan(&out.Nome, &out.Estabelecimentos, &out.Registros, &out.Contratos, &out.Valor, &out.Primeiro, &out.Ultimo, &out.QtOrgaos,
			&out.Fora, &out.OutrosNomes)
	if err != nil {
		return out, err
	}
	out.Nome = NomeEmpresa(out.Nome)
	_, out.Estadual = empresasEstaduais[raiz]
	if out.NoAno, _, err = s.periodo(ctx, "marts.mart_fornecedor_ano", "cod_fornecedor", corte.Ano, raiz); err != nil {
		return out, err
	}
	if out.BensNoAno, err = s.bensNoAno(ctx, "mart_fornecedor_ano", "cod_fornecedor", corte.Ano, raiz); err != nil {
		return out, err
	}
	if out.Pago, err = s.pagoPorAno(ctx, "mart_fornecedor_pagamento_ano", "cod_fornecedor", raiz); err != nil {
		return out, err
	}
	if out.PorAno, err = s.assinadoPagoPorAno(ctx, "mart_fornecedor_assinado_pago_ano", "cod_fornecedor", raiz); err != nil {
		return out, err
	}
	const dele = "c.cod_fornecedor = $1"
	if out.Anos, err = s.anosDe(ctx, dele, raiz); err != nil {
		return out, err
	}
	rows, err := s.pool.Query(ctx, `select max(o.nm_orgao_lista), max(c.slug_orgao), count(*), coalesce(sum(c.vl_conta), 0)::float8
from marts.mart_contrato as c
inner join marts.mart_orgao as o on o.cod_unidade_gestora = c.cod_unidade_gestora
where `+naSoma+` and `+dele+`
group by c.cod_unidade_gestora
order by sum(c.vl_conta) desc nulls last, c.cod_unidade_gestora
limit 10`, raiz)
	if err != nil {
		return out, err
	}
	if out.Orgaos, err = pgx.CollectRows(rows, pgx.RowToStructByPos[OrgaoValor]); err != nil {
		return out, err
	}
	if out.Contratos > ContratosRecentes {
		if out.Maiores, err = s.contratos(ctx, naSoma+" and "+dele, ordens["soma"], maioresContratos, 0, raiz); err != nil {
			return out, err
		}
	}
	if out.Ramos, err = s.principaisRamos(ctx, dele, raiz); err != nil {
		return out, err
	}
	out.Recentes, out.RecentesCortados, err = s.contratosRecentes(ctx, dele, raiz)
	return out, err
}

// Buscar procura nos três assuntos e devolve até cinco de cada.
func (s *Store) Buscar(ctx context.Context, q string) (Busca, error) {
	out := Busca{Orgaos: []ItemBusca{}, Fornecedores: []ItemBusca{}, Contratos: []ItemBusca{}}
	partes := strings.Fields(normalizar(q))
	if len([]rune(strings.Join(partes, ""))) < 2 || buscaBloqueada(q) {
		return out, nil
	}
	orgaos, err := s.orgaosDoAno(ctx, 0)
	if err != nil {
		return out, err
	}
	for _, o := range orgaos {
		if len(out.Orgaos) == 5 {
			break
		}
		if casaOrgao(o, partes) {
			out.Orgaos = append(out.Orgaos, ItemBusca{Titulo: o.Nome, Apoio: plural(o.Contratos, "contrato", "contratos"), Href: "/orgaos/" + o.Slug})
		}
	}
	cte, cond, args := s.sqlFornecedores(q, 0)
	rows, err := s.pool.Query(ctx, cte+` `+colunasFornecedor+cond+` and r.raiz_cnpj is not null order by r.posicao limit 5`, args...)
	if err != nil {
		return out, err
	}
	empresas, err := pgx.CollectRows(rows, lerFornecedor)
	if err != nil {
		return out, err
	}
	for _, f := range empresas {
		out.Fornecedores = append(out.Fornecedores, ItemBusca{
			Titulo: f.Nome, Apoio: plural(f.Contratos, "contrato", "contratos"), Href: "/fornecedores/" + f.RaizCNPJ,
		})
	}
	onde, args := Recorte{Q: q}.onde()
	contratos, err := s.contratos(ctx, onde, ordens["relevante"], 5, 0, args...)
	if err != nil {
		return out, err
	}
	for _, c := range contratos {
		out.Contratos = append(out.Contratos, ItemBusca{Titulo: encurtar(c.Objeto, 90), Apoio: c.Numero + ", " + c.Orgao, Href: c.Href})
	}
	return out, nil
}

func plural(n int64, um, varios string) string {
	if n == 1 {
		return "1 " + um
	}
	return milhar(n) + " " + varios
}

func milhar(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}
