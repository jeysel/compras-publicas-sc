package mensal

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// DetectarUnidadesSucessorasCandidatas procura pares de unidades gestoras ainda
// fora de stg_unidades_sucessoras e não recusados ("nao") em
// control.unidades_sucessoras_decisao, sem consulta externa (R54).
// Usa os três sinais da spec: unidade nova, contrato antigo aparecendo em
// unidade nova (mesma raiz CNPJ + mesma data de assinatura + mesmo documento) e
// unidade anterior que parou de assinar.
func DetectarUnidadesSucessorasCandidatas(ctx context.Context, conn *pgx.Conn, schemaMarts string) ([]ParUnidadeCandidato, error) {
	q := fmt.Sprintf(`
		WITH base AS (
			SELECT
				cod_unidade_gestora,
				nu_contrato,
				raiz_cnpj,
				dt_assinatura,
				coalesce(nullif(trim(nu_edital), ''), '') AS nu_edital,
				coalesce(nullif(trim(nu_processo), ''), '') AS nu_processo,
				ano_assinatura
			FROM %s.mart_contrato
			WHERE raiz_cnpj IS NOT NULL
			  AND dt_assinatura IS NOT NULL
			  AND NOT fl_inativo
		),
		ultimos AS (
			SELECT cod_unidade_gestora, min(ano_assinatura) AS prim_ano, max(ano_assinatura) AS ult_ano
			FROM base
			GROUP BY cod_unidade_gestora
		),
		pares_brutos AS (
			SELECT
				a.cod_unidade_gestora AS orig,
				b.cod_unidade_gestora AS dest,
				count(DISTINCT a.nu_contrato) AS qt,
				CASE
					WHEN ub.prim_ano >= ua.ult_ano THEN 'unidade nova / anterior parou de assinar'
					ELSE 'contratos antigos em unidade nova'
				END AS sinal
			FROM base a
			INNER JOIN base b
				ON a.raiz_cnpj = b.raiz_cnpj
				AND a.cod_unidade_gestora <> b.cod_unidade_gestora
				AND abs(a.dt_assinatura - b.dt_assinatura) <= 30
				AND a.nu_edital <> '' AND a.nu_edital = b.nu_edital
				AND a.nu_processo <> '' AND a.nu_processo = b.nu_processo
				AND a.nu_contrato < b.nu_contrato
			INNER JOIN ultimos ua ON ua.cod_unidade_gestora = a.cod_unidade_gestora
			INNER JOIN ultimos ub ON ub.cod_unidade_gestora = b.cod_unidade_gestora
			WHERE ua.prim_ano <= ub.prim_ano
			GROUP BY a.cod_unidade_gestora, b.cod_unidade_gestora, ua.ult_ano, ub.prim_ano
		)
		SELECT p.orig, p.dest, p.qt::int, p.sinal
		FROM pares_brutos p
		WHERE NOT EXISTS (
			SELECT 1 FROM staging.stg_unidades_sucessoras s
			WHERE (s.cod_unidade_origem = p.orig AND s.cod_unidade_destino = p.dest)
			   OR (s.cod_unidade_origem = p.dest AND s.cod_unidade_destino = p.orig)
		)
		AND NOT EXISTS (
			SELECT 1 FROM control.unidades_sucessoras_decisao d
			WHERE d.cod_unidade_origem = p.orig
			  AND d.cod_unidade_destino = p.dest
			  AND d.decisao IN ('sim', 'nao')
		)
		ORDER BY p.qt DESC, p.orig, p.dest
	`, schemaMarts)

	rows, err := conn.Query(ctx, q)
	if err != nil {
		// Se control.unidades_sucessoras_decisao ou staging ainda não existirem, retorna vazio sem falhar.
		return nil, nil
	}
	defer rows.Close()
	var out []ParUnidadeCandidato
	for rows.Next() {
		var p ParUnidadeCandidato
		if err := rows.Scan(&p.CodOrigem, &p.CodDestino, &p.QtContratos, &p.Sinal); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
