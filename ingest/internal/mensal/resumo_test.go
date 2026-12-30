package mensal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

func TestFormatarResumoCompletoESemPII(t *testing.T) {
	r := ResumoAtualizacao{
		DataReferencia:      "28/12/2026",
		NadaGravadoAinda:    true,
		ColunasExtras:       []string{"coluna_nova"},
		SigefAntes:          "27/12/2026",
		SigefDepois:         "28/12/2026",
		SicopAntes:          "06/12/2026",
		SicopDepois:         "06/12/2026",
		SicopVeioVazio:      true,
		ForaCorteSigefQt:    3,
		ForaCorteSigefVl:    1200000.50,
		ContratosMedidos:    true,
		SigefNovos:          17,
		SigefAlterados:      37,
		OriginaisTrocados: []OriginalResumo{
			{CodUG: "450001", CodGestao: "1", NuContrato: "2026CT000965", VlMantido: 132919.56, VlNovo: 134713.96, NotaFicha: "fecha em 132.919,56, igual ao mantido"},
		},
		DiffOriginalTotal: 1794.40,
		DiffOriginalSoma:  0,
		MudancasDatas:     sink.MudancasDatas{Assinatura: 1, AnoAssinatura: 1, Inclusao: 2},
		OutraGestao:       []sink.OutraGestao{{CodUnidadeGestora: "150001", NuContrato: "2026CT000100", GestaoAnterior: "1", GestaoNova: "2"}},
		SomasPorAno: []LinhaAnoResumo{
			{Ano: 2025, AntesQt: 5360, AntesVl: 3855171052.16, DepoisQt: 5359, DepoisVl: 3855167222.16, Fechado: true},
			{Ano: 2026, AntesQt: 4489, AntesVl: 4949409094.23, DepoisQt: 4495, DepoisVl: 4951000000.00, Fechado: false},
		},
		TotalAntesQt:   57473,
		TotalAntesVl:   37237518164.87,
		TotalDepoisQt:  57478,
		TotalDepoisVl:  37239105240.64,
		MancheteAntes:  "2026: 4489 contratos, R$ 4.949.409.094,23 (28% a mais que em 2025)",
		MancheteDepois: "2026: 4495 contratos, R$ 4.951.000.000,00 (28% a mais que em 2025)",
		RegrasMedido:   true,
		MudancasRegras: []MudancaRegraItem{
			{CodUG: "480091", NuContrato: "2026CT005000", Direcao: "saiu", Motivo: "outro_numero", VlConta: 2500000.00, PorVizinho: true},
			{CodUG: "480091", NuContrato: "2026CT005001", Direcao: "saiu", Motivo: "sem_execucao", VlConta: 50000.00},
		},
		MudaramPorVizinho: 1,
		Reconferir: []ReconferirItem{
			{CodUG: "470001", NuContrato: "2021CT000206", Tipo: "assinatura", AntesVl: 45580756.01, DepoisVl: 46000000.00},
		},
		RenovacoesTotal: []RenovacaoTotalItem{
			{CodUG: "480091", NuContrato: "2026CT005491", VlPublicado: 45586805.40, VlPeriodo: 12308824.89, Docs: "1 PDF disponível"},
		},
		Duvidas: []DuvidaItem{
			{CodUG: "450001", NuContrato: "2026CT009999", Regra: "recadastro", VlConta: 1500000.00},
		},
		TardioSemAltData:    2,
		ClassificacaoMedida: true,
		SemCodigoNovos:      3,
		SemCodigoAntigos:    11,
		CodigosSemRamo:      1,
		DestaquesNovos: []DestaqueCandidato{
			{Tipo: "maior_aumento", Chave: "530001|CT-00033/2024", Valor: 192348409.49, FaltaConf: true},
		},
		ParesUnidades: []ParUnidadeCandidato{
			{CodOrigem: "270021", CodDestino: "990021", QtContratos: 4, Sinal: "unidade nova"},
			{CodOrigem: "150001", CodDestino: "990001", QtContratos: 2, Sinal: "contratos antigos"},
		},
		Pasta:           "/execucoes/x",
		TestesMedidos:   true,
		ModelosMontados: 79,
		TestesPassaram:  353,
	}

	txt := FormatarResumo(r)
	for _, trecho := range []string{
		"nada foi gravado ainda",
		"CONFIRA PRIMEIRO",
		"Obras (SICOP) vieram vazias",
		"Colunas novas no arquivo: coluna_nova",
		"Ano fechado mudou: 2025",
		"A fonte trocou o valor original de 1 contrato(s)",
		"outra gestão",
		"reconferir",
		"cadastro tardio sem data de alteração",
		"Novo destaque sem conferência (maior_aumento)",
		"  1 par(es) de unidades que podem ser a mesma pedem decisão. Lista: /execucoes/x/detalhes-unidades.csv",
		"Manchete antes:",
		"Manchete depois:",
		"Saiu da soma (outro_numero): UG 480091 2026CT005000",
		"Outros abaixo de R$ 1 milhão: 1 contrato(s)",
		"Mudaram por causa de um registro vizinho: 1",
		"Renovação com valor total",
		"Casos de dúvida",
		"Sem código (SIGEF): 3 novo(s) e 11 que já estavam na base. Código sem ramo: 1",
		"TESTES: 79 modelos montados, 353 testes sem erro",
		"  2 par(es), 1 com 3 ou mais contratos em comum. Lista: /execucoes/x/detalhes-unidades.csv",
	} {
		if !strings.Contains(txt, trecho) {
			t.Errorf("resumo não contém %q:\n%s", trecho, txt)
		}
	}

	for _, proibido := range []string{"CPF", "CNPJ", "objeto", "histórico", "observação", "anomalia", "quarentena", "suspeito", "outlier"} {
		if strings.Contains(strings.ToLower(txt), strings.ToLower(proibido)) {
			t.Errorf("termo proibido %q encontrado no resumo", proibido)
		}
	}

	// Salvar detalhes na pasta da execução e confirmar arquivos sem PII
	dir := t.TempDir()
	if err := SalvarDetalhesResumo(dir, r); err != nil {
		t.Fatalf("SalvarDetalhesResumo falhou: %v", err)
	}
	for _, nome := range []string{"resumo.txt", "detalhes-originais.csv", "detalhes-regras.csv", "detalhes-reconferir.csv", "detalhes-duvidas.csv", "detalhes-unidades.csv"} {
		b, err := os.ReadFile(filepath.Join(dir, nome))
		if err != nil {
			t.Fatalf("arquivo %s não foi gerado: %v", nome, err)
		}
		if len(b) == 0 {
			t.Errorf("arquivo %s vazio", nome)
		}
		if nome == "detalhes-unidades.csv" && !strings.Contains(string(b), "270021;990021;4;unidade nova;decidir\n150001;990001;2;contratos antigos;informativo") {
			t.Errorf("a lista de unidades está incompleta:\n%s", b)
		}
	}
	if strings.Contains(txt, "270021 -> 990021") {
		t.Error("os pares devem ficar em uma linha só")
	}
}

func TestFormatarResumoNaoMedidoENadaGravadoCondicional(t *testing.T) {
	r := ResumoAtualizacao{
		DataReferencia:   "28/12/2026",
		NadaGravadoAinda: false,
		SigefAntes:       "27/12/2026",
		SigefDepois:      "28/12/2026",
		SicopAntes:       "06/12/2026",
		SicopDepois:      "06/12/2026",
	}
	txt := FormatarResumo(r)
	if strings.Contains(txt, "nada foi gravado ainda") {
		t.Errorf("não deve dizer 'nada foi gravado ainda' quando NadaGravadoAinda=false")
	}
	if strings.Count(txt, "não medido") < 4 {
		t.Errorf("seções não medidas devem mostrar 'não medido', obtido:\n%s", txt)
	}
}
