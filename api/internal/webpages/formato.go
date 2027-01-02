package webpages

import (
	"math"
	"strconv"
	"strings"
)

// Números, datas e dinheiro em português, iguais aos de web/src/formato.ts. Os dois lados
// leem os mesmos casos em testdata/formato.json (spec 070).

const nbsp = "\u00a0"

// arredondar escreve n com até `casas` decimais, meio para longe do zero, sobre a menor
// escrita decimal do número, como o Intl.NumberFormat: 1,005 vira "1,01".
func arredondar(n float64, casas int, fixas bool) string {
	s := strconv.FormatFloat(math.Abs(n), 'f', -1, 64)
	inteiro, fracao, _ := strings.Cut(s, ".")
	sobe := len(fracao) > casas && fracao[casas] >= '5'
	for len(fracao) < casas {
		fracao += "0"
	}
	digitos := []byte("0" + inteiro + fracao[:casas])
	for i := len(digitos) - 1; sobe; i-- {
		if digitos[i] < '9' {
			digitos[i]++
			sobe = false
		} else {
			digitos[i] = '0'
		}
	}
	corte := len(digitos) - casas
	inteiro, fracao = strings.TrimLeft(string(digitos[:corte]), "0"), string(digitos[corte:])
	if inteiro == "" {
		inteiro = "0"
	}
	for i := len(inteiro) - 3; i > 0; i -= 3 {
		inteiro = inteiro[:i] + "." + inteiro[i:]
	}
	if !fixas {
		fracao = strings.TrimRight(fracao, "0")
	}
	if fracao != "" {
		inteiro += "," + fracao
	}
	if n < 0 {
		return "-" + inteiro
	}
	return inteiro
}

func numero(n int64) string { return arredondar(float64(n), 0, false) }

func contar(n int64, um, varios string) string {
	if n == 1 {
		return numero(n) + " " + um
	}
	return numero(n) + " " + varios
}

func cifrao(n float64) string {
	if n < 0 {
		return "−R$" + nbsp
	}
	return "R$" + nbsp
}

// reais abrevia: R$ 223,1 mi, R$ 5 bi, R$ 47,6 mil.
func reais(n float64) string {
	v := math.Abs(n)
	switch {
	case v >= 999_950_000:
		return cifrao(n) + arredondar(v/1e9, 1, false) + nbsp + "bi"
	case v >= 999_950:
		return cifrao(n) + arredondar(v/1e6, 1, false) + nbsp + "mi"
	case v >= 10_000:
		return cifrao(n) + arredondar(v/1e3, 1, false) + nbsp + "mil"
	}
	return reaisExatos(n)
}

func reaisExatos(n float64) string { return cifrao(n) + arredondar(math.Abs(n), 2, true) }

// dinheiro aceita o valor que a fonte não informou.
func dinheiro(v *float64) string {
	if v == nil {
		return "Não informado"
	}
	return reais(*v)
}

type escalaDoGrafico struct {
	divisor float64
	unidade string
}

// escala escolhe uma unidade só por gráfico, pelo maior valor.
func escala(maior float64) escalaDoGrafico {
	switch {
	case maior >= 1e9:
		return escalaDoGrafico{1e9, "R$ bilhões"}
	case maior >= 1e6:
		return escalaDoGrafico{1e6, "R$ milhões"}
	}
	return escalaDoGrafico{1e3, "R$ mil"}
}

// escrever mostra "<0,1" para o que não chega a uma casa, para não parecer zero.
func (e escalaDoGrafico) escrever(n float64) string {
	v := n / e.divisor
	switch {
	case v == 0:
		return "0"
	case v > 0 && v < 0.05:
		return "<0,1"
	}
	return arredondar(v, 1, true)
}

var meses = [...]string{
	"janeiro", "fevereiro", "março", "abril", "maio", "junho",
	"julho", "agosto", "setembro", "outubro", "novembro", "dezembro",
}

// partesDaData lê o texto AAAA-MM-DD que vem do banco. Nada passa por fuso horário.
func partesDaData(iso string) (ano, mes, dia string, ok bool) {
	p := strings.Split(iso, "-")
	if len(p) != 3 || p[0] == "" || p[1] == "" || p[2] == "" {
		return "", "", "", false
	}
	return p[0], p[1], p[2], true
}

func data(iso string) string {
	a, m, d, ok := partesDaData(iso)
	if !ok {
		return ""
	}
	return d + "/" + m + "/" + a
}

// diaMes escreve "6 de dezembro" e "1º de janeiro".
func diaMes(iso string) string {
	_, m, d, ok := partesDaData(iso)
	mes, _ := strconv.Atoi(m)
	if !ok || mes < 1 || mes > 12 {
		return ""
	}
	dia, _ := strconv.Atoi(d)
	if dia == 1 {
		return "1º de " + meses[mes-1]
	}
	return strconv.Itoa(dia) + " de " + meses[mes-1]
}

func raizCNPJ(raiz string) string {
	if len(raiz) != 8 {
		return raiz
	}
	return raiz[:2] + "." + raiz[2:5] + "." + raiz[5:]
}

// enumerar junta com vírgulas e "e", como o Intl.ListFormat.
func enumerar(itens []string) string {
	if len(itens) < 2 {
		return strings.Join(itens, "")
	}
	ultimo := len(itens) - 1
	return strings.Join(itens[:ultimo], ", ") + " e " + itens[ultimo]
}

// reaisPorExtenso escreve R$ 5 bilhões, R$ 1,6 bilhão, R$ 422,2 milhões.
func reaisPorExtenso(n float64) string {
	v := math.Abs(n)
	escrever := func(x float64, um, varios string) string {
		r := math.Floor(x*10+0.5) / 10
		if r >= 2 {
			um = varios
		}
		return cifrao(n) + arredondar(r, 1, false) + nbsp + um
	}
	switch {
	case v >= 999_950_000:
		return escrever(v/1e9, "bilhão", "bilhões")
	case v >= 999_950:
		return escrever(v/1e6, "milhão", "milhões")
	}
	return reais(n)
}

// porcento só mostra a casa decimal abaixo de 10%.
func porcento(parte, todo float64) string {
	if todo == 0 {
		return "0%"
	}
	p := parte / todo * 100
	if p != 0 && math.Abs(p) < 10 {
		return arredondar(p, 1, false) + "%"
	}
	return arredondar(p, 0, false) + "%"
}
