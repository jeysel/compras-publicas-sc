package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/jeysel/compras-publicas-sc/api/internal/httpapi/handlers"
	"github.com/jeysel/compras-publicas-sc/api/internal/site"
	"github.com/jeysel/compras-publicas-sc/api/internal/sqlc"
	"github.com/jeysel/compras-publicas-sc/api/internal/webpages"
)

const healthCheckTimeout = 3 * time.Second

// tiposComprimidos inclui o CSV, que não está na lista padrão do chi.
var tiposComprimidos = []string{
	"text/html", "text/css", "text/plain", "text/csv", "text/javascript", "application/javascript",
	"application/json", "application/openapi+json", "application/problem+json", "application/xml", "image/svg+xml",
}

// NewRouter monta o roteador chi + Huma v2 + SSR html/template + /static + /health.
func NewRouter(pool sqlc.DBTX, renderer *webpages.Renderer, cacheTTL time.Duration, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.GetHead)
	r.Use(middleware.Compress(5, tiposComprimidos...))

	// Health check usando o pool de produção real com timeout de 3s.
	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		ctx, cancel := context.WithTimeout(req.Context(), healthCheckTimeout)
		defer cancel()

		w.Header().Set("Content-Type", "application/json")
		var one int
		if err := pool.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "unhealthy"})
			return
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Assets estáticos com Cache-Control imutável apenas em /static/assets/* (spec 027).
	fileServer := http.StripPrefix("/static/", http.FileServer(http.FS(renderer.StaticFS())))
	r.Handle("/static/*", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if strings.HasPrefix(req.URL.Path, "/static/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		fileServer.ServeHTTP(w, req)
	}))

	// Navegadores e a página /docs pedem /favicon.ico na raiz.
	r.Get("/favicon.ico", func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "/static/favicon.svg", http.StatusPermanentRedirect)
	})

	dados := site.NewStore(pool, cacheTTL, logger)
	renderer.Registrar(r, dados)

	// Huma v2 (OpenAPI 3.1 automático em /openapi.json e docs em /docs).
	humaCfg := huma.DefaultConfig("Compras Públicas SC — API (Go)", "0.3.0")
	humaCfg.Info.Description = "Serving layer em Go (chi + Huma v2 + pgx/v5 + sqlc) para as marts do pipeline dbt (specs 047 e 052)."
	// O padrão do Huma põe em cada resposta $schema e Link com o host do pedido,
	// que aqui é o nome interno do servidor.
	humaCfg.CreateHooks = nil
	humaAPI := humachi.New(r, humaCfg)

	dados.Registrar(humaAPI)
	apiHandlers := handlers.New(pool, cacheTTL, logger)
	apiHandlers.Register(humaAPI)

	return r
}
