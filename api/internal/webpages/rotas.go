package webpages

import (
	"context"
	"encoding/xml"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/jeysel/compras-publicas-sc/api/internal/site"
)

const marca = " | Contratos SC"

// Fixas são as páginas que não dependem de um registro do banco.
var Fixas = []Pagina{
	{
		Modelo: "inicio", Menu: "/", Caminho: "/", Dados: "/api/v1/home/resumo",
		Titulo:    "Quanto o Governo de Santa Catarina contratou" + marca,
		Descricao: "Contratos do Governo do Estado de Santa Catarina no ano: valor na assinatura, maiores contratos, órgãos que mais contratam e a comparação com o ano anterior.",
	},
	{
		Modelo: "orgaos", Menu: "/orgaos", Caminho: "/orgaos",
		Titulo:    "Quem compra: órgãos do Governo de Santa Catarina" + marca,
		Descricao: "Quanto cada órgão do Governo de Santa Catarina contratou por ano, com quantidade, contrato típico e maior contrato.",
	},
	{
		Modelo: "fornecedores", Menu: "/fornecedores", Caminho: "/fornecedores",
		Titulo:    "Quem fornece: empresas contratadas por Santa Catarina" + marca,
		Descricao: "Empresas contratadas pelo Governo de Santa Catarina por ano, com busca por nome ou CNPJ.",
	},
	{
		Modelo: "ramos", Menu: "/ramos", Caminho: "/ramos",
		Titulo:    "Em que o Estado contrata: ramos de contratação" + marca,
		Descricao: "Os 21 ramos de contratação do Governo de Santa Catarina por ano, com participação, quantidade e comparação com o ano anterior.",
	},
	{
		Modelo: "contratos", Menu: "/contratos", Caminho: "/contratos",
		Titulo:    "O que foi contratado e o que mudou" + marca,
		Descricao: "Lista de contratos do Governo de Santa Catarina desde 2016, com busca, filtros por ramo, órgão, ano e tipo, aumentos e reduções de valor.",
	},
	{
		Modelo: "metodologia", Caminho: "/metodologia", Dados: "/api/v1/metodologia/resumo",
		Titulo:    "Metodologia: de onde vêm os números" + marca,
		Descricao: "Fonte, datas de carga, o que entra e o que sai da conta, como os destaques são conferidos e o que estes dados não permitem concluir.",
	},
	{
		Modelo: "como-foi-feito", Menu: "/como-foi-feito", Caminho: "/como-foi-feito",
		Titulo:    "Como foi feito" + marca,
		Descricao: "Do requisito à tela: arquitetura, papel da pessoa e dos agentes de IA, testes, decisões registradas e limites conhecidos.",
	},
}

// Redirecionamento manda um endereço antigo direto ao destino final (ADR 003).
type Redirecionamento struct {
	Antigo string
	Novo   string
}

var Redirecionamentos = []Redirecionamento{
	{"/serie-temporal", "/"},
	{"/graficos/serie-temporal", "/"},
	{"/aditivos", "/contratos?aba=aumentos"},
	{"/graficos/escalada-custo", "/contratos?aba=aumentos"},
	{"/relatorios/variacao-custo-modalidade", "/contratos?aba=aumentos"},
	{"/relatorios/variacao-prazo-modalidade", "/contratos?aba=aumentos"},
	{"/segmentos", "/ramos"},
	{"/graficos/fornecedor-por-segmento", "/ramos"},
	{"/relatorios/fornecedor-por-segmento", "/ramos"},
	{"/graficos/concentracao-fornecedor", "/fornecedores"},
	{"/relatorios/perfil-fornecedores", "/fornecedores"},
	{"/graficos/diversidade-vencedores", "/orgaos"},
	{"/relatorios/perfil-orgaos", "/orgaos"},
	// Até a versão anterior, /metodologia respondia 308 para /qualidade, e os
	// navegadores guardaram. Voltar para /metodologia fecharia o ciclo; com a
	// consulta, o endereço é outro e não está guardado em nenhum navegador.
	{"/qualidade", "/metodologia?origem=qualidade"},
	{"/relatorios/qualidade-dado-orgao", "/metodologia?origem=qualidade"},
}

// robots libera só os endpoints que as páginas pedem, para o buscador ver os
// números (spec 068). Vale a regra de caminho mais longo: os CSV, a busca e a
// lista de contratos com filtro continuam bloqueados.
const robots = `User-agent: *
Allow: /api/v1/home/resumo
Allow: /api/v1/metodologia/resumo
Allow: /api/v1/orgaos/
Allow: /api/v1/fornecedores/
Allow: /api/v1/ramos/
Allow: /api/v1/anos/
Allow: /api/v1/contratos/
Allow: /api/v1/contratos$
Disallow: /api/
`

