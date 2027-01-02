package webpages

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jeysel/compras-publicas-sc/api/internal/site"
)

type casoPorAno struct {
	Nome       string
	Corte      string
	PagoAte    *string `json:"pago_ate"`
	Anos       [][7]any
	Linhas     [][]string
	SemNovo    string `json:"sem_novo"`
	Incompleto string
	Barras     int
}

func lerCasos(t *testing.T) (c struct {
	Numero, Contar, Reais, Dinheiro, Data, Escala, Comparacao [][]any
	ReaisExatos                                               [][]any `json:"reais_exatos"`
	DiaMes                                                    [][]any `json:"dia_mes"`
	RaizCNPJ                                                  [][]any `json:"raiz_cnpj"`
	SemPrazo                                                  [][]any `json:"sem_prazo"`
	ComPeriodo                                                [][]any `json:"com_periodo"`
	ReaisPorExtenso                                           [][]any `json:"reais_por_extenso"`
	Porcento                                                  [][]any
	AnoDoCorte                                                [][]any `json:"ano_do_corte"`
	TituloAnual                                               [][]any `json:"titulo_anual"`
	Cortes                                                    map[string]site.Corte
	PorAno                                                    []casoPorAno `json:"por_ano"`
}) {
	t.Helper()
	b, err := os.ReadFile("testdata/formato.json")
	if err == nil {
		err = json.Unmarshal(b, &c)
	}
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func igual(t *testing.T, caso any, veio, quero string) {
	t.Helper()
	if veio = strings.ReplaceAll(veio, nbsp, " "); veio != quero {
		t.Errorf("%v = %q, quero %q", caso, veio, quero)
	}
}

func opcional(v any) *float64 {
	if f, ok := v.(float64); ok {
		return &f
	}
	return nil
}

func TestFormatoIgualAoDoNavegador(t *testing.T) {
	c := lerCasos(t)
	local := time.Local
	t.Cleanup(func() { time.Local = local })
	for _, horas := range []int{-3, 0, 14} {
		time.Local = time.FixedZone("teste", horas*3600)
		for nome, g := range map[string]struct {
			casos [][]any
			f     func(any) string
		}{
			"numero":            {c.Numero, func(v any) string { return numero(int64(v.(float64))) }},
			"contar":            {c.Contar, func(v any) string { return contar(int64(v.(float64)), "contrato", "contratos") }},
			"reais":             {c.Reais, func(v any) string { return reais(v.(float64)) }},
			"reais_exatos":      {c.ReaisExatos, func(v any) string { return reaisExatos(v.(float64)) }},
			"reais_por_extenso": {c.ReaisPorExtenso, func(v any) string { return reaisPorExtenso(v.(float64)) }},
			"dinheiro":          {c.Dinheiro, func(v any) string { return dinheiro(opcional(v)) }},
			"data":              {c.Data, func(v any) string { return data(v.(string)) }},
			"dia_mes":           {c.DiaMes, func(v any) string { return diaMes(v.(string)) }},
			"raiz_cnpj":         {c.RaizCNPJ, func(v any) string { return raizCNPJ(v.(string)) }},
			"sem_prazo":         {c.SemPrazo, func(v any) string { return semPrazo(int64(v.(float64))) }},
		} {
			if len(g.casos) == 0 {
				t.Errorf("%s sem casos", nome)
			}
			for _, k := range g.casos {
				igual(t, []any{nome, k[0]}, g.f(k[0]), k[1].(string))
			}
		}
	}
	for _, k := range c.Escala {
		e := escala(k[0].(float64))
		igual(t, k, e.unidade, k[2].(string))
		igual(t, k, e.escrever(k[1].(float64)), k[3].(string))
	}
	for _, k := range c.Comparacao {
		igual(t, k, comparacao(site.Periodo{Valor: k[0].(float64), ValorAnterior: k[1].(float64)}, 2026), k[2].(string))
	}
	for _, k := range c.ComPeriodo {
		igual(t, k, strings.TrimSpace(comPeriodo("", c.Cortes[k[0].(string)], int(k[1].(float64)))), k[2].(string))
	}
}

func TestFrasesIguaisAsDoNavegador(t *testing.T) {
	c := lerCasos(t)
	for _, k := range c.Porcento {
		igual(t, k, porcento(k[0].(float64), k[1].(float64)), k[2].(string))
	}
	for _, k := range c.AnoDoCorte {
		corte, ano := c.Cortes[k[0].(string)], int(k[1].(float64))
		igual(t, k, periodoPorExtenso(corte, ano), k[2].(string))
		igual(t, k, nomeDoAno(ano, corte), k[3].(string))
		igual(t, k, avisoSistemaFaltando(corte, ano), k[4].(string))
	}
	for _, k := range c.TituloAnual {
		var anos []site.Ano
		for _, a := range k[0].([]any) {
			l := a.([]any)
			anos = append(anos, site.Ano{Ano: int(l[0].(float64)), Bens: l[1].(float64), Obras: l[2].(float64), Incompleto: l[3].(bool)})
		}
		igual(t, k, tituloAnual(anos), k[1].(string))
	}
}

func TestTabelaPorAno(t *testing.T) {
	c := lerCasos(t)
	for _, k := range c.PorAno {
		var anos []site.AssinadoPagoAno
		for _, a := range k.Anos {
			n := func(i int) float64 { return a[i].(float64) }
			anos = append(anos, site.AssinadoPagoAno{
				Ano: int(n(0)), Bens: n(1), Obras: n(2), Contratos: int64(n(3)), EmVigencia: int64(n(4)), Pago: opcional(a[5]), Incompleto: a[6].(bool),
			})
		}
		var linhas [][]string
		for _, l := range linhasPorAno(anos) {
			linhas = append(linhas, []string{l.Ano, l.Valor, l.Novos, l.Vigentes, l.Pago})
		}
		if !reflect.DeepEqual(linhas, k.Linhas) {
			t.Errorf("%s: linhas = %q, quero %q", k.Nome, linhas, k.Linhas)
		}
		g := montarGrafico(anos, k.PagoAte != nil)
		barras := 0
		if g != nil {
			for _, a := range g.Anos {
				if a.Obras != nil || a.Bens != nil {
					barras++
				}
				if a.Pg != nil {
					barras++
				}
			}
		}
		if (g != nil) != (k.Barras > 1) || g != nil && barras != k.Barras {
			t.Errorf("%s: %d barras, quero %d", k.Nome, barras, k.Barras)
		}
		ate := ""
		if k.PagoAte != nil {
			ate = *k.PagoAte
		}
		igual(t, k.Nome, fraseSemContratoNovo(anos, c.Cortes[k.Corte]), k.SemNovo)
		igual(t, k.Nome, fraseDoAnoIncompleto(anos, c.Cortes[k.Corte], ate, g != nil), k.Incompleto)
	}
}

func TestLegendaDosRecentes(t *testing.T) {
	for _, k := range []struct {
		n       int
		cortada bool
		quero   string
	}{
		{1, false, "1 contrato"},
		{2, false, "Os 2 contratos, do mais recente ao mais antigo"},
		{10, false, "Os 10 contratos, do mais recente ao mais antigo"},
		{10, true, "Os 10 contratos assinados por último"},
	} {
		igual(t, k.n, legendaDosRecentes(k.n, k.cortada), k.quero)
	}
}

func TestResumoDoFornecedor(t *testing.T) {
	anos := []site.Ano{{Ano: 2017}, {Ano: 2024}}
	for _, k := range []struct {
		d     site.FornecedorResumo
		quero string
	}{
		{site.FornecedorResumo{Nome: "Alfa", Contratos: 1200, QtOrgaos: 2, Valor: 1340972.22, Anos: anos}, "Alfa tem 1.200 contratos com 2 órgãos do Governo de Santa Catarina, assinados entre 2017 e 2024. Somam R$ 1.340.972,22, pelo valor na assinatura."},
		{site.FornecedorResumo{Nome: "Alfa", Contratos: 2, QtOrgaos: 1, Valor: 10, Anos: anos[:1]}, "Alfa tem 2 contratos com 1 órgão do Governo de Santa Catarina, assinados em 2017. Somam R$ 10,00, pelo valor na assinatura."},
		{site.FornecedorResumo{Nome: "Alfa", Contratos: 1, QtOrgaos: 1, Valor: 0.5, Anos: anos[:1]}, "Alfa tem 1 contrato com 1 órgão do Governo de Santa Catarina, assinado em 2017. O valor na assinatura é de R$ 0,50."},
		{site.FornecedorResumo{Nome: "Alfa"}, "Nenhum contrato de Alfa entra nas somas deste site."},
	} {
		igual(t, k.d.Contratos, resumoFornecedor(k.d), k.quero)
	}
}
