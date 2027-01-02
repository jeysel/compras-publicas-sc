package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/jeysel/compras-publicas-sc/api/internal/config"
	"github.com/jeysel/compras-publicas-sc/api/internal/db"
	"github.com/jeysel/compras-publicas-sc/api/internal/httpapi"
	"github.com/jeysel/compras-publicas-sc/api/internal/site"
	"github.com/jeysel/compras-publicas-sc/api/internal/webpages"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.Load()

	renderer, err := webpages.New(cfg.StaticDir, cfg.PublicBaseURL)
	if err != nil {
		logger.Error("falha na inicialização dos templates/manifest Vite", "erro", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg)
	if err != nil {
		logger.Error("falha ao inicializar pool PostgreSQL", "erro", err)
		os.Exit(1)
	}
	defer pool.Close()

	router := httpapi.NewRouter(pool, renderer, cfg.CacheTTL, logger)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		logger.Error("erro fatal no servidor HTTP", "erro", err)
		os.Exit(1)
	}
	parar, cancelar := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer cancelar()
	if err := servir(parar, srv, ln, logger); err != nil {
		logger.Error("erro fatal no servidor HTTP", "erro", err)
		os.Exit(1)
	}
}

// prazoEncerramento cobre o pedido mais longo, o CSV, com folga. O
// terminationGracePeriodSeconds do deployment.yaml precisa cobrir a pausa do
// preStop mais este prazo; main_test.go confere.
const prazoEncerramento = site.PrazoCSV + 5*time.Second

// ouvinte entrega conexões que, no encerramento, só fecham depois de enviar o que escreveram.
type ouvinte struct {
	net.Listener
	encerrando *atomic.Bool
}

func (o ouvinte) Accept() (net.Conn, error) {
	c, err := o.Listener.Accept()
	if tcp, ok := c.(*net.TCPConn); ok {
		return conexao{tcp, o.encerrando}, err
	}
	return c, err
}

type conexao struct {
	*net.TCPConn
	encerrando *atomic.Bool
}

// Close espera, durante o encerramento, o cliente confirmar que recebeu tudo: o fim da resposta
// pode estar só no buffer do kernel, e a rede do pod some com o processo. SO_LINGER não serve:
// qualquer sinal interrompe a espera, e o runtime do Go usa sinais.
func (c conexao) Close() error {
	if c.encerrando.Load() && c.CloseWrite() == nil {
		for fim := time.Now().Add(prazoEncerramento); c.enviando() && time.Now().Before(fim); {
			time.Sleep(20 * time.Millisecond)
		}
	}
	return c.TCPConn.Close()
}

// enviando diz se ainda há dados, ou o aviso de fim, sem confirmação do cliente.
func (c conexao) enviando() bool {
	bruta, err := c.SyscallConn()
	if err != nil {
		return false
	}
	var info int
	var errInfo error
	// O primeiro byte de TCP_INFO é o estado da conexão.
	err = bruta.Control(func(fd uintptr) {
		info, errInfo = syscall.GetsockoptInt(int(fd), syscall.IPPROTO_TCP, syscall.TCP_INFO)
	})
	if err != nil || errInfo != nil {
		return false
	}
	const finWait1, lastAck, closing = 4, 9, 11
	estado := info & 0xff
	return estado == finWait1 || estado == lastAck || estado == closing
}

// servir atende até parar ser cancelado. Depois não aceita conexões novas,
// termina os pedidos em andamento e espera a entrega; sem nenhum, encerra na hora.
func servir(parar context.Context, srv *http.Server, ln net.Listener, logger *slog.Logger) error {
	var encerrando atomic.Bool
	falha := make(chan error, 1)
	go func() { falha <- srv.Serve(ouvinte{ln, &encerrando}) }()
	logger.Info("servidor Go iniciado", "addr", srv.Addr)

	select {
	case err := <-falha:
		return err
	case <-parar.Done():
	}

	logger.Info("encerrando servidor HTTP (graceful shutdown)")
	encerrando.Store(true)
	ctx, cancel := context.WithTimeout(context.Background(), prazoEncerramento)
	defer cancel()
	// Fechar com espera não respeita o ctx: por isso o encerramento roda à parte.
	fim := make(chan error, 1)
	go func() { fim <- srv.Shutdown(ctx) }()
	var err error
	select {
	case err = <-fim:
	case <-ctx.Done():
		err = ctx.Err()
	}
	if err != nil {
		logger.Error("erro no graceful shutdown", "erro", err)
	}
	return nil
}
