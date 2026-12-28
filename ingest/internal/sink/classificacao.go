package sink

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/classificacao"
)

// ResumoClassificacao é o que a carga dos códigos mudou, ou mudaria.
type ResumoClassificacao struct {
	Novos, Alterados int64
	ForaDaBase       int64 // contratos que não estão em raw.contratos
	Total            int64 // códigos guardados depois da carga
}

// GuardarClassificacao acrescenta ou atualiza os códigos em uma transação. Uma
// leitura mais antiga que a guardada não vale. Com simular, desfaz no fim.
func (s *PostgresSink) GuardarClassificacao(ctx context.Context, codigos []classificacao.Codigo, simular bool) (r ResumoClassificacao, err error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return r, fmt.Errorf("erro ao iniciar transação: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `
		CREATE SCHEMA IF NOT EXISTS raw;
		CREATE TABLE IF NOT EXISTS raw.contratos_classificacao (
			cod_unidade_gestora varchar NOT NULL,
			cod_gestao varchar NOT NULL,
			nu_contrato varchar NOT NULL,
			cod_classificacao varchar NOT NULL,
			dt_leitura date NOT NULL,
			PRIMARY KEY (cod_unidade_gestora, nu_contrato, cod_gestao)
		);
		CREATE TEMP TABLE lidos (LIKE raw.contratos_classificacao) ON COMMIT DROP;`); err != nil {
		return r, fmt.Errorf("erro ao criar a tabela de classificação: %w", err)
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"lidos"},
		[]string{"cod_unidade_gestora", "cod_gestao", "nu_contrato", "cod_classificacao", "dt_leitura"},
		pgx.CopyFromSlice(len(codigos), func(i int) ([]any, error) {
			c := codigos[i]
			return []any{c.UnidadeGestora, c.Gestao, c.Contrato, c.Classificacao, c.Lido}, nil
		})); err != nil {
		return r, fmt.Errorf("erro ao copiar os códigos: %w", err)
	}
	if err := tx.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE g.nu_contrato IS NULL),
		       count(*) FILTER (WHERE g.cod_classificacao <> l.cod_classificacao AND l.dt_leitura >= g.dt_leitura),
		       count(*) FILTER (WHERE NOT EXISTS (
		           SELECT 1 FROM raw.contratos AS c
		           WHERE c.cdunidadegestora = l.cod_unidade_gestora AND c.nucontrato = l.nu_contrato))
		FROM lidos AS l
		LEFT JOIN raw.contratos_classificacao AS g USING (cod_unidade_gestora, nu_contrato, cod_gestao)`).
		Scan(&r.Novos, &r.Alterados, &r.ForaDaBase); err != nil {
		return r, fmt.Errorf("erro ao comparar os códigos: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO raw.contratos_classificacao AS g (cod_unidade_gestora, cod_gestao, nu_contrato, cod_classificacao, dt_leitura)
		SELECT cod_unidade_gestora, cod_gestao, nu_contrato, cod_classificacao, dt_leitura FROM lidos
		ON CONFLICT (cod_unidade_gestora, nu_contrato, cod_gestao) DO UPDATE
		SET cod_classificacao = excluded.cod_classificacao, dt_leitura = excluded.dt_leitura
		WHERE excluded.dt_leitura >= g.dt_leitura`); err != nil {
		return r, fmt.Errorf("erro ao gravar os códigos: %w", err)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM raw.contratos_classificacao`).Scan(&r.Total); err != nil {
		return r, fmt.Errorf("erro ao contar os códigos: %w", err)
	}
	if simular {
		return r, nil
	}
	if err := tx.Commit(ctx); err != nil {
		return r, fmt.Errorf("erro ao efetuar commit da transação: %w", err)
	}
	return r, nil
}
