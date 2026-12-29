package sink

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/normalizer"
)

// garantirTabelasControle cria, de forma idempotente, as tabelas do esquema
// control usadas pelo histórico de valor original (R33) e pelas conferências
// aceitas sem mudança de código (R52, R54, R56).
func garantirTabelasControle(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
		CREATE SCHEMA IF NOT EXISTS control;
		CREATE TABLE IF NOT EXISTS control.pipeline_metadata (
			chave varchar primary key,
			valor varchar,
			atualizado_em timestamp
		);
		CREATE TABLE IF NOT EXISTS control.valor_original_historico (
			id bigserial primary key,
			cod_unidade_gestora varchar not null,
			cod_gestao varchar not null default '',
			nu_contrato varchar not null,
			vl_original_mantido numeric(18, 2),
			vl_original_anterior numeric(18, 2),
			vl_original_novo numeric(18, 2),
			dt_assinatura_anterior date,
			dt_assinatura_nova date,
			dt_fim_anterior date,
			dt_fim_nova date,
			dt_inclusao_anterior date,
			dt_inclusao_nova date,
			status text not null,
			motivo text,
			fonte text,
			dt_evento date not null default (now() AT TIME ZONE 'America/Sao_Paulo')::date,
			criado_em timestamp not null default now()
		);
		CREATE INDEX IF NOT EXISTS ix_valor_orig_hist_chave
			ON control.valor_original_historico (cod_unidade_gestora, cod_gestao, nu_contrato, id DESC);
		CREATE TABLE IF NOT EXISTS control.conferencia_aceita (
			id bigserial primary key,
			tipo text not null,
			cod_unidade_gestora varchar,
			cod_gestao varchar,
			nu_contrato varchar,
			chave text,
			vl_original_conferido numeric(18, 2),
			vl_atual_conferido numeric(18, 2),
			ds_situacao_conferida text,
			dt_assinatura_conferida date,
			vl_conta numeric(18, 2),
			nu_contrato_relacionado varchar,
			dt_inicio_periodo date,
			dt_fim_periodo date,
			texto text,
			fonte text,
			url_fonte text,
			dt_conferencia date not null default (now() AT TIME ZONE 'America/Sao_Paulo')::date,
			criado_em timestamp not null default now()
		);
		CREATE TABLE IF NOT EXISTS control.unidades_sucessoras_decisao (
			cod_unidade_origem varchar not null,
			cod_unidade_destino varchar not null,
			decisao text not null,
			qt_contratos integer not null default 0,
			periodo text,
			prova text,
			dt_decisao date not null default (now() AT TIME ZONE 'America/Sao_Paulo')::date,
			atualizado_em timestamp not null default now(),
			primary key (cod_unidade_origem, cod_unidade_destino)
		);
		CREATE TABLE IF NOT EXISTS control.execucao_atualizacao (
			id bigserial primary key,
			execucao_id text not null unique,
			etapa text not null,
			backup_anterior_exec_id text,
			esquemas_anteriores_exec_id text,
			aplicado_em timestamp not null default now(),
			desfeito_em timestamp
		);
	`)
	if err != nil {
		return fmt.Errorf("erro ao garantir tabelas em control: %w", err)
	}
	return nil
}

// calcularMudancasPreview compara tmp_contratos_upsert com raw.contratos antes
// da gravação para detectar originais trocados (R28/R29), retorno ao mantido,
// mudanças só de datas (R34) e mesma (UG, número) com outra gestão (R35).
func calcularMudancasPreview(ctx context.Context, tx pgx.Tx, preview *UpsertPreview) error {
	// 1. Contratos cujo valor original mudou (R28/R29), respeitando o primeiro mantido.
	rows, err := tx.Query(ctx, `
		WITH ativos AS (
			SELECT DISTINCT ON (cod_unidade_gestora, cod_gestao, nu_contrato)
				cod_unidade_gestora,
				cod_gestao,
				nu_contrato,
				vl_original_mantido,
				status
			FROM control.valor_original_historico
			WHERE status IN ('pendente', 'resolvido', 'voltou_original')
			ORDER BY cod_unidade_gestora, cod_gestao, nu_contrato, id DESC
		)
		SELECT
			t.cdunidadegestora,
			coalesce(t.cdgestao, ''),
			t.nucontrato,
			coalesce(
				CASE WHEN a.status = 'pendente' THEN a.vl_original_mantido END,
				r.vloriginal::numeric(18, 2)
			)::text AS vl_mantido,
			coalesce(r.vloriginal::numeric(18, 2), 0)::text AS vl_anterior,
			coalesce(t.vloriginal::numeric(18, 2), 0)::text AS vl_novo,
			coalesce(t.vlatual::numeric(18, 2), 0)::text AS vl_atual,
			coalesce(to_char(t.dtinclusao::date, 'YYYY-MM-DD'), '') AS dt_inclusao
		FROM tmp_contratos_upsert t
		INNER JOIN raw.contratos r
			ON r.cdunidadegestora = t.cdunidadegestora
			AND r.cdgestao IS NOT DISTINCT FROM t.cdgestao
			AND r.nucontrato = t.nucontrato
		LEFT JOIN ativos a
			ON a.cod_unidade_gestora = t.cdunidadegestora
			AND a.cod_gestao = coalesce(t.cdgestao, '')
			AND a.nu_contrato = t.nucontrato
		WHERE t.vloriginal::numeric(18, 2) IS DISTINCT FROM r.vloriginal::numeric(18, 2)
		  AND NOT (
		      a.status = 'pendente'
		      AND t.vloriginal::numeric(18, 2) IS NOT DISTINCT FROM a.vl_original_mantido
		  )
		ORDER BY abs(coalesce(t.vloriginal::numeric(18, 2), 0) - coalesce(r.vloriginal::numeric(18, 2), 0)) DESC,
		         t.cdunidadegestora, t.nucontrato
	`)
	if err != nil {
		return fmt.Errorf("erro ao detectar valores originais trocados: %w", err)
	}
	preview.OriginaisTrocados, err = pgx.CollectRows(rows, pgx.RowToStructByPos[OriginalTrocado])
	if err != nil {
		return fmt.Errorf("erro ao ler valores originais trocados: %w", err)
	}

	// 2. Contratos pendentes cujo valor original voltou ao valor mantido.
	if err := tx.QueryRow(ctx, `
		WITH ativos AS (
			SELECT DISTINCT ON (cod_unidade_gestora, cod_gestao, nu_contrato)
				cod_unidade_gestora,
				cod_gestao,
				nu_contrato,
				vl_original_mantido,
				status
			FROM control.valor_original_historico
			WHERE status IN ('pendente', 'resolvido', 'voltou_original')
			ORDER BY cod_unidade_gestora, cod_gestao, nu_contrato, id DESC
		)
		SELECT count(*)
		FROM tmp_contratos_upsert t
		INNER JOIN ativos a
			ON a.cod_unidade_gestora = t.cdunidadegestora
			AND a.cod_gestao = coalesce(t.cdgestao, '')
			AND a.nu_contrato = t.nucontrato
		WHERE a.status = 'pendente'
		  AND t.vloriginal::numeric(18, 2) IS NOT DISTINCT FROM a.vl_original_mantido
	`).Scan(&preview.VoltaramOriginal); err != nil {
		return fmt.Errorf("erro ao contar retornos ao valor mantido: %w", err)
	}

	// 3. Mudanças apenas em datas (assinatura, ano da assinatura, fim original, inclusão, R34).
	if err := tx.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE t.dtassinatura::date IS DISTINCT FROM r.dtassinatura::date) AS assinatura,
			count(*) FILTER (WHERE extract(year FROM t.dtassinatura::date) IS DISTINCT FROM extract(year FROM r.dtassinatura::date)) AS ano_assinatura,
			count(*) FILTER (WHERE t.dtfim::date IS DISTINCT FROM r.dtfim::date) AS fim_original,
			count(*) FILTER (WHERE t.dtinclusao::date IS DISTINCT FROM r.dtinclusao::date) AS inclusao
		FROM tmp_contratos_upsert t
		INNER JOIN raw.contratos r
			ON r.cdunidadegestora = t.cdunidadegestora
			AND r.cdgestao IS NOT DISTINCT FROM t.cdgestao
			AND r.nucontrato = t.nucontrato
		WHERE t.vloriginal::numeric(18, 2) IS NOT DISTINCT FROM r.vloriginal::numeric(18, 2)
	`).Scan(
		&preview.MudancasDatas.Assinatura,
		&preview.MudancasDatas.AnoAssinatura,
		&preview.MudancasDatas.FimOriginal,
		&preview.MudancasDatas.Inclusao,
	); err != nil {
		return fmt.Errorf("erro ao contar mudanças de datas: %w", err)
	}

	// 4. Mesmo (cdunidadegestora, nucontrato) chegando com outra gestão (R35).
	ogRows, err := tx.Query(ctx, `
		SELECT DISTINCT
			t.cdunidadegestora,
			t.nucontrato,
			coalesce(r.cdgestao, ''),
			coalesce(t.cdgestao, '')
		FROM tmp_contratos_upsert t
		INNER JOIN raw.contratos r
			ON r.cdunidadegestora = t.cdunidadegestora
			AND r.nucontrato = t.nucontrato
			AND r.cdgestao IS DISTINCT FROM t.cdgestao
		WHERE NOT EXISTS (
			SELECT 1 FROM raw.contratos r2
			WHERE r2.cdunidadegestora = t.cdunidadegestora
			  AND r2.nucontrato = t.nucontrato
			  AND r2.cdgestao IS NOT DISTINCT FROM t.cdgestao
		)
		ORDER BY t.cdunidadegestora, t.nucontrato
	`)
	if err != nil {
		return fmt.Errorf("erro ao detectar contratos com outra gestão: %w", err)
	}
	preview.OutraGestao, err = pgx.CollectRows(ogRows, pgx.RowToStructByPos[OutraGestao])
	if err != nil {
		return fmt.Errorf("erro ao ler contratos com outra gestão: %w", err)
	}

	// 5. Contratos realmente alterados em algum campo, por sistema (SIGEF vs SICOP).
	keySet := make(map[string]bool, len(normalizer.KeyColumns))
	for _, k := range normalizer.KeyColumns {
		keySet[k] = true
	}
	var cmpParts []string
	for _, col := range normalizer.ExpectedColumns {
		if keySet[col] {
			continue
		}
		switch {
		case normalizer.NumericColumns[col]:
			cmpParts = append(cmpParts, fmt.Sprintf("t.%[1]s::numeric IS DISTINCT FROM r.%[1]s::numeric", col))
		case normalizer.IntegerColumns[col]:
			cmpParts = append(cmpParts, fmt.Sprintf("t.%[1]s::integer IS DISTINCT FROM r.%[1]s::integer", col))
		case normalizer.TimestampColumns[col]:
			cmpParts = append(cmpParts, fmt.Sprintf("t.%[1]s::timestamp IS DISTINCT FROM NULLIF(r.%[1]s::text, '')::timestamp", col))
		default:
			cmpParts = append(cmpParts, fmt.Sprintf("NULLIF(btrim(t.%[1]s::text), '') IS DISTINCT FROM NULLIF(btrim(r.%[1]s::text), '')", col))
		}
	}
	qAlt := fmt.Sprintf(`
		SELECT
			count(*) FILTER (WHERE t.nucontrato ~ '^[0-9]{4}CT[0-9]' AND (%[1]s)),
			count(*) FILTER (WHERE NOT (t.nucontrato ~ '^[0-9]{4}CT[0-9]') AND (%[1]s))
		FROM tmp_contratos_upsert t
		INNER JOIN raw.contratos r
			ON r.cdunidadegestora = t.cdunidadegestora
			AND r.cdgestao IS NOT DISTINCT FROM t.cdgestao
			AND r.nucontrato = t.nucontrato
	`, strings.Join(cmpParts, " OR "))
	if err := tx.QueryRow(ctx, qAlt).Scan(&preview.SigefAlterados, &preview.SicopAlterados); err != nil {
		return fmt.Errorf("erro ao contar contratos efetivamente alterados por sistema: %w", err)
	}

	return nil
}

