package mensal

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ExecucaoNoBanco é o que o próprio banco registrou sobre uma execução. O
// estado.json fica na estação e pode estar atrasado se o processo morrer.
type ExecucaoNoBanco struct {
	ID    string
	Etapa string // gravado, trocado, concluido ou desfeito; vazia se não houver
}

// Aberta diz se a execução gravou no banco e não terminou nem foi desfeita.
func (e ExecucaoNoBanco) Aberta() bool { return e.Etapa == "gravado" || e.Etapa == "trocado" }

// LerExecucaoNoBanco devolve a execução pedida ou, sem id, a última registrada.
func LerExecucaoNoBanco(ctx context.Context, conn *pgx.Conn, id string) (ExecucaoNoBanco, error) {
	var e ExecucaoNoBanco
	var existe bool
	if err := conn.QueryRow(ctx, `SELECT to_regclass('control.execucao_atualizacao') IS NOT NULL`).Scan(&existe); err != nil {
		return e, fmt.Errorf("erro ao procurar control.execucao_atualizacao: %w", err)
	}
	if !existe {
		return e, nil
	}
	err := conn.QueryRow(ctx, `
		SELECT execucao_id, etapa FROM control.execucao_atualizacao
		WHERE $1 = '' OR execucao_id = $1 ORDER BY id DESC LIMIT 1`, id).Scan(&e.ID, &e.Etapa)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return e, fmt.Errorf("erro ao ler a execução registrada no banco: %w", err)
	}
	return e, nil
}
