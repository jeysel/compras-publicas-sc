package fichas

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func alt(data, item string, valor Centavos) Alteracao {
	return Alteracao{Data: data, Tipo: "Aditivo", Situacao: "Aplicada", Item: item, Valor: valor}
}

// ficha de 12 meses assinada em 2021 e incluída no fim de 2023.
func exemplo(original, atual Centavos, alteracoes ...Alteracao) Ficha {
	return Ficha{
		Chave: Chave{"1", "1", "2021CT000001"}, Lida: "2026-12-28", Original: original, Atual: atual,
		Situacao: "Vencido", Assinatura: "2020-12-15", Inicio: "2021-01-01", Fim: "2021-12-31", FimAtual: "2021-12-31",
		Inclusao: "2023-10-17", Alteracoes: alteracoes,
	}
}

func TestCalcular(t *testing.T) {
	c := func(v Centavos) *Centavos { return &v }
	longa := func(f Ficha) Ficha { f.Fim, f.FimAtual = "2025-12-31", "2025-12-31"; return f }
	renovada := alt("2022-01-11", "Quantidade", 1000)
	descrita := renovada
	descrita.Prorroga = true
	grande := alt("2022-01-11", "Quantidade", 4000)
	grande.Prorroga = true
	cancelada := alt("2022-05-01", "Quantidade", 500)
	cancelada.Situacao = "Cancelada"

	casos := []struct {
		nome       string
		f          Ficha
		anterior   *Centavos
		aceito     *Centavos
		doc        *Documento
		situacao   string
		conta      string
		motivo     string
		assinatura Centavos
	}{
		{"original certo", exemplo(1000, 1300, alt("2022-01-01", "Quantidade", 300)), nil, nil, nil, Certo, "", "", 1000},
		{"sem alteração e igual", exemplo(1000, 1000), nil, nil, nil, Certo, "", "", 1000},
		{"todas até a inclusão, com redução e uma posterior", exemplo(1250, 1650,
			alt("2022-01-01", "Quantidade", 300), alt("2022-06-01", "Quantidade", -50), alt("2024-01-01", "Quantidade", 400)),
			nil, nil, nil, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"2026CT000965 fecha pela primeira conta em 132.919,56 com ajuste após inclusão", Ficha{
			Chave: Chave{"450001", "1", "2026CT000965"}, Lida: "2026-12-28",
			Original: 13471396, Atual: 13470397, Situacao: "Em Execução",
			Assinatura: "2026-01-10", Inicio: "2026-01-10", Fim: "2026-12-31", FimAtual: "2026-12-31",
			Inclusao: "2026-06-15",
			Alteracoes: []Alteracao{
				alt("2026-05-01", "Quantidade", 179440),
				alt("2026-07-01", "Quantidade", -999),
			},
		}, c(13291956), nil, nil, Corrigir, ContaTodasAteInclusao, "", 13291956},
		{"na data da inclusão também conta", exemplo(1300, 1300, alt("2023-10-17", "Quantidade", 300)),
			nil, nil, nil, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"só as positivas", exemplo(1300, 1250, alt("2022-01-01", "Quantidade", 300), alt("2022-06-01", "Quantidade", -50)),
			nil, nil, nil, Corrigir, ContaPositivas, "", 1000},
		{"alteração cancelada não entra", exemplo(1300, 1300, alt("2022-01-01", "Quantidade", 300), cancelada),
			nil, nil, nil, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"um centavo de diferença não fecha", exemplo(1301, 1300, alt("2022-01-01", "Quantidade", 300)),
			nil, nil, nil, NaoFechou, "", MotivoOutro, 0},
		{"outra data não é procurada", exemplo(1100, 1300, alt("2022-01-01", "Quantidade", 100), alt("2022-06-01", "Quantidade", 200)),
			nil, nil, nil, NaoFechou, "", MotivoOutro, 0},
		{"zero", exemplo(300, 300, alt("2022-01-01", "Quantidade", 300)), nil, nil, nil, NaoFechou, "", MotivoNaoCombina, 0},
		{"negativo", exemplo(200, 200, alt("2022-01-01", "Quantidade", 300)), nil, nil, nil, NaoFechou, "", MotivoNaoCombina, 0},
		{"sem lista", exemplo(1000, 1300), nil, nil, nil, NaoFechou, "", MotivoSemAlteracoes, 0},
		{"maior que o original anterior", exemplo(1300, 1300, alt("2022-01-01", "Quantidade", 300)),
			c(900), nil, nil, NaoFechou, ContaTodasAteInclusao, MotivoMarco, 0},
		{"já aceito e igual", exemplo(1300, 1300, alt("2022-01-01", "Quantidade", 300)), nil, c(1000), nil, JaCorreta, "", "", 1000},
		{"já aceito e diferente", exemplo(1300, 1300, alt("2022-01-01", "Quantidade", 300)), nil, c(999), nil, NaoFechou, "", MotivoOutraLeitura, 0},

		{"vários anos, sem descrição nem documento", longa(exemplo(2000, 2000, renovada)),
			nil, nil, nil, NaoFechou, ContaTodasAteInclusao, MotivoParcela, 0},
		{"vários anos, descrita como prorrogação", longa(exemplo(2000, 2000, descrita)),
			nil, nil, nil, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"vários anos, documento confirma", longa(exemplo(2000, 2000, renovada)),
			nil, nil, &Documento{Leitura: DocConfirma, Valor: 1000, Inicio: "2021-01-01", Fim: "2021-12-31"}, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"documento já trazia vários anos", longa(exemplo(2500, 2500, renovada, alt("2023-01-01", "Valor Unitário", 500))),
			nil, nil, &Documento{Leitura: DocValor, Valor: 2000, Inicio: "2021-01-01", Fim: "2022-12-31"}, Corrigir, ContaDocumento, "", 2000},
		{"documento igual ao original", longa(exemplo(2000, 2000, descrita)),
			nil, nil, &Documento{Leitura: DocValor, Valor: 2000, Inicio: "2021-01-01", Fim: "2025-12-31"}, Certo, ContaDocumento, "", 2000},
		{"documento não resolve, mesmo descrita", longa(exemplo(2000, 2000, descrita)),
			nil, nil, &Documento{Leitura: DocDuvida}, NaoFechou, ContaTodasAteInclusao, MotivoParcela, 0},
		{"documento com vigência de um ano tira a dúvida", longa(exemplo(2000, 2000, renovada)),
			nil, nil, &Documento{Leitura: DocPrazo, Fim: "2021-12-31"}, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"documento de vários anos sem total: a ficha decide", longa(exemplo(2000, 2000, renovada)),
			nil, nil, &Documento{Leitura: DocSoPrazo, Fim: "2022-12-31"}, NaoFechou, ContaTodasAteInclusao, MotivoParcela, 0},
		{"4 vezes o valor em contrato de 60 meses", longa(exemplo(5000, 5000, alt("2022-01-11", "Quantidade", 4000))),
			nil, nil, nil, NaoFechou, ContaTodasAteInclusao, MotivoParcela, 0},
		{"aumento de 79% em contrato de 60 meses", longa(exemplo(1790, 1790, alt("2022-01-11", "Quantidade", 790))),
			nil, nil, nil, NaoFechou, ContaTodasAteInclusao, MotivoParcela, 0},
		{"exatamente metade não é dúvida", longa(exemplo(1500, 1500, alt("2022-01-11", "Quantidade", 500))),
			nil, nil, nil, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"aumento de 25% continua corrigindo", longa(exemplo(1250, 1250, alt("2022-01-11", "Quantidade", 250))),
			nil, nil, nil, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"4 vezes o valor, descrita como prorrogação", longa(exemplo(5000, 5000, grande)),
			nil, nil, nil, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"4 vezes o valor em contrato de 12 meses", exemplo(5000, 5000, alt("2022-01-11", "Quantidade", 4000)),
			nil, nil, nil, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"lançado e desfeito na mesma data", longa(exemplo(1100, 1100, alt("2022-01-11", "Quantidade", 90000), alt("2022-01-11", "Quantidade", -89900))),
			nil, nil, nil, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"desfeito em outra data: a regra não decide", longa(exemplo(1100, 1100, alt("2022-01-11", "Quantidade", 90000), alt("2022-02-11", "Quantidade", -89900))),
			nil, nil, nil, NaoFechou, ContaTodasAteInclusao, MotivoParcela, 0},
		{"desfeito em outra data, conferido", longa(exemplo(1100, 1100, alt("2022-01-11", "Quantidade", 90000), alt("2022-02-11", "Quantidade", -89900))),
			nil, nil, &Documento{Leitura: DocDesfeito}, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"parcela em dúvida, conferida um a um", longa(exemplo(5000, 5000, alt("2022-01-11", "Quantidade", 4000))),
			nil, nil, &Documento{Leitura: DocConferido, Valor: 1000}, Corrigir, ContaTodasAteInclusao, "", 1000},
		{"conferida com valor diferente do calculado", longa(exemplo(5000, 5000, alt("2022-01-11", "Quantidade", 4000))),
			nil, nil, &Documento{Leitura: DocConferido, Valor: 1001}, NaoFechou, ContaTodasAteInclusao, MotivoParcela, 0},
		{"documento com outro valor", longa(exemplo(2000, 2000, renovada)),
			nil, nil, &Documento{Leitura: DocDiverge}, NaoFechou, ContaTodasAteInclusao, MotivoDiverge, 0},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			r := Calcular(k.f, Base{Chave: k.f.Chave, Original: k.f.Original, Atual: k.f.Atual, Anterior: k.anterior, Aceito: k.aceito}, k.doc)
			if r.Situacao != k.situacao || r.Conta != k.conta || r.Motivo != k.motivo {
				t.Fatalf("deu %q %q %q", r.Situacao, r.Conta, r.Motivo)
			}
			if k.situacao != NaoFechou && r.Assinatura != k.assinatura {
				t.Fatalf("assinatura = %v, quer %v", r.Assinatura, k.assinatura)
			}
		})
	}

	f := exemplo(1000, 1000)
	if r := Calcular(f, Base{Original: 999, Atual: 1000}, nil); r.Motivo != MotivoMudou {
		t.Errorf("ficha diferente da base: %+v", r)
	}
	f.SemFicha = true
	if r := Calcular(f, Base{Original: 1000, Atual: 1000}, nil); r.Situacao != SemLeitura {
		t.Errorf("sem ficha: %+v", r)
	}
}

