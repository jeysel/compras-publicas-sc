package site

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Valor na assinatura, prazo e equivalente a 12 meses (spec 058). As contas são do dbt.

// novaLei vale para bens e serviços assinados por mais de 13 meses. A lei permite o
// prazo; o site não diz que o contrato será renovado.
const novaLei = `coalesce(c.fl_bens_servicos and c.qt_meses_assinatura > 13 and c.nm_modalidade like '%14.133%', false)`

// Alteracao é uma linha da ficha oficial que mudou o valor ou o prazo.
type Alteracao struct {
	Data  string  `json:"data"`
	Tipo  string  `json:"tipo" doc:"Como na fonte, com o item alterado"`
	Valor float64 `json:"valor"`
}

// ContaAssinatura mostra como se chegou ao valor na assinatura:
// atualizado menos as alterações feitas depois.
type ContaAssinatura struct {
	Atualizado float64         `json:"valor_atualizado"`
	Mudancas   float64         `json:"soma_das_alteracoes" doc:"Com sinal"`
	Assinatura float64         `json:"valor_na_assinatura"`
	Alteracoes []Alteracao     `json:"alteracoes" nullable:"false"`
	PorAno     []AlteracoesAno `json:"alteracoes_por_ano" nullable:"false" doc:"Os anos somam soma_das_alteracoes"`
}

// AlteracoesFicha são as alterações da ficha oficial em contrato cujo original publicado
// já é o valor na assinatura (spec 060).
type AlteracoesFicha struct {
	Mudancas   float64         `json:"soma_das_alteracoes" doc:"Com sinal"`
	Fonte      string          `json:"fonte"`
	Data       string          `json:"data"`
	Alteracoes []Alteracao     `json:"alteracoes" nullable:"false"`
	PorAno     []AlteracoesAno `json:"alteracoes_por_ano" nullable:"false" doc:"Os anos somam soma_das_alteracoes"`
}

// AlteracoesAno junta as alterações de um ano (spec 059).
type AlteracoesAno struct {
	Ano        int      `json:"ano"`
	DatasPrazo []string `json:"datas_das_alteracoes_de_prazo" nullable:"false" doc:"Sem repetir"`
	Valor      float64  `json:"valor" doc:"Soma das alterações de valor, com sinal"`
}

// contaDaAssinatura devolve nulo quando não há conta a mostrar: o valor veio do contrato
// assinado, ou o atualizado mudou depois da leitura.
func (s *Store) contaDaAssinatura(ctx context.Context, slugOrgao, slugContrato string) (*ContaAssinatura, error) {
	var c ContaAssinatura
	var lista string
	err := s.pool.QueryRow(ctx, `select a.vl_atual_conferido::float8, a.vl_alteracoes::float8, a.vl_assinatura::float8, coalesce(a.alteracoes, '')
from marts.mart_contrato_assinatura as a
inner join marts.mart_contrato as c on c.cod_unidade_gestora = a.cod_unidade_gestora and c.nu_contrato = a.nu_contrato
where c.slug_orgao = $1 and c.slug_contrato = $2 and a.fl_corrigido and a.fl_conta_fecha`, slugOrgao, slugContrato).
		Scan(&c.Atualizado, &c.Mudancas, &c.Assinatura, &lista)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.Alteracoes = lerAlteracoes(lista)
	c.PorAno, err = s.alteracoesPorAno(ctx, slugOrgao, slugContrato)
	return &c, err
}

// alteracoesDaFicha devolve as alterações da ficha oficial quando o original publicado
// já é o valor na assinatura e a soma fecha com o atualizado (spec 060).
func (s *Store) alteracoesDaFicha(ctx context.Context, slugOrgao, slugContrato string) (*AlteracoesFicha, error) {
	var a AlteracoesFicha
	var lista string
	err := s.pool.QueryRow(ctx, `select a.vl_alteracoes::float8, a.fonte, to_char(a.dt_leitura, 'YYYY-MM-DD'), coalesce(a.alteracoes, '')
from marts.mart_contrato_assinatura as a
inner join marts.mart_contrato as c on c.cod_unidade_gestora = a.cod_unidade_gestora and c.nu_contrato = a.nu_contrato
where c.slug_orgao = $1 and c.slug_contrato = $2 and not a.fl_corrigido and a.fl_conta_fecha`, slugOrgao, slugContrato).
		Scan(&a.Mudancas, &a.Fonte, &a.Data, &lista)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.Alteracoes = lerAlteracoes(lista)
	a.PorAno, err = s.alteracoesPorAno(ctx, slugOrgao, slugContrato)
	return &a, err
}

