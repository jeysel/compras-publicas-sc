package site

import (
	"context"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
)

// Ramos devolve os 21 ramos em um ano (com comparação contra o mesmo período
// do ano anterior) ou somando todos os anos quando ano == 0 (spec 063).
func (s *Store) Ramos(ctx context.Context, ano int, ordenar string) (ListaRamos, error) {
	if ordenar == "" {
		ordenar = "valor"
	}
	return guardado(ctx, s, fmt.Sprintf("ramos-%d-%s", ano, ordenar), func(ctx context.Context) (ListaRamos, error) {
		corte, err := s.Corte(ctx)
		if err != nil {
			return ListaRamos{}, err
		}
		out := ListaRamos{Corte: corte, Ano: ano, Itens: []RamoLinha{}}
		if out.Anos, err = s.listaDeAnos(ctx); err != nil {
			return out, err
		}

		var sql string
		var args []any
		if ano == 0 {
			sql = `with t as (
    select c.slug_ramo, count(*) as qt, sum(c.vl_conta) as vl,
        percentile_cont(0.5) within group (order by c.vl_conta) as mediana
    from marts.mart_contrato as c where ` + naSoma + ` group by c.slug_ramo
), maiores as (
    select distinct on (c.slug_ramo) c.slug_ramo, c.nu_contrato, c.slug_orgao, c.slug_contrato, c.vl_conta
    from marts.mart_contrato as c where ` + naSoma + `
    order by c.slug_ramo, c.vl_conta desc nulls last, c.nu_contrato
)
select r.ramo, r.slug_ramo,
    coalesce(t.qt, 0), coalesce(t.vl, 0)::float8,
    0::bigint, 0::float8,
    t.mediana::float8, m.vl_conta::float8,
    coalesce(m.nu_contrato, ''), coalesce(m.slug_orgao, ''), coalesce(m.slug_contrato, '')
from marts.mart_ramo as r
left join t on t.slug_ramo = r.slug_ramo
left join maiores as m on m.slug_ramo = r.slug_ramo`
		} else {
			args = []any{ano}
			qtAnt, vlAnt := "coalesce(ant.qt_contratos, 0)", "coalesce(ant.vl_original, 0)::float8"
			anterior := "marts.mart_ramo_ano"
			if ano > corte.Ano {
				// Virada de ano: a tabela guarda o mesmo período do ano da página inicial, não
				// o do ano novo. Só conta o sistema que já tem dados dele (spec 057, R49/R50).
				anterior = `(
    select c.slug_ramo, $1::int - 1 as ano, count(*) as qt_mesmo_periodo, sum(c.vl_conta) as vl_original_mesmo_periodo
    from marts.mart_contrato as c
    cross join marts.mart_corte as corte
    where ` + naSoma + ` and c.ano_assinatura = $1::int - 1
        and case when c.sistema_origem = 'SICOP' then
            extract(year from corte.dt_carga_sicop)::int >= $1::int
            and to_char(c.dt_assinatura, 'MMDD') <= to_char(corte.dt_carga_sicop, 'MMDD')
        else
            extract(year from corte.dt_carga_sigef)::int >= $1::int
            and to_char(c.dt_assinatura, 'MMDD') <= to_char(corte.dt_carga_sigef, 'MMDD')
        end
    group by c.slug_ramo)`
			}
			if ano >= corte.Ano {
				qtAnt, vlAnt = "coalesce(ant.qt_mesmo_periodo, 0)", "coalesce(ant.vl_original_mesmo_periodo, 0)::float8"
			}
			sql = fmt.Sprintf(`select r.ramo, r.slug_ramo,
    coalesce(a.qt_contratos, 0), coalesce(a.vl_original, 0)::float8,
    %s, %s,
    a.vl_mediana::float8, a.vl_maior_contrato::float8,
    coalesce(a.nu_maior_contrato, ''), coalesce(a.slug_orgao_maior_contrato, ''), coalesce(a.slug_maior_contrato, '')
from marts.mart_ramo as r
left join marts.mart_ramo_ano as a on a.slug_ramo = r.slug_ramo and a.ano = $1
left join %s as ant on ant.slug_ramo = r.slug_ramo and ant.ano = $1 - 1`, qtAnt, vlAnt, anterior)
		}

		rows, err := s.pool.Query(ctx, sql, args...)
		if err != nil {
			return out, err
		}
		itens, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (RamoLinha, error) {
			var it RamoLinha
			var so, sc string
			err := row.Scan(&it.Nome, &it.Slug, &it.Contratos, &it.Valor, &it.ContratosAnterior, &it.ValorAnterior,
				&it.Mediana, &it.Maior, &it.MaiorNum, &so, &sc)
			if so != "" && sc != "" {
				it.MaiorHref = hrefContrato(so, sc)
			}
			return it, err
		})
		if err != nil {
			return out, err
		}
		for _, it := range itens {
			out.Total += it.Valor
			out.Contratos += it.Contratos
		}
		sort.SliceStable(itens, func(i, j int) bool {
			switch ordenar {
			case "contratos":
				if itens[i].Contratos != itens[j].Contratos {
					return itens[i].Contratos > itens[j].Contratos
				}
			case "nome":
				if (itens[i].Slug == "outros") != (itens[j].Slug == "outros") {
					return itens[i].Slug != "outros"
				}
				return itens[i].Nome < itens[j].Nome
			default:
				if itens[i].Valor != itens[j].Valor {
					return itens[i].Valor > itens[j].Valor
				}
			}
			return itens[i].Nome < itens[j].Nome
		})
		out.Itens = itens
		return out, nil
	})
}

