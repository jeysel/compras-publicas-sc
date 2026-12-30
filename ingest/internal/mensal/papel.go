package mensal

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

type consultavel interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// ConferirPapelLeitura falha se o papel da API não existir. Sem ele, a troca
// deixaria o site sem permissão de ler as tabelas novas (R43).
func ConferirPapelLeitura(ctx context.Context, q consultavel, papel string) error {
	var existe bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)`, papel).Scan(&existe); err != nil {
		return fmt.Errorf("erro ao procurar o papel de leitura %s: %w", papel, err)
	}
	if !existe {
		return fmt.Errorf("o papel de leitura %q não existe neste servidor", papel)
	}
	return nil
}

// concederLeitura dá ao papel da API a leitura de marts e confere, na mesma
// transação, que ele lê todas as tabelas. Com erro, quem chama desfaz tudo.
func concederLeitura(ctx context.Context, tx pgx.Tx, papel string) error {
	if papel = strings.TrimSpace(papel); papel == "" {
		return nil
	}
	if err := ConferirPapelLeitura(ctx, tx, papel); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, fmt.Sprintf(`
		GRANT USAGE ON SCHEMA marts TO %[1]s;
		GRANT SELECT ON ALL TABLES IN SCHEMA marts TO %[1]s;
		ALTER DEFAULT PRIVILEGES IN SCHEMA marts GRANT SELECT ON TABLES TO %[1]s;
	`, pgx.Identifier{papel}.Sanitize())); err != nil {
		return fmt.Errorf("erro ao conceder leitura a %s: %w", papel, err)
	}
	var esquema bool
	var total, semLeitura int
	if err := tx.QueryRow(ctx, `
		SELECT has_schema_privilege($1, 'marts', 'USAGE'),
		       count(*),
		       count(*) FILTER (WHERE NOT has_table_privilege($1, oid, 'SELECT'))
		FROM pg_class
		WHERE relnamespace = 'marts'::regnamespace AND relkind IN ('r', 'v', 'm', 'p', 'f')
	`, papel).Scan(&esquema, &total, &semLeitura); err != nil {
		return fmt.Errorf("erro ao conferir a leitura de %s: %w", papel, err)
	}
	if !esquema || total == 0 || semLeitura > 0 {
		return fmt.Errorf("o papel %s não lê todas as tabelas de marts (%d de %d sem leitura)", papel, semLeitura, total)
	}
	return nil
}
