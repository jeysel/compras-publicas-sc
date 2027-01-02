package webpages

import (
	"github.com/jeysel/compras-publicas-sc/api/internal/site"
)

// A página do órgão sai pronta do servidor (spec 072), com os números de site.OrgaoResumo, a
// mesma função da API.

type paginaOrgao struct {
	Resumo     string
	Principais []citacao
	Incompleto string
	Apoio      string
	Numeros    []numeroGrande
	MaisAntigo string
	Fora       string
	ForaHref   string
	PorAno     *secaoPorAno
	Formas     *secaoFormas
	Empresas   []linhaValor
	Recentes   *tabelaContratos
	TodosHref  string
}

func montarOrgao(d site.OrgaoResumo) *paginaOrgao {
	p := &paginaOrgao{
		Resumo:     "Nenhum contrato deste órgão entrou nas somas desde 2016.",
		Principais: citar(citarEmpresas(d.Fornecedores), citarRamos(d.Ramos)),
		Incompleto: incompletos(d.Anos, d.Corte),
		Numeros:    append([]numeroGrande{contratadoNoAno(d.NoAno, d.Corte)}, contratoTipico(d.Mediana)...),
		PorAno: montarPorAno(d.PorAno, d.Pago, d.Corte,
			"É só o que foi pago nos contratos que entram na soma desta página, e pode não ser tudo o que o órgão pagou."),
		Formas:    montarFormas(d.Formas, "orgao="+d.Slug, "Forma de contratação em "+d.Nome+" desde 2016"),
		Empresas:  linhasDeEmpresas(d.Fornecedores),
		Recentes:  montarContratos(legendaDosRecentes(len(d.Recentes), d.RecentesCortados), d.Recentes, d.Corte, comFornecedor),
		TodosHref: "/contratos?orgao=" + d.Slug,
	}
	if d.Contratos > 0 && len(d.Anos) > 0 {
		p.Resumo = resumoDe(d.Nome+" tem", "", d.Contratos, d.Valor, d.Anos)
		p.Apoio = "O último contrato foi assinado em " + data(d.Ultimo) + "."
	}
	if d.Maior != nil {
		valor := 0.0
		if d.Maior.ValorNaSoma != nil {
			valor = *d.Maior.ValorNaSoma
		}
		p.Numeros = append(p.Numeros, numeroGrande{
			Rotulo: "Maior contrato desde 2016", Valor: reais(valor), InicioHref: d.Maior.Href, InicioTexto: d.Maior.Numero,
			Apoio: ", com " + d.Maior.Fornecedor + ", em " + data(d.Maior.Assinatura) + ".",
		})
	}
	p.Numeros = append(p.Numeros, equivalenteNoAno(d.BensNoAno, d.Corte)...)
	if d.Primeiro != "" {
		p.MaisAntigo = "O contrato mais antigo na base é de " + data(d.Primeiro) + ". "
	}
	if d.Fora > 0 {
		p.Fora = contar(d.Fora, "outro registro fica", "outros registros ficam") + " fora das somas."
		p.ForaHref = "/contratos?aba=fora-da-soma&orgao=" + d.Slug
	}
	if p.PorAno != nil {
		p.PorAno.Aviso = d.AvisoPagamento
	}
	return p
}
