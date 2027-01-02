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

// Frases da página da empresa. As de mesmo nome em web/src/frases.ts e web/src/partes/por-ano.ts
// continuam nas páginas montadas no navegador, e testdata/formato.json confere as duas (spec 070).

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
	var com, partes []string
	for _, s := range []struct{ nome, iso string }{{"bens e serviços", c.Sigef}, {"obras", c.Sicop}} {
		if ate := alcance(s.iso, ano); ate != "" {
			com = append(com, s.nome+" "+ate)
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
