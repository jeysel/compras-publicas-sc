package site

import "testing"

func TestAvisoPagamentoSemContrato(t *testing.T) {
	if got := avisoPagamentoOrgao("480091"); got != "Até 2022, quase todos os pagamentos deste órgão foram publicados sem o número do contrato e não aparecem aqui." {
		t.Errorf("avisoPagamentoOrgao(480091) = %q", got)
	}
	if got := avisoPagamentoOrgao("150001"); got != "Até 2019, quase todos os pagamentos deste órgão foram publicados sem o número do contrato e não aparecem aqui." {
		t.Errorf("avisoPagamentoOrgao(150001) = %q", got)
	}
	if got := avisoPagamentoOrgao("450001"); got != "" {
		t.Errorf("avisoPagamentoOrgao(450001) = %q, quero vazio", got)
	}

	if got := avisoPagamentoContrato("480091", 2018); got != "Pagamentos até 2022 foram publicados sem o número do contrato e podem não estar nesta conta." {
		t.Errorf("avisoPagamentoContrato(480091, 2018) = %q", got)
	}
	if got := avisoPagamentoContrato("480091", 2022); got == "" {
		t.Error("avisoPagamentoContrato(480091, 2022) vazio")
	}
	if got := avisoPagamentoContrato("480091", 2023); got != "" {
		t.Errorf("avisoPagamentoContrato(480091, 2023) = %q, quero vazio", got)
	}
	if got := avisoPagamentoContrato("150001", 2019); got == "" {
		t.Error("avisoPagamentoContrato(150001, 2019) vazio")
	}
	if got := avisoPagamentoContrato("150001", 2020); got != "" {
		t.Errorf("avisoPagamentoContrato(150001, 2020) = %q, quero vazio", got)
	}
}

func TestMotivoMudouUnidade(t *testing.T) {
	m := (marcas{
		codigo:      "mudou_unidade",
		outroNumero: "2022CT000693",
		outroOrgao:  "departamento-estadual-de-transito",
		outroSlug:   "2022ct000693",
	}).motivo()
	if m == nil || m.Codigo != "mudou_unidade" || m.Texto != "O mesmo contrato continuou em outra unidade: 2022CT000693" || m.Href != "/contratos/departamento-estadual-de-transito/2022ct000693" {
		t.Errorf("motivo mudou_unidade = %+v", m)
	}
}

func TestMotivoOutroNumero(t *testing.T) {
	m := (marcas{
		codigo:      "outro_numero",
		outroNumero: "2026CT005606",
		outroOrgao:  "fundo-estadual-de-saude",
		outroSlug:   "2026ct005606",
	}).motivo()
	if m == nil || m.Codigo != "outro_numero" || m.Texto != "O mesmo contrato continuou em outro número: 2026CT005606" || m.Href != "/contratos/fundo-estadual-de-saude/2026ct005606" {
		t.Errorf("motivo outro_numero = %+v", m)
	}
}

func TestAvisoCadastroTardio(t *testing.T) {
	const esperado = "Este contrato entrou na base muito tempo depois da assinatura. O valor pode já incluir renovações."
	if got := avisoCadastroTardio("480091", "2018CT015481"); got != esperado {
		t.Errorf("avisoCadastroTardio(480091, 2018CT015481) = %q", got)
	}
	// Corrigidos por documento (item 2), confirmados (470001/2023CT000346, 160099/2024CT000635, 520002/2017CT014356)
	// e fora da soma (520087/2026CT001965) não recebem o aviso.
	for _, k := range [][2]string{
		{"480091", "2019CT006066"},
		{"480091", "2018CT015466"},
		{"480091", "2020CT005391"},
		{"160020", "2022CT000713"},
		{"480091", "2020CT005379"},
		{"470001", "2023CT000346"},
		{"160099", "2024CT000635"},
		{"520002", "2017CT014356"},
		{"520087", "2026CT001965"},
		{"520001", "2021CT001654"},
	} {
		if got := avisoCadastroTardio(k[0], k[1]); got != "" {
			t.Errorf("avisoCadastroTardio(%s, %s) = %q, quero vazio", k[0], k[1], got)
		}
	}
}
