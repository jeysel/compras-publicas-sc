package sink

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/normalizer"
)

// PostgresConfig reúne os parâmetros de conexão com o PostgreSQL.
type PostgresConfig struct {
	Host     string
	Port     string
	DBName   string
	User     string
	Password string
}

// PostgresConfigFromEnv lê POSTGRES_* do ambiente usando os mesmos padrões de dbt/profiles.yml.
func PostgresConfigFromEnv() PostgresConfig {
	return PostgresConfig{
		Host:     envOrDefault("POSTGRES_HOST", "localhost"),
		Port:     envOrDefault("POSTGRES_PORT", "5432"),
		DBName:   envOrDefault("POSTGRES_DB", "compras_publicas"),
		User:     envOrDefault("POSTGRES_USER", "cp_user"),
		Password: envOrDefault("POSTGRES_PASSWORD", "cp_pass"),
	}
}

// PostgresLocalFromEnv lê LOCAL_POSTGRES_*, o servidor desta estação com as cópias
// de trabalho da atualização mensal. Não tem padrão para o host e nunca cai nas
// variáveis POSTGRES_*, que são as do destino.
func PostgresLocalFromEnv() (PostgresConfig, bool) {
	c := PostgresConfig{
		Host:     strings.TrimSpace(os.Getenv("LOCAL_POSTGRES_HOST")),
		Port:     envOrDefault("LOCAL_POSTGRES_PORT", "5432"),
		DBName:   strings.TrimSpace(os.Getenv("LOCAL_POSTGRES_DB")),
		User:     envOrDefault("LOCAL_POSTGRES_USER", "postgres"),
		Password: os.Getenv("LOCAL_POSTGRES_PASSWORD"),
	}
	return c, c.Host != ""
}

func envOrDefault(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// DSN constrói a connection string PostgreSQL escapando credenciais.
func (c PostgresConfig) DSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   fmt.Sprintf("%s:%s", c.Host, c.Port),
		Path:   c.DBName,
	}
	return u.String()
}

// PostgresSink executa cargas e upserts idempotentes em raw.contratos via pgx/v5.
type PostgresSink struct {
	conn *pgx.Conn
}

// NewPostgresSink abre uma conexão pgx/v5 com o PostgreSQL configurado.
func NewPostgresSink(ctx context.Context, cfg PostgresConfig) (*PostgresSink, error) {
	conn, err := pgx.Connect(ctx, cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("erro ao conectar ao PostgreSQL (%s:%s/%s): %w", cfg.Host, cfg.Port, cfg.DBName, err)
	}
	return &PostgresSink{conn: conn}, nil
}

// Close encerra a conexão com o banco.
func (s *PostgresSink) Close(ctx context.Context) error {
	if s.conn == nil {
		return nil
	}
	return s.conn.Close(ctx)
}

// DeveAvancarData decide se a data do sistema em control.pipeline_metadata deve
// avançar (R21/R23): exige que o período pedido inclua o ano corrente até o dia
// do download (ou que PeriodoAte não tenha sido restringido).
func DeveAvancarData(dataDownload, periodoAte string) bool {
	if strings.TrimSpace(periodoAte) == "" {
		return true
	}
	dl, err1 := time.Parse("2006-01-02", strings.TrimSpace(dataDownload))
	pa, err2 := time.Parse("2006-01-02", strings.TrimSpace(periodoAte))
	if err1 != nil || err2 != nil {
		return false
	}
	return !pa.Before(dl)
}

func dataDownloadEfetiva(dataDownload string) string {
	if d := strings.TrimSpace(dataDownload); d != "" {
		return d
	}
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.Now().Format("2006-01-02")
	}
	return time.Now().In(loc).Format("2006-01-02")
}

// chaveDaCarga diz de que sistema é cada registro, pelo formato do número.
const chaveDaCarga = `CASE WHEN nucontrato ~ '^[0-9]{4}CT[0-9]' THEN 'carga_sigef' ELSE 'carga_sicop' END`

