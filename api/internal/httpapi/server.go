package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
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

// semIndice deixa o buscador ler a API para montar as páginas, sem que o JSON
// vire resultado de busca (spec 068).
func semIndice(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if strings.HasPrefix(req.URL.Path, "/api/") {
			w.Header().Set("X-Robots-Tag", "noindex")
		}
		next.ServeHTTP(w, req)
	})
}

// etagsSemHash calcula o ETag dos arquivos de fora de assets/, cujo nome não
// muda quando o conteúdo muda.
func etagsSemHash(arquivos fs.FS) (map[string]string, error) {
	etags := map[string]string{}
	err := fs.WalkDir(arquivos, ".", func(caminho string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if caminho == "assets" {
				return fs.SkipDir
			}
			return nil
		}
		conteudo, err := fs.ReadFile(arquivos, caminho)
		if err != nil {
			return err
		}
		etags[caminho] = fmt.Sprintf(`"%x"`, sha256.Sum256(conteudo))
		return nil
	})
	return etags, err
}

// NewRouter monta o roteador chi + Huma v2 + SSR html/template + /static + /health.
func NewRouter(pool sqlc.DBTX, renderer *webpages.Renderer, cacheTTL time.Duration, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(semIndice)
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

	// Assets com hash no nome são imutáveis (spec 027). Os outros guardam por um
	// dia e depois conferem pelo ETag (spec 068).
	arquivos := renderer.StaticFS()
	etags, err := etagsSemHash(arquivos)
	if err != nil {
		logger.Error("arquivos estáticos sem ETag", "erro", err)
	}
	fileServer := http.StripPrefix("/static/", http.FileServer(http.FS(arquivos)))
	r.Handle("/static/*", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		caminho := strings.TrimPrefix(req.URL.Path, "/static/")
		// Na troca de versão, um pod antigo recebe pedidos de arquivos novos. Sem o
		// no-store, a borda guardaria o 404. O FileServer apaga o Cache-Control dos
		// erros, por isso a resposta sai daqui (spec 069).
		if info, err := fs.Stat(arquivos, caminho); err != nil || info.IsDir() {
			w.Header().Set("Cache-Control", "no-store")
			http.Error(w, "arquivo não encontrado", http.StatusNotFound)
			return
		}
		if strings.HasPrefix(caminho, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else if etag, ok := etags[caminho]; ok {
			// O http.ServeContent responde o If-None-Match a partir deste ETag.
			w.Header().Set("Cache-Control", "public, max-age=86400")
			w.Header().Set("ETag", etag)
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
