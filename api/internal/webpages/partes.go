package webpages

import (
	"fmt"
	"strconv"

	"github.com/jeysel/compras-publicas-sc/api/internal/site"
)

// Partes comuns às páginas que saem prontas do servidor (specs 070 e 072).

// numeroGrande é um número com a explicação embaixo. Inicio vem antes do apoio; Link, depois.
type numeroGrande struct{ Rotulo, Valor, InicioHref, InicioTexto, Apoio, LinkHref, LinkTexto string }

// linhaValor é um órgão, uma empresa ou uma forma de contratação em uma tabela.
type linhaValor struct{ Nome, Href, Raiz, Contratos, NoCelular, Parte, Valor string }

// citacao é uma frase do resumo com links: "Os ramos com maior valor são A, B e C."
type citacao struct {
	Texto string
	Itens []citado
}

type citado struct{ Nome, Href, Depois string }

func citar(frases ...*citacao) (out []citacao) {
	for _, f := range frases {
		if f != nil {
			out = append(out, *f)
		}
	}
	return out
}

func montarCitacao(um, varios string, itens []citado) *citacao {
	if len(itens) == 0 {
		return nil
	}
	f := &citacao{Texto: um, Itens: itens}
	if len(itens) > 1 {
		f.Texto = varios
	}
	for i := range itens {
		switch ultimo := len(itens) - 1; {
		case i < ultimo-1:
			itens[i].Depois = ", "
		case i < ultimo:
			itens[i].Depois = " e "
		case itens[i].Nome != "" && itens[i].Nome[len(itens[i].Nome)-1] != '.':
			itens[i].Depois = "."
		}
	}
	return f
}

// noResumo é quantos nomes cada frase do resumo cita.
const noResumo = 3

func citarRamos(ramos []site.RamoValor) *citacao {
	var itens []citado
	for _, r := range ramos[:min(noResumo, len(ramos))] {
		itens = append(itens, citado{Nome: r.Nome, Href: "/ramos/" + r.Slug})
	}
	return montarCitacao("O ramo com maior valor é ", "Os ramos com maior valor são ", itens)
}

func citarOrgaos(orgaos []site.OrgaoValor) *citacao {
	var itens []citado
	for _, o := range orgaos[:min(noResumo, len(orgaos))] {
		itens = append(itens, citado{Nome: o.Nome, Href: "/orgaos/" + o.Slug})
	}
	return montarCitacao("O órgão com maior valor é ", "Os órgãos com maior valor são ", itens)
}

// citarEmpresas não diz "fornecedores": as pessoas físicas não aparecem na lista.
func citarEmpresas(empresas []site.FornecedorValor) *citacao {
	var itens []citado
	for _, e := range empresas[:min(noResumo, len(empresas))] {
		itens = append(itens, citado{Nome: e.Nome, Href: hrefFornecedor(e.RaizCNPJ)})
	}
	return montarCitacao("A empresa com maior valor é ", "As empresas com maior valor são ", itens)
}

func hrefFornecedor(raiz string) string {
	if raiz == "" {
		return ""
	}
	return "/fornecedores/" + raiz
}

// resumoDe só fala dos contratos que entram nas somas. O período vem dos anos desses contratos:
// a última assinatura da API conta também os registros de fora.
func resumoDe(inicio, complemento string, contratos int64, valor float64, anos []site.Ano) string {
	primeiro, ultimo := anos[0].Ano, anos[len(anos)-1].Ano
	quando := fmt.Sprintf("assinados entre %d e %d", primeiro, ultimo)
	if primeiro == ultimo {
		quando = fmt.Sprintf("assinados em %d", ultimo)
	}
	somam := "Somam " + reaisExatos(valor) + ", pelo valor na assinatura"
	if contratos == 1 {
		quando = fmt.Sprintf("assinado em %d", ultimo)
		somam = "O valor na assinatura é de " + reaisExatos(valor)
	}
	return fmt.Sprintf("%s %s%s, %s. %s.", inicio, contar(contratos, "contrato", "contratos"), complemento, quando, somam)
}

