package httpapi

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/jeysel/compras-publicas-sc/api/internal/webpages"
)

const umDia = "public, max-age=86400"

// semBanco sobe o roteador com arquivos de teste, para as rotas que não consultam o banco.
func semBanco(t *testing.T, arquivos map[string]string) http.Handler {
	t.Helper()
	dir := t.TempDir()
	arquivos[".vite/manifest.json"] = `{"src/main.ts":{"file":"assets/main-x.js"}}`
	for nome, conteudo := range arquivos {
		caminho := filepath.Join(dir, nome)
		if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(caminho, []byte(conteudo), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	renderer, err := webpages.New(dir, "https://exemplo.test")
	if err != nil {
		t.Fatal(err)
	}
	return NewRouter(nil, renderer, 0, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func get(h http.Handler, caminho, ifNoneMatch string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, caminho, nil)
	if ifNoneMatch != "" {
		req.Header.Set("If-None-Match", ifNoneMatch)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCacheDosArquivosSemHash(t *testing.T) {
	arquivos := map[string]string{"favicon.svg": "<svg/>", "compartilhar.png": "png", "assets/main-x.js": "1"}
	h := semBanco(t, arquivos)
	for _, nome := range []string{"favicon.svg", "compartilhar.png"} {
		caminho := "/static/" + nome
		etag := fmt.Sprintf(`"%x"`, sha256.Sum256([]byte(arquivos[nome])))
		rec := get(h, caminho, "")
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != umDia || rec.Header().Get("ETag") != etag {
			t.Errorf("%s = %d, cache %q, ETag %q", caminho, rec.Code, rec.Header().Get("Cache-Control"), rec.Header().Get("ETag"))
		}
		for _, guardado := range []string{etag, "W/" + etag, `"outro", ` + etag, "*"} {
			rec := get(h, caminho, guardado)
			if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 || rec.Header().Get("ETag") != etag || rec.Header().Get("Cache-Control") != umDia {
				t.Errorf("%s com If-None-Match %s = %d, %d bytes, cabeçalhos %v", caminho, guardado, rec.Code, rec.Body.Len(), rec.Header())
			}
		}
		if rec := get(h, caminho, `"outro"`); rec.Code != http.StatusOK {
			t.Errorf("%s com ETag antigo = %d, quero 200", caminho, rec.Code)
		}
	}
	if rec := get(h, "/static/assets/main-x.js", ""); rec.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" || rec.Header().Get("ETag") != "" {
		t.Errorf("arquivo com hash no nome: cabeçalhos %v", rec.Header())
	}
}

// Um 404 guardado pela borda na troca de versão deixaria a página sem estilo (spec 069).
func TestErroDeArquivoNaoFicaGuardado(t *testing.T) {
	h := semBanco(t, map[string]string{"favicon.svg": "<svg/>", "assets/main-x.js": "1"})
	for _, caminho := range []string{
		"/static/assets/main-novo.css", "/static/nao-existe.svg", "/static/", "/static/assets", "/static/assets/", "/static/../server.go",
	} {
		for _, metodo := range []string{http.MethodGet, http.MethodHead} {
			req := httptest.NewRequest(metodo, caminho, nil)
			req.Header.Set("If-None-Match", "*")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("ETag") != "" {
				t.Errorf("%s %s = %d, cabeçalhos %v", metodo, caminho, rec.Code, rec.Header())
			}
		}
	}
}

func TestRobots(t *testing.T) {
	quero := `User-agent: *
Allow: /api/v1/home/resumo
Allow: /api/v1/metodologia/resumo
Allow: /api/v1/orgaos/
Allow: /api/v1/fornecedores/
Allow: /api/v1/ramos/
Allow: /api/v1/anos/
Allow: /api/v1/contratos/
Allow: /api/v1/contratos$
Disallow: /api/

Sitemap: https://exemplo.test/sitemap.xml
`
	rec := get(semBanco(t, map[string]string{}), "/robots.txt", "")
	if rec.Code != http.StatusOK || rec.Body.String() != quero {
		t.Errorf("robots.txt = %d\n%s", rec.Code, rec.Body)
	}
	if v := rec.Header().Get("Cache-Control"); v != "public, max-age=300" {
		t.Errorf("robots.txt com Cache-Control %q", v)
	}
	if v := rec.Header().Get("X-Robots-Tag"); v != "" {
		t.Errorf("robots.txt com X-Robots-Tag %q", v)
	}
}

// O 200 de /api/ depende do banco e está em TestIntegrationSitemapERobots.
func TestAPIForaDoIndiceEm404(t *testing.T) {
	rec := get(semBanco(t, map[string]string{}), "/api/v1/nao-existe", "")
	if rec.Code != http.StatusNotFound || rec.Header().Get("X-Robots-Tag") != "noindex" {
		t.Errorf("404 da API = %d, X-Robots-Tag %q", rec.Code, rec.Header().Get("X-Robots-Tag"))
	}
}
