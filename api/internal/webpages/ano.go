package webpages

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jeysel/compras-publicas-sc/api/internal/site"
)

// A página do ano sai pronta do servidor (spec 072), com os números de site.AnoResumo, a mesma
// função da API.

type paginaAno struct {
	Ano          int
	Outros       []outroAno
	Resumo       string
	Principais   []citacao
	Apoio        string
	FaltaSistema string
	Numeros      []numeroGrande
	TemPago      bool
	AvisoObras   string
	Grupos       quadro
	Comparacao   *comparacaoAno
	Distribuicao *distribuicaoAno
	Formas       *secaoFormas
}

type outroAno struct {
	Ano   int
	Atual bool
}

type comparacaoAno struct {
	Titulo, SemPrazo string
	Quadro           quadro
}

type distribuicaoAno struct {
	Abertura, Fora string
	Quadro         *quadro
}

var nomesDosGrupos = map[string]string{"bens_e_servicos": "Bens e serviços", "obras": "Obras", "total": "Total"}

func montarAno(d site.AnoResumo) *paginaAno {
	var total site.AnoGrupo
	for _, g := range d.Grupos {
		if g.Grupo == "total" {
			total = g
		}
	}
	p := &paginaAno{
		Ano:          d.Ano,
		Resumo:       resumoDoAno(d.Ano, total),
		Principais:   citar(citarOrgaos(d.Orgaos), citarEmpresas(d.Fornecedores), citarRamos(d.Ramos)),
		Apoio:        "Quanto foi contratado e quanto já foi pago nos mesmos contratos.",
		FaltaSistema: avisoSistemaFaltando(d.Corte, d.Ano),
		TemPago:      d.PagoAte != "" && total.Pago != nil,
		AvisoObras:   avisoDasObras(d),
		Comparacao:   montarComparacao(d),
		Distribuicao: montarDistribuicao(d),
		Formas:       montarFormas(d.Formas, "ano="+strconv.Itoa(d.Ano), fmt.Sprintf("Forma de contratação dos contratos assinados em %d", d.Ano)),
	}
	for _, a := range d.Anos {
		p.Outros = append(p.Outros, outroAno{a, a == d.Ano})
	}
	if d.Ano >= d.Corte.Ano {
		p.Apoio = assinadosNoAno(d.Corte, d.Ano)
	}
	p.Numeros = append(p.Numeros, numeroGrande{
		Rotulo: "Contratado", Valor: reais(total.Contratado), Apoio: contar(total.Contratos, "contrato", "contratos") + ", pelo valor na assinatura",
	})
	p.Grupos = quadro{Legenda: fmt.Sprintf("Contratos assinados em %d", d.Ano), Titulos: []string{"Tipo", "Contratado"}}
	if p.TemPago {
		comPagamento := int64(0)
		if total.ComPagamento != nil {
			comPagamento = *total.ComPagamento
		}
		p.Numeros = append(p.Numeros, numeroGrande{
			Rotulo: "Pago até " + data(d.PagoAte), Valor: reais(*total.Pago), Apoio: "Nos mesmos contratos. " + numero(comPagamento) + " têm pagamento encontrado",
		})
		p.Grupos.Legenda += ", com o pago até " + data(d.PagoAte)
		p.Grupos.Titulos = append(p.Grupos.Titulos, "Pago")
	}
	if d.Comparacao != nil {
		p.Numeros = append(p.Numeros, numeroGrande{
			Rotulo: "Equivalente a 12 meses", Valor: reais(d.Comparacao.Ano.Equivalente), Apoio: "Só bens e serviços. É uma conta do site, explicada abaixo",
		})
	}
	for _, g := range d.Grupos {
		forte := g.Grupo == "total"
		linha := []celula{
			{Texto: nomesDosGrupos[g.Grupo], Sub: contar(g.Contratos, "contrato", "contratos"), Forte: forte},
			{Texto: reais(g.Contratado), Forte: forte},
		}
		if p.TemPago {
			pago := 0.0
			if g.Pago != nil {
				pago = *g.Pago
			}
			linha = append(linha, celula{Texto: reais(pago), Forte: forte})
		}
		p.Grupos.Linhas = append(p.Grupos.Linhas, linha)
	}
	return p
}

