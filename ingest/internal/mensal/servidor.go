package mensal

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Servidor identifica o Postgres do outro lado da conexão. O nome do host não
// serve para isso: com um túnel, a produção também atende em localhost.
type Servidor struct {
	Sistema string // system_identifier, criado no initdb; vazio sem permissão
	Inicio  string // hora em que o servidor subiu
}

// IdentificarServidor lê o identificador do sistema e a hora de início.
func IdentificarServidor(ctx context.Context, conn *pgx.Conn) (Servidor, error) {
	var s Servidor
	if err := conn.QueryRow(ctx, `SELECT extract(epoch FROM pg_postmaster_start_time())::text`).Scan(&s.Inicio); err != nil {
		return s, fmt.Errorf("erro ao identificar o servidor do banco: %w", err)
	}
	// Sem permissão, fica só a hora de início.
	_ = conn.QueryRow(ctx, `SELECT system_identifier::text FROM pg_control_system()`).Scan(&s.Sistema)
	if s.Inicio == "" {
		return s, errors.New("não foi possível identificar o servidor do banco")
	}
	return s, nil
}

// Mesmo diz se as duas conexões chegam ao mesmo servidor. Basta um dos sinais
// ser igual: um servidor clonado também é recusado.
func (s Servidor) Mesmo(o Servidor) bool {
	return s.Inicio == o.Inicio || (s.Sistema != "" && s.Sistema == o.Sistema)
}

// Chave resume o servidor para guardar no estado da execução.
func (s Servidor) Chave() string {
	if s.Sistema != "" {
		return s.Sistema
	}
	return s.Inicio
}

// PodeCriarBanco confirma que o usuário cria bancos. O servidor local precisa
// disso para testar o backup, e um banco de produção não costuma permitir.
func PodeCriarBanco(ctx context.Context, conn *pgx.Conn) (bool, error) {
	var ok bool
	err := conn.QueryRow(ctx, `SELECT rolcreatedb OR rolsuper FROM pg_roles WHERE rolname = current_user`).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("erro ao conferir o usuário do banco local: %w", err)
	}
	return ok, nil
}
