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
