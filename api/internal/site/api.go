package site

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type saida[T any] struct {
	CacheControl string `header:"Cache-Control"`
	Body         T
}

// responder traduz erros sem repetir o texto da busca nem o erro do banco: o
// primeiro iria para o log, o segundo para quem pediu.
func responder[T any](s *Store, rota string, v T, err error) (*saida[T], error) {
	switch {
	case err == nil:
		return &saida[T]{CacheControl: "public, max-age=60", Body: v}, nil
	case NaoExiste(err):
		return nil, huma.Error404NotFound("registro não encontrado")
	case errors.Is(err, context.Canceled):
		return nil, huma.NewError(499, "pedido cancelado")
	}
	s.logger.Error("falha na consulta", "rota", rota, "erro", err)
	return nil, huma.Error500InternalServerError("não foi possível consultar os dados agora")
}

func operacao(id, caminho, resumo string) huma.Operation {
	return huma.Operation{
		OperationID: id, Method: http.MethodGet, Path: "/api/v1" + caminho,
		Tags: []string{"site"}, Summary: resumo,
	}
}

// EntradaLista são os filtros comuns às listas de órgãos e fornecedores.
type EntradaLista struct {
	Q      string `query:"q" maxLength:"100"`
	Ano    int    `query:"ano" minimum:"0" maximum:"2100" doc:"Sem valor, usa o ano do corte"`
	Todos  bool   `query:"todos_os_anos" doc:"Soma todos os anos, desde 2016"`
	Pagina int    `query:"pagina" default:"1" minimum:"1" maximum:"2000"`
}

func (s *Store) anoPedido(ctx context.Context, ano int, todos bool) (int, error) {
	if todos {
		return 0, nil
	}
	if ano != 0 {
		return ano, nil
	}
	c, err := s.Corte(ctx)
	return c.Ano, err
}