func TestPrazoNaAssinatura(t *testing.T) {
	prazoAntes := exemplo(1000, 1000, alt("2022-01-11", "Prazo", 0))
	prazoDepois := exemplo(1000, 1000, alt("2024-01-11", "Prazo", 0))
	for nome, k := range map[string]struct {
		f   Ficha
		doc *Documento
		fim string
	}{
		"sem alteração de prazo":             {exemplo(1000, 1000), nil, "2021-12-31"},
		"prazo alterado depois do cadastro":  {prazoDepois, nil, "2021-12-31"},
		"prazo alterado antes: não confirma": {prazoAntes, nil, ""},
		"documento confirma":                 {prazoAntes, &Documento{Fim: "2021-06-30"}, "2021-06-30"},
	} {
		if ok, fim := prazoNaAssinatura(k.f, k.doc); fim != k.fim || ok != (k.fim != "") {
			t.Errorf("%s: %v %q", nome, ok, fim)
		}
	}
}

func TestConferirEEscrever(t *testing.T) {
	pasta := t.TempDir()
	base, docs := filepath.Join(pasta, "base.csv"), filepath.Join(pasta, "docs.csv")
	gravar := func(caminho, s string) {
		t.Helper()
		if err := os.WriteFile(caminho, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gravar(base, "1,1,2021CT000001,20.00,20.00,Vencido,,,15.00,t,A1\n1,1,2021CT000002,10.00,10.00,Vencido,,,,t,A1\n1,1,2021CT000003,10.00,15.00,Vencido,,,,t,A1\n1,1,2021CT000004,10.00,10.00,Vencido,,,,t,A1\n")
	gravar(docs, "cod_unidade_gestora,cod_gestao,nu_contrato,valor,inicio,fim,referencia,leitura\n1,1,2021CT000001,10.00,2021-01-01,2021-12-31,CT d'1 {{x}},confirma\n")
	b, err := LerBase(base)
	if err != nil {
		t.Fatal(err)
	}
	d, err := LerDocumentos(docs)
	if err != nil {
		t.Fatal(err)
	}
	f := exemplo(2000, 2000, alt("2022-01-11", "Quantidade", 1000))
	certo := exemplo(1000, 1000)
	certo.Numero = "2021CT000002"
	antiga := certo
	antiga.Original = 1
	certoComAlt := exemplo(1000, 1500, alt("2024-02-01", "Quantidade", 500))
	certoComAlt.Numero = "2021CT000003"
	certoPrazo := exemplo(1000, 1000, alt("2022-01-11", "Prazo", 0))
	certoPrazo.Numero = "2021CT000004"
	out := Conferir([]Ficha{antiga, f, certo, certoComAlt, certoPrazo}, b, d)

	var modelo, rel bytes.Buffer
	n, err := EscreverModelo(&modelo, out)
	if err != nil || n != 3 {
		t.Fatalf("linhas = %d, %v", n, err)
	}
	quer := `('1', '1', '2021CT000001', 'assinatura', 20.00, 20.00, 'Vencido', '2020-12-15', 10.00, 'todas_ate_inclusao', '2021-12-31', false, 'CT d''1 ((x))', '2026-12-28', '2022-01-11;Aditivo;Quantidade;10.00')`
	if !strings.Contains(modelo.String(), quer) {
		t.Errorf("modelo:\n%s", modelo.String())
	}
	querAlt := `('1', '1', '2021CT000003', 'alteracoes', 10.00, 15.00, 'Vencido', '2020-12-15', null, null, null, false, null, '2026-12-28', '2024-02-01;Aditivo;Quantidade;5.00')`
	if !strings.Contains(modelo.String(), querAlt) {
		t.Errorf("esperava linha alteracoes:\n%s", modelo.String())
	}
	querPrazo := `('1', '1', '2021CT000004', 'prazo', 10.00, 10.00, 'Vencido', '2020-12-15', null, null, null, true, null, '2026-12-28', '2022-01-11;Aditivo;Prazo;0.00')`
	if !strings.Contains(modelo.String(), querPrazo) {
		t.Errorf("esperava linha prazo com alteracoes:\n%s", modelo.String())
	}
	if err := EscreverRelatorio(&rel, out); err != nil || strings.Count(rel.String(), "\n") != 5 {
		t.Errorf("relatório: %v\n%s", err, rel.String())
	}
	gravar(docs, "1,1,A,1,,,,\n1,1,A,1,,,,\n")
	if _, err := LerDocumentos(docs); err == nil {
		t.Error("documento repetido deveria falhar")
	}
}