// sistemasAusentes compara o arquivo, já na tabela temporária, com os dois
// sistemas de origem. O corte das somas do site para na carga mais antiga dos
// dois: quem carrega precisa saber quando um deles não veio.
func sistemasAusentes(ctx context.Context, tx pgx.Tx) ([]SistemaAusente, error) {
	var temControle bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass('control.pipeline_metadata') IS NOT NULL`).Scan(&temControle); err != nil {
		return nil, fmt.Errorf("erro ao procurar control.pipeline_metadata: %w", err)
	}
	ultima := "''"
	if temControle {
		ultima = "coalesce((SELECT valor FROM control.pipeline_metadata AS m WHERE m.chave = s.chave), '')"
	}
	rows, err := tx.Query(ctx, `
		SELECT s.nome, `+ultima+`
		FROM (VALUES (1, 'carga_sigef', 'SIGEF (bens e serviços)'), (2, 'carga_sicop', 'SICOP (obras)')) AS s (ordem, chave, nome)
		WHERE NOT EXISTS (SELECT 1 FROM tmp_contratos_upsert WHERE `+chaveDaCarga+` = s.chave)
		ORDER BY s.ordem`)
	if err != nil {
		return nil, fmt.Errorf("erro ao conferir os sistemas do arquivo: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[SistemaAusente])
}

// Upsert carrega os registros em tabela temporária via protocolo COPY e executa
// INSERT ... ON CONFLICT (cdunidadegestora, nucontrato) DO UPDATE dentro de uma única transação.
func (s *PostgresSink) Upsert(ctx context.Context, rows []normalizer.Row, opts UpsertOptions) (*UpsertResult, error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("erro ao iniciar transação: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// 1. Garante índice único com gestão para ON CONFLICT (R35, idempotente).
	// Remove índices antigos sem cdgestao para que outro registro com outra gestão
	// não sobrescreva nem colida com o anterior.
	if _, err := tx.Exec(ctx, `
		ALTER TABLE raw.contratos DROP CONSTRAINT IF EXISTS uq_contratos_chave;
		DROP INDEX IF EXISTS raw.uq_contratos_chave;
		DROP INDEX IF EXISTS raw.ux_raw_contratos_ug_contrato;
		CREATE UNIQUE INDEX IF NOT EXISTS ux_raw_contratos_ug_gestao_contrato
		 ON raw.contratos (cdunidadegestora, cdgestao, nucontrato) NULLS NOT DISTINCT
	`); err != nil {
		return nil, fmt.Errorf("erro ao garantir índice único em raw.contratos: %w", err)
	}

	// Bootstrap das tabelas de controle de valor original e conferências (R33).
	if err := garantirTabelasControle(ctx, tx); err != nil {
		return nil, err
	}

	// 2. Cria tabela temporária com o mesmo layout físico de raw.contratos.
	if _, err := tx.Exec(ctx,
		`CREATE TEMP TABLE tmp_contratos_upsert
		 (LIKE raw.contratos INCLUDING DEFAULTS) ON COMMIT DROP`,
	); err != nil {
		return nil, fmt.Errorf("erro ao criar tabela temporária de upsert: %w", err)
	}

	// raw.contratos pode ter as datas em text (base carregada por fora do dbt
	// seed) ou em timestamp. A temporária usa sempre timestamp: o INSERT abaixo
	// converte para o tipo de destino, e em text o valor sai como
	// "2006-01-02 15:04:05", que os modelos dbt sabem ler.
	alters := make([]string, 0, len(normalizer.TimestampColumns))
	for col := range normalizer.TimestampColumns {
		alters = append(alters, fmt.Sprintf("ALTER COLUMN %[1]s TYPE timestamp USING %[1]s::timestamp", col))
	}
	if _, err := tx.Exec(ctx,
		"ALTER TABLE tmp_contratos_upsert "+strings.Join(alters, ", ")+"; SET LOCAL datestyle = 'ISO, YMD'",
	); err != nil {
		return nil, fmt.Errorf("erro ao ajustar tipos de data da tabela temporária: %w", err)
	}

	// 3. Carga rápida em lote via protocolo COPY do PostgreSQL.
	copyRows := make([][]any, len(rows))
	for i, r := range rows {
		copyRows[i] = []any(r)
	}
	if _, err := tx.CopyFrom(
		ctx,
		pgx.Identifier{"tmp_contratos_upsert"},
		normalizer.ExpectedColumns,
		pgx.CopyFromRows(copyRows),
	); err != nil {
		return nil, fmt.Errorf("erro no COPY para tabela temporária: %w", err)
	}

	// 4. Preview exato de impacto antes de alterar raw.contratos.
	var preview UpsertPreview
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM raw.contratos`).Scan(&preview.TotalAtual); err != nil {
		return nil, fmt.Errorf("erro ao contar raw.contratos: %w", err)
	}
	if err := tx.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE r.nucontrato IS NULL) AS novas,
			count(*) FILTER (WHERE r.nucontrato IS NOT NULL) AS atualizadas
		FROM tmp_contratos_upsert t
		LEFT JOIN raw.contratos r
		  ON r.cdunidadegestora = t.cdunidadegestora
		 AND r.cdgestao IS NOT DISTINCT FROM t.cdgestao
		 AND r.nucontrato = t.nucontrato
	`).Scan(&preview.Novas, &preview.Atualizadas); err != nil {
		return nil, fmt.Errorf("erro ao calcular preview de impacto: %w", err)
	}
	preview.Preservadas = preview.TotalAtual - preview.Atualizadas
	if preview.Ausentes, err = sistemasAusentes(ctx, tx); err != nil {
		return nil, err
	}
	if err := calcularMudancasPreview(ctx, tx, &preview); err != nil {
		return nil, err
	}

	res := &UpsertResult{Preview: preview}

	if opts.DryRun {
		return res, nil
	}
	if opts.Confirm != nil && !opts.Confirm(preview) {
		return res, nil
	}

	// 5. Registra histórico de valor original e datas antes de sobrescrever raw.contratos (R28/R29/R33/R34).
	if err := registrarHistoricoValorOriginal(ctx, tx); err != nil {
		return nil, err
	}

	// 6. Upsert atômico em raw.contratos pela chave (cdunidadegestora, cdgestao, nucontrato).
	colsSQL := strings.Join(normalizer.ExpectedColumns, ", ")
	keySet := make(map[string]bool, len(normalizer.KeyColumns))
	for _, k := range normalizer.KeyColumns {
		keySet[k] = true
	}
	updateParts := make([]string, 0, len(normalizer.ExpectedColumns)-len(normalizer.KeyColumns))
	for _, col := range normalizer.ExpectedColumns {
		if !keySet[col] {
			updateParts = append(updateParts, fmt.Sprintf("%s = EXCLUDED.%s", col, col))
		}
	}
	upsertSQL := fmt.Sprintf(`
		WITH upserted AS (
			INSERT INTO raw.contratos (%s)
			SELECT %s FROM tmp_contratos_upsert
			ON CONFLICT (cdunidadegestora, cdgestao, nucontrato) DO UPDATE
			SET %s
			RETURNING (xmax = 0) AS inserted
		)
		SELECT
			count(*) FILTER (WHERE inserted) AS real_inseridas,
			count(*) FILTER (WHERE NOT inserted) AS real_atualizadas
		FROM upserted
	`, colsSQL, colsSQL, strings.Join(updateParts, ", "))

	if err := tx.QueryRow(ctx, upsertSQL).Scan(&res.Inseridas, &res.Atualizadas); err != nil {
		return nil, fmt.Errorf("erro ao executar upsert em raw.contratos: %w", err)
	}

	// 6. Bootstrap e registro de metadados em control.pipeline_metadata.
	if _, err := tx.Exec(ctx, `
		CREATE SCHEMA IF NOT EXISTS control;
		CREATE TABLE IF NOT EXISTS control.pipeline_metadata (
			chave varchar primary key,
			valor varchar,
			atualizado_em timestamp
		);
	`); err != nil {
		return nil, fmt.Errorf("erro no bootstrap de control.pipeline_metadata: %w", err)
	}

	if res.Inseridas > 0 || res.Atualizadas > 0 {
		val := fmt.Sprintf("inserted=%d,updated=%d", res.Inseridas, res.Atualizadas)
		if _, err := tx.Exec(ctx, `
			INSERT INTO control.pipeline_metadata (chave, valor, atualizado_em)
			VALUES ('contratos_manual_upsert', $1, now())
			ON CONFLICT (chave) DO UPDATE
				SET valor = EXCLUDED.valor,
					atualizado_em = EXCLUDED.atualizado_em
		`, val); err != nil {
			return nil, fmt.Errorf("erro ao atualizar control.pipeline_metadata: %w", err)
		}

		// Data da carga de cada sistema de origem, só dos que vieram no arquivo e
		// somente quando o período pedido inclui o ano corrente até a data do download
		// (R21 a R24). A data registrada é a do download, não a da gravação.
		dataDL := dataDownloadEfetiva(opts.DataDownload)
		if DeveAvancarData(dataDL, opts.PeriodoAte) {
			if _, err := tx.Exec(ctx, `
				INSERT INTO control.pipeline_metadata (chave, valor, atualizado_em)
				SELECT DISTINCT
					`+chaveDaCarga+`,
					$1,
					now()
				FROM tmp_contratos_upsert
				ON CONFLICT (chave) DO UPDATE
					SET valor = EXCLUDED.valor,
						atualizado_em = EXCLUDED.atualizado_em
			`, dataDL); err != nil {
				return nil, fmt.Errorf("erro ao gravar a data da carga por sistema: %w", err)
			}
		}
	}

	if err := tx.QueryRow(ctx, `SELECT count(*) FROM raw.contratos`).Scan(&res.TotalFinal); err != nil {
		return nil, fmt.Errorf("erro ao contar total final em raw.contratos: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("erro ao efetuar commit da transação: %w", err)
	}
	res.Applied = true
	return res, nil
}