// registrarHistoricoValorOriginal grava no histórico (R33) toda troca de valor
// original (mantendo o primeiro valor mantido se já houver pendência), retorno
// ao valor mantido e mudança somente de datas (R34).
func registrarHistoricoValorOriginal(ctx context.Context, tx pgx.Tx) error {
	// 1. Retorno ao valor mantido -> sai da lista de pendentes sem alterar a soma.
	if _, err := tx.Exec(ctx, `
		WITH ativos AS (
			SELECT DISTINCT ON (cod_unidade_gestora, cod_gestao, nu_contrato)
				cod_unidade_gestora,
				cod_gestao,
				nu_contrato,
				vl_original_mantido,
				status
			FROM control.valor_original_historico
			WHERE status IN ('pendente', 'resolvido', 'voltou_original')
			ORDER BY cod_unidade_gestora, cod_gestao, nu_contrato, id DESC
		)
		INSERT INTO control.valor_original_historico (
			cod_unidade_gestora, cod_gestao, nu_contrato,
			vl_original_mantido, vl_original_anterior, vl_original_novo,
			dt_assinatura_anterior, dt_assinatura_nova,
			dt_fim_anterior, dt_fim_nova,
			dt_inclusao_anterior, dt_inclusao_nova,
			status, motivo, fonte
		)
		SELECT
			t.cdunidadegestora,
			coalesce(t.cdgestao, ''),
			t.nucontrato,
			a.vl_original_mantido,
			r.vloriginal::numeric(18, 2),
			t.vloriginal::numeric(18, 2),
			r.dtassinatura::date, t.dtassinatura::date,
			r.dtfim::date, t.dtfim::date,
			r.dtinclusao::date, t.dtinclusao::date,
			'voltou_original',
			'Valor original voltou ao valor mantido na fonte',
			'comparacao_carga'
		FROM tmp_contratos_upsert t
		INNER JOIN raw.contratos r
			ON r.cdunidadegestora = t.cdunidadegestora
			AND r.cdgestao IS NOT DISTINCT FROM t.cdgestao
			AND r.nucontrato = t.nucontrato
		INNER JOIN ativos a
			ON a.cod_unidade_gestora = t.cdunidadegestora
			AND a.cod_gestao = coalesce(t.cdgestao, '')
			AND a.nu_contrato = t.nucontrato
		WHERE a.status = 'pendente'
		  AND t.vloriginal::numeric(18, 2) IS NOT DISTINCT FROM a.vl_original_mantido
	`); err != nil {
		return fmt.Errorf("erro ao registrar retorno ao valor mantido: %w", err)
	}

	// 2. Valor original trocado -> mantém o anterior (ou o primeiro mantido já ativo) e grava histórico.
	if _, err := tx.Exec(ctx, `
		WITH ativos AS (
			SELECT DISTINCT ON (cod_unidade_gestora, cod_gestao, nu_contrato)
				cod_unidade_gestora,
				cod_gestao,
				nu_contrato,
				vl_original_mantido,
				status
			FROM control.valor_original_historico
			WHERE status IN ('pendente', 'resolvido', 'voltou_original')
			ORDER BY cod_unidade_gestora, cod_gestao, nu_contrato, id DESC
		)
		INSERT INTO control.valor_original_historico (
			cod_unidade_gestora, cod_gestao, nu_contrato,
			vl_original_mantido, vl_original_anterior, vl_original_novo,
			dt_assinatura_anterior, dt_assinatura_nova,
			dt_fim_anterior, dt_fim_nova,
			dt_inclusao_anterior, dt_inclusao_nova,
			status, motivo, fonte
		)
		SELECT
			t.cdunidadegestora,
			coalesce(t.cdgestao, ''),
			t.nucontrato,
			coalesce(
				CASE WHEN a.status = 'pendente' THEN a.vl_original_mantido END,
				r.vloriginal::numeric(18, 2)
			),
			r.vloriginal::numeric(18, 2),
			t.vloriginal::numeric(18, 2),
			r.dtassinatura::date, t.dtassinatura::date,
			r.dtfim::date, t.dtfim::date,
			r.dtinclusao::date, t.dtinclusao::date,
			'pendente',
			'Valor original alterado na fonte; anterior mantido até conferência',
			'comparacao_carga'
		FROM tmp_contratos_upsert t
		INNER JOIN raw.contratos r
			ON r.cdunidadegestora = t.cdunidadegestora
			AND r.cdgestao IS NOT DISTINCT FROM t.cdgestao
			AND r.nucontrato = t.nucontrato
		LEFT JOIN ativos a
			ON a.cod_unidade_gestora = t.cdunidadegestora
			AND a.cod_gestao = coalesce(t.cdgestao, '')
			AND a.nu_contrato = t.nucontrato
		WHERE t.vloriginal::numeric(18, 2) IS DISTINCT FROM r.vloriginal::numeric(18, 2)
		  AND NOT (
		      a.status = 'pendente'
		      AND t.vloriginal::numeric(18, 2) IS NOT DISTINCT FROM a.vl_original_mantido
		  )
	`); err != nil {
		return fmt.Errorf("erro ao registrar histórico de valor original trocado: %w", err)
	}

	// 3. Apenas datas alteradas (R34) -> grava histórico para auditoria sem alterar valor.
	if _, err := tx.Exec(ctx, `
		INSERT INTO control.valor_original_historico (
			cod_unidade_gestora, cod_gestao, nu_contrato,
			vl_original_mantido, vl_original_anterior, vl_original_novo,
			dt_assinatura_anterior, dt_assinatura_nova,
			dt_fim_anterior, dt_fim_nova,
			dt_inclusao_anterior, dt_inclusao_nova,
			status, motivo, fonte
		)
		SELECT
			t.cdunidadegestora,
			coalesce(t.cdgestao, ''),
			t.nucontrato,
			r.vloriginal::numeric(18, 2),
			r.vloriginal::numeric(18, 2),
			t.vloriginal::numeric(18, 2),
			r.dtassinatura::date, t.dtassinatura::date,
			r.dtfim::date, t.dtfim::date,
			r.dtinclusao::date, t.dtinclusao::date,
			'apenas_datas',
			'Data de assinatura, fim original ou inclusão alterada na fonte',
			'comparacao_carga'
		FROM tmp_contratos_upsert t
		INNER JOIN raw.contratos r
			ON r.cdunidadegestora = t.cdunidadegestora
			AND r.cdgestao IS NOT DISTINCT FROM t.cdgestao
			AND r.nucontrato = t.nucontrato
		WHERE t.vloriginal::numeric(18, 2) IS NOT DISTINCT FROM r.vloriginal::numeric(18, 2)
		  AND (
		      t.dtassinatura::date IS DISTINCT FROM r.dtassinatura::date
		      OR t.dtfim::date IS DISTINCT FROM r.dtfim::date
		      OR t.dtinclusao::date IS DISTINCT FROM r.dtinclusao::date
		  )
	`); err != nil {
		return fmt.Errorf("erro ao registrar histórico de datas: %w", err)
	}

	return nil
}

