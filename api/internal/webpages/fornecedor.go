package webpages

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/jeysel/compras-publicas-sc/api/internal/site"
)

// A página da empresa sai pronta do servidor (spec 070). Os números vêm de
// site.FornecedorResumo, a mesma função da API: aqui só se escolhe como escrevê-los.

type paginaFornecedor struct {
	Resumo      string
	Filiais     string
	Estadual    bool
	OutrosNomes string
	Numeros     []numeroGrande
	Fora        string
	ForaHref    string
	PorAno      *secaoPorAno
	Orgaos      []linhaOrgao
	Maiores     *tabelaContratos
	Recentes    *tabelaContratos
	TodosHref   string
}

type numeroGrande struct{ Rotulo, Valor, Apoio, LinkHref, LinkTexto string }

type linhaOrgao struct{ Nome, Href, Contratos, Quantidade, Valor string }

type tabelaContratos struct {
	Legenda string
	Aviso   string // por que há contrato ainda fora da soma
	Linhas  []linhaContrato
}

type linhaContrato struct {
	Href, Titulo, Numero, Orgao, OrgaoHref, Assinatura, Valor, NaSoma string
	AindaFora                                                         bool
	Motivo                                                            *motivoFora
}

type motivoFora struct{ Texto, Href, Numero, Detalhe, Fonte string }

type secaoPorAno struct {
	SemNovo    string
	Grafico    *graficoPorAno
	Incompleto string
	ComPago    bool
	Linhas     []linhaAno
	Total      string
	TotalPago  string
	PagoForte  string
	PagoTexto  string
}

type linhaAno struct {
	Ano, Valor, Novos, NovosPorExtenso, Vigentes, Pago string
	Incompleto                                         bool
}

type graficoPorAno struct {
	ComBens, ComObras, ComPago, ComTraco bool
	NomeBens, NomeObras                  string
	Unidade, Descricao                   string
	Anos                                 []colunaAno
}

type colunaAno struct {
	Seculo, Ano     string
	Incompleto      bool
	Assinado, Pago  string // rótulo da barra; vazio vira traço
	Obras, Bens, Pg *barra
}

type barra struct{ Altura, Titulo string }