func (s *Store) alteracoesPorAno(ctx context.Context, slugOrgao, slugContrato string) ([]AlteracoesAno, error) {
	rows, err := s.pool.Query(ctx, `select a.ano, coalesce(string_to_array(nullif(a.datas_prazo, ''), ';'), '{}'), a.vl_alteracoes::float8
from marts.mart_contrato_alteracao_ano as a
inner join marts.mart_contrato as c on c.cod_unidade_gestora = a.cod_unidade_gestora and c.nu_contrato = a.nu_contrato
where c.slug_orgao = $1 and c.slug_contrato = $2
order by a.ano`, slugOrgao, slugContrato)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AlteracoesAno])
}

// lerAlteracoes separa "data;tipo;item;valor|...". Linha fora do formato é pulada.
func lerAlteracoes(lista string) []Alteracao {
	out := []Alteracao{}
	for l := range strings.SplitSeq(lista, "|") {
		p := strings.Split(l, ";")
		if len(p) != 4 {
			continue
		}
		v, err := strconv.ParseFloat(p[3], 64)
		if err != nil {
			continue
		}
		tipo := p[1]
		if p[2] != "" {
			tipo += ": " + strings.ToLower(p[2])
		}
		out = append(out, Alteracao{Data: p[0], Tipo: tipo, Valor: v})
	}
	return out
}

// BensServicos são os contratos de bens e serviços de um ano. O equivalente é uma conta
// do site, não um dado oficial.
type BensServicos struct {
	Contratos   int64   `json:"contratos"`
	Assinado    float64 `json:"valor_na_assinatura"`
	Equivalente float64 `json:"equivalente_12_meses" doc:"Conta do site: contrato com prazo acima de 13 meses entra pelo valor na assinatura ÷ meses × 12"`
	SemPrazo    int64   `json:"prazo_nao_confirmado" doc:"Contratos que entram com o valor sem dividir"`
}

// bensNoAno fica zerado quando o órgão ou a empresa não contratou no ano.
func (s *Store) bensNoAno(ctx context.Context, tabela, coluna string, ano int, chave string) (b BensServicos, err error) {
	err = s.pool.QueryRow(ctx, `select qt_bens_servicos, vl_bens_servicos::float8, vl_equivalente::float8, qt_prazo_nao_confirmado
from marts.`+tabela+` where `+coluna+` = $1 and ano = $2`, chave, ano).Scan(&b.Contratos, &b.Assinado, &b.Equivalente, &b.SemPrazo)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return b, err
}

// ComparacaoAno põe o ano ao lado do anterior. O ano incompleto só se compara com os
// mesmos dias do anterior.
type ComparacaoAno struct {
	Ano                 BensServicos `json:"bens_e_servicos"`
	Total               float64      `json:"total"`
	TotalAnterior       float64      `json:"total_anterior"`
	AssinadoAnterior    float64      `json:"bens_e_servicos_anterior"`
	EquivalenteAnterior float64      `json:"equivalente_12_meses_anterior"`
	PrazoLongo          float64      `json:"valor_prazo_longo" doc:"Parte assinada por mais de 13 meses, com prazo confirmado"`
}

