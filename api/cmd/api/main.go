package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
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

// servir atende até parar ser cancelado. Depois não aceita conexões novas e
// termina os pedidos em andamento; sem nenhum, encerra na hora.
func servir(parar context.Context, srv *http.Server, ln net.Listener, logger *slog.Logger) error {
	falha := make(chan error, 1)
	go func() { falha <- srv.Serve(ln) }()
	logger.Info("servidor Go iniciado", "addr", srv.Addr)

	select {
	case err := <-falha:
		return err
	case <-parar.Done():
	}

	logger.Info("encerrando servidor HTTP (graceful shutdown)")
	ctx, cancel := context.WithTimeout(context.Background(), prazoEncerramento)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("erro no graceful shutdown", "erro", err)
	}
	return nil
}