func montarFornecedor(d site.FornecedorResumo) *paginaFornecedor {
	p := &paginaFornecedor{
		Resumo:    resumoFornecedor(d),
		Filiais:   fmt.Sprintf("Esta página junta matriz e filiais pela raiz do CNPJ, %s. Nos dados há um CNPJ só.", raizCNPJ(d.RaizCNPJ)),
		Estadual:  d.Estadual,
		TodosHref: "/contratos?fornecedor=" + d.RaizCNPJ,
		PorAno:    montarPorAno(d),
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
	p.Numeros = append(p.Numeros, numeroGrande{Rotulo: "Total desde 2016", Valor: reais(d.Valor), Apoio: apoio + "."}, contratadoNoAno(d.NoAno, d.Corte))
	if b := d.BensNoAno; b.Contratos > 0 {
		p.Numeros = append(p.Numeros, numeroGrande{
			Rotulo: fmt.Sprintf("Equivalente a 12 meses em %d", d.Corte.Ano), Valor: reais(b.Equivalente),
			Apoio:    fmt.Sprintf("Só bens e serviços, que somam %s na assinatura. %s %s", reais(b.Assinado), contaDoSite, semPrazo(b.SemPrazo)),
			LinkHref: "/metodologia#equivalente", LinkTexto: "Como calculamos",
		})
	}
	p.Numeros = append(p.Numeros, numeroGrande{Rotulo: "Órgãos compradores", Valor: numero(d.QtOrgaos)})

	for _, o := range d.Orgaos {
		p.Orgaos = append(p.Orgaos, linhaOrgao{
			Nome: o.Nome, Href: "/orgaos/" + o.Slug, Contratos: numero(o.Contratos),
			Quantidade: contar(o.Contratos, "contrato", "contratos"), Valor: reais(o.Valor),
		})
	}
	p.Maiores = montarContratos(fmt.Sprintf("Os %d maiores, pelo valor que entrou na soma", len(d.Maiores)), d.Maiores, d.Corte)
	p.Recentes = montarContratos(legendaDosRecentes(len(d.Recentes), d.RecentesCortados), d.Recentes, d.Corte)
	return p
}

// resumoFornecedor só fala dos contratos que entram nas somas. O período vem dos anos desses
// contratos: a última assinatura da API conta também os registros de fora.
func resumoFornecedor(d site.FornecedorResumo) string {
	if d.Contratos == 0 || len(d.Anos) == 0 {
		return "Nenhum contrato de " + d.Nome + " entra nas somas deste site."
	}
	primeiro, ultimo := d.Anos[0].Ano, d.Anos[len(d.Anos)-1].Ano
	quando := fmt.Sprintf("assinados entre %d e %d", primeiro, ultimo)
	if primeiro == ultimo {
		quando = fmt.Sprintf("assinados em %d", ultimo)
	}
	somam := "Somam " + reaisExatos(d.Valor) + ", pelo valor na assinatura"
	if d.Contratos == 1 {
		quando = fmt.Sprintf("assinado em %d", ultimo)
		somam = "O valor na assinatura é de " + reaisExatos(d.Valor)
	}
	return fmt.Sprintf("%s tem %s com %s do Governo de Santa Catarina, %s. %s.", d.Nome,
		contar(d.Contratos, "contrato", "contratos"), contar(d.QtOrgaos, "órgão", "órgãos"), quando, somam)
}

// legendaDosRecentes só fala em "por último" quando a lista não traz todos.
func legendaDosRecentes(n int, cortada bool) string {
	switch {
	case cortada:
		return fmt.Sprintf("Os %d contratos assinados por último", n)
	case n == 1:
		return "1 contrato"
	}
	return fmt.Sprintf("Os %d contratos, do mais recente ao mais antigo", n)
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

func montarContratos(legenda string, itens []site.Contrato, c site.Corte) *tabelaContratos {
	if len(itens) == 0 {
		return nil
	}
	t := &tabelaContratos{Legenda: legenda}
	for _, i := range itens {
		l := linhaContrato{
			Href: i.Href, Titulo: i.Objeto, Numero: i.Numero, Orgao: i.Orgao, OrgaoHref: "/orgaos/" + i.OrgaoSlug,
			Assinatura: data(i.Assinatura), Valor: dinheiro(i.Assinado),
		}
		if l.Titulo == "" {
			l.Titulo = i.Numero
		}
		if i.Tipo == "ata" {
			l.Valor = dinheiro(i.LimiteAta)
		}
		if i.Fora == nil && i.ValorNaSoma != nil && (i.Assinado == nil || *i.ValorNaSoma != *i.Assinado) {
			l.NaSoma = "na soma, " + reais(*i.ValorNaSoma)
		}
		if i.Fora != nil && i.Fora.Codigo == "depois_do_corte" {
			l.AindaFora = true
			t.Aviso = avisoDepoisDoCorte(c)
		} else {
			l.Motivo = montarMotivo(i)
		}
		t.Linhas = append(t.Linhas, l)
	}
	return t
}

func avisoDepoisDoCorte(c site.Corte) string {
	ate := data(c.Data)
	if duasDatas(c) {
		ate = data(c.Sigef) + " em bens e serviços e até " + data(c.Sicop) + " em obras"
	}
	return "Contratos assinados depois da data dos dados do seu sistema ainda não entram na soma. Os dados vão até " + ate + "."
}

func montarMotivo(c site.Contrato) *motivoFora {
	f := c.Fora
	if f == nil || f.Codigo == "ata" {
		return nil
	}
	m := &motivoFora{Texto: f.Texto}
	if f.Href != "" && f.Numero != "" {
		m.Texto, m.Href, m.Numero = strings.Replace(f.Texto, f.Numero, "", 1), f.Href, f.Numero
	}
	if f.Codigo == "em_conferencia" {
		m.Fonte = c.LinkOficial
		if f.Detalhe != "" {
			m.Detalhe = ": " + minuscula(strings.TrimSuffix(f.Detalhe, ".")) + "."
		}
	}
	return m
}

func montarPorAno(d site.FornecedorResumo) *secaoPorAno {
	if len(d.PorAno) == 0 {
		return nil
	}
	// A tabela só marca o ano da página inicial; na virada, o ano novo também está incompleto.
	anos := make([]site.AssinadoPagoAno, len(d.PorAno))
	copy(anos, d.PorAno)
	algumPago, centavos := false, 0.0
	for i := range anos {
		anos[i].Incompleto = anos[i].Incompleto || anos[i].Ano >= d.Corte.Ano
		algumPago = algumPago || anos[i].Pago != nil
		centavos += math.Round(assinado(anos[i]) * 100)
	}
	pagoAte := ""
	if d.Pago != nil {
		pagoAte = d.Pago.Ate
	}
	s := &secaoPorAno{
		SemNovo: fraseSemContratoNovo(anos, d.Corte), Grafico: montarGrafico(anos, d.Pago != nil), ComPago: d.Pago != nil,
		Linhas: linhasPorAno(anos), Total: semCifrao(centavos / 100), TotalPago: semPagamento,
	}
	s.Incompleto = fraseDoAnoIncompleto(anos, d.Corte, pagoAte, s.Grafico != nil)
	if d.Pago != nil && algumPago {
		s.TotalPago = semCifrao(d.Pago.Total)
		s.PagoForte = "Pago nesses contratos até " + data(pagoAte) + ": " + reais(d.Pago.Total) + "."
		s.PagoTexto = "É só o que foi pago nos contratos que entram na soma desta página, e pode não ser tudo o que a empresa recebeu."
	} else if d.Pago != nil {
		s.PagoTexto = "Nenhum pagamento encontrado nesses contratos até " + data(pagoAte) + ". Isso não quer dizer que nada foi pago."
	}
	return s
}

// linhasPorAno junta anos seguidos sem contrato novo, vigência nem pagamento (spec 060).
func linhasPorAno(anos []site.AssinadoPagoAno) (out []linhaAno) {
	parado := func(a site.AssinadoPagoAno) bool {
		return !a.Incompleto && a.Contratos == 0 && a.EmVigencia == 0 && a.Pago == nil
	}
	for i := 0; i < len(anos); i++ {
		a := anos[i]
		l := linhaAno{
			Ano: strconv.Itoa(a.Ano), Valor: semContrato, Novos: numero(a.Contratos), Vigentes: numero(a.EmVigencia),
			Pago: semPagamento, Incompleto: a.Incompleto,
		}
		if a.Contratos > 0 {
			l.Valor = semCifrao(assinado(a))
			l.NovosPorExtenso = contar(a.Contratos, "contrato novo", "contratos novos")
		}
		if a.Pago != nil {
			l.Pago = semCifrao(*a.Pago)
		}
		if parado(a) {
			for i+1 < len(anos) && parado(anos[i+1]) {
				i++
				l.Ano = fmt.Sprintf("%d a %d", a.Ano, anos[i].Ano)
			}
		}
		out = append(out, l)
	}
	return out
}

// alturaDasBarras é a altura em px da maior barra, a mesma de web/src/partes/por-ano.ts.
const alturaDasBarras = 227

// montarGrafico devolve nil com até uma barra: a tabela basta (spec 060).
func montarGrafico(anos []site.AssinadoPagoAno, comPago bool) *graficoPorAno {
	g := &graficoPorAno{}
	maior, barras := 1.0, 0
	for _, a := range anos {
		g.ComPago = g.ComPago || comPago && a.Pago != nil
	}
	for _, a := range anos {
		g.ComObras = g.ComObras || a.Obras > 0
		g.ComBens = g.ComBens || a.Bens > 0
		g.ComTraco = g.ComTraco || a.Contratos == 0 || g.ComPago && a.Pago == nil
		maior = max(maior, assinado(a))
		if a.Contratos > 0 && assinado(a) > 0 {
			barras++
		}
		if g.ComPago && a.Pago != nil {
			maior = max(maior, *a.Pago)
			if *a.Pago > 0 {
				barras++
			}
		}
	}
	if barras < 2 {
		return nil
	}
	e := escala(maior)
	g.Unidade = e.unidade
	g.NomeBens, g.NomeObras = "Assinado em bens e serviços", "Assinado em obras"
	if g.ComBens && g.ComObras {
		g.NomeBens, g.NomeObras = "Assinado, bens e serviços", "Assinado, obras"
	}
	g.Descricao = fmt.Sprintf("Valor assinado por ano, de %d a %d. Os valores estão na tabela abaixo.", anos[0].Ano, anos[len(anos)-1].Ano)
	if g.ComPago {
		g.Descricao = fmt.Sprintf("Duas barras por ano, assinado e pago, de %d a %d. Os valores estão na tabela abaixo.", anos[0].Ano, anos[len(anos)-1].Ano)
	}
	rotulo := func(v float64) string {
		if v < 0 {
			return reais(v)
		}
		return e.escrever(v)
	}
	desenhar := func(nome string, ano int, v float64) *barra {
		if v <= 0 {
			return nil
		}
		return &barra{strconv.FormatFloat(v/maior*alturaDasBarras, 'f', 1, 64), fmt.Sprintf("%s em %d: %s", nome, ano, reaisExatos(v))}
	}
	for _, a := range anos {
		ano := fmt.Sprintf("%04d", a.Ano)
		c := colunaAno{Seculo: ano[:2], Ano: ano[2:], Incompleto: a.Incompleto}
		if a.Contratos > 0 {
			c.Assinado = rotulo(assinado(a))
			c.Obras = desenhar("Assinado em obras", a.Ano, a.Obras)
			c.Bens = desenhar("Assinado em bens e serviços", a.Ano, a.Bens)
		}
		if a.Pago != nil {
			c.Pago = rotulo(*a.Pago)
			c.Pg = desenhar("Pago", a.Ano, *a.Pago)
		}
		g.Anos = append(g.Anos, c)
	}
	return g
}
