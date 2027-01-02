package webpages

import (
	"fmt"

	"github.com/jeysel/compras-publicas-sc/api/internal/site"
)

// A página da empresa sai pronta do servidor (spec 070). Os números vêm de
// site.FornecedorResumo, a mesma função da API: aqui só se escolhe como escrevê-los.

type paginaFornecedor struct {
	Resumo      string
	Principais  []citacao
	Filiais     string
	Estadual    bool
	OutrosNomes string
	Numeros     []numeroGrande
	Fora        string
	ForaHref    string
	PorAno      *secaoPorAno
	Orgaos      *tabelaOrgaos
	Maiores     *tabelaContratos
	Recentes    *tabelaContratos
	TodosHref   string
}

func montarFornecedor(d site.FornecedorResumo) *paginaFornecedor {
	p := &paginaFornecedor{
		Resumo:     resumoFornecedor(d),
		Principais: citar(citarRamos(d.Ramos)),
		Filiais:    fmt.Sprintf("Esta página junta matriz e filiais pela raiz do CNPJ, %s. Nos dados há um CNPJ só.", raizCNPJ(d.RaizCNPJ)),
		Estadual:   d.Estadual,
		TodosHref:  "/contratos?fornecedor=" + d.RaizCNPJ,
		PorAno: montarPorAno(d.PorAno, d.Pago, d.Corte,
			"É só o que foi pago nos contratos que entram na soma desta página, e pode não ser tudo o que a empresa recebeu."),
	}
	if d.Estabelecimentos > 1 {
		p.Filiais = fmt.Sprintf("Esta página junta matriz e filiais: são %s CNPJs com a raiz %s.", numero(d.Estabelecimentos), raizCNPJ(d.RaizCNPJ))
	}
	if len(d.OutrosNomes) > 0 {
		nomes := make([]string, len(d.OutrosNomes))
		for i, n := range d.OutrosNomes {
			nomes[i] = `"` + n + `"`
		}
		p.OutrosNomes = "A fonte também publica contratos com esta raiz de CNPJ em nome de " + enumerar(nomes) +
			". Pode ser troca de razão social ou engano no cadastro. O site soma pelo CNPJ e mostra o nome como veio."
	}
	if d.Fora > 0 {
		p.Fora = contar(d.Fora, "outro registro fica", "outros registros ficam") + " fora das somas."
		p.ForaHref = "/contratos?aba=fora-da-soma&fornecedor=" + d.RaizCNPJ
	}

	apoio := contar(d.Contratos, "contrato", "contratos")
	if d.Primeiro != "" {
		apoio += ", o mais antigo na base é de " + data(d.Primeiro)
	}
	p.Numeros = append(p.Numeros,
		numeroGrande{Rotulo: "Total desde 2016", Valor: reais(d.Valor), Apoio: apoio + "."},
		contratadoNoAno(d.NoAno, d.Corte))
	p.Numeros = append(p.Numeros, equivalenteNoAno(d.BensNoAno, d.Corte)...)
	p.Numeros = append(p.Numeros, numeroGrande{Rotulo: "Órgãos compradores", Valor: numero(d.QtOrgaos)})

	p.Orgaos = montarOrgaos("Os maiores compradores, por valor na assinatura", d.Orgaos)
	p.Maiores = montarContratos(fmt.Sprintf("Os %d maiores, pelo valor que entrou na soma", len(d.Maiores)), d.Maiores, d.Corte, comOrgao)
	p.Recentes = montarContratos(legendaDosRecentes(len(d.Recentes), d.RecentesCortados), d.Recentes, d.Corte, comOrgao)
	return p
}

func resumoFornecedor(d site.FornecedorResumo) string {
	if d.Contratos == 0 || len(d.Anos) == 0 {
		return "Nenhum contrato de " + d.Nome + " entra nas somas deste site."
	}
	return resumoDe(d.Nome+" tem", " com "+contar(d.QtOrgaos, "órgão", "órgãos")+" do Governo de Santa Catarina", d.Contratos, d.Valor, d.Anos)
}