func contratadoNoAno(p site.Periodo, c site.Corte) numeroGrande {
	antes := maiuscula(comparacao(p, c.Ano)) + ", quando foram " + reais(p.ValorAnterior) + " no mesmo período."
	if rumo(p) == "sem-base" {
		antes = fmt.Sprintf("No mesmo período de %d, nenhum contrato entrou na soma.", c.Ano-1)
	} else if p.Valor == 0 {
		antes = fmt.Sprintf("No mesmo período de %d: %s.", c.Ano-1, reais(p.ValorAnterior))
	}
	return numeroGrande{
		Rotulo: fmt.Sprintf("Contratado em %d", c.Ano), Valor: reais(p.Valor),
		Apoio: comPeriodo(contar(p.Contratos, "contrato", "contratos"), c, c.Ano) + ". " + antes,
	}
}

// contratoTipico fica vazio quando não houve contrato no ano.
func contratoTipico(mediana *float64) []numeroGrande {
	if mediana == nil {
		return nil
	}
	return []numeroGrande{{
		Rotulo: "Contrato típico do ano", Valor: reais(*mediana),
		Apoio: "Mediana: metade dos contratos vale menos, metade vale mais.",
	}}
}

// equivalenteNoAno reduz a 12 meses os contratos longos de bens e serviços do ano em curso.
func equivalenteNoAno(b site.BensServicos, c site.Corte) []numeroGrande {
	if b.Contratos == 0 {
		return nil
	}
	return []numeroGrande{{
		Rotulo: fmt.Sprintf("Equivalente a 12 meses em %d", c.Ano), Valor: reais(b.Equivalente),
		Apoio:    fmt.Sprintf("Só bens e serviços, que somam %s na assinatura. %s %s", reais(b.Assinado), contaDoSite, semPrazo(b.SemPrazo)),
		LinkHref: "/metodologia#equivalente", LinkTexto: "Como calculamos",
	}}
}

type tabelaOrgaos struct {
	Legenda string
	Linhas  []linhaValor
}

func montarOrgaos(legenda string, orgaos []site.OrgaoValor) *tabelaOrgaos {
	if len(orgaos) == 0 {
		return nil
	}
	t := &tabelaOrgaos{Legenda: legenda}
	for _, o := range orgaos {
		t.Linhas = append(t.Linhas, linhaValor{
			Nome: o.Nome, Href: "/orgaos/" + o.Slug, Contratos: numero(o.Contratos),
			NoCelular: contar(o.Contratos, "contrato", "contratos"), Valor: reais(o.Valor),
		})
	}
	return t
}

func linhasDeEmpresas(empresas []site.FornecedorValor) (out []linhaValor) {
	for _, e := range empresas {
		out = append(out, linhaValor{
			Nome: e.Nome, Href: hrefFornecedor(e.RaizCNPJ), Raiz: raizCNPJ(e.RaizCNPJ), Contratos: strconv.FormatInt(e.Contratos, 10),
			NoCelular: contar(e.Contratos, "contrato", "contratos"), Valor: reais(e.Valor),
		})
	}
	return out
}

type secaoFormas struct {
	Legenda  string
	TemObras bool // há obras, que vêm de um sistema que não informa a forma
	Linhas   []linhaValor
}

// montarFormas recebe o filtro da página, como "orgao=saude". Os grupos já vêm em ordem do banco.
func montarFormas(formas []site.FormaValor, filtro, legenda string) *secaoFormas {
	if len(formas) == 0 {
		return nil
	}
	total := 0.0
	for _, f := range formas {
		total += f.Valor
	}
	s := &secaoFormas{Legenda: legenda}
	for _, f := range formas {
		s.TemObras = s.TemObras || f.Slug == "nao-informado" && f.TemObras
		parte := porcento(f.Valor, total)
		s.Linhas = append(s.Linhas, linhaValor{
			Nome: f.Forma, Href: "/contratos?" + filtro + "&forma=" + f.Slug, Contratos: numero(f.Contratos),
			NoCelular: contar(f.Contratos, "contrato", "contratos") + ", " + parte, Parte: parte, Valor: reais(f.Valor),
		})
	}
	return s
}

// quadro é uma tabela pequena de números, igual em qualquer tela.
type quadro struct {
	Legenda string
	Titulos []string
	Linhas  [][]celula
}

type celula struct {
	Texto, Sub string
	Forte      bool
}