// ConferenciaAceita representa uma conferência aceita no comando sem mudança de código (R33/R52/R56).
type ConferenciaAceita struct {
	Tipo                  string
	CodUnidadeGestora     string
	CodGestao             string
	NuContrato            string
	Chave                 string
	VlOriginalConferido   *string
	VlAtualConferido      *string
	DsSituacaoConferida   *string
	DtAssinaturaConferida *string
	VlConta               *string
	NuContratoRelacionado *string
	DtInicioPeriodo       *string
	DtFimPeriodo          *string
	Texto                 string
	Fonte                 string
	URLFonte              string
	DtConferencia         string
}

// ValidarConferenciaAceita exige os campos obrigatórios de cada tipo de
// conferência aceita sem mudança de código (spec 057, R33/R52/R56).
func ValidarConferenciaAceita(c ConferenciaAceita) error {
	req := func(val, nome string) error {
		if val == "" {
			return fmt.Errorf("campo obrigatório ausente para tipo %q: %s", c.Tipo, nome)
		}
		return nil
	}
	reqPtr := func(val *string, nome string) error {
		if val == nil || *val == "" {
			return fmt.Errorf("campo obrigatório ausente para tipo %q: %s", c.Tipo, nome)
		}
		return nil
	}
	switch c.Tipo {
	case "renovacao_valor_total":
		for _, err := range []error{
			req(c.CodUnidadeGestora, "--ug"),
			req(c.CodGestao, "--gestao"),
			req(c.NuContrato, "--contrato"),
			reqPtr(c.NuContratoRelacionado, "--contrato-relacionado"),
			reqPtr(c.VlConta, "--valor"),
			reqPtr(c.DtInicioPeriodo, "--inicio-periodo"),
			reqPtr(c.DtFimPeriodo, "--fim-periodo"),
			req(c.Texto, "--texto"),
			req(c.Fonte, "--fonte"),
		} {
			if err != nil {
				return err
			}
		}
	case "maior_contrato", "maior_fornecedor", "maior_aumento":
		for _, err := range []error{
			req(c.Chave, "--chave"),
			req(c.Fonte, "--fonte"),
		} {
			if err != nil {
				return err
			}
		}
		if c.Texto == "" && c.URLFonte == "" {
			return fmt.Errorf("tipo %q exige --texto ou --url", c.Tipo)
		}
	case "assinatura", "assinatura_sem_final", "final", "empenhado", "original", "original_sem_final":
		for _, err := range []error{
			req(c.CodUnidadeGestora, "--ug"),
			req(c.NuContrato, "--contrato"),
			reqPtr(c.VlConta, "--valor"),
			req(c.Texto, "--texto"),
			req(c.Fonte, "--fonte"),
		} {
			if err != nil {
				return err
			}
		}
	case "em_dobro":
		for _, err := range []error{
			req(c.CodUnidadeGestora, "--ug"),
			req(c.NuContrato, "--contrato"),
			reqPtr(c.NuContratoRelacionado, "--contrato-relacionado"),
			req(c.Texto, "--texto"),
			req(c.Fonte, "--fonte"),
		} {
			if err != nil {
				return err
			}
		}
	case "valor_excluido":
		for _, err := range []error{
			req(c.CodUnidadeGestora, "--ug"),
			req(c.NuContrato, "--contrato"),
			req(c.Texto, "--texto"),
			req(c.Fonte, "--fonte"),
		} {
			if err != nil {
				return err
			}
		}
	case "excecao_cadastro_tardio":
		for _, err := range []error{
			req(c.CodUnidadeGestora, "--ug"),
			req(c.NuContrato, "--contrato"),
			req(c.Fonte, "--fonte"),
		} {
			if err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("tipo de conferência desconhecido: %q", c.Tipo)
	}
	return nil
}

// RegistrarConferenciaAceita grava uma conferência aceita em control.conferencia_aceita
// e, quando aplicável, marca eventual pendência em control.valor_original_historico como resolvida.
func (s *PostgresSink) RegistrarConferenciaAceita(ctx context.Context, c ConferenciaAceita) error {
	if err := ValidarConferenciaAceita(c); err != nil {
		return err
	}
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("erro ao iniciar transação de conferência: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if err := garantirTabelasControle(ctx, tx); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO control.conferencia_aceita (
			tipo, cod_unidade_gestora, cod_gestao, nu_contrato, chave,
			vl_original_conferido, vl_atual_conferido, ds_situacao_conferida,
			dt_assinatura_conferida, vl_conta, nu_contrato_relacionado,
			dt_inicio_periodo, dt_fim_periodo,
			texto, fonte, url_fonte, dt_conferencia
		) VALUES (
			$1, nullif($2, ''), nullif($3, ''), nullif($4, ''), nullif($5, ''),
			$6::numeric(18,2), $7::numeric(18,2), $8,
			$9::date, $10::numeric(18,2), $11,
			$12::date, $13::date,
			nullif($14, ''), nullif($15, ''), nullif($16, ''),
			coalesce(nullif($17, '')::date, (now() AT TIME ZONE 'America/Sao_Paulo')::date)
		)
	`, c.Tipo, c.CodUnidadeGestora, c.CodGestao, c.NuContrato, c.Chave,
		c.VlOriginalConferido, c.VlAtualConferido, c.DsSituacaoConferida,
		c.DtAssinaturaConferida, c.VlConta, c.NuContratoRelacionado,
		c.DtInicioPeriodo, c.DtFimPeriodo,
		c.Texto, c.Fonte, c.URLFonte, c.DtConferencia,
	); err != nil {
		return fmt.Errorf("erro ao gravar conferência aceita: %w", err)
	}

	if c.CodUnidadeGestora != "" && c.NuContrato != "" && c.VlConta != nil {
		if _, err := tx.Exec(ctx, `
			INSERT INTO control.valor_original_historico (
				cod_unidade_gestora, cod_gestao, nu_contrato,
				vl_original_mantido, status, motivo, fonte
			) VALUES ($1, $2, $3, $4::numeric(18,2), 'resolvido', $5, $6)
		`, c.CodUnidadeGestora, c.CodGestao, c.NuContrato, *c.VlConta, c.Texto, c.Fonte); err != nil {
			return fmt.Errorf("erro ao marcar pendência resolvida: %w", err)
		}
	}

	return tx.Commit(ctx)
}

// DecisaoUnidadeSucessora registra a decisão do usuário sobre um par candidato (R54).
type DecisaoUnidadeSucessora struct {
	CodUnidadeOrigem  string
	CodUnidadeDestino string
	Decisao           string // "sim", "nao", "depois"
	QtContratos       int
	Periodo           string
	Prova             string
}

// RegistrarDecisaoUnidadeSucessora grava ou atualiza a decisão de unidade sucessora.
func (s *PostgresSink) RegistrarDecisaoUnidadeSucessora(ctx context.Context, d DecisaoUnidadeSucessora) error {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("erro ao iniciar transação de decisão de unidade: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if err := garantirTabelasControle(ctx, tx); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO control.unidades_sucessoras_decisao (
			cod_unidade_origem, cod_unidade_destino, decisao, qt_contratos, periodo, prova, atualizado_em
		) VALUES ($1, $2, $3, $4, $5, $6, now())
		ON CONFLICT (cod_unidade_origem, cod_unidade_destino) DO UPDATE
		SET decisao = EXCLUDED.decisao,
		    qt_contratos = EXCLUDED.qt_contratos,
		    periodo = EXCLUDED.periodo,
		    prova = EXCLUDED.prova,
		    dt_decisao = (now() AT TIME ZONE 'America/Sao_Paulo')::date,
		    atualizado_em = now()
	`, d.CodUnidadeOrigem, d.CodUnidadeDestino, d.Decisao, d.QtContratos, d.Periodo, d.Prova); err != nil {
		return fmt.Errorf("erro ao gravar decisão de unidade sucessora: %w", err)
	}

	return tx.Commit(ctx)
}