func resumoDoAno(ano int, total site.AnoGrupo) string {
	somam := "Somam"
	if total.Contratos == 1 {
		somam = "Soma"
	}
	return fmt.Sprintf("Em %d, o Governo de Santa Catarina assinou %s. %s %s, pelo valor na assinatura.",
		ano, contar(total.Contratos, "contrato", "contratos"), somam, reaisExatos(total.Contratado))
}

// montarComparacao põe o ano ao lado do anterior (spec 058).
func montarComparacao(d site.AnoResumo) *comparacaoAno {
	c := d.Comparacao
	if c == nil {
		return nil
	}
	s := &comparacaoAno{
		Titulo: fmt.Sprintf("Assinado em %d", d.Ano),
		Quadro: quadro{Legenda: "Valor na assinatura", Titulos: []string{"Valor", strconv.Itoa(d.Ano)}},
	}
	comAnterior := c.TotalAnterior > 0
	if comAnterior {
		s.Titulo += fmt.Sprintf(" e em %d", d.Ano-1)
		s.Quadro.Titulos = append(s.Quadro.Titulos, strconv.Itoa(d.Ano-1))
		if d.Ano >= d.Corte.Ano {
			s.Quadro.Legenda = "De 1º de janeiro a " + diaMes(d.Corte.Data) + " de cada ano"
			if duasDatas(d.Corte) {
				s.Quadro.Legenda = "No mesmo período de cada sistema (" + periodoPorExtenso(d.Corte, d.Ano) + ")"
			}
		}
	}
	for _, l := range []struct {
		nome         string
		agora, antes float64
	}{
		{"Total assinado", c.Total, c.TotalAnterior},
		{"Bens e serviços, sem o ramo de obras", c.Ano.Assinado, c.AssinadoAnterior},
		{"Os mesmos, no equivalente a 12 meses", c.Ano.Equivalente, c.EquivalenteAnterior},
	} {
		linha := []celula{
			{Texto: l.nome, Sub: comparacao(site.Periodo{Valor: l.agora, ValorAnterior: l.antes}, d.Ano)},
			{Texto: reais(l.agora)},
		}
		if comAnterior {
			linha = append(linha, celula{Texto: reais(l.antes)})
		}
		s.Quadro.Linhas = append(s.Quadro.Linhas, linha)
	}
	if aviso := semPrazo(c.Ano.SemPrazo); aviso != "" {
		s.SemPrazo = fmt.Sprintf("Em %d, %s", d.Ano, aviso)
	}
	return s
}

// montarDistribuicao diz para quais anos vale o que foi assinado em bens e serviços (spec 065).
func montarDistribuicao(d site.AnoResumo) *distribuicaoAno {
	t := d.Distribuicao
	if t == nil || len(t.Linhas) == 0 && t.ContratosSemDiv == 0 {
		return nil
	}
	s := &distribuicaoAno{}
	if t.TotalDividido > 0 {
		s.Abertura = fmt.Sprintf("Dos %s em bens e serviços assinados em %d, %s valem para %d em diante.",
			reais(t.TotalDividido), d.Ano, reais(t.ValorAnosSeguintes), d.Ano+1)
	}
	if len(t.Linhas) > 0 {
		s.Quadro = &quadro{
			Legenda: fmt.Sprintf("Distribuição pelo prazo na assinatura dos contratos de bens e serviços assinados em %d", d.Ano),
			Titulos: []string{"Ano", "Valor", "Contratos"},
		}
		for _, l := range t.Linhas {
			s.Quadro.Linhas = append(s.Quadro.Linhas, celulas(l.Rotulo, reais(l.Valor), numero(l.Contratos)))
		}
	}
	if t.ContratosSemDiv > 0 {
		motivos := make([]string, len(t.SemDivisao))
		for i, m := range t.SemDivisao {
			motivos[i] = fmt.Sprintf("%s (%s) por %s", contar(m.Contratos, "contrato", "contratos"), reais(m.Valor), m.Motivo)
		}
		s.Fora = fmt.Sprintf("Ficaram de fora da divisão %s de bens e serviços (%s): %s.",
			contar(t.ContratosSemDiv, "contrato", "contratos"), reais(t.TotalSemDivisao), strings.Join(motivos, "; "))
	}
	return s
}
