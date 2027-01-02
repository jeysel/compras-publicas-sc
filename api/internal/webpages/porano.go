package webpages

import (
	"fmt"
	"math"
	"strconv"

	"github.com/jeysel/compras-publicas-sc/api/internal/site"
)

// Assinado e pago por ano, na página da empresa e do órgão (specs 059, 060 e 070).

type secaoPorAno struct {
	SemNovo    string
	Aviso      string // por que os pagamentos de alguns anos não aparecem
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
	Ano, Href, Valor, Novos, NovosPorExtenso, Vigentes, Pago string
	Incompleto                                               bool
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

// montarPorAno recebe em limite o que o pago não cobre.
func montarPorAno(porAno []site.AssinadoPagoAno, pago *site.Pago, c site.Corte, limite string) *secaoPorAno {
	if len(porAno) == 0 {
		return nil
	}
	// A tabela só marca o ano da página inicial; na virada, o ano novo também está incompleto.
	anos := make([]site.AssinadoPagoAno, len(porAno))
	copy(anos, porAno)
	algumPago, centavos := false, 0.0
	for i := range anos {
		anos[i].Incompleto = anos[i].Incompleto || anos[i].Ano >= c.Ano
		algumPago = algumPago || anos[i].Pago != nil
		centavos += math.Round(assinado(anos[i]) * 100)
	}
	pagoAte := ""
	if pago != nil {
		pagoAte = pago.Ate
	}
	s := &secaoPorAno{
		SemNovo: fraseSemContratoNovo(anos, c), Grafico: montarGrafico(anos, pago != nil), ComPago: pago != nil,
		Linhas: linhasPorAno(anos), Total: semCifrao(centavos / 100), TotalPago: semPagamento,
	}
	s.Incompleto = fraseDoAnoIncompleto(anos, c, pagoAte, s.Grafico != nil)
	if pago != nil && algumPago {
		s.TotalPago = semCifrao(pago.Total)
		s.PagoForte = "Pago nesses contratos até " + data(pagoAte) + ": " + reais(pago.Total) + "."
		s.PagoTexto = limite
	} else if pago != nil {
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
			// Só o ano com contrato na soma tem página própria com certeza.
			l.Href = "/anos/" + l.Ano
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