// Fonte é o que as páginas precisam do banco.
type Fonte interface {
	Corte(ctx context.Context) (site.Corte, error)
	OrgaoResumo(ctx context.Context, slug string) (site.OrgaoResumo, error)
	FornecedorResumo(ctx context.Context, raiz string) (site.FornecedorResumo, error)
	RamoPagina(ctx context.Context, slug string) (site.RamoPagina, error)
	AnoResumo(ctx context.Context, ano int) (site.AnoResumo, error)
	PaginaGuardada(ctx context.Context, chave string, montar func(context.Context) ([]byte, error)) ([]byte, error)
	NomeContrato(ctx context.Context, slugOrgao, slugContrato string) (numero, orgao string, err error)
	Sitemap(ctx context.Context) ([]string, error)
}

// Registrar liga páginas, redirecionamentos, sitemap, robots e a 404.
func (r *Renderer) Registrar(m chi.Router, f Fonte) {
	mostrar := func(w http.ResponseWriter, req *http.Request, status int, p Pagina) {
		rodape := p.Rodape
		if rodape == "" {
			rodape = datas(req.Context(), f)
		}
		r.escrever(w, status, p, rodape)
	}
	naoAchou := func(w http.ResponseWriter, req *http.Request) {
		mostrar(w, req, http.StatusNotFound, Pagina{
			Modelo: "erro", Titulo: "Página não encontrada" + marca, Noindex: true,
			Descricao: "Este endereço não existe.", Cabecalho: "Página não encontrada",
			Mensagem: "Este endereço não existe ou mudou. Procure o contrato, a empresa ou o órgão pela busca.",
		})
	}
	falhou := func(w http.ResponseWriter, req *http.Request, err error) {
		if site.NaoExiste(err) {
			naoAchou(w, req)
			return
		}
		w.Header().Set("Retry-After", "60")
		r.escrever(w, http.StatusServiceUnavailable, Pagina{
			Modelo: "erro", Titulo: "Dados indisponíveis" + marca, Noindex: true,
			Descricao: "Os dados não responderam agora.", Cabecalho: "Os dados não responderam",
			Mensagem: "Tente de novo em um minuto.",
		}, "")
	}
	// registro mostra a página de um item, ou 404 quando ele não existe.
	registro := func(ler func(*http.Request) (Pagina, error)) http.HandlerFunc {
		return func(w http.ResponseWriter, req *http.Request) {
			p, err := ler(req)
			if err != nil {
				falhou(w, req, err)
				return
			}
			mostrar(w, req, http.StatusOK, p)
		}
	}
	// guardada é o registro cujo HTML fica em memória até a carga seguinte. Erro e 404 não ficam.
	guardada := func(tipo, param string, ler func(*http.Request) (Pagina, error)) http.HandlerFunc {
		return func(w http.ResponseWriter, req *http.Request) {
			html, err := f.PaginaGuardada(req.Context(), tipo+"/"+chi.URLParam(req, param), func(ctx context.Context) ([]byte, error) {
				p, err := ler(req.WithContext(ctx))
				if err != nil {
					return nil, err
				}
				return r.montar(p, p.Rodape)
			})
			if err != nil {
				falhou(w, req, err)
				return
			}
			enviar(w, http.StatusOK, html)
		}
	}

	for _, p := range Fixas {
		m.Get(p.Caminho, func(w http.ResponseWriter, req *http.Request) { mostrar(w, req, http.StatusOK, p) })
	}
	m.Get("/orgaos/{slug}", guardada("orgao", "slug", func(req *http.Request) (Pagina, error) {
		slug := chi.URLParam(req, "slug")
		d, err := f.OrgaoResumo(req.Context(), slug)
		if err != nil {
			return Pagina{}, err
		}
		return Pagina{
			Modelo: "orgao", Menu: "/orgaos", Caminho: "/orgaos/" + slug,
			Titulo: d.Nome + ": contratos" + marca, Cabecalho: d.Nome,
			Descricao: "Contratos de " + d.Nome + " desde 2016: total do ano, evolução, maior contrato e maiores fornecedores.",
			Conteudo:  montarOrgao(d), Rodape: d.Corte.Texto,
		}, nil
	}))
	m.Get("/fornecedores/{raiz}", registro(func(req *http.Request) (Pagina, error) {
		raiz := chi.URLParam(req, "raiz")
		d, err := f.FornecedorResumo(req.Context(), raiz)
		if err != nil {
			return Pagina{}, err
		}
		return Pagina{
			Modelo: "fornecedor", Menu: "/fornecedores", Caminho: "/fornecedores/" + raiz,
			Titulo: d.Nome + ": contratos com o Estado" + marca, Cabecalho: d.Nome,
			Descricao: "Contratos de " + d.Nome + " com o Governo de Santa Catarina desde 2016: total, órgãos compradores e evolução por ano.",
			Conteudo:  montarFornecedor(d), Rodape: d.Corte.Texto,
		}, nil
	}))
	m.Get("/ramos/{slug}", guardada("ramo", "slug", func(req *http.Request) (Pagina, error) {
		slug := chi.URLParam(req, "slug")
		d, err := f.RamoPagina(req.Context(), slug)
		if err != nil {
			return Pagina{}, err
		}
		return Pagina{
			Modelo: "ramo", Menu: "/ramos", Caminho: "/ramos/" + slug,
			Titulo: d.Nome + ": contratos" + marca, Cabecalho: d.Nome,
			Descricao: "Contratos em " + d.Nome + " no Governo de Santa Catarina desde 2016: evolução por ano, maiores órgãos, empresas e formas de contratação.",
			Conteudo:  montarRamo(d), Rodape: d.Corte.Texto,
		}, nil
	}))
	m.Get("/contratos/{ug}/{slug}", registro(func(req *http.Request) (Pagina, error) {
		ug, slug := chi.URLParam(req, "ug"), chi.URLParam(req, "slug")
		numero, orgao, err := f.NomeContrato(req.Context(), ug, slug)
		return Pagina{
			Modelo: "contrato", Menu: "/contratos", Caminho: "/contratos/" + ug + "/" + slug,
			Dados: "/api/v1/contratos/" + ug + "/" + slug, Titulo: "Contrato " + numero + ", " + orgao + marca,
			Cabecalho: "Contrato " + numero,
			Descricao: "Contrato " + numero + " de " + orgao + ": objeto, fornecedor, datas, valor na assinatura, valor atualizado e pago.",
		}, err
	}))

	m.Get("/anos/{ano:[0-9]{4}}", guardada("ano", "ano", func(req *http.Request) (Pagina, error) {
		ano := chi.URLParam(req, "ano")
		n, _ := strconv.Atoi(ano)
		d, err := f.AnoResumo(req.Context(), n)
		if err != nil {
			return Pagina{}, err
		}
		return Pagina{
			Modelo: "ano", Menu: "/contratos", Caminho: "/anos/" + ano,
			Titulo: "Contratos assinados em " + ano + marca, Cabecalho: "Contratos assinados em " + ano,
			Descricao: "Contratos do Governo de Santa Catarina assinados em " + ano + ": quanto foi contratado e quanto já foi pago nos mesmos contratos.",
			Conteudo:  montarAno(d), Rodape: d.Corte.Texto,
		}, nil
	}))

	for _, red := range Redirecionamentos {
		m.Get(red.Antigo, func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Cache-Control", "max-age=3600")
			http.Redirect(w, req, red.Novo, http.StatusPermanentRedirect)
		})
	}

	m.Get("/robots.txt", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		// Sem isto, a borda escolhe o prazo e segura a versão antiga por horas (spec 069).
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write([]byte(robots + "\nSitemap: " + r.base + "/sitemap.xml\n"))
	})
	m.Get("/sitemap.xml", func(w http.ResponseWriter, req *http.Request) {
		itens, err := f.Sitemap(req.Context())
		if err != nil {
			http.Error(w, "sitemap indisponível", http.StatusServiceUnavailable)
			return
		}
		r.sitemap(w, itens)
	})

	m.NotFound(func(w http.ResponseWriter, req *http.Request) {
		if strings.HasPrefix(req.URL.Path, "/api/") {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"title":"Not Found","status":404,"detail":"endpoint não encontrado"}`))
			return
		}
		naoAchou(w, req)
	})
}

// datas fica vazio, e o rodapé sem a frase, quando o banco não responde.
func datas(ctx context.Context, f Fonte) string {
	c, _ := f.Corte(ctx)
	return c.Texto
}

type urlset struct {
	XMLName xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
	URL     []urlLoc `xml:"url"`
}

type urlLoc struct {
	Loc string `xml:"loc"`
}

func (r *Renderer) sitemap(w http.ResponseWriter, itens []string) {
	var s urlset
	for _, p := range Fixas {
		s.URL = append(s.URL, urlLoc{r.base + p.Caminho})
	}
	for _, i := range itens {
		s.URL = append(s.URL, urlLoc{r.base + i})
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "max-age=3600")
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(s)
}