func (s *Store) comparacao(ctx context.Context, ano int) (*ComparacaoAno, error) {
	corte, err := s.Corte(ctx)
	if err != nil {
		return nil, err
	}
	var c ComparacaoAno
	err = s.pool.QueryRow(ctx, `with total as (
    select ano, sum(vl_original) as vl, sum(vl_original_mesmo_periodo) as vl_mesmo_periodo
    from marts.mart_ano where tipo_instrumento <> 'ata' group by ano
)
select a.qt_contratos, a.vl_assinado::float8, a.vl_equivalente::float8, a.qt_prazo_nao_confirmado, a.vl_prazo_longo::float8,
    coalesce(t.vl, 0)::float8,
    coalesce(case when a.fl_incompleto then ta.vl_mesmo_periodo else ta.vl end, 0)::float8,
    coalesce(case when a.fl_incompleto then b.vl_assinado_mesmo_periodo else b.vl_assinado end, 0)::float8,
    coalesce(case when a.fl_incompleto then b.vl_equivalente_mesmo_periodo else b.vl_equivalente end, 0)::float8
from marts.mart_ano_equivalente as a
left join marts.mart_ano_equivalente as b on b.ano = a.ano - 1
left join total as t on t.ano = a.ano
left join total as ta on ta.ano = a.ano - 1
where a.ano = $1`, ano).Scan(&c.Ano.Contratos, &c.Ano.Assinado, &c.Ano.Equivalente, &c.Ano.SemPrazo, &c.PrazoLongo,
		&c.Total, &c.TotalAnterior, &c.AssinadoAnterior, &c.EquivalenteAnterior)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// No cenário B (ano > corte.Ano, ex.: /anos/2027 com SIGEF em jan/2027 e SICOP ainda em 2026),
	// o mesmo período de 2026 deve usar o dia/mês exato do sistema que já tem dados no ano novo,
	// nunca o ano anterior inteiro (spec 057, R49/R50).
	if ano > corte.Ano {
		err = s.pool.QueryRow(ctx, `select
    coalesce(sum(c.vl_conta), 0)::float8,
    coalesce(sum(c.vl_conta) filter (where c.fl_bens_servicos), 0)::float8,
    coalesce(sum(c.vl_equivalente) filter (where c.fl_bens_servicos), 0)::float8
from marts.mart_contrato as c
cross join marts.mart_corte as corte
where `+naSoma+` and c.ano_assinatura = $1 - 1
    and case
        when c.sistema_origem = 'SICOP' then
            extract(year from corte.dt_carga_sicop)::int >= $1
            and to_char(c.dt_assinatura, 'MMDD') <= to_char(corte.dt_carga_sicop, 'MMDD')
        else
            extract(year from corte.dt_carga_sigef)::int >= $1
            and to_char(c.dt_assinatura, 'MMDD') <= to_char(corte.dt_carga_sigef, 'MMDD')
    end`, ano).Scan(&c.TotalAnterior, &c.AssinadoAnterior, &c.EquivalenteAnterior)
		if err != nil {
			return nil, err
		}
	}
	return &c, nil
}

// PagoAno é o pago em um ano.
type PagoAno struct {
	Ano  int     `json:"ano"`
	Pago float64 `json:"pago"`
}

// Pago é o que foi pago nos contratos que entram na soma da página. Não é tudo o que a
// empresa recebeu ou o órgão pagou.
type Pago struct {
	Ate   string    `json:"ate" doc:"Até que dia vale o pago"`
	Total float64   `json:"total"`
	Anos  []PagoAno `json:"anos" nullable:"false" doc:"Pelo ano do pagamento"`
}

// pagoPorAno devolve nulo enquanto não houver pagamentos carregados.
func (s *Store) pagoPorAno(ctx context.Context, tabela, coluna, chave string) (*Pago, error) {
	p := Pago{Anos: []PagoAno{}}
	err := s.pool.QueryRow(ctx, `select to_char(dt_pago_ate, 'YYYY-MM-DD'),
    (select coalesce(sum(vl_pago), 0)::float8 from marts.`+tabela+` where `+coluna+` = $1)
from marts.mart_documentos_corte`, chave).Scan(&p.Ate, &p.Total)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `select ano, vl_pago::float8 from marts.`+tabela+` where `+coluna+` = $1 order by ano`, chave)
	if err != nil {
		return nil, err
	}
	p.Anos, err = pgx.CollectRows(rows, pgx.RowToStructByPos[PagoAno])
	return &p, err
}

// AssinadoPagoAno é um ano da página de uma empresa ou de um órgão (spec 059).
type AssinadoPagoAno struct {
	Ano        int      `json:"ano"`
	Bens       float64  `json:"bens_e_servicos" doc:"Valor na assinatura dos contratos novos, sem obras"`
	Obras      float64  `json:"obras"`
	Contratos  int64    `json:"contratos" doc:"Contratos assinados no ano"`
	EmVigencia int64    `json:"em_vigencia" doc:"Contratos com a vigência publicada passando pelo ano. Não se soma entre anos"`
	Pago       *float64 `json:"pago" doc:"Pelo ano do pagamento. Nulo quando nenhum pagamento foi encontrado"`
	Incompleto bool     `json:"incompleto"`
}

func (s *Store) assinadoPagoPorAno(ctx context.Context, tabela, coluna, chave string) ([]AssinadoPagoAno, error) {
	rows, err := s.pool.Query(ctx, `select ano, vl_bens_e_servicos::float8, vl_obras::float8, qt_contratos, qt_em_vigencia, vl_pago::float8, fl_incompleto
from marts.`+tabela+` where `+coluna+` = $1 order by ano`, chave)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AssinadoPagoAno])
}
