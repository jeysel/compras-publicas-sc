package webpages

import (
	"bytes"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/jeysel/compras-publicas-sc/api/internal/site"
	"github.com/jeysel/compras-publicas-sc/api/webembed"

	"html/template"
)

// Textos das páginas de órgão, ramo e ano (spec 072) e da tabela por ano, que antes ficavam nos
// testes do navegador.

func corteDe(ano int, sigef, sicop string) site.Corte {
	return site.Corte{Ano: ano, Sigef: sigef, Sicop: sicop, Data: min(sigef, sicop)}
}

var (
	datasIguais     = corteDe(2026, "2026-12-27", "2026-12-27")
	datasDiferentes = corteDe(2026, "2026-12-27", "2026-12-06")
	emJaneiro       = corteDe(2026, "2027-01-31", "2026-12-06")
)

var marcas = regexp.MustCompile(`<[^>]*>`)

// mostrar devolve o texto do <main>, com um espaço no lugar de cada marca.
func mostrar(t *testing.T, modelo string, conteudo any) string {
	t.Helper()
	tpl, err := template.ParseFS(webembed.Templates, "templates/layout.html", "templates/partes.html", "templates/"+modelo+".html")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := tpl.ExecuteTemplate(&b, "conteudo", Pagina{Conteudo: conteudo}); err != nil {
		t.Fatal(err)
	}
	s := html.UnescapeString(marcas.ReplaceAllString(b.String(), " "))
	return strings.Join(strings.Fields(strings.ReplaceAll(s, nbsp, " ")), " ")
}

func TestAberturaDoAnoIncompleto(t *testing.T) {
	for _, k := range []struct {
		c     site.Corte
		ano   int
		quero string
	}{
		{datasDiferentes, 2026, "Bens e serviços assinados até 27 de dezembro e obras até 6 de dezembro de 2026."},
		{emJaneiro, 2026, "Bens e serviços assinados no ano inteiro e obras até 6 de dezembro de 2026."},
		{datasIguais, 2026, "Assinados de 1º de janeiro a 27 de dezembro de 2026."},
		{emJaneiro, 2027, "Bens e serviços assinados até 31 de janeiro; obras ainda sem dados de 2027. O ano está incompleto, e a comparação com 2026 usa o mesmo período."},
		{corteDe(2027, "2026-12-06", "2027-04-01"), 2027, "Obras assinadas até 1º de abril; bens e serviços ainda sem dados de 2027."},
	} {
		igual(t, k, assinadosNoAno(k.c, k.ano), k.quero)
	}
}

func TestAvisoDasObras(t *testing.T) {
	d := site.AnoResumo{Ano: 2026, PagoAte: "2026-12-24", ObrasForaDaBase: true, Corte: datasDiferentes}
	igual(t, "ano em curso", avisoDasObras(d), "Obras com dados até 06/12/2026. Há pagamentos de obras que ainda não estão na base.")
	d.Ano = 2025
	igual(t, "ano fechado", avisoDasObras(d), "")
	d.Ano, d.ObrasForaDaBase = 2026, false
	igual(t, "base completa", avisoDasObras(d), "")
}

func TestIncompletos(t *testing.T) {
	anos := []site.Ano{{Ano: 2025, Contratos: 1}, {Ano: 2026, Contratos: 2}, {Ano: 2027, Contratos: 1}}
	for _, k := range []struct {
		anos  []site.Ano
		c     site.Corte
		quero string
	}{
		{anos[:1], datasDiferentes, ""},
		{anos[:2], datasIguais, "2026 está incompleto, com dados até 27 de dezembro."},
		{anos[:2], datasDiferentes, "2026 está incompleto: bens e serviços até 27 de dezembro e obras até 6 de dezembro."},
		{anos, emJaneiro, "2026 está incompleto: bens e serviços do ano inteiro e obras até 6 de dezembro. 2027 está incompleto: bens e serviços até 31 de janeiro; obras ainda sem dados de 2027."},
	} {
		igual(t, k, incompletos(k.anos, k.c), k.quero)
	}
}

