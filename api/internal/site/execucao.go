package site

import (
	"context"
	"errors"
	"fmt"
	"strconv"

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

// AnoResumo compara contratado e pago dos mesmos contratos, os assinados no ano. Alimenta a API e a
// página do ano (spec 072), com a mesma regra de erro de FornecedorResumo.
func (s *Store) AnoResumo(ctx context.Context, ano int) (AnoResumo, error) {
	return daCarga(ctx, s, "ano-"+strconv.Itoa(ano), func(ctx context.Context) (AnoResumo, error) { return s.lerAnoResumo(ctx, ano) })
}

func (s *Store) lerAnoResumo(ctx context.Context, ano int) (r AnoResumo, err error) {
	if err = s.AnoExiste(ctx, ano); err != nil {
		return r, err
	}
	r.Ano = ano
	if r.Corte, err = s.corteDaPagina(ctx); err != nil {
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
	if r.Comparacao, err = s.comparacao(ctx, ano); err != nil {
		return r, err
	}
	if r.Distribuicao, err = s.distribuicaoDoAno(ctx, ano); err != nil {
		return r, err
	}
	return r, s.principaisDoAno(ctx, &r)
}

// principaisDoAno lê os de maior valor nas tabelas por ano, as mesmas das listas (spec 072).
func (s *Store) principaisDoAno(ctx context.Context, r *AnoResumo) error {
	fim := fmt.Sprintf(" where a.ano = $1 and a.qt_contratos > 0 order by a.vl_original desc nulls last, 2 limit %d", principais)
	rows, err := s.pool.Query(ctx, `select o.nm_orgao_lista, o.slug_orgao, a.qt_contratos, coalesce(a.vl_original, 0)::float8
from marts.mart_orgao_ano as a
inner join marts.mart_orgao as o on o.cod_unidade_gestora = a.cod_unidade_gestora`+fim, r.Ano)
	if err != nil {
		return err
	}
	if r.Orgaos, err = pgx.CollectRows(rows, pgx.RowToStructByPos[OrgaoValor]); err != nil {
		return err
	}
	rows, err = s.pool.Query(ctx, `select f.nm_fornecedor, coalesce(f.raiz_cnpj, ''), a.qt_contratos, coalesce(a.vl_original, 0)::float8
from marts.mart_fornecedor_ano as a
inner join marts.mart_fornecedor as f on f.cod_fornecedor = a.cod_fornecedor`+fim, r.Ano)
	if err != nil {
		return err
	}
	if r.Fornecedores, err = pgx.CollectRows(rows, pgx.RowToStructByPos[FornecedorValor]); err != nil {
		return err
	}
	for i := range r.Fornecedores {
		r.Fornecedores[i].Nome = NomeEmpresa(r.Fornecedores[i].Nome)
	}
	rows, err = s.pool.Query(ctx, `select r.ramo, r.slug_ramo, a.qt_contratos, coalesce(a.vl_original, 0)::float8
from marts.mart_ramo_ano as a
inner join marts.mart_ramo as r on r.slug_ramo = a.slug_ramo`+fim, r.Ano)
	if err != nil {
		return err
	}
	r.Ramos, err = pgx.CollectRows(rows, pgx.RowToStructByPos[RamoValor])
	return err
}

// parcelasDoContrato lê a parcela estimada por ano do contrato (spec 065).
func (s *Store) parcelasDoContrato(ctx context.Context, codUG, nuContrato string) ([]ParcelaAno, error) {
	rows, err := s.pool.Query(ctx, `select ano, vl_parcela::float8
from marts.mart_contrato_parcela_ano
where cod_unidade_gestora = $1 and nu_contrato = $2
order by ano`, codUG, nuContrato)
	if err != nil {
		return nil, err
	}
	parcelas, err := pgx.CollectRows(rows, pgx.RowToStructByPos[ParcelaAno])
	if err != nil || len(parcelas) == 0 {
		return nil, err
	}
	return parcelas, nil
}

// distribuicaoDoAno agrega para quais anos vale o valor de bens e serviços assinado no ano (spec 065).
func (s *Store) distribuicaoDoAno(ctx context.Context, ano int) (*DistribuicaoPrazo, error) {
	d := &DistribuicaoPrazo{
		Linhas:     []ParcelaDistribuicao{},
		SemDivisao: []SemDivisaoMotivo{},
	}
	err := s.pool.QueryRow(ctx, `select
    coalesce(sum(vl_parcela), 0)::float8,
    count(distinct (cod_unidade_gestora, nu_contrato))::bigint,
    coalesce(sum(vl_parcela) filter (where ano > $1), 0)::float8
from marts.mart_contrato_parcela_ano
where ano_assinatura = $1 and not fl_depois_do_corte`, ano).
		Scan(&d.TotalDividido, &d.ContratosDivididos, &d.ValorAnosSeguintes)
	if err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, `with agrupado as (
    select
        case
            when ano < $1 then 'anteriores'
            when ano >= $1 + 6 then 'futuro'
            else ano::text
        end as chave,
        case
            when ano < $1 then 0
            when ano >= $1 + 6 then 2
            else 1
        end as ordem_grupo,
        case
            when ano < $1 then 0
            when ano >= $1 + 6 then $1 + 6
            else ano
        end as ordem_ano,
        cod_unidade_gestora,
        nu_contrato,
        vl_parcela
    from marts.mart_contrato_parcela_ano
    where ano_assinatura = $1 and not fl_depois_do_corte
)
select
    chave,
    case
        when chave = 'anteriores' then 'Anos anteriores'
        when chave = 'futuro' then ($1 + 6)::text || ' em diante'
        else chave
    end as rotulo,
    count(distinct (cod_unidade_gestora, nu_contrato))::bigint,
    sum(vl_parcela)::float8
from agrupado
group by chave, ordem_grupo, ordem_ano
order by ordem_grupo, ordem_ano`, ano)
	if err != nil {
		return nil, err
	}
	if d.Linhas, err = pgx.CollectRows(rows, pgx.RowToStructByPos[ParcelaDistribuicao]); err != nil {
		return nil, err
	}

	rowsSem, err := s.pool.Query(ctx, `with divididos as (
    select distinct cod_unidade_gestora, nu_contrato
    from marts.mart_contrato_parcela_ano
    where ano_assinatura = $1 and not fl_depois_do_corte
)
select
    case
        when not c.fl_prazo_confirmado then 'prazo não confirmado'
        when c.origem_valor not in ('original', 'assinatura') then 'contados pelo valor final ou empenhado'
        else 'prazo acima de 10 anos'
    end as motivo,
    count(*)::bigint,
    coalesce(sum(c.vl_conta), 0)::float8
from marts.mart_contrato as c
left join divididos as d
    on c.cod_unidade_gestora = d.cod_unidade_gestora
    and c.nu_contrato = d.nu_contrato
where c.ano_assinatura = $1
    and c.fl_conta_no_total
    and c.fl_bens_servicos
    and not c.fl_depois_do_corte
    and d.nu_contrato is null
group by 1
order by sum(c.vl_conta) desc, 1`, ano)
	if err != nil {
		return nil, err
	}
	if d.SemDivisao, err = pgx.CollectRows(rowsSem, pgx.RowToStructByPos[SemDivisaoMotivo]); err != nil {
		return nil, err
	}
	for _, m := range d.SemDivisao {
		d.ContratosSemDiv += m.Contratos
		d.TotalSemDivisao += m.Valor
	}
	if d.ContratosDivididos == 0 && d.ContratosSemDiv == 0 {
		return nil, nil
	}
	return d, nil
}