func celulas(textos ...string) (out []celula) {
	for _, t := range textos {
		out = append(out, celula{Texto: t})
	}
	return out
}

type graficoAnual struct {
	Titulo, Unidade, Resumo, Incompleto string
	AnoDoCorte                          int
	Anos                                []barraDoAno
	Tabela                              quadro
}

type barraDoAno struct {
	Href, Rotulo, Soma, Obras, Bens, Seculo, Ano string // Obras e Bens são alturas em px
	Realce, Incompleto                           bool
}

// montarGraficoAnual desenha o valor por ano, como web/src/partes/anual.ts na página inicial.
func montarGraficoAnual(dados []site.Ano, c site.Corte) *graficoAnual {
	if len(dados) == 0 || dados[0].Ano > c.Ano {
		return nil
	}
	// Preenche os anos sem contrato, para o eixo não pular nenhum.
	anos := make([]site.Ano, c.Ano-dados[0].Ano+1)
	for i := range anos {
		anos[i] = site.Ano{Ano: dados[0].Ano + i, Incompleto: dados[0].Ano+i == c.Ano}
	}
	for _, d := range dados {
		if d.Ano <= c.Ano {
			anos[d.Ano-dados[0].Ano] = d
		}
	}
	soma := func(a site.Ano) float64 { return a.Bens + a.Obras }
	maior, pico := 1.0, -1
	for i, a := range anos {
		if soma(a) >= maior && (pico < 0 || soma(a) > maior) {
			maior, pico = soma(a), i
		}
	}
	e := escala(maior)
	ultimo := len(anos) - 1
	rotuloIncompleto := comPeriodo(fmt.Sprintf("%d, incompleto", c.Ano), c, c.Ano)
	g := &graficoAnual{
		Titulo: tituloAnual(dados), Unidade: e.unidade, AnoDoCorte: c.Ano,
		Resumo: fmt.Sprintf("Barras por ano, de %d a %d, em %s.", anos[0].Ano, anos[ultimo].Ano, e.unidade),
		Tabela: quadro{
			Legenda: fmt.Sprintf("Valor na assinatura, em %s. %s.", e.unidade, rotuloIncompleto),
			Titulos: []string{"Ano", "Bens e serviços", "Obras", "Total", "Contratos"},
		},
	}
	if pico >= 0 {
		g.Resumo += fmt.Sprintf(" O maior é %d, com %s.", anos[pico].Ano, e.escrever(maior))
	}
	if anos[ultimo].Incompleto {
		g.Resumo += fmt.Sprintf(" %s. Soma %s.", rotuloIncompleto, e.escrever(soma(anos[ultimo])))
		liga := "vai só "
		if duasDatas(c) {
			liga = "ainda está incompleto: "
		}
		g.Incompleto = fmt.Sprintf("%d está tracejado porque %s%s. Contratos podem entrar no sistema meses depois da assinatura, então o total ainda deve subir.",
			c.Ano, liga, periodoDoAno(c, c.Ano))
	}
	altura := func(v float64) string {
		if v <= 0 {
			return ""
		}
		return strconv.FormatFloat(v/maior*alturaDasBarras, 'f', 1, 64)
	}
	for i, a := range anos {
		rotulo := fmt.Sprintf("%d:", a.Ano)
		if a.Incompleto {
			rotulo = rotuloIncompleto + ". Soma"
		}
		ano := fmt.Sprintf("%04d", a.Ano)
		g.Anos = append(g.Anos, barraDoAno{
			Href:   "/anos/" + strconv.Itoa(a.Ano),
			Rotulo: fmt.Sprintf("%s %s em %s. Ver contratado e pago", rotulo, reaisPorExtenso(soma(a)), contar(a.Contratos, "contrato", "contratos")),
			Soma:   e.escrever(soma(a)), Obras: altura(a.Obras), Bens: altura(a.Bens), Seculo: ano[:2], Ano: ano[2:],
			Realce: i == pico || i == ultimo, Incompleto: a.Incompleto,
		})
		g.Tabela.Linhas = append(g.Tabela.Linhas, celulas(nomeDoAno(a.Ano, c), e.escrever(a.Bens), e.escrever(a.Obras), e.escrever(soma(a)), numero(a.Contratos)))
	}
	return g
}
