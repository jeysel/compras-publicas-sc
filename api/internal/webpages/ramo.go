package webpages

import (
	"fmt"

	"github.com/jeysel/compras-publicas-sc/api/internal/site"
)

// A página do ramo sai pronta do servidor (spec 072), com os números de site.RamoPagina, a
// mesma função da API.

type paginaRamo struct {
	Resumo        string
	Principais    []citacao
	Incompleto    string
	Numeros       []numeroGrande
	TodosHref     string
	Grafico       *graficoAnual
	Formas        *secaoFormas
	Orgaos        *tabelaOrgaos
	Empresas      []linhaValor
	Ano           int
	Maiores       *tabelaContratos
	TodosDoAnoURL string
}

func montarRamo(d site.RamoPagina) *paginaRamo {
	total := contar(d.Contratos, "contrato", "contratos")
	if d.Primeiro != "" {
		total += ", desde " + data(d.Primeiro)
	}
	p := &paginaRamo{
		Resumo:     "Nenhum contrato deste ramo entrou nas somas desde 2016.",
		Principais: citar(citarOrgaos(d.Orgaos), citarEmpresas(d.Fornecedores)),
		Incompleto: incompletos(d.Anos, d.Corte),
		Numeros: append([]numeroGrande{
			contratadoNoAno(d.NoAno, d.Corte),
			{Rotulo: "Total desde 2016", Valor: reais(d.Valor), Apoio: total + "."},
		}, append(contratoTipico(d.Mediana), equivalenteNoAno(d.BensNoAno, d.Corte)...)...),
		TodosHref: "/contratos?ramo=" + d.Slug,
		Grafico:   montarGraficoAnual(d.Anos, d.Corte),
		Formas:    montarFormas(d.Formas, "ramo="+d.Slug, "Forma de contratação em "+d.Nome+" desde 2016"),
		Orgaos:    montarOrgaos("Os maiores compradores neste ramo, por valor na assinatura", d.Orgaos),
		Empresas:  linhasDeEmpresas(d.Fornecedores),
		Ano:       d.Corte.Ano,
		Maiores: montarContratos(fmt.Sprintf("Os 10 maiores contratos de %s em %d", d.Nome, d.Corte.Ano),
			d.MaioresNoAno, d.Corte, comOsDois),
		TodosDoAnoURL: fmt.Sprintf("/contratos?ramo=%s&ano=%d&ordenar=maior", d.Slug, d.Corte.Ano),
	}
	if d.Contratos > 0 && len(d.Anos) > 0 {
		p.Resumo = resumoDe(d.Nome+" reúne", " do Governo de Santa Catarina", d.Contratos, d.Valor, d.Anos)
	}
	return p
}