// RamoPagina alimenta a API e a página do ramo (specs 063 e 072), com a mesma regra de erro de FornecedorResumo.
func (s *Store) RamoPagina(ctx context.Context, slug string) (RamoPagina, error) {
	return daCarga(ctx, s, "ramo-"+slug, func(ctx context.Context) (RamoPagina, error) { return s.lerRamoPagina(ctx, slug) })
}

func (s *Store) lerRamoPagina(ctx context.Context, slug string) (RamoPagina, error) {
	corte, err := s.corteDaPagina(ctx)
	if err != nil {
		return RamoPagina{}, err
	}
	out := RamoPagina{
		Corte: corte, Slug: slug,
		Anos: []Ano{}, Orgaos: []OrgaoValor{}, Fornecedores: []FornecedorValor{},
		MaioresNoAno: []Contrato{}, Formas: []FormaValor{},
	}
	err = s.pool.QueryRow(ctx, `select ramo,
    coalesce(to_char(dt_primeiro_contrato, 'YYYY-MM-DD'), ''),
    coalesce(to_char(dt_ultimo_contrato, 'YYYY-MM-DD'), ''),
    qt_contratos, coalesce(vl_original, 0)::float8
from marts.mart_ramo where slug_ramo = $1`, slug).
		Scan(&out.Nome, &out.Primeiro, &out.Ultimo, &out.Contratos, &out.Valor)
	if err != nil {
		return out, err
	}
	if out.NoAno, out.Mediana, err = s.periodoRamo(ctx, corte.Ano, slug); err != nil {
		return out, err
	}
	if out.BensNoAno, err = s.bensNoAno(ctx, "mart_ramo_ano", "slug_ramo", corte.Ano, slug); err != nil {
		return out, err
	}
	const doRamo = "c.slug_ramo = $1"
	if out.Anos, err = s.anosDe(ctx, doRamo, slug); err != nil {
		return out, err
	}
	rows, err := s.pool.Query(ctx, `select max(o.nm_orgao_lista), max(c.slug_orgao), count(*), coalesce(sum(c.vl_conta), 0)::float8
from marts.mart_contrato as c
inner join marts.mart_orgao as o on o.cod_unidade_gestora = c.cod_unidade_gestora
where `+naSoma+` and `+doRamo+`
group by c.cod_unidade_gestora
order by sum(c.vl_conta) desc nulls last, c.cod_unidade_gestora
limit 10`, slug)
	if err != nil {
		return out, err
	}
	if out.Orgaos, err = pgx.CollectRows(rows, pgx.RowToStructByPos[OrgaoValor]); err != nil {
		return out, err
	}
	if out.Fornecedores, err = s.maioresFornecedores(ctx, naSoma+" and "+doRamo, 10, slug); err != nil {
		return out, err
	}
	if out.MaioresNoAno, err = s.contratos(ctx, naSoma+" and "+doRamo+" and c.ano_assinatura = $2", ordens["soma"], 10, 0, slug, corte.Ano); err != nil {
		return out, err
	}
	out.Formas, err = s.formasDoRamo(ctx, slug)
	return out, err
}

