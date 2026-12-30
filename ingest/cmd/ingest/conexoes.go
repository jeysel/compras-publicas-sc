package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/mensal"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

// A atualização mensal usa duas conexões, com variáveis próprias:
//
//	LOCAL_POSTGRES_*  servidor desta estação: cópias do preparar e teste do backup
//	POSTGRES_*        destino em produção: só o aplicar e o desfazer com --producao
//
// Como a produção pode atender em localhost por um túnel, os servidores são
// comparados pelo identificador, não pelo nome. Na dúvida, o comando recusa.

const semLocal = "defina LOCAL_POSTGRES_HOST, LOCAL_POSTGRES_USER e LOCAL_POSTGRES_PASSWORD com o servidor desta estação"

// configLocal lê a conexão local e recusa host que não seja desta máquina.
func configLocal() (sink.PostgresConfig, error) {
	cfg, ok := sink.PostgresLocalFromEnv()
	if !ok {
		return cfg, errors.New(semLocal)
	}
	if !mensal.EhHostLocal(cfg.Host) {
		return cfg, fmt.Errorf("LOCAL_POSTGRES_HOST aponta para outra máquina (%q)", cfg.Host)
	}
	return cfg, nil
}

// configDestino lê a conexão de destino, que precisa estar configurada de propósito.
func configDestino() (sink.PostgresConfig, bool) {
	return sink.PostgresConfigFromEnv(), strings.TrimSpace(os.Getenv("POSTGRES_HOST")) != ""
}

func identificar(ctx context.Context, cfg sink.PostgresConfig, qual string) (mensal.Servidor, error) {
	conn, err := pgx.Connect(ctx, cfg.DSN())
	if err != nil {
		return mensal.Servidor{}, fmt.Errorf("não foi possível conectar ao %s para conferir se são servidores diferentes: %w", qual, err)
	}
	defer conn.Close(ctx)
	return mensal.IdentificarServidor(ctx, conn)
}

// exigirServidorLocal recusa gravar em conn se houver qualquer sinal de que ela
// chega ao servidor de destino configurado.
func exigirServidorLocal(ctx context.Context, conn *pgx.Conn) error {
	cria, err := mensal.PodeCriarBanco(ctx, conn)
	if err != nil {
		return err
	}
	if !cria {
		return errors.New("o usuário de LOCAL_POSTGRES_* não pode criar bancos; o servidor local precisa disso, e a falta indica que este pode não ser o servidor da estação")
	}
	cfgDestino, tem := configDestino()
	if !tem {
		return nil
	}
	aqui, err := mensal.IdentificarServidor(ctx, conn)
	if err != nil {
		return err
	}
	destino, err := identificar(ctx, cfgDestino, "destino configurado em POSTGRES_*")
	if err != nil {
		return fmt.Errorf("%w (abra o caminho até o destino ou, para trabalhar só na estação, remova POSTGRES_HOST do ambiente)", err)
	}
	if aqui.Mesmo(destino) {
		return errors.New("LOCAL_POSTGRES_* e POSTGRES_* chegam ao mesmo servidor; as cópias locais não podem ficar no servidor de destino")
	}
	return nil
}

// alvo é o banco em que o aplicar, o desfazer e os registros manuais gravam.
type alvo struct {
	conn     *pgx.Conn
	cfg      sink.PostgresConfig
	local    sink.PostgresConfig
	servidor mensal.Servidor
	producao bool
}

func (a alvo) rotulo() string {
	if a.producao {
		return fmt.Sprintf("PRODUÇÃO (banco %s)", a.cfg.DBName)
	}
	return fmt.Sprintf("cópia local (banco %s)", a.cfg.DBName)
}

func (a alvo) disco(comando string) mensal.DiscoBanco {
	d := mensal.DiscoBanco{Alvo: mensal.AlvoLocal, Comando: comando}
	if a.producao {
		d.Alvo = mensal.AlvoProducao
	}
	return d
}

func (a alvo) dbt(comando string) mensal.ComandoDBT {
	return mensal.ComandoDBT{Comando: comando, Alvo: a.disco("").Alvo, Banco: a.cfg}
}

// chave identifica o destino no estado da execução.
func (a alvo) chave() string { return a.servidor.Chave() + "/" + a.cfg.DBName }

// abrirAlvo conecta ao destino. Sem producao, só aceita o servidor local
// configurado. Com producao, exige um destino diferente do servidor local; se
// exigirLocal for falso, o servidor local desligado gera só um aviso.
func abrirAlvo(ctx context.Context, producao, exigirLocal bool, banco string, avisos io.Writer) (alvo, error) {
	a := alvo{producao: producao}
	local, errLocal := configLocal()
	a.local = local
	if producao {
		cfg, tem := configDestino()
		if !tem {
			return a, errors.New("--producao exige POSTGRES_HOST e as demais variáveis POSTGRES_* do destino")
		}
		a.cfg = cfg
	} else {
		if errLocal != nil {
			return a, fmt.Errorf("sem --producao, o destino é sempre uma cópia local: %w", errLocal)
		}
		a.cfg = local
	}
	if banco = strings.TrimSpace(banco); banco != "" {
		a.cfg.DBName = banco
	}
	if a.cfg.DBName == "" {
		return a, errors.New("informe o banco com --destino-db")
	}
	conn, err := pgx.Connect(ctx, a.cfg.DSN())
	if err != nil {
		return a, fmt.Errorf("erro ao conectar ao banco de destino (%s): %w", a.cfg.DBName, err)
	}
	a.conn = conn
	if err := a.conferirServidores(ctx, exigirLocal, errLocal, avisos); err != nil {
		conn.Close(ctx)
		return a, err
	}
	return a, nil
}

func (a *alvo) conferirServidores(ctx context.Context, exigirLocal bool, errLocal error, avisos io.Writer) error {
	var err error
	if a.servidor, err = mensal.IdentificarServidor(ctx, a.conn); err != nil {
		return err
	}
	if !a.producao {
		return exigirServidorLocal(ctx, a.conn)
	}
	var local mensal.Servidor
	if errLocal == nil {
		cfg := a.local
		cfg.DBName = "postgres"
		local, errLocal = identificar(ctx, cfg, "servidor local")
	}
	if errLocal != nil {
		if exigirLocal {
			return fmt.Errorf("--producao precisa do servidor local para testar o backup: %w", errLocal)
		}
		fmt.Fprintf(avisos, "AVISO: servidor local não conferido (%v).\n", errLocal)
		return nil
	}
	if a.servidor.Mesmo(local) {
		return errors.New("--producao foi informado, mas POSTGRES_* e LOCAL_POSTGRES_* chegam ao mesmo servidor; o teste do backup não pode criar um banco no destino")
	}
	return nil
}

// exigirPapel impede trocar ou voltar esquemas em produção sem a permissão da API.
func (a alvo) exigirPapel(ctx context.Context, papel string) error {
	if papel = strings.TrimSpace(papel); papel == "" {
		if a.producao {
			return errors.New("--producao exige --papel-leitura (ou POSTGRES_READONLY_ROLE): sem ele, o site perde a leitura das tabelas")
		}
		return nil
	}
	return mensal.ConferirPapelLeitura(ctx, a.conn, papel)
}

// leitorPorLinha entrega um byte por vez, para que cada bufio.Scanner criado
// sobre a mesma entrada não leve junto as respostas do passo seguinte.
type leitorPorLinha struct{ r io.Reader }

func (l leitorPorLinha) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return l.r.Read(p[:1])
}
