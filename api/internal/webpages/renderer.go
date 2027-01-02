// Package webpages monta as páginas em html/template e os arquivos que os
// buscadores leem (specs 027 e 052).
package webpages

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"strings"

	"github.com/jeysel/compras-publicas-sc/api/webembed"
)

// ItemMenu é uma das cinco entradas do menu, sem submenu.
type ItemMenu struct {
	Caminho string
	Nome    string
}

var Menu = []ItemMenu{
	{"/", "Início"},
	{"/orgaos", "Órgãos"},
	{"/fornecedores", "Fornecedores"},
	{"/ramos", "Ramos"},
	{"/contratos", "Contratos"},
	{"/como-foi-feito", "Como foi feito"},
}

// modelos são os arquivos de templates/, sem a extensão.
var modelos = []string{
	"inicio", "orgaos", "orgao", "fornecedores", "fornecedor", "ramos", "ramo", "contratos", "contrato", "ano",
	"metodologia", "como-foi-feito", "erro",
}

type manifestEntry struct {
	File   string   `json:"file"`
	CSS    []string `json:"css"`
	Assets []string `json:"assets"`
}

// Pagina é o que muda de uma página para outra no layout.
type Pagina struct {
	Modelo    string
	Menu      string // caminho do item de menu marcado como atual
	Titulo    string
	Descricao string
	Caminho   string // endereço canônico, sem filtros
	Dados     string // endpoint que a página pede ao abrir, pré-carregado
	Cabecalho string // título visível antes de os dados chegarem
	Mensagem  string
	Noindex   bool
	Conteudo  any    // o que o modelo mostra pronto, sem pedir nada à API (specs 070 e 072)
	Rodape    string // datas dos dados, quando o conteúdo já as trouxe
}

type dadosLayout struct {
	Pagina
	Base    string
	Itens   []ItemMenu
	MainJS  string
	MainCSS []string
	Fonte   string
	Datas   string // até quando vão os dados, para o rodapé
}

// Renderer pré-compila os templates HTML e resolve o manifest do Vite (spec 027).
type Renderer struct {
	templates map[string]*template.Template
	mainJS    string
	mainCSS   []string
	fonte     string
	staticFS  fs.FS
	base      string
}

// New carrega o manifest do Vite e falha na subida se ele faltar. Com
// staticDirOverride, lê os arquivos do disco; sem ele, os embutidos no binário.
func New(staticDirOverride, baseURL string) (*Renderer, error) {
	var staticFS fs.FS
	if staticDirOverride != "" {
		staticFS = os.DirFS(staticDirOverride)
	} else {
		sub, err := fs.Sub(webembed.Static, "static")
		if err != nil {
			return nil, fmt.Errorf("erro ao abrir embed static: %w", err)
		}
		staticFS = sub
	}

	manifestBytes, err := fs.ReadFile(staticFS, ".vite/manifest.json")
	if err != nil {
		return nil, fmt.Errorf(
			"manifest do Vite não encontrado em .vite/manifest.json — rode `npm run build` em web/ antes de iniciar a API (spec 027): %w",
			err,
		)
	}
	var manifest map[string]manifestEntry
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return nil, fmt.Errorf("erro ao decodificar manifest do Vite: %w", err)
	}
	entry, ok := manifest["src/main.ts"]
	if !ok || entry.File == "" {
		return nil, fmt.Errorf("manifest do Vite não tem entrada válida para src/main.ts (spec 027)")
	}

	r := &Renderer{
		templates: make(map[string]*template.Template, len(modelos)),
		mainJS:    "/static/" + entry.File,
		staticFS:  staticFS,
		base:      strings.TrimRight(baseURL, "/"),
	}
	for _, css := range entry.CSS {
		r.mainCSS = append(r.mainCSS, "/static/"+css)
	}
	// Só o recorte latino da fonte é pré-carregado; o estendido vem se precisar.
	for _, a := range entry.Assets {
		if strings.HasSuffix(a, ".woff2") && strings.Contains(a, "archivo-latin-wdth") {
			r.fonte = "/static/" + a
		}
	}
	for _, m := range modelos {
		t, err := template.ParseFS(webembed.Templates, "templates/layout.html", "templates/partes.html", "templates/"+m+".html")
		if err != nil {
			return nil, fmt.Errorf("erro ao compilar template %s: %w", m, err)
		}
		r.templates[m] = t
	}
	return r, nil
}

// StaticFS retorna o fs.FS dos assets estáticos do frontend.
func (r *Renderer) StaticFS() fs.FS {
	return r.staticFS
}

func (r *Renderer) escrever(w http.ResponseWriter, status int, p Pagina, datas string) {
	html, err := r.montar(p, datas)
	if err != nil {
		http.Error(w, "erro interno ao renderizar página", http.StatusInternalServerError)
		return
	}
	enviar(w, status, html)
}

func (r *Renderer) montar(p Pagina, datas string) ([]byte, error) {
	var buf bytes.Buffer
	err := r.templates[p.Modelo].ExecuteTemplate(&buf, "layout.html", dadosLayout{
		Pagina: p, Base: r.base, Itens: Menu, MainJS: r.mainJS, MainCSS: r.mainCSS, Fonte: r.fonte, Datas: datas,
	})
	return buf.Bytes(), err
}

func enviar(w http.ResponseWriter, status int, html []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if status >= http.StatusInternalServerError {
		// Falha passageira: nem o navegador nem a borda podem guardá-la.
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	_, _ = w.Write(html)
}
