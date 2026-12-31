package site

import (
	"strings"
	"testing"
)

func TestNomeEmpresa(t *testing.T) {
	for entrada, quer := range map[string]string{
		"SOLUCOES SERVICOS TERCEIRIZADOS LTDA": "Soluções Serviços Terceirizados Ltda.",
		"LCM CONSTRUÇÃO E COMERCIO S/A":        "LCM Construção e Comércio S.A.",
		"CELESC DISTRIBUICAO S A":              "Celesc Distribuição S.A.",
		"VERDI - Construções S/A":              "Verdi - Construções S.A.",
		"Gaia Rodovias Ltda":                   "Gaia Rodovias Ltda.",
		"EMPRESA  DE\nTESTE LTDA":              "Empresa de Teste Ltda.",
		"SUL CLEAN LTDA":                       "Sul Clean Ltda.",
		"":                                     "",
	} {
		if got := NomeEmpresa(entrada); got != quer {
			t.Errorf("NomeEmpresa(%q) = %q, quero %q", entrada, got, quer)
		}
	}
}

func TestNomeCurto(t *testing.T) {
	for entrada, quer := range map[string]string{
		"TECON TECNOLOGIA EM CONSTRUÇÕES LTDA":                  "Tecon",
		"VERDI - Construções S/A":                               "Verdi",
		"SOLUCOES SERVICOS TERCEIRIZADOS LTDA":                  "Soluções Serviços Terceirizados",
		"Consórcio Segurança Catarinense":                       "Segurança Catarinense",
		"Consórcio Construtor Botuverá":                         "Botuverá",
		"CENTRO DE INFORMATICA E AUTOMACAO DO ESTADO DE SC S A": "Centro de Informática e Automação do Estado de SC",
		"TCI PROJETOS E CONSTRUCOES LTDA":                       "TCI Projetos e Construções",
		"SC ADMINISTRACAO E SERVICOS LTDA":                      "SC Administração e Serviços",
		"DVA - VEICULOS LTDA":                                   "DVA",
	} {
		if got := NomeCurto(entrada); got != quer {
			t.Errorf("NomeCurto(%q) = %q, quero %q", entrada, got, quer)
		}
	}
}

func TestNomeOrgao(t *testing.T) {
	casos := []struct{ nome, curto, frase string }{
		{"Secretaria de Estado da Educação", "Educação", "a Educação"},
		{"Secretaria de Estado do Planejamento", "Planejamento", "o Planejamento"},
		{"Secretaria de Estado de Justiça e Reintegração Social", "Justiça e Reintegração Social", "a Secretaria de Justiça e Reintegração Social"},
		{"Fundo Penitenciário do Estado de Santa Catarina", "Fundo Penitenciário", "o Fundo Penitenciário"},
		{"Encargos Gerais do Estado", "Encargos Gerais do Estado", ""},
	}
	for _, c := range casos {
		if curto, frase := NomeOrgao(c.nome); curto != c.curto || frase != c.frase {
			t.Errorf("NomeOrgao(%q) = %q, %q", c.nome, curto, frase)
		}
	}
}

// R16: 11 dígitos não consultam nada, com ou sem pontuação.
func TestBuscaBloqueada(t *testing.T) {
	onze := strings.Repeat("1", 11)
	for _, q := range []string{onze, "111.111.111-11", "nome 111.111.111-11 2026", "111 111 111 11", "x" + onze} {
		if !buscaBloqueada(q) {
			t.Errorf("busca com 11 dígitos passou (%d caracteres)", len(q))
		}
	}
	for _, q := range []string{"", "uniforme escolar", "2026CT008370", "CT-00267/2026/SES-FESAUDE", "03.928.516", "03.928.516/0001-10", "03928516000110"} {
		if buscaBloqueada(q) {
			t.Errorf("buscaBloqueada(%q) = true", q)
		}
	}
}

func TestTermosERaiz(t *testing.T) {
	if got := strings.Join(termos(" Alimentação  100%_ "), "|"); got != `%alimentacao%|%100\%\_%` {
		t.Errorf("termos = %s", got)
	}
	for q, quer := range map[string]string{"03.928.516": "03928516", "03928516000110": "03928516", "2026": "", "CT-00267/2026": ""} {
		if got := raizDaBusca(q); got != quer {
			t.Errorf("raizDaBusca(%q) = %q", q, got)
		}
	}
	if raizEstadual("Ciasc") != "83043745" {
		t.Error("Ciasc não encontrada pelo nome conhecido")
	}
}

