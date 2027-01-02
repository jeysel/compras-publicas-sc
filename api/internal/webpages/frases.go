package webpages

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jeysel/compras-publicas-sc/api/internal/site"
)

// Frases das páginas que saem prontas do servidor. As de mesmo nome em web/src/frases.ts continuam
// nas páginas montadas no navegador, e testdata/formato.json confere as duas (specs 070 e 072).

const (
	contaDoSite  = "É uma conta do site, não um dado oficial nem o gasto de um ano."
	semContrato  = "sem contrato novo"
	semPagamento = "nenhum encontrado"
)

func rumo(p site.Periodo) string {
	if p.ValorAnterior <= 0 {
		return "sem-base"
	}
	v := p.Valor/p.ValorAnterior - 1
	switch {
	case math.Abs(v) < 0.02:
		return "estavel"
	case v > 0:
		return "alta"
	}
	return "queda"
}

// comparacao é sempre com o mesmo período do ano anterior.
func comparacao(p site.Periodo, ano int) string {
	variacao := int64(math.Floor(math.Abs(p.Valor/p.ValorAnterior-1)*100 + 0.5))
	switch rumo(p) {
	case "alta":
		if variacao >= 1000 {
			return fmt.Sprintf("mais de dez vezes o valor de %d", ano-1)
		}
		return fmt.Sprintf("%s%% a mais que em %d", numero(variacao), ano-1)
	case "queda":
		return fmt.Sprintf("%s%% a menos que em %d", numero(variacao), ano-1)
	case "estavel":
		return fmt.Sprintf("quase o mesmo que em %d", ano-1)
	}
	return ""
}

func duasDatas(c site.Corte) bool { return c.Sigef != "" && c.Sicop != "" && c.Sigef != c.Sicop }

func anoDe(iso string) int {
	if len(iso) < 4 {
		return 0
	}
	ano, _ := strconv.Atoi(iso[:4])
	return ano
}

func nomeDoAno(ano int, c site.Corte) string {
	if ano >= c.Ano {
		return strconv.Itoa(ano) + " (incompleto)"
	}
	return strconv.Itoa(ano)
}

// alcance diz até quando um sistema tem dados de um ano; vazio quando não tem nenhum.
func alcance(iso string, ano int) string {
	switch a := anoDe(iso); {
	case a > ano:
		return "do ano inteiro"
	case a == ano:
		return "até " + diaMes(iso)
	}
	return ""
}

func periodoDoAno(c site.Corte, ano int) string {
	if !duasDatas(c) {
		if ate := alcance(c.Data, ano); ate != "" {
			return ate
		}
		return fmt.Sprintf("ainda sem dados de %d", ano)
	}
	return juntarSistemas(c, ano, "bens e serviços", "obras")
}

// juntarSistemas dá a data de cada sistema; bens e obras são o nome de quem tem dados do ano.
func juntarSistemas(c site.Corte, ano int, bens, obras string) string {
	var com, partes []string
	for _, s := range []struct{ rotulo, nome, iso string }{{bens, "bens e serviços", c.Sigef}, {obras, "obras", c.Sicop}} {
		if ate := alcance(s.iso, ano); ate != "" {
			com = append(com, s.rotulo+" "+ate)
		} else {
			partes = append(partes, fmt.Sprintf("%s ainda sem dados de %d", s.nome, ano))
		}
	}
	if len(com) > 0 {
		partes = append([]string{strings.Join(com, " e ")}, partes...)
	}
	return strings.Join(partes, "; ")
}

func comPeriodo(texto string, c site.Corte, ano int) string {
	if duasDatas(c) {
		texto += ":"
	}
	return texto + " " + periodoDoAno(c, ano)
}

// comAno só acrescenta o ano quando a frase ainda não termina nele.
func comAno(frase string, ano int) string {
	de := fmt.Sprintf(" de %d", ano)
	return strings.TrimSuffix(frase, de) + de
}

// periodoPorExtenso é o mesmo período, com o ano escrito.
func periodoPorExtenso(c site.Corte, ano int) string {
	if duasDatas(c) {
		return comAno(periodoDoAno(c, ano), ano)
	}
	return fmt.Sprintf("1º de janeiro a %s de %d", diaMes(c.Data), ano)
}

// assinadosNoAno abre a página de um ano incompleto.
func assinadosNoAno(c site.Corte, ano int) string {
	frase := "Assinados de " + periodoPorExtenso(c, ano)
	if duasDatas(c) {
		obras := "obras"
		if anoDe(c.Sigef) < ano {
			obras = "obras assinadas"
		}
		frase = maiuscula(comAno(juntarSistemas(c, ano, "bens e serviços assinados", obras), ano))
		for _, s := range []string{"assinados", "assinadas"} {
			frase = strings.Replace(frase, s+" do ano", s+" no ano", 1)
		}
	}
	if ano > c.Ano {
		return fmt.Sprintf("%s. O ano está incompleto, e a comparação com %d usa o mesmo período.", frase, ano-1)
	}
	return frase + "."
}

// avisoSistemaFaltando vale na virada, quando só um sistema tem dados do ano.
func avisoSistemaFaltando(c site.Corte, ano int) string {
	falta := func(sistema, iso string) bool {
		a := anoDe(iso)
		return c.SistemaSemAno == sistema && ano == c.Ano || a > 0 && a < ano
	}
	if falta("obras", c.Sicop) {
		return fmt.Sprintf("Obras (SICOP) ainda não têm dados de %d; os números abaixo incluem apenas bens e serviços (SIGEF).", ano)
	}
	if falta("bens_e_servicos", c.Sigef) {
		return fmt.Sprintf("Bens e serviços (SIGEF) ainda não têm dados de %d; os números abaixo incluem apenas obras (SICOP).", ano)
	}
	return ""
}