func TestCitacoes(t *testing.T) {
	texto := func(c *citacao) string {
		if c == nil {
			return ""
		}
		s := c.Texto
		for _, i := range c.Itens {
			s += i.Nome + i.Depois
		}
		return s
	}
	o := []site.OrgaoValor{{Nome: "A"}, {Nome: "B"}, {Nome: "C"}, {Nome: "D"}}
	igual(t, "nenhum", texto(citarOrgaos(nil)), "")
	igual(t, "um", texto(citarOrgaos(o[:1])), "O órgão comprador é A.")
	igual(t, "dois", texto(citarOrgaos(o[:2])), "Os órgãos com maior valor são A e B.")
	igual(t, "quatro", texto(citarOrgaos(o)), "Os órgãos com maior valor são A, B e C.")
	igual(t, "nome com ponto", texto(citarEmpresas([]site.FornecedorValor{{Nome: "X S.A."}})), "A empresa contratada é X S.A.")
	igual(t, "ramo", texto(citarRamos([]site.RamoValor{{Nome: "Obras"}})), "O ramo é Obras.")
}

func porAnoDe(anos ...site.AssinadoPagoAno) []site.AssinadoPagoAno { return anos }

func TestFraseSemContratoNovo(t *testing.T) {
	vigente := func(anos ...int) (out []site.AssinadoPagoAno) {
		for _, a := range anos {
			out = append(out, site.AssinadoPagoAno{Ano: a, EmVigencia: 1})
		}
		return out
	}
	const resto = " não houve contrato novo, mas havia contratos em vigência. Prorrogação sem número próprio não conta como contrato novo."
	for _, k := range []struct {
		anos  []site.AssinadoPagoAno
		quero string
	}{
		{vigente(2022), "Em 2022" + resto},
		{porAnoDe(site.AssinadoPagoAno{Ano: 2020, Contratos: 2, EmVigencia: 1}, site.AssinadoPagoAno{Ano: 2021}, site.AssinadoPagoAno{Ano: 2022, EmVigencia: 2}, site.AssinadoPagoAno{Ano: 2023, EmVigencia: 1}), "Em 2022 e 2023" + resto},
		{vigente(2022, 2023, 2024, 2025), "De 2022 a 2025" + resto},
		{vigente(2017, 2018, 2019, 2022), "De 2017 a 2019 e em 2022" + resto},
		{vigente(2017, 2020, 2021, 2022), "Em 2017 e de 2020 a 2022" + resto},
		{vigente(2024, 2025, 2026), "De 2024 a 2026 (incompleto)" + resto},
		{porAnoDe(site.AssinadoPagoAno{Ano: 2020, Contratos: 1}, site.AssinadoPagoAno{Ano: 2021, Pago: opcional(10.0)}), ""},
	} {
		igual(t, k.quero, fraseSemContratoNovo(k.anos, datasDiferentes), k.quero)
	}
}

func TestFraseDoAnoIncompleto(t *testing.T) {
	const resto = " Contratos podem entrar no sistema meses depois da assinatura."
	em := porAnoDe(site.AssinadoPagoAno{Ano: 2026, Incompleto: true})
	pago := porAnoDe(site.AssinadoPagoAno{Ano: 2026, Incompleto: true, Pago: opcional(5.0)})
	const assinado = " Assinado: bens e serviços até 27 de dezembro e obras até 6 de dezembro."
	for _, k := range []struct {
		anos    []site.AssinadoPagoAno
		c       site.Corte
		ate     string
		grafico bool
		quero   string
	}{
		{em, datasDiferentes, "2026-12-24", true, "2026 está incompleto." + assinado + " Pago: até 24/12/2026." + resto},
		{em, datasDiferentes, "", true, "2026 está incompleto." + assinado + resto},
		{pago, datasDiferentes, "", true, "2026 está incompleto, e por isso tracejado." + assinado + resto},
		{pago, datasDiferentes, "", false, "2026 está incompleto." + assinado + resto},
		{em, datasIguais, "2026-12-24", true, "2026 está incompleto: o assinado vai até 27/12/2026, e o pago, até 24/12/2026." + resto},
		{porAnoDe(site.AssinadoPagoAno{Ano: 2025}), datasDiferentes, "2026-12-24", true, ""},
	} {
		igual(t, k.quero, fraseDoAnoIncompleto(k.anos, k.c, k.ate, k.grafico), k.quero)
	}
}

