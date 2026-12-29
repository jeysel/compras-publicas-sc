package mensal

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
)

var esquemasDBT = []string{"staging", "intermediate", "marts"}

// VerificarEspacoLivre garante que o sistema de arquivos em caminho tenha pelo
// menos o dobro do espaço estimado (R40a).
func VerificarEspacoLivre(caminho string, estimadoBytes uint64) error {
	var st syscall.Statfs_t
	if err := syscall.Statfs(caminho, &st); err != nil {
		return fmt.Errorf("erro ao conferir espaço livre em %s: %w", caminho, err)
	}
	livre := st.Bavail * uint64(st.Bsize)
	minimo := estimadoBytes * 2
	if livre < minimo {
		return fmt.Errorf("espaço livre insuficiente em %s: disponível %d MB, necessário ao menos %d MB (2x estimado)",
			caminho, livre>>20, minimo>>20)
	}
	return nil
}

// TamanhoBancoBytes retorna o tamanho real do banco conectado via pg_database_size.
func TamanhoBancoBytes(ctx context.Context, conn *pgx.Conn) (uint64, error) {
	var sz int64
	if err := conn.QueryRow(ctx, `SELECT pg_database_size(current_database())::bigint`).Scan(&sz); err != nil {
		return 0, fmt.Errorf("erro ao medir tamanho do banco: %w", err)
	}
	if sz < 64<<20 {
		return 64 << 20, nil
	}
	return uint64(sz), nil
}

// ResultadoEspacoDiscos detalha os discos medidos e os que não puderam ser medidos.
type ResultadoEspacoDiscos struct {
	EstimadoBytes uint64
	NaoMedidos    []string
}

// VerificarEspacoTodosDiscos confere o espaço livre (mínimo 2x estimadoBytes) na
// estação, na pasta do backup e no disco de dados do banco (R40a).
// Se um disco medido não tiver espaço suficiente, retorna erro imediato.
// Se algum disco não puder ser medido (ex.: banco remoto ou sem permissão em
// data_directory), devolve a lista em NaoMedidos para que o chamador pare e peça confirmação.
func VerificarEspacoTodosDiscos(ctx context.Context, conn *pgx.Conn, hostBanco, estacaoDir, backupDir string, estimadoBytes uint64) (ResultadoEspacoDiscos, error) {
	res := ResultadoEspacoDiscos{EstimadoBytes: estimadoBytes}
	if err := VerificarEspacoLivre(estacaoDir, estimadoBytes); err != nil {
		return res, fmt.Errorf("disco da estação: %w", err)
	}
	if strings.TrimSpace(backupDir) != "" && backupDir != estacaoDir {
		if err := VerificarEspacoLivre(backupDir, estimadoBytes); err != nil {
			if strings.Contains(err.Error(), "espaço livre insuficiente") {
				return res, fmt.Errorf("disco do backup: %w", err)
			}
			res.NaoMedidos = append(res.NaoMedidos, fmt.Sprintf("disco do backup (%s): %v", backupDir, err))
		}
	}
	if conn == nil {
		res.NaoMedidos = append(res.NaoMedidos, "disco do banco: conexão não fornecida")
		return res, nil
	}
	if !EhHostLocal(hostBanco) {
		res.NaoMedidos = append(res.NaoMedidos, fmt.Sprintf("disco do banco (%s): banco não local, não é possível medir statfs diretamente", hostBanco))
		return res, nil
	}
	var dataDir string
	if err := conn.QueryRow(ctx, `SHOW data_directory`).Scan(&dataDir); err != nil || strings.TrimSpace(dataDir) == "" {
		res.NaoMedidos = append(res.NaoMedidos, fmt.Sprintf("disco do banco: não foi possível consultar data_directory (%v)", err))
		return res, nil
	}
	if err := VerificarEspacoLivre(dataDir, estimadoBytes); err != nil {
		if strings.Contains(err.Error(), "espaço livre insuficiente") {
			return res, fmt.Errorf("disco do banco (%s): %w", dataDir, err)
		}
		res.NaoMedidos = append(res.NaoMedidos, fmt.Sprintf("disco do banco (%s): não acessível localmente (%v)", dataDir, err))
	}
	return res, nil
}

// EhHostLocal informa se o host PostgreSQL aponta para a própria máquina local.
func EhHostLocal(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	return h == "" || h == "localhost" || h == "127.0.0.1" || h == "::1" || strings.HasPrefix(h, "/")
}

