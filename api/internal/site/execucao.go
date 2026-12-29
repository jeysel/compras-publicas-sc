package site

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Unidades gestoras que publicaram quase todos os pagamentos sem número de contrato até determinado ano (spec 062).
var orgaosPagamentoSemContrato = map[string]int{
	"480091": 2022, // Fundo Estadual de Saúde: 0,2% a 0,9% do valor com número de contrato até 2022
	"150001": 2019, // Defensoria Pública do Estado de SC: 0% a 1,4% do valor com número de contrato até 2019
}

func avisoPagamentoOrgao(codUG string) string {
	ate, ok := orgaosPagamentoSemContrato[codUG]
	if !ok {
		return ""
	}
	return fmt.Sprintf("Até %d, quase todos os pagamentos deste órgão foram publicados sem o número do contrato e não aparecem aqui.", ate)
}

func avisoPagamentoContrato(codUG string, anoAssinatura int) string {
	ate, ok := orgaosPagamentoSemContrato[codUG]
	if !ok || anoAssinatura == 0 || anoAssinatura > ate {
		return ""
	}
	return fmt.Sprintf("Pagamentos até %d foram publicados sem o número do contrato e podem não estar nesta conta.", ate)
}

// O pago nunca entra nas somas do site, e o empenhado só sai com o ano (spec 055).

const (
	// pagoNoCSV deixa vazio o que não é total: contrato anterior aos dados, e o
	// registro repetido, que tem os pagamentos na obra que conta.
	pagoNoCSV = `case when periodo.dt_pago_ate is not null then pago.vl_pago end::text,
    coalesce(to_char(periodo.dt_pago_ate, 'YYYY-MM-DD'), '')`

	juntasPago = `
left join marts.mart_contrato_pagamento as pago
    on pago.cod_unidade_gestora = c.cod_unidade_gestora and pago.nu_contrato = c.nu_contrato
left join marts.mart_documentos_corte as periodo
    on periodo.mes_pago_inicio <= date_trunc('month', c.dt_assinatura) and coalesce(c.motivo_fora, '') not in ('repetido', 'mudou_unidade', 'outro_numero')`
)

// execucao devolve nulo enquanto não houver pagamentos carregados.
func (s *Store) execucao(ctx context.Context, slugOrgao, slugContrato string) (*Execucao, error) {
	var e Execucao
	err := s.pool.QueryRow(ctx, `select to_char(periodo.mes_pago_inicio, 'YYYY-MM-DD'), to_char(periodo.dt_pago_ate, 'YYYY-MM-DD'),
    periodo.mes_pago_inicio <= date_trunc('month', c.dt_assinatura),
    pago.vl_pago::float8, coalesce(pago.vl_pago_outra_unidade, 0)::float8
from marts.mart_contrato as c
cross join marts.mart_documentos_corte as periodo
left join marts.mart_contrato_pagamento as pago
    on pago.cod_unidade_gestora = c.cod_unidade_gestora and pago.nu_contrato = c.nu_contrato
where c.slug_orgao = $1 and c.slug_contrato = $2`, slugOrgao, slugContrato).
		Scan(&e.Desde, &e.Ate, &e.Completa, &e.Pago, &e.OutraUG)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// Do primeiro ao último ano com documento, sem pular nenhum.
	rows, err := s.pool.Query(ctx, `with documentos as (
    select e.ano, e.vl_empenhado_ano, e.vl_pago
    from marts.mart_contrato_execucao_ano as e
    inner join marts.mart_contrato as c on c.cod_unidade_gestora = e.cod_unidade_gestora and c.nu_contrato = e.nu_contrato
    where c.slug_orgao = $1 and c.slug_contrato = $2
),
carregados as (
    select extract(year from mes)::integer as ano,
        count(*) filter (where etapa = 'empenho') = count(*) filter (where etapa = 'pagamento') as fl_empenhos
    from marts.mart_documentos_mes
    group by 1
)
select a.ano, case when k.fl_empenhos then coalesce(d.vl_empenhado_ano, 0) end::float8, coalesce(d.vl_pago, 0)::float8
from (select generate_series(min(ano), max(ano)) as ano from documentos) as a
left join documentos as d on d.ano = a.ano
left join carregados as k on k.ano = a.ano
order by a.ano`, slugOrgao, slugContrato)
	if err != nil {
		return nil, err
	}
	e.Anos, err = pgx.CollectRows(rows, pgx.RowToStructByPos[ExecucaoAno])
	return &e, err
}

// AnoExiste devolve pgx.ErrNoRows para ano sem contrato nas somas.
func (s *Store) AnoExiste(ctx context.Context, ano int) error {
	var n int
	return s.pool.QueryRow(ctx, `select ano from marts.mart_ano where ano = $1 and tipo_instrumento <> 'ata' limit 1`, ano).Scan(&n)
}

// AnoResumo compara contratado e pago dos mesmos contratos, os assinados no ano.
func (s *Store) AnoResumo(ctx context.Context, ano int) (r AnoResumo, err error) {
	if err = s.AnoExiste(ctx, ano); err != nil {
		return r, err
	}
	r.Ano = ano
	if r.Corte, err = s.Corte(ctx); err != nil {
		return r, err
	}
	if r.Anos, err = s.listaDeAnos(ctx); err != nil {
		return r, err
	}
	err = s.pool.QueryRow(ctx, `select
    coalesce((select to_char(dt_pago_ate, 'YYYY-MM-DD') from marts.mart_documentos_corte where make_date($1, 1, 1) >= mes_pago_inicio), ''),
    exists (select 1 from marts.mart_documentos_cobertura
        where etapa = 'pagamento' and sistema_origem = 'SICOP' and regra = 'fora_da_base' and ano = $1)`, ano).Scan(&r.PagoAte, &r.ObrasForaDaBase)
	if err != nil {
		return r, err
	}
	rows, err := s.pool.Query(ctx, `select
    case when grouping(a.tipo_instrumento = 'obra') = 1 then 'total' when a.tipo_instrumento = 'obra' then 'obras' else 'bens_e_servicos' end,
    sum(a.qt_contratos)::bigint, coalesce(sum(a.vl_original), 0)::float8, sum(p.qt_com_pagamento)::bigint, sum(p.vl_pago)::float8
from marts.mart_ano as a
left join marts.mart_ano_pagamento as p on p.ano = a.ano and p.tipo_instrumento = a.tipo_instrumento
where a.ano = $1 and a.tipo_instrumento <> 'ata'
group by grouping sets ((a.tipo_instrumento = 'obra'), ())
order by grouping(a.tipo_instrumento = 'obra'), a.tipo_instrumento = 'obra'`, ano)
	if err != nil {
		return r, err
	}
	if r.Grupos, err = pgx.CollectRows(rows, pgx.RowToStructByPos[AnoGrupo]); err != nil {
		return r, err
	}
	if r.Formas, err = s.formasDoAno(ctx, ano); err != nil {
		return r, err
	}
	r.Comparacao, err = s.comparacao(ctx, ano)
	return r, err
}