func TestGraficoPorAnoSoComMaisDeUmaBarra(t *testing.T) {
	um := site.AssinadoPagoAno{Ano: 2020, Contratos: 1, Bens: 100}
	if g := montarGrafico(porAnoDe(um, site.AssinadoPagoAno{Ano: 2021}, site.AssinadoPagoAno{Ano: 2022, Contratos: 1, Bens: 200}), true); g == nil || g.ComPago || !g.ComTraco {
		t.Errorf("sem pagamento, quero só o assinado, com traço: %+v", g)
	}
	if g := montarGrafico(porAnoDe(um, site.AssinadoPagoAno{Ano: 2021, Pago: opcional(-50.0)}), true); g != nil {
		t.Error("pago negativo contou como barra")
	}
	um.Pago = opcional(50.0)
	if g := montarGrafico(porAnoDe(um), true); g == nil || !g.ComPago || g.ComTraco {
		t.Errorf("assinado e pago no mesmo ano são duas barras: %+v", g)
	}
}

func TestPaginaDoOrgao(t *testing.T) {
	d := site.OrgaoResumo{
		Corte: datasDiferentes, Nome: "Órgão X", Slug: "x", Contratos: 8, Valor: 300, Ultimo: "2026-12-20", Primeiro: "2016-01-04", Fora: 2,
		NoAno: site.Periodo{Contratos: 8, Valor: 300, ContratosAnterior: 5, ValorAnterior: 200}, AvisoPagamento: "Aviso do órgão.",
		Anos:         []site.Ano{{Ano: 2025, Contratos: 3}, {Ano: 2026, Contratos: 5, Incompleto: true}},
		PorAno:       porAnoDe(site.AssinadoPagoAno{Ano: 2025, Contratos: 3, Bens: 100, EmVigencia: 1}, site.AssinadoPagoAno{Ano: 2026, Contratos: 5, Bens: 200, Incompleto: true}),
		Fornecedores: []site.FornecedorValor{{Nome: "Empresa <Y>", RaizCNPJ: "99999999", Contratos: 1200, Valor: 10}, {Nome: "Estrangeira", Contratos: 1}},
		Ramos:        []site.RamoValor{{Nome: "Ramo Z", Slug: "z"}},
	}
	s := mostrar(t, "orgao", montarOrgao(d))
	for _, quero := range []string{
		"Órgão X tem 8 contratos, assinados entre 2025 e 2026. Somam R$ 300,00, pelo valor na assinatura. As empresas com maior valor são Empresa <Y> e Estrangeira. O ramo é Ramo Z . 2026 está incompleto: bens e serviços até 27 de dezembro e obras até 6 de dezembro.",
		"O último contrato foi assinado em 20/12/2026.",
		"Contratado em 2026 R$ 300,00 8 contratos: bens e serviços até 27 de dezembro e obras até 6 de dezembro. 50% a mais que em 2025, quando foram R$ 200,00 no mesmo período.",
		"O contrato mais antigo na base é de 04/01/2016. O site mostra contratos assinados a partir de 2016.",
		"2 outros registros ficam fora das somas. Ver quais e por quê", "Aviso do órgão.", "99.999.999 1200 R$ 10,00",
	} {
		if !strings.Contains(s, quero) {
			t.Errorf("falta %q em:\n%s", quero, s)
		}
	}
	vazio := mostrar(t, "orgao", montarOrgao(site.OrgaoResumo{Corte: datasIguais, Nome: "Órgão X", Ultimo: "2026-12-20"}))
	if !strings.Contains(vazio, "Nenhum contrato deste órgão entrou nas somas desde 2016.") || strings.Contains(vazio, "O último contrato") ||
		strings.Contains(vazio, "Maiores fornecedores") || strings.Contains(vazio, "incompleto") {
		t.Errorf("órgão sem contrato na soma: %s", vazio)
	}
}