// avisoDasObras vale no ano em curso: as obras chegam depois dos pagamentos.
func avisoDasObras(d site.AnoResumo) string {
	if !d.ObrasForaDaBase || d.PagoAte == "" || d.Ano != d.Corte.Ano || d.Corte.Sicop == "" {
		return ""
	}
	return "Obras com dados até " + data(d.Corte.Sicop) + ". Há pagamentos de obras que ainda não estão na base."
}

// incompletos diz até quando vão os dados dos anos ainda abertos em que houve contrato.
func incompletos(anos []site.Ano, c site.Corte) string {
	var frases []string
	for _, a := range anos {
		if a.Ano < c.Ano || a.Contratos == 0 {
			continue
		}
		liga := ", com dados "
		if duasDatas(c) {
			liga = ": "
		}
		frases = append(frases, fmt.Sprintf("%d está incompleto%s%s.", a.Ano, liga, periodoDoAno(c, a.Ano)))
	}
	return strings.Join(frases, " ")
}

func tituloAnual(anos []site.Ano) string {
	soma := func(a site.Ano) float64 { return a.Bens + a.Obras }
	if len(anos) < 2 {
		return "Valor contratado por ano"
	}
	m, ultimo := 0, len(anos)-1
	for i, a := range anos {
		if soma(a) > soma(anos[m]) {
			m = i
		}
	}
	maior := anos[m]
	if soma(maior) <= 0 {
		return "Valor contratado por ano"
	}
	verbo := "ainda é"
	if m == ultimo {
		verbo = "é"
		if maior.Incompleto {
			verbo = "já é"
		}
	}
	titulo := fmt.Sprintf("%d %s o ano de maior valor", maior.Ano, verbo)
	if maior.Obras > soma(maior)/2 {
		titulo += "; mais da metade veio de obras"
	}
	return titulo
}

func semPrazo(n int64) string {
	if n == 0 {
		return ""
	}
	verbo := "entram"
	if n == 1 {
		verbo = "entra"
	}
	return contar(n, "contrato está", "contratos estão") + " com prazo não confirmado e " + verbo + " com o valor inteiro."
}

func maiuscula(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

func minuscula(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToLower(r)) + s[n:]
}

func assinado(a site.AssinadoPagoAno) float64 { return a.Bens + a.Obras }

// fraseSemContratoNovo junta três ou mais anos seguidos sem contrato novo.
func fraseSemContratoNovo(anos []site.AssinadoPagoAno, c site.Corte) string {
	var grupos [][]int
	intervalo := false
	for _, a := range anos {
		if a.Contratos != 0 || a.EmVigencia == 0 {
			continue
		}
		if n := len(grupos); n > 0 && grupos[n-1][len(grupos[n-1])-1]+1 == a.Ano {
			grupos[n-1] = append(grupos[n-1], a.Ano)
			intervalo = intervalo || len(grupos[n-1]) >= 3
		} else {
			grupos = append(grupos, []int{a.Ano})
		}
	}
	if len(grupos) == 0 {
		return ""
	}
	var partes []string
	for _, g := range grupos {
		if len(g) >= 3 {
			partes = append(partes, "de "+nomeDoAno(g[0], c)+" a "+nomeDoAno(g[len(g)-1], c))
			continue
		}
		for _, ano := range g {
			if intervalo {
				partes = append(partes, "em "+nomeDoAno(ano, c))
			} else {
				partes = append(partes, nomeDoAno(ano, c))
			}
		}
	}
	inicio := maiuscula(enumerar(partes))
	if !intervalo {
		inicio = "Em " + enumerar(partes)
	}
	return inicio + " não houve contrato novo, mas havia contratos em vigência. Prorrogação sem número próprio não conta como contrato novo."
}

// fraseDoAnoIncompleto diz até quando vão o assinado e o pago do ano em curso.
func fraseDoAnoIncompleto(anos []site.AssinadoPagoAno, c site.Corte, pagoAte string, comGrafico bool) string {
	var frases []string
	for _, a := range anos {
		if !a.Incompleto {
			continue
		}
		inicio := fmt.Sprintf("%d está incompleto", a.Ano)
		if comGrafico && (assinado(a) > 0 || a.Pago != nil && *a.Pago > 0) {
			inicio += ", e por isso tracejado"
		}
		if duasDatas(c) {
			frases = append(frases, inicio+". Assinado: "+periodoDoAno(c, a.Ano)+".")
			continue
		}
		inicio += ": o assinado vai até " + data(c.Data)
		if pagoAte != "" {
			inicio += ", e o pago, até " + data(pagoAte)
		}
		frases = append(frases, inicio+".")
	}
	if len(frases) == 0 {
		return ""
	}
	if duasDatas(c) && pagoAte != "" {
		frases = append(frases, "Pago: até "+data(pagoAte)+".")
	}
	return strings.Join(frases, " ") + " Contratos podem entrar no sistema meses depois da assinatura."
}

// semCifrao serve à tabela, que já diz "em reais" na legenda.
func semCifrao(v float64) string { return strings.Replace(reaisExatos(v), "R$"+nbsp, "", 1) }
