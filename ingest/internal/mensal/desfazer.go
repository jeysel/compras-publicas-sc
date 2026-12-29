package mensal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// ConferenciaPosterior descreve uma conferência aceita após a última atualização
// que seria perdida ao desfazer (Item 1.3).
type ConferenciaPosterior struct {
	Tipo  string
	Chave string
	Data  string
}

// PlanoDesfazer informa exatamente o que será revertido antes de pedir "sim".
type PlanoDesfazer struct {
	ExecucaoID              string
	Etapa                   string
	AplicadoEm              time.Time
	VoltaEsquemas           bool
	VoltaBrutas             bool
	JaDesfeita              bool
	ConferenciasPosteriores []ConferenciaPosterior
}

// ResultadoDesfazer resume o que foi revertido por DesfazerAtualizacao (R46).
type ResultadoDesfazer struct {
	ExecucaoID             string
	EsquemasVoltaram       int
	TabelasBrutasVoltaram  int
	ArquivosAcervoVoltaram int
	JaEstavaDesfeita       bool
}

// InspecionarDesfazer verifica a última execução em control.execucao_atualizacao,
// confere se _anterior e backup_anterior pertencem à mesma execução e lista
// eventuais conferências aceitas depois dela.
func InspecionarDesfazer(ctx context.Context, conn *pgx.Conn) (PlanoDesfazer, error) {
	var p PlanoDesfazer
	var existeTabela bool
	if err := conn.QueryRow(ctx, `SELECT to_regclass('control.execucao_atualizacao') IS NOT NULL`).Scan(&existeTabela); err != nil {
		return p, fmt.Errorf("erro ao consultar control.execucao_atualizacao: %w", err)
	}
	if !existeTabela {
		return p, errors.New("nenhuma execução registrada no banco; se precisar voltar, use a restauração pelo backup (R47)")
	}

	var bkpExec, schExec *string
	err := conn.QueryRow(ctx, `
		SELECT execucao_id, etapa, backup_anterior_exec_id, esquemas_anteriores_exec_id, aplicado_em
		FROM control.execucao_atualizacao
		ORDER BY id DESC
		LIMIT 1
	`).Scan(&p.ExecucaoID, &p.Etapa, &bkpExec, &schExec, &p.AplicadoEm)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, errors.New("nenhuma execução registrada para desfazer")
	}
	if err != nil {
		return p, fmt.Errorf("erro ao ler última execução: %w", err)
	}

	if p.Etapa == "desfeito" {
		p.JaDesfeita = true
		return p, nil
	}

	if bkpExec != nil && *bkpExec == p.ExecucaoID {
		p.VoltaBrutas = true
	}
	if (p.Etapa == "trocado" || p.Etapa == "concluido") && schExec != nil && *schExec == p.ExecucaoID {
		p.VoltaEsquemas = true
	}

	// Verifica conferências aceitas depois da aplicação (não podem se perder em silêncio).
	var temConf bool
	if err := conn.QueryRow(ctx, `SELECT to_regclass('control.conferencia_aceita') IS NOT NULL`).Scan(&temConf); err != nil {
		return p, err
	}
	if temConf {
		rows, err := conn.Query(ctx, `
			SELECT tipo,
			       coalesce(nullif(chave, ''), coalesce(cod_unidade_gestora, '') || '|' || coalesce(nu_contrato, '')),
			       to_char(dt_conferencia, 'DD/MM/YYYY')
			FROM control.conferencia_aceita
			WHERE criado_em > $1
			ORDER BY id
		`, p.AplicadoEm)
		if err != nil {
			return p, fmt.Errorf("erro ao listar conferências posteriores: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var c ConferenciaPosterior
			if err := rows.Scan(&c.Tipo, &c.Chave, &c.Data); err != nil {
				return p, err
			}
			p.ConferenciasPosteriores = append(p.ConferenciasPosteriores, c)
		}
		if err := rows.Err(); err != nil {
			return p, err
		}
	}

	return p, nil
}

// DesfazerAtualizacao reverte a última atualização em UMA ÚNICA TRANSAÇÃO com
// lock_timeout (esquemas se a troca ocorreu + raw.* + control.*), garantindo que
// tudo pertence à mesma execução e nunca trocando esquemas quando só houve gravação.
func DesfazerAtualizacao(ctx context.Context, conn *pgx.Conn, papelLeitura, acervoDir string, lockTimeout time.Duration) (ResultadoDesfazer, error) {
	var res ResultadoDesfazer
	if lockTimeout <= 0 {
		lockTimeout = 5 * time.Second
	}

	plano, err := InspecionarDesfazer(ctx, conn)
	if err != nil {
		return res, err
	}
	res.ExecucaoID = plano.ExecucaoID
	if plano.JaDesfeita {
		res.JaEstavaDesfeita = true
		return res, nil
	}
	if !plano.VoltaEsquemas && !plano.VoltaBrutas {
		return res, fmt.Errorf("execução %s (etapa %q) não possui backup_anterior nem *_anterior correspondentes; use a restauração pelo backup (R47)",
			plano.ExecucaoID, plano.Etapa)
	}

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

	// 1. Esquemas voltam SOMENTE se a troca realmente ocorreu nesta mesma execução.
	if plano.VoltaEsquemas {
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
	} else {
		// Se a troca não ocorreu, descarta eventuais *_novo pendentes sem tocar nos esquemas ativos.
		for _, s := range esquemasDBT {
			if _, err := tx.Exec(ctx, fmt.Sprintf(`DROP SCHEMA IF EXISTS %s_novo CASCADE`, s)); err != nil {
				return res, fmt.Errorf("erro ao limpar %s_novo: %w", s, err)
			}
		}
	}

	// 2. Tabelas brutas e controle voltam dentro da MESMA transação.
	if plano.VoltaBrutas {
		nBrutas, err := restaurarTabelasBrutasTx(ctx, tx)
		if err != nil {
			return res, fmt.Errorf("erro ao restaurar tabelas brutas na mesma transação: %w", err)
		}
		res.TabelasBrutasVoltaram = nBrutas
	}

	// 3. Marca execução como desfeita na mesma transação.
	if _, err := tx.Exec(ctx, `
		UPDATE control.execucao_atualizacao
		SET etapa = 'desfeito', desfeito_em = now()
		WHERE execucao_id = $1
	`, plano.ExecucaoID); err != nil {
		return res, fmt.Errorf("erro ao marcar execução como desfeita: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return res, err
	}

	// 4. Restaura o acervo local (se informado e se a troca tinha ocorrido).
	if acervoDir != "" && plano.VoltaEsquemas {
		nAcervo, err := RestaurarAcervo(acervoDir)
		if err != nil {
			return res, fmt.Errorf("banco voltou, mas falhou ao restaurar acervo: %w", err)
		}
		res.ArquivosAcervoVoltaram = nAcervo
	}

	return res, nil
}