func TestPaginaDoRamo(t *testing.T) {
	d := site.RamoPagina{
		Corte: datasDiferentes, Nome: "Obras", Slug: "obras", Contratos: 1, Valor: 50, Primeiro: "2026-02-01",
		NoAno: site.Periodo{Contratos: 1, Valor: 50}, Anos: []site.Ano{{Ano: 2024, Bens: 10, Contratos: 1}, {Ano: 2026, Obras: 50, Contratos: 1, Incompleto: true}},
		MaioresNoAno: []site.Contrato{{Numero: "CT1", Objeto: "Ponte", Orgao: "Órgão X", OrgaoSlug: "x", Fornecedor: "Empresa Y", RaizCNPJ: "99999999", Assinatura: "2026-02-01"}},
	}
	s := mostrar(t, "ramo", montarRamo(d))
	for _, quero := range []string{
		"Obras reúne 1 contrato do Governo de Santa Catarina, assinado em 2026. O valor na assinatura é de R$ 50,00.",
		"No mesmo período de 2025, nenhum contrato entrou na soma.",
		"R$ 50,00 1 contrato, desde 01/02/2026.",
		"2026 já é o ano de maior valor; mais da metade veio de obras",
		"2026 está tracejado porque ainda está incompleto: bens e serviços até 27 de dezembro e obras até 6 de dezembro. Contratos podem entrar",
		"2025 0 0 0 0 2026 (incompleto) 0 0,1 0,1 1",
		"Ponte CT1, Órgão X Empresa Y, 01/02/2026 Empresa Y 01/02/2026 Não informado",
	} {
		if !strings.Contains(s, quero) {
			t.Errorf("falta %q em:\n%s", quero, s)
		}
	}
	g := montarGraficoAnual(d.Anos, d.Corte)
	igual(t, "leitor de tela", g.Anos[2].Rotulo, "2026, incompleto: bens e serviços até 27 de dezembro e obras até 6 de dezembro. Soma R$ 50,00 em 1 contrato. Ver contratado e pago")
	igual(t, "leitor de tela", g.Anos[1].Rotulo, "2025: R$ 0,00 em 0 contratos. Ver contratado e pago")
	igual(t, "resumo", g.Resumo, "Barras por ano, de 2024 a 2026, em R$ mil. O maior é 2026, com 0,1. 2026, incompleto: bens e serviços até 27 de dezembro e obras até 6 de dezembro. Soma 0,1.")
	igual(t, "altura", g.Anos[2].Obras, "227.0")
	if montarGraficoAnual(nil, d.Corte) != nil || montarGraficoAnual([]site.Ano{{Ano: 2027}}, d.Corte) != nil {
		t.Error("gráfico sem ano até o corte")
	}
}