// Registrar publica os endpoints do site no OpenAPI.
func (s *Store) Registrar(api huma.API) {
	huma.Register(api, operacao("get_home_resumo", "/home/resumo", "Tudo o que a página inicial mostra"),
		func(ctx context.Context, _ *struct{}) (*saida[Home], error) {
			v, err := s.Home(ctx)
			return responder(s, "home", v, err)
		})

	huma.Register(api, operacao("list_orgaos_site", "/orgaos/lista", "Órgãos por valor contratado, em um ano ou em todos"),
		func(ctx context.Context, in *struct {
			EntradaLista
			SemRecentes bool `query:"sem_recentes" doc:"Inclui órgãos sem contrato há 24 meses"`
		}) (*saida[ListaOrgaos], error) {
			ano, err := s.anoPedido(ctx, in.Ano, in.Todos)
			if err != nil {
				return responder(s, "orgaos", ListaOrgaos{}, err)
			}
			v, err := s.Orgaos(ctx, in.Q, ano, in.SemRecentes, in.Pagina)
			return responder(s, "orgaos", v, err)
		})

	huma.Register(api, operacao("get_orgao_resumo", "/orgaos/{slug}/resumo", "Página de um órgão"),
		func(ctx context.Context, in *struct {
			Slug string `path:"slug" maxLength:"120"`
		}) (*saida[OrgaoResumo], error) {
			v, err := s.OrgaoResumo(ctx, in.Slug)
			return responder(s, "orgao", v, err)
		})

	huma.Register(api, operacao("list_fornecedores_site", "/fornecedores/lista", "Empresas por valor contratado, em um ano ou em todos"),
		func(ctx context.Context, in *EntradaLista) (*saida[ListaFornecedores], error) {
			ano, err := s.anoPedido(ctx, in.Ano, in.Todos)
			if err != nil {
				return responder(s, "fornecedores", ListaFornecedores{}, err)
			}
			v, err := s.Fornecedores(ctx, in.Q, ano, in.Pagina)
			return responder(s, "fornecedores", v, err)
		})

	huma.Register(api, operacao("get_fornecedor_resumo", "/fornecedores/{raiz}/resumo", "Página de uma empresa, pela raiz do CNPJ"),
		func(ctx context.Context, in *struct {
			Raiz string `path:"raiz" pattern:"^[0-9]{8}$"`
		}) (*saida[FornecedorResumo], error) {
			v, err := s.FornecedorResumo(ctx, in.Raiz)
			return responder(s, "fornecedor", v, err)
		})

	huma.Register(api, operacao("list_ramos_site", "/ramos/lista", "Os 21 ramos por valor contratado, em um ano ou em todos"),
		func(ctx context.Context, in *struct {
			Ano     int    `query:"ano" minimum:"0" maximum:"2100" doc:"Sem valor, usa o ano do corte"`
			Todos   bool   `query:"todos_os_anos" doc:"Soma todos os anos, desde 2016"`
			Ordenar string `query:"ordenar" enum:"valor,contratos,nome" default:"valor"`
		}) (*saida[ListaRamos], error) {
			ano, err := s.anoPedido(ctx, in.Ano, in.Todos)
			if err != nil {
				return responder(s, "ramos", ListaRamos{}, err)
			}
			v, err := s.Ramos(ctx, ano, in.Ordenar)
			return responder(s, "ramos", v, err)
		})

	huma.Register(api, operacao("get_ramo_resumo", "/ramos/{slug}/resumo", "Página de um ramo de contratação"),
		func(ctx context.Context, in *struct {
			Slug string `path:"slug" maxLength:"80"`
		}) (*saida[RamoPagina], error) {
			v, err := s.RamoPagina(ctx, in.Slug)
			return responder(s, "ramo", v, err)
		})

	huma.Register(api, operacao("list_contratos", "/contratos", "Lista de contratos, 50 por página, com o total do recorte"),
		func(ctx context.Context, in *struct {
			Recorte
			Pagina int `query:"pagina" default:"1" minimum:"1" maximum:"2000"`
		}) (*saida[ListaContratos], error) {
			if in.semFiltro() && in.Pagina == 1 {
				v, err := guardado(ctx, s, "contratos-"+in.Aba+"-"+in.Ordenar, func(ctx context.Context) (ListaContratos, error) {
					return s.Contratos(ctx, in.Recorte, 1)
				})
				return responder(s, "contratos", v, err)
			}
			v, err := s.Contratos(ctx, in.Recorte, in.Pagina)
			return responder(s, "contratos", v, err)
		})

	huma.Register(api, operacao("get_contratos_filtros", "/contratos/filtros", "Opções dos filtros da lista de contratos"),
		func(ctx context.Context, _ *struct{}) (*saida[Filtros], error) {
			v, err := s.Filtros(ctx)
			return responder(s, "filtros", v, err)
		})

	huma.Register(api, operacao("get_contrato", "/contratos/{ug}/{slug}", "Ficha de um contrato"),
		func(ctx context.Context, in *struct {
			UG   string `path:"ug" maxLength:"120" doc:"Slug da unidade gestora"`
			Slug string `path:"slug" maxLength:"120"`
		}) (*saida[Ficha], error) {
			v, err := s.Ficha(ctx, in.UG, in.Slug)
			return responder(s, "contrato", v, err)
		})

	huma.Register(api, operacao("get_ano_resumo", "/anos/{ano}/resumo", "Contratos assinados em um ano: contratado e pago até a data dos dados"),
		func(ctx context.Context, in *struct {
			Ano int `path:"ano" minimum:"2000" maximum:"2100"`
		}) (*saida[AnoResumo], error) {
			v, err := s.AnoResumo(ctx, in.Ano)
			return responder(s, "ano", v, err)
		})

	huma.Register(api, operacao("buscar", "/busca", "Até 5 órgãos, 5 empresas e 5 contratos"),
		func(ctx context.Context, in *struct {
			Q string `query:"q" maxLength:"100"`
		}) (*saida[Busca], error) {
			v, err := s.Buscar(ctx, in.Q)
			return responder(s, "busca", v, err)
		})

	huma.Register(api, operacao("get_metodologia_resumo", "/metodologia/resumo", "Quantos registros cada regra tira das somas"),
		func(ctx context.Context, _ *struct{}) (*saida[Metodologia], error) {
			v, err := s.Metodologia(ctx)
			return responder(s, "metodologia", v, err)
		})

	s.registrarCSV(api)
}