// TabelasBrutas lista as tabelas de raw e control preservadas antes da gravação
// e restauradas em caso de falha ou desfazer (R44, R46).
func listarTabelasSchema(ctx context.Context, tx pgx.Tx, schema string) ([]string, error) {
	rows, err := tx.Query(ctx, `
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = $1 AND table_type = 'BASE TABLE'
		ORDER BY table_name
	`, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

// GuardarTabelasBrutas cria uma cópia das tabelas de raw e control no esquema
// backup_anterior do mesmo banco, antes de qualquer escrita (R44, R46), e
// registra a execução em control.execucao_atualizacao (Item 1.3).
func GuardarTabelasBrutas(ctx context.Context, conn *pgx.Conn, execucaoID string) (int, error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `
		CREATE SCHEMA IF NOT EXISTS control;
		CREATE TABLE IF NOT EXISTS control.execucao_atualizacao (
			id bigserial primary key,
			execucao_id text not null unique,
			etapa text not null,
			backup_anterior_exec_id text,
			esquemas_anteriores_exec_id text,
			aplicado_em timestamp not null default now(),
			desfeito_em timestamp
		);
		DROP SCHEMA IF EXISTS backup_anterior CASCADE;
		CREATE SCHEMA backup_anterior;
	`); err != nil {
		return 0, fmt.Errorf("erro ao preparar backup_anterior: %w", err)
	}

	copiadas := 0
	for _, sch := range []string{"raw", "control"} {
		tabelas, err := listarTabelasSchema(ctx, tx, sch)
		if err != nil {
			return 0, err
		}
		for _, tbl := range tabelas {
			if sch == "control" && tbl == "execucao_atualizacao" {
				continue
			}
			dest := fmt.Sprintf("backup_anterior.%s__%s", sch, tbl)
			q := fmt.Sprintf(`CREATE TABLE %s AS TABLE %s.%s`, dest, sch, tbl)
			if _, err := tx.Exec(ctx, q); err != nil {
				return 0, fmt.Errorf("erro ao copiar %s.%s para backup_anterior: %w", sch, tbl, err)
			}
			copiadas++
		}
	}

	if execucaoID != "" {
		if _, err := tx.Exec(ctx, `
			INSERT INTO control.execucao_atualizacao (execucao_id, etapa, backup_anterior_exec_id, aplicado_em)
			VALUES ($1, 'gravado', $1, now())
			ON CONFLICT (execucao_id) DO UPDATE
				SET etapa = 'gravado',
				    backup_anterior_exec_id = EXCLUDED.backup_anterior_exec_id,
				    aplicado_em = now(),
				    desfeito_em = NULL
		`, execucaoID); err != nil {
			return 0, fmt.Errorf("erro ao registrar execução em control.execucao_atualizacao: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return copiadas, nil
}

// restaurarTabelasBrutasTx restaura raw.* e control.* (exceto execucao_atualizacao)
// a partir de backup_anterior dentro de uma transação já aberta.
func restaurarTabelasBrutasTx(ctx context.Context, tx pgx.Tx) (int, error) {
	tabelas, err := listarTabelasSchema(ctx, tx, "backup_anterior")
	if err != nil {
		return 0, err
	}
	if len(tabelas) == 0 {
		return 0, fmt.Errorf("nenhuma tabela encontrada em backup_anterior")
	}

	type parTabela struct {
		sch, tbl, bkp string
	}
	var pares []parTabela
	var nomesTrunc []string
	for _, bkp := range tabelas {
		var sch, tbl string
		if len(bkp) > 5 && bkp[:5] == "raw__" {
			sch, tbl = "raw", bkp[5:]
		} else if len(bkp) > 9 && bkp[:9] == "control__" {
			sch, tbl = "control", bkp[9:]
		} else {
			continue
		}
		if sch == "control" && tbl == "execucao_atualizacao" {
			continue
		}
		pares = append(pares, parTabela{sch: sch, tbl: tbl, bkp: bkp})
		nomesTrunc = append(nomesTrunc, fmt.Sprintf("%s.%s", sch, tbl))
	}
	if len(pares) == 0 {
		return 0, fmt.Errorf("nenhuma tabela raw/control encontrada em backup_anterior")
	}

	// Trunca todas de uma vez com CASCADE para respeitar chaves estrangeiras (ex.: raw.documentos_contrato -> raw.documentos_mes).
	if _, err := tx.Exec(ctx, "TRUNCATE TABLE "+strings.Join(nomesTrunc, ", ")+" CASCADE"); err != nil {
		return 0, fmt.Errorf("erro ao limpar tabelas na restauração: %w", err)
	}

	// Garante que tabelas pai (ex.: documentos_mes) sejam inseridas antes das filhas (documentos_contrato).
	sort.SliceStable(pares, func(i, j int) bool {
		if pares[i].tbl == "documentos_mes" && pares[j].tbl != "documentos_mes" {
			return true
		}
		if pares[j].tbl == "documentos_mes" && pares[i].tbl != "documentos_mes" {
			return false
		}
		return pares[i].bkp < pares[j].bkp
	})

	restauradas := 0
	for _, p := range pares {
		if _, err := tx.Exec(ctx, fmt.Sprintf(`INSERT INTO %s.%s SELECT * FROM backup_anterior.%s`, p.sch, p.tbl, p.bkp)); err != nil {
			return 0, fmt.Errorf("erro ao restaurar %s.%s: %w", p.sch, p.tbl, err)
		}
		restauradas++
	}
	return restauradas, nil
}

// RestaurarTabelasBrutas restaura todas as tabelas de raw e control a partir de
// backup_anterior em uma única transação (R44, R46).
func RestaurarTabelasBrutas(ctx context.Context, conn *pgx.Conn) (int, error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	restauradas, err := restaurarTabelasBrutasTx(ctx, tx)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return restauradas, nil
}

// DescartarEsquemasNovos remove staging_novo, intermediate_novo e marts_novo
// quando ocorre falha antes da troca (R44).
func DescartarEsquemasNovos(ctx context.Context, conn *pgx.Conn) error {
	for _, s := range esquemasDBT {
		if _, err := conn.Exec(ctx, fmt.Sprintf(`DROP SCHEMA IF EXISTS %s_novo CASCADE`, s)); err != nil {
			return err
		}
	}
	return nil
}

// TrocarEsquemas executa a troca atômica de *_novo para os esquemas ativos,
// guardando os anteriores em *_anterior, aplicando permissões ao papel de
// leitura da API e registrando execucaoID em control.execucao_atualizacao,
// tudo em uma única transação com lock_timeout (R42, R43).
func TrocarEsquemas(ctx context.Context, conn *pgx.Conn, execucaoID, papelLeitura string, lockTimeout time.Duration) error {
	if lockTimeout <= 0 {
		lockTimeout = 5 * time.Second
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	ms := lockTimeout.Milliseconds()
	if ms < 100 {
		ms = 100
	}
	if _, err := tx.Exec(ctx, fmt.Sprintf(`SET LOCAL lock_timeout = '%dms'`, ms)); err != nil {
		return fmt.Errorf("erro ao configurar lock_timeout: %w", err)
	}

	for _, s := range esquemasDBT {
		var existeNovo bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = $1)`, s+"_novo").Scan(&existeNovo); err != nil {
			return err
		}
		if !existeNovo {
			return fmt.Errorf("esquema %s_novo não encontrado para a troca", s)
		}
		if _, err := tx.Exec(ctx, fmt.Sprintf(`DROP SCHEMA IF EXISTS %s_anterior CASCADE`, s)); err != nil {
			return fmt.Errorf("erro ao limpar %s_anterior: %w", s, err)
		}
		var existeAtual bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = $1)`, s).Scan(&existeAtual); err != nil {
			return err
		}
		if existeAtual {
			if _, err := tx.Exec(ctx, fmt.Sprintf(`ALTER SCHEMA %s RENAME TO %s_anterior`, s, s)); err != nil {
				return fmt.Errorf("erro ao mover %s para %s_anterior: %w", s, s, err)
			}
		}
		if _, err := tx.Exec(ctx, fmt.Sprintf(`ALTER SCHEMA %s_novo RENAME TO %s`, s, s)); err != nil {
			return fmt.Errorf("erro ao ativar %s_novo: %w", s, err)
		}
	}

	if papelLeitura != "" {
		var existePapel bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)`, papelLeitura).Scan(&existePapel); err == nil && existePapel {
			if _, err := tx.Exec(ctx, fmt.Sprintf(`
				GRANT USAGE ON SCHEMA marts TO %[1]s;
				GRANT SELECT ON ALL TABLES IN SCHEMA marts TO %[1]s;
				ALTER DEFAULT PRIVILEGES IN SCHEMA marts GRANT SELECT ON TABLES TO %[1]s;
			`, pgx.Identifier{papelLeitura}.Sanitize())); err != nil {
				return fmt.Errorf("erro ao conceder permissão de leitura a %s: %w", papelLeitura, err)
			}
		}
	}

	if execucaoID != "" {
		if _, err := tx.Exec(ctx, `
			INSERT INTO control.execucao_atualizacao (execucao_id, etapa, esquemas_anteriores_exec_id, aplicado_em)
			VALUES ($1, 'trocado', $1, now())
			ON CONFLICT (execucao_id) DO UPDATE
				SET etapa = 'trocado',
				    esquemas_anteriores_exec_id = EXCLUDED.esquemas_anteriores_exec_id,
				    aplicado_em = now(),
				    desfeito_em = NULL
		`, execucaoID); err != nil {
			return fmt.Errorf("erro ao atualizar etapa da execução na troca: %w", err)
		}
	}

	return tx.Commit(ctx)
}

// HashTabela calcula um hash determinístico do conteúdo de schema.tabela para
// provar igualdade exata após restauração ou desfazer (R40, R46).
func HashTabela(ctx context.Context, conn *pgx.Conn, schema, tabela string) (string, int64, error) {
	var h string
	var n int64
	q := fmt.Sprintf(`
		SELECT
			count(*)::bigint,
			coalesce(md5(string_agg(md5(t::text), '' ORDER BY md5(t::text))), 'vazio')
		FROM %s.%s AS t
	`, pgx.Identifier{schema}.Sanitize(), pgx.Identifier{tabela}.Sanitize())
	if err := conn.QueryRow(ctx, q).Scan(&n, &h); err != nil {
		return "", 0, err
	}
	return h, n, nil
}
