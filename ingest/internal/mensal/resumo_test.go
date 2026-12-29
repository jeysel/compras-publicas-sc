package mensal

import (
	"strings"
	"testing"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

func TestFormatarResumoCompletoESemPII(t *testing.T) {
	r := ResumoAtualizacao{
		DataReferencia: "28/12/2026",
		ColunasExtras:  []string{"coluna_nova"},
		SigefAntes:     "27/12/2026",
		SigefDepois:    "28/12/2026",
		SicopAntes:     "06/12/2026",
		SicopDepois:    "06/12/2026",
		SicopVeioVazio: true,
		ForaCorteSigefQt: 3,
		ForaCorteSigefVl: 1200000.50,
		SigefNovos:     17,
		SigefAlterados: 37,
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
		TotalAntesQt:  57473,
		TotalAntesVl:  37237518164.87,
		TotalDepoisQt: 57478,
		TotalDepoisVl: 37239105240.64,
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
		DestaquesNovos: []DestaqueCandidato{
			{Tipo: "maior_aumento", Chave: "530001|CT-00033/2024", Valor: 192348409.49, FaltaConf: true},
		},
		ParesUnidades: []ParUnidadeCandidato{
			{CodOrigem: "270021", CodDestino: "990021", QtContratos: 4, Sinal: "unidade nova"},
			{CodOrigem: "150001", CodDestino: "990001", QtContratos: 2, Sinal: "contratos antigos"},
		},
		ModelosMontados: 79,
		TestesPassaram:  353,
	}

	txt := FormatarResumo(r)
	for _, trecho := range []string{
		"CONFIRA PRIMEIRO",
		"Obras (SICOP) vieram vazias",
		"Colunas novas no arquivo: coluna_nova",
		"Ano fechado mudou: 2025",
		"A fonte trocou o valor original de 1 contrato(s)",
		"outra gestão",
		"reconferir",
		"Novo destaque sem conferência (maior_aumento)",
		"Par candidato de unidades sucessoras: 270021 -> 990021",
		"Saiu da soma (outro_numero): UG 480091 2026CT005000",
		"Outros abaixo de R$ 1 milhão: 1 contrato(s)",
		"Mudaram por causa de um registro vizinho: 1",
		"Renovação com valor total",
		"Casos de dúvida",
		"decidir (sim/não/depois)",
		"informativo",
	} {
		if !strings.Contains(txt, trecho) {
			t.Errorf("resumo não contém %q:\n%s", trecho, txt)
		}
	}

	// Garante que nenhuma palavra/dado pessoal aparece no resumo (R6).
	for _, proibido := range []string{"CPF", "CNPJ", "objeto", "histórico", "observação", "anomalia", "quarentena", "suspeito"} {
		if strings.Contains(strings.ToLower(txt), strings.ToLower(proibido)) {
			t.Errorf("termo proibido %q encontrado no resumo", proibido)
		}
	}
}