func TestPaginaDoAno(t *testing.T) {
	um := int64(1)
	d := site.AnoResumo{
		Corte: datasDiferentes, Ano: 2026, Anos: []int{2026, 2025}, PagoAte: "2026-12-24",
		Grupos:       []site.AnoGrupo{{Grupo: "obras", Contratos: 1, Contratado: 100}, {Grupo: "total", Contratos: 8, Contratado: 300, ComPagamento: &um, Pago: opcional(10.0)}},
		Comparacao:   &site.ComparacaoAno{Total: 300, TotalAnterior: 200, Ano: site.BensServicos{Contratos: 1, Assinado: 1, Equivalente: 1, SemPrazo: 1}},
		Distribuicao: &site.DistribuicaoPrazo{TotalDividido: 20, ValorAnosSeguintes: 5, Linhas: []site.ParcelaDistribuicao{{Rotulo: "2026", Contratos: 1, Valor: 15}}, ContratosSemDiv: 1, TotalSemDivisao: 7, SemDivisao: []site.SemDivisaoMotivo{{Motivo: "prazo não confirmado", Contratos: 1, Valor: 7}}},
		Orgaos:       []site.OrgaoValor{{Nome: "Órgão X", Slug: "x"}}, Ramos: []site.RamoValor{{Nome: "Obras", Slug: "obras"}},
	}
	p := montarAno(d)
	s := mostrar(t, "ano", p)
	for _, quero := range []string{
		"2026 2025 Em 2026, o Governo de Santa Catarina assinou 8 contratos. Somam R$ 300,00, pelo valor na assinatura. O órgão comprador é Órgão X . O ramo é Obras .",
		"Bens e serviços assinados até 27 de dezembro e obras até 6 de dezembro de 2026.",
		"Pago até 24/12/2026 R$ 10,00 Nos mesmos contratos. 1 têm pagamento encontrado",
		"Contratos assinados em 2026, com o pago até 24/12/2026 Tipo Contratado Pago Obras 1 contrato R$ 100,00 R$ 0,00 Total 8 contratos R$ 300,00 R$ 10,00",
		"Assinado em 2026 e em 2025", "No mesmo período de cada sistema (bens e serviços até 27 de dezembro e obras até 6 de dezembro de 2026) Valor 2026 2025 Total assinado 50% a mais que em 2025 R$ 300,00 R$ 200,00",
		"Em 2026, 1 contrato está com prazo não confirmado e entra com o valor inteiro.",
		"Dos R$ 20,00 em bens e serviços assinados em 2026, R$ 5,00 valem para 2027 em diante.",
		"Ficaram de fora da divisão 1 contrato de bens e serviços (R$ 7,00): 1 contrato (R$ 7,00) por prazo não confirmado.",
	} {
		if !strings.Contains(s, quero) {
			t.Errorf("falta %q em:\n%s", quero, s)
		}
	}
	if !p.Outros[0].Atual || p.Outros[1].Atual {
		t.Error("o ano da página é o único marcado como atual")
	}
	d.Ano, d.PagoAte = 2025, ""
	s = mostrar(t, "ano", montarAno(d))
	if !strings.Contains(s, "Quanto foi contratado e quanto já foi pago nos mesmos contratos.") || strings.Contains(s, "Pago") || strings.Contains(s, "pagamentos por vir") {
		t.Errorf("ano fechado e sem pagamento carregado: %s", s)
	}
	d.Ano, d.Corte = 2027, emJaneiro
	s = mostrar(t, "ano", montarAno(d))
	if !strings.Contains(s, "Obras (SICOP) ainda não têm dados de 2027") || !strings.Contains(s, "(bens e serviços até 31 de janeiro; obras ainda sem dados de 2027)") {
		t.Errorf("virada do ano: %s", s)
	}
}

func TestAvisoDaFormaDeContratacao(t *testing.T) {
	d := site.RamoPagina{Corte: datasIguais, Slug: "z", Formas: []site.FormaValor{{Forma: "Pregão", Slug: "pregao", Contratos: 3, Valor: 75}, {Forma: "Não informado", Slug: "nao-informado", Contratos: 1, Valor: 25}}}
	s := mostrar(t, "ramo", montarRamo(d))
	if !strings.Contains(s, "Dispensa e inexigibilidade são previstas em lei. A forma de contratação, sozinha, não indica irregularidade. Entenda os grupos") ||
		!strings.Contains(s, "Pregão 3 contratos, 75% 3 75% R$ 75,00") {
		t.Error(s)
	}
	d.Formas[1].TemObras = true
	if !strings.Contains(mostrar(t, "ramo", montarRamo(d)), "As obras vêm de um sistema que não informa a forma de contratação.") {
		t.Error("falta o aviso das obras")
	}
}