func TestMotivo(t *testing.T) {
	casos := []struct {
		m      marcas
		codigo string
		texto  string
		href   string
	}{
		{marcas{codigo: "inativo"}, "inativo", "Registro inativo", ""},
		{marcas{codigo: "repetido", outroNumero: "CT-1/2026", outroOrgao: "outro-orgao", outroSlug: "ct-1-2026"}, "repetido", "Já contado na obra CT-1/2026", "/contratos/outro-orgao/ct-1-2026"},
		{marcas{codigo: "repetido"}, "repetido", "Já contado na obra", ""},
		{marcas{codigo: "em_dobro", outroNumero: "2020CT1", outroOrgao: "orgao", outroSlug: "2020ct1"}, "em_dobro", "Mesmo contrato registrado duas vezes: conta o 2020CT1", "/contratos/orgao/2020ct1"},
		{marcas{codigo: "em_conferencia", regra: "negativo"}, "em_conferencia", "Valor em conferência", ""},
		{marcas{codigo: "em_edicao"}, "em_edicao", "Registro ainda em edição na fonte", ""},
		{marcas{codigo: "sem_execucao"}, "sem_execucao", "Encerrado sem execução: a fonte zerou o valor", ""},
		{marcas{codigo: "teste"}, "teste", "Cadastro de teste na fonte", ""},
		{marcas{codigo: "ata"}, "ata", "Ata de registro de preço: fixa preços e condições, mas não obriga o órgão a comprar", ""},
		{marcas{codigo: "depois_do_corte"}, "depois_do_corte", "Entra na soma quando os dados do seu sistema chegarem a essa data", ""},
	}
	for _, c := range casos {
		got := c.m.motivo()
		if got == nil || got.Codigo != c.codigo || got.Texto != c.texto || got.Href != c.href {
			t.Errorf("motivo(%+v) = %+v", c.m, got)
		}
	}
	if (marcas{}).motivo() != nil {
		t.Error("contrato comum não pode ter motivo")
	}
}

func TestCampoCSV(t *testing.T) {
	for entrada, quer := range map[string]string{
		"=SOMA(A1)": "'=SOMA(A1)", "-10,50": "-10,50", "- item": "'- item", `diz "oi"; e sai`: `"diz ""oi""; e sai"`, "duas\nlinhas": "duas linhas",
	} {
		if got := campoCSV(entrada); got != quer {
			t.Errorf("campoCSV(%q) = %q, quero %q", entrada, got, quer)
		}
	}
}

func TestLinkOficial(t *testing.T) {
	link, detalhe := linkOficial(false, "contrato", "2020CT004883", "540096", "54096")
	if !detalhe || link != "https://www.transparencia.sc.gov.br/contratos/extratosigef?nucontratofiltro%5B%5D=2020CT004883&unidadegestorafiltro%5B%5D=540096&gestaofiltro%5B%5D=54096" {
		t.Errorf("link SIGEF = %s", link)
	}
	if link, detalhe = linkOficial(false, "obra", "CT-1/2026", "1", "1"); detalhe || link != consultaGeral {
		t.Errorf("link de obra = %s", link)
	}
	if link, detalhe = linkOficial(true, "contrato", "2020CT004883", "540096", "54096"); detalhe || link != consultaGeral {
		t.Errorf("link de contrato com texto omitido = %s", link)
	}
}

func TestSufixoDoCSV(t *testing.T) {
	for _, c := range []struct {
		corte Corte
		quero string
	}{
		{Corte{Data: "2026-12-06", Sigef: "2026-12-27", Sicop: "2026-12-06"}, "bens-ate-2026-12-27_obras-ate-2026-12-06"},
		{Corte{Data: "2026-12-06", Sigef: "2026-12-06", Sicop: "2027-01-31"}, "bens-ate-2026-12-06_obras-ate-2027-01-31"},
		{Corte{Data: "2026-12-27", Sigef: "2026-12-27", Sicop: "2026-12-27"}, "dados-ate-2026-12-27"},
		{Corte{Data: "2026-12-27", Sigef: "2026-12-27"}, "dados-ate-2026-12-27"},
	} {
		if got := c.corte.sufixo(); got != c.quero {
			t.Errorf("sufixo(%+v) = %s, quero %s", c.corte, got, c.quero)
		}
	}
}

func TestTextoDasDatas(t *testing.T) {
	for _, c := range []struct {
		corte Corte
		quero string
	}{
		{Corte{Data: "2026-12-06", Sigef: "2026-12-27", Sicop: "2026-12-06"},
			"Bens e serviços até 27/12/2026. Obras até 06/12/2026. Cada sistema conta até a própria data."},
		{Corte{Data: "2026-12-06", Sigef: "2026-12-06", Sicop: "2026-12-27"},
			"Bens e serviços até 06/12/2026. Obras até 27/12/2026. Cada sistema conta até a própria data."},
		{Corte{Data: "2026-12-06", Sigef: "2027-01-10", Sicop: "2026-12-06"},
			"Bens e serviços até 10/01/2027. Obras até 06/12/2026. Cada sistema conta até a própria data."},
		{Corte{Data: "2026-12-27", Sigef: "2026-12-27", Sicop: "2026-12-27"}, "Dados até 27/12/2026."},
		{Corte{Data: "2026-12-27", Sigef: "2026-12-27"}, "Dados até 27/12/2026."},
	} {
		if got := c.corte.texto(); got != c.quero {
			t.Errorf("texto(%+v) =\n%s\nquero\n%s", c.corte, got, c.quero)
		}
	}
}