func (s *Store) periodoRamo(ctx context.Context, ano int, slug string) (Periodo, *float64, error) {
	var p Periodo
	var mediana *float64
	err := s.pool.QueryRow(ctx, `select
    coalesce(sum(qt_contratos) filter (where ano = $1), 0)::bigint,
    coalesce(sum(vl_original) filter (where ano = $1), 0)::float8,
    max(vl_mediana) filter (where ano = $1)::float8,
    coalesce(sum(qt_mesmo_periodo) filter (where ano = $1 - 1), 0)::bigint,
    coalesce(sum(vl_original_mesmo_periodo) filter (where ano = $1 - 1), 0)::float8
from marts.mart_ramo_ano where slug_ramo = $2 and ano in ($1, $1 - 1)`, ano, slug).
		Scan(&p.Contratos, &p.Valor, &mediana, &p.ContratosAnterior, &p.ValorAnterior)
	return p, mediana, err
}

func (s *Store) formasDoAno(ctx context.Context, ano int) ([]FormaValor, error) {
	rows, err := s.pool.Query(ctx, `select
    forma_contratacao,
    slug_forma_contratacao,
    qt_contratos,
    coalesce(vl_original, 0)::float8,
    slug_forma_contratacao = 'nao-informado' and exists (
        select 1 from marts.mart_contrato
        where fl_conta_no_total and not fl_depois_do_corte
          and ano_assinatura = $1 and tipo_instrumento = 'obra'
          and slug_forma_contratacao = 'nao-informado'
    )
from marts.mart_ano_forma_contratacao
where ano = $1
order by case when slug_forma_contratacao = 'nao-informado' then 1 else 0 end, vl_original desc nulls last, forma_contratacao`, ano)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[FormaValor])
}

func (s *Store) formasDoOrgao(ctx context.Context, codUG string) ([]FormaValor, error) {
	rows, err := s.pool.Query(ctx, `select
    forma_contratacao,
    slug_forma_contratacao,
    sum(qt_contratos)::bigint,
    coalesce(sum(vl_original), 0)::float8,
    slug_forma_contratacao = 'nao-informado' and exists (
        select 1 from marts.mart_contrato
        where fl_conta_no_total and not fl_depois_do_corte
          and cod_unidade_gestora = $1 and tipo_instrumento = 'obra'
          and slug_forma_contratacao = 'nao-informado'
    )
from marts.mart_orgao_forma_contratacao
where cod_unidade_gestora = $1
group by forma_contratacao, slug_forma_contratacao
order by case when slug_forma_contratacao = 'nao-informado' then 1 else 0 end, sum(vl_original) desc nulls last, forma_contratacao`, codUG)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[FormaValor])
}

func (s *Store) formasDoRamo(ctx context.Context, slug string) ([]FormaValor, error) {
	rows, err := s.pool.Query(ctx, `select
    forma_contratacao,
    slug_forma_contratacao,
    sum(qt_contratos)::bigint,
    coalesce(sum(vl_original), 0)::float8,
    slug_forma_contratacao = 'nao-informado' and exists (
        select 1 from marts.mart_contrato
        where fl_conta_no_total and not fl_depois_do_corte
          and slug_ramo = $1 and tipo_instrumento = 'obra'
          and slug_forma_contratacao = 'nao-informado'
    )
from marts.mart_ramo_forma_contratacao
where slug_ramo = $1
group by forma_contratacao, slug_forma_contratacao
order by case when slug_forma_contratacao = 'nao-informado' then 1 else 0 end, sum(vl_original) desc nulls last, forma_contratacao`, slug)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[FormaValor])
}
