package mensal

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// ResultadoDesfazer resume o que foi revertido por DesfazerAtualizacao (R46).
type ResultadoDesfazer struct {
	EsquemasVoltaram  int
	TabelasBrutasVoltaram int
	ArquivosAcervoVoltaram int
}

// DesfazerAtualizacao reverte a última atualização inteira em um comando só (R46):
// 1. Esquemas staging_anterior/intermediate_anterior/marts_anterior voltam a ser ativos
//    (com permissões para o papel de leitura, em transação única com lock_timeout);
// 2. Tabelas brutas de raw.* e control.* (datas, histórico, conferências aceitas)
//    voltam a partir de backup_anterior;
// 3. Acervo volta para a versão guardada em acervo/.anterior/.
// Se os esquemas anteriores não existirem mais, retorna erro orientando a volta pelo backup (R47).
func DesfazerAtualizacao(ctx context.Context, conn *pgx.Conn, papelLeitura, acervoDir string, lockTimeout time.Duration) (ResultadoDesfazer, error) {
	var res ResultadoDesfazer
	if lockTimeout <= 0 {
		lockTimeout = 5 * time.Second
	}

	// 1. Volta os esquemas *_anterior -> ativos em transação única.
	tx, err := conn.Begin(ctx)
	if err != nil {
		return res, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	ms := lockTimeout.Milliseconds()
	if ms < 100 {
		ms = 100
	}
	if _, err := tx.Exec(ctx, fmt.Sprintf(`SET LOCAL lock_timeout = '%dms'`, ms)); err != nil {
		return res, fmt.Errorf("erro ao configurar lock_timeout: %w", err)
	}

	for _, s := range esquemasDBT {
		var existeAnt bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = $1)`, s+"_anterior").Scan(&existeAnt); err != nil {
			return res, err
		}
		if !existeAnt {
			return res, fmt.Errorf("esquema %s_anterior não existe mais; use a restauração pelo backup (R47)", s)
		}
		if _, err := tx.Exec(ctx, fmt.Sprintf(`DROP SCHEMA IF EXISTS %s CASCADE`, s)); err != nil {
			return res, fmt.Errorf("erro ao remover %s atual: %w", s, err)
		}
		if _, err := tx.Exec(ctx, fmt.Sprintf(`ALTER SCHEMA %s_anterior RENAME TO %s`, s, s)); err != nil {
			return res, fmt.Errorf("erro ao voltar %s_anterior: %w", s, err)
		}
		res.EsquemasVoltaram++
	}

	if papelLeitura != "" {
		var existePapel bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)`, papelLeitura).Scan(&existePapel); err == nil && existePapel {
			if _, err := tx.Exec(ctx, fmt.Sprintf(`
				GRANT USAGE ON SCHEMA marts TO %[1]s;
				GRANT SELECT ON ALL TABLES IN SCHEMA marts TO %[1]s;
			`, pgx.Identifier{papelLeitura}.Sanitize())); err != nil {
				return res, fmt.Errorf("erro ao restaurar permissão de leitura a %s: %w", papelLeitura, err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return res, err
	}

	// 2. Restaura raw.* e control.* a partir de backup_anterior.
	nBrutas, err := RestaurarTabelasBrutas(ctx, conn)
	if err != nil {
		return res, fmt.Errorf("esquemas voltaram, mas falhou ao restaurar tabelas brutas: %w", err)
	}
	res.TabelasBrutasVoltaram = nBrutas

	// 3. Restaura o acervo local (se informado).
	if acervoDir != "" {
		nAcervo, err := RestaurarAcervo(acervoDir)
		if err != nil {
			return res, fmt.Errorf("banco voltou, mas falhou ao restaurar acervo: %w", err)
		}
		res.ArquivosAcervoVoltaram = nAcervo
	}

	return res, nil
}
