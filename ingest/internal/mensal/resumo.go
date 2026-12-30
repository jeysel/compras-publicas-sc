package mensal

import (
	"context"
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

// ResumoAtualizacao reúne todos os números comparados entre o estado anterior
// (produção/origem) e a cópia local após dbt run + dbt test (R36-R39, R52-R56).
// Nunca armazena nome de fornecedor, CPF, objeto, histórico ou observação (R6).
type ResumoAtualizacao struct {
	DataReferencia   string
	NadaGravadoAinda bool
	ColunasExtras    []string

	SigefAntes, SigefDepois string
	SicopAntes, SicopDepois string
	ForaCorteSigefQt        int64
	ForaCorteSigefVl        float64
	ForaCorteSicopQt        int64
	ForaCorteSicopVl        float64

	ContratosMedidos                          bool
	SigefNovos, SigefAlterados, SigefAusentes int64
	SicopNovos, SicopAlterados, SicopAusentes int64
	SicopVeioVazio                            bool
	SigefVeioVazio                            bool

	OriginaisTrocados []OriginalResumo
	DiffOriginalTotal float64
	DiffOriginalSoma  float64
	VoltaramOriginal  int64
	MudancasDatas     sink.MudancasDatas
	OutraGestao       []sink.OutraGestao

	SomasPorAno          []LinhaAnoResumo
	TotalAntesQt         int64
	TotalAntesVl         float64
	TotalDepoisQt        int64
	TotalDepoisVl        float64
	PagoSomaDepois       float64
	PagoTodosDepois      float64
	PagoMedido           bool
	MancheteAntes        string
	MancheteDepois       string

	RegrasMedido      bool
	MudancasRegras    []MudancaRegraItem
	MudaramPorVizinho int64
	Reconferir        []ReconferirItem
	RenovacoesTotal   []RenovacaoTotalItem
	Duvidas           []DuvidaItem
	TardioSemAltData  int64

	ClassificacaoMedida bool
	SemCodigoNovos      int64 // entraram nesta atualização
	SemCodigoAntigos    int64 // já estavam na base
	CodigosSemRamo      int64

	DocsRecarregados  bool
	DocsResumo        string
	DocsSemLigacaoQt  int64
	DocsSemLigacaoVl  float64
	AlertasDocumentos []string

	TestesMedidos   bool
	ModelosMontados int
	TestesPassaram  int

	DestaquesNovos []DestaqueCandidato
	ParesUnidades  []ParUnidadeCandidato
	Pasta          string // onde ficam os detalhes; vazia, o resumo cita só o nome do arquivo
}

type OriginalResumo struct {
	CodUG      string
	CodGestao  string
	NuContrato string
	VlMantido  float64
	VlNovo     float64
	NaSoma     bool
	NotaFicha  string
}

type LinhaAnoResumo struct {
	Ano      int
	AntesQt  int64
	AntesVl  float64
	DepoisQt int64
	DepoisVl float64
	Fechado  bool
}

type MudancaRegraItem struct {
	CodUG      string
	NuContrato string
	Direcao    string // "saiu" ou "entrou"
	Motivo     string
	VlConta    float64
	PorVizinho bool
}

type ReconferirItem struct {
	CodUG      string
	NuContrato string
	Tipo       string
	AntesVl    float64
	DepoisVl   float64
	MudouAno   bool
}

type RenovacaoTotalItem struct {
	CodUG       string
	NuContrato  string
	VlPublicado float64
	VlPeriodo   float64
	Docs        string
}

type DuvidaItem struct {
	CodUG      string
	NuContrato string
	Regra      string
	VlConta    float64
}

type DestaqueCandidato struct {
	Tipo      string
	Chave     string
	Valor     float64
	FaltaConf bool
}

type ParUnidadeCandidato struct {
	CodOrigem   string
	CodDestino  string
	QtContratos int
	Sinal       string
}

// FormatarResumo gera o texto em português simples pronto para tela e arquivo (R37-R39).
// O que não foi medido aparece explicitamente como "não medido", nunca como zero.
func FormatarResumo(r ResumoAtualizacao) string {
	var b strings.Builder

	avisoGravacao := ""
	if r.NadaGravadoAinda {
		avisoGravacao = "                    nada foi gravado ainda"
	}
	fmt.Fprintf(&b, "ATUALIZAÇÃO DE %s%s\n\n", r.DataReferencia, avisoGravacao)

	// TOPO: CONFIRA PRIMEIRO (R38)
	var alertas []string
	if r.SicopVeioVazio {
		alertas = append(alertas, fmt.Sprintf("  Obras (SICOP) vieram vazias. Ficam os dados de %s.", r.SicopAntes))
	}
	if r.SigefVeioVazio {
		alertas = append(alertas, fmt.Sprintf("  Bens e serviços (SIGEF) vieram vazios. Ficam os dados de %s.", r.SigefAntes))
	}
	if len(r.ColunasExtras) > 0 {
		alertas = append(alertas, fmt.Sprintf("  Colunas novas no arquivo: %s.", strings.Join(r.ColunasExtras, ", ")))
	}
	for _, a := range r.SomasPorAno {
		if a.Fechado && (a.AntesQt != a.DepoisQt || math.Abs(a.DepoisVl-a.AntesVl) >= 0.005) {
			alertas = append(alertas, fmt.Sprintf("  Ano fechado mudou: %d, %+d contrato(s), %s.",
				a.Ano, a.DepoisQt-a.AntesQt, fmtReaisSinal(a.DepoisVl-a.AntesVl)))
		}
	}
	if r.TotalDepoisVl < r.TotalAntesVl-0.005 {
		alertas = append(alertas, fmt.Sprintf("  Total do site caiu: %s.", fmtReaisSinal(r.TotalDepoisVl-r.TotalAntesVl)))
	}
	if len(r.OriginaisTrocados) > 0 {
		alertas = append(alertas, fmt.Sprintf("  A fonte trocou o valor original de %d contrato(s). O anterior foi mantido.", len(r.OriginaisTrocados)))
	}
	if len(r.OutraGestao) > 0 {
		alertas = append(alertas, fmt.Sprintf("  %d contrato(s) vieram com outra gestão e não sobrescreveram o anterior.", len(r.OutraGestao)))
	}
	if len(r.Reconferir) > 0 {
		alertas = append(alertas, fmt.Sprintf("  %d contrato(s) de listas conferidas mudaram na fonte (reconferir).", len(r.Reconferir)))
	}
	if r.TardioSemAltData > 0 {
		alertas = append(alertas, fmt.Sprintf("  %d contrato(s) novos com cadastro tardio sem data de alteração para conferir.", r.TardioSemAltData))
	}
	for _, d := range r.DestaquesNovos {
		if d.FaltaConf {
			alertas = append(alertas, fmt.Sprintf("  Novo destaque sem conferência (%s): %s (%s).", d.Tipo, d.Chave, fmtReais(d.Valor)))
		}
	}
	paresDecidir := 0
	for _, p := range r.ParesUnidades {
		if p.QtContratos >= 3 {
			paresDecidir++
		}
	}
	if paresDecidir > 0 {
		alertas = append(alertas, fmt.Sprintf("  %d par(es) de unidades que podem ser a mesma pedem decisão. Lista: %s", paresDecidir, filepath.Join(r.Pasta, "detalhes-unidades.csv")))
	}
	for _, ad := range r.AlertasDocumentos {
		alertas = append(alertas, "  "+ad)
	}

	b.WriteString("CONFIRA PRIMEIRO\n")
	if len(alertas) == 0 {
		b.WriteString("  Nenhum alerta.\n")
	} else {
		for _, al := range alertas {
			b.WriteString(al + "\n")
		}
	}

	// DATAS POR SISTEMA
	b.WriteString("\nATÉ QUE DIA VÃO OS DADOS\n")
	fmt.Fprintf(&b, "  Bens e serviços (SIGEF)   %-12s  antes %s\n", r.SigefDepois, r.SigefAntes)
	fmt.Fprintf(&b, "  Obras (SICOP)             %-12s  antes %s\n", r.SicopDepois, r.SicopAntes)
	if r.ForaCorteSigefQt > 0 || r.ForaCorteSicopQt > 0 {
		b.WriteString("  Assinatura posterior à data do sistema (fora da soma):\n")
		if r.ForaCorteSigefQt > 0 {
			fmt.Fprintf(&b, "    %d contratos do SIGEF, %s\n", r.ForaCorteSigefQt, fmtReais(r.ForaCorteSigefVl))
		}
		if r.ForaCorteSicopQt > 0 {
			fmt.Fprintf(&b, "    %d obras do SICOP, %s\n", r.ForaCorteSicopQt, fmtReais(r.ForaCorteSicopVl))
		}
	}

	// CONTRATOS
	b.WriteString("\nCONTRATOS                    novos   alterados   não vieram\n")
	if !r.ContratosMedidos {
		b.WriteString("  não medido\n")
	} else {
		if r.SigefVeioVazio {
			b.WriteString("  SIGEF                          0           0        todos\n")
		} else {
			fmt.Fprintf(&b, "  SIGEF                     %6d  %10d   %10d\n", r.SigefNovos, r.SigefAlterados, r.SigefAusentes)
		}
		if r.SicopVeioVazio {
			b.WriteString("  SICOP                          0           0        todos\n")
		} else {
			fmt.Fprintf(&b, "  SICOP                     %6d  %10d   %10d\n", r.SicopNovos, r.SicopAlterados, r.SicopAusentes)
		}
	}

	// VALOR ORIGINAL TROCADO
	b.WriteString("\nVALOR ORIGINAL TROCADO PELA FONTE\n")
	fmt.Fprintf(&b, "  %d contrato(s), %s no total, %s nas somas do site\n",
		len(r.OriginaisTrocados), fmtReaisSinal(r.DiffOriginalTotal), fmtReaisSinal(r.DiffOriginalSoma))
	for i, o := range r.OriginaisTrocados {
		if i >= 15 {
			fmt.Fprintf(&b, "  ... e mais %d contrato(s) (ver detalhes-originais.csv na pasta da execução)\n", len(r.OriginaisTrocados)-15)
			break
		}
		fmt.Fprintf(&b, "  UG %s  %s  mantido %s   publicado %s\n",
			o.CodUG, o.NuContrato, fmtValor(o.VlMantido), fmtValor(o.VlNovo))
		if o.NotaFicha != "" {
			fmt.Fprintf(&b, "             ficha: %s\n", o.NotaFicha)
		}
	}
	fmt.Fprintf(&b, "  Só datas mudaram — assinatura: %d (mudou ano: %d). Fim original: %d. Inclusão: %d.\n",
		r.MudancasDatas.Assinatura, r.MudancasDatas.AnoAssinatura, r.MudancasDatas.FimOriginal, r.MudancasDatas.Inclusao)
	if r.VoltaramOriginal > 0 {
		fmt.Fprintf(&b, "  Voltaram ao valor mantido: %d\n", r.VoltaramOriginal)
	}

	// SOMAS DO SITE
	b.WriteString("\nSOMAS DO SITE                 antes                 depois      diferença\n")
	mudouAlgumAno := false
	for _, a := range r.SomasPorAno {
		diff := a.DepoisVl - a.AntesVl
		if a.AntesQt == a.DepoisQt && math.Abs(diff) < 0.005 {
			continue
		}
		mudouAlgumAno = true
		fmt.Fprintf(&b, "  %d           %5d  %16s   %5d  %16s  %14s\n",
			a.Ano, a.AntesQt, fmtValor(a.AntesVl), a.DepoisQt, fmtValor(a.DepoisVl), fmtValorSinal(diff))
	}
	if !mudouAlgumAno {
		b.WriteString("  Todos os anos sem mudança.\n")
	}
	fmt.Fprintf(&b, "  Total         %5d  %16s   %5d  %16s  %14s\n",
		r.TotalAntesQt, fmtValor(r.TotalAntesVl), r.TotalDepoisQt, fmtValor(r.TotalDepoisVl),
		fmtValorSinal(r.TotalDepoisVl-r.TotalAntesVl))
	if r.MancheteAntes != "" || r.MancheteDepois != "" {
		if r.MancheteDepois != r.MancheteAntes {
			fmt.Fprintf(&b, "  Manchete antes:  %s\n", r.MancheteAntes)
			fmt.Fprintf(&b, "  Manchete depois: %s\n", r.MancheteDepois)
		} else {
			fmt.Fprintf(&b, "  Manchete (sem mudança): %s\n", r.MancheteDepois)
		}
	}

	// REGRAS (R39, R52, R53)
	b.WriteString("\nREGRAS\n")
	if !r.RegrasMedido {
		b.WriteString("  não medido\n")
	} else {
		var grandes []MudancaRegraItem
		var outrosQt int
		var outrosVl float64
		for _, m := range r.MudancasRegras {
			if math.Abs(m.VlConta) >= 1_000_000 {
				grandes = append(grandes, m)
			} else {
				outrosQt++
				outrosVl += m.VlConta
			}
		}
		sort.Slice(grandes, func(i, j int) bool { return grandes[i].VlConta > grandes[j].VlConta })
		for _, m := range grandes {
			viz := ""
			if m.PorVizinho {
				viz = " [por registro vizinho]"
			}
			fmt.Fprintf(&b, "  %s da soma (%s): UG %s %s — %s%s\n",
				strings.ToUpper(m.Direcao[:1])+m.Direcao[1:], m.Motivo, m.CodUG, m.NuContrato, fmtReais(m.VlConta), viz)
		}
		if outrosQt > 0 {
			fmt.Fprintf(&b, "  Outros abaixo de R$ 1 milhão: %d contrato(s), %s\n", outrosQt, fmtReais(outrosVl))
		}
		if len(grandes) == 0 && outrosQt == 0 {
			b.WriteString("  Nenhum contrato entrou ou saiu da soma por regra.\n")
		}
		fmt.Fprintf(&b, "  Mudaram por causa de um registro vizinho: %d\n", r.MudaramPorVizinho)
		fmt.Fprintf(&b, "  Correções a reconferir: %d\n", len(r.Reconferir))
		for i, rc := range r.Reconferir {
			if i >= 10 {
				fmt.Fprintf(&b, "    ... e mais %d (ver detalhes-reconferir.csv na pasta da execução)\n", len(r.Reconferir)-10)
				break
			}
			fmt.Fprintf(&b, "    UG %s %s (%s): antes %s -> depois %s\n",
				rc.CodUG, rc.NuContrato, rc.Tipo, fmtValor(rc.AntesVl), fmtValor(rc.DepoisVl))
		}
		if len(r.RenovacoesTotal) > 0 {
			b.WriteString("  Renovação com valor total (nunca corrigida sozinha):\n")
			for _, rn := range r.RenovacoesTotal {
				fmt.Fprintf(&b, "    UG %s %s: publicado %s, período novo pela ficha %s, docs: %s\n",
					rn.CodUG, rn.NuContrato, fmtValor(rn.VlPublicado), fmtValor(rn.VlPeriodo), rn.Docs)
			}
		}
		if len(r.Duvidas) > 0 {
			sort.Slice(r.Duvidas, func(i, j int) bool { return r.Duvidas[i].VlConta > r.Duvidas[j].VlConta })
			fmt.Fprintf(&b, "  Casos de dúvida (maior para menor): %d\n", len(r.Duvidas))
			for i, dv := range r.Duvidas {
				if i >= 10 {
					fmt.Fprintf(&b, "    ... e mais %d (ver detalhes-duvidas.csv na pasta da execução)\n", len(r.Duvidas)-10)
					break
				}
				fmt.Fprintf(&b, "    UG %s %s (%s): %s\n", dv.CodUG, dv.NuContrato, dv.Regra, fmtReais(dv.VlConta))
			}
		}
	}

	// UNIDADES SUCESSORAS (R54)
	if len(r.ParesUnidades) > 0 {
		b.WriteString("\nUNIDADES SUCESSORAS CANDIDATAS\n")
		fmt.Fprintf(&b, "  %d par(es), %d com 3 ou mais contratos em comum. Lista: %s\n",
			len(r.ParesUnidades), paresDecidir, filepath.Join(r.Pasta, "detalhes-unidades.csv"))
	}

	// CLASSIFICAÇÃO
	b.WriteString("\nCLASSIFICAÇÃO\n")
	if !r.ClassificacaoMedida {
		b.WriteString("  não medido\n")
	} else {
		fmt.Fprintf(&b, "  Sem código (SIGEF): %d novo(s) e %d que já estavam na base. Código sem ramo: %d\n",
			r.SemCodigoNovos, r.SemCodigoAntigos, r.CodigosSemRamo)
	}

	// EMPENHOS E PAGAMENTOS
	b.WriteString("\nEMPENHOS E PAGAMENTOS\n")
	if !r.DocsRecarregados {
		b.WriteString("  não medido (não recarregados nesta execução)\n")
	} else {
		fmt.Fprintf(&b, "  %s\n", r.DocsResumo)
		if r.DocsSemLigacaoQt > 0 {
			fmt.Fprintf(&b, "  Documentos sem ligação: %d (%s)\n", r.DocsSemLigacaoQt, fmtReais(r.DocsSemLigacaoVl))
		}
	}

	// TESTES
	if !r.TestesMedidos {
		b.WriteString("\nTESTES: não medido\n")
	} else {
		fmt.Fprintf(&b, "\nTESTES: %d modelos montados, %d testes sem erro\n", r.ModelosMontados, r.TestesPassaram)
	}
	return b.String()
}

// ColetarResumoBanco compara o banco de origem (antes) com o banco/esquema
// atualizado (depois, após dbt run + dbt test), preenchendo todos os campos
// reais sem ignorar nenhum erro de consulta e sem ler campos pessoais (R6).
func ColetarResumoBanco(ctx context.Context, connAntes, connDepois *pgx.Conn, schemaAntes, schemaDepois, schemaIntDepois string) (ResumoAtualizacao, error) {
	var r ResumoAtualizacao
	if schemaIntDepois == "" {
		schemaIntDepois = "intermediate"
	}

	// 1. Datas por sistema
	if err := connAntes.QueryRow(ctx, fmt.Sprintf(`SELECT to_char(dt_carga_sigef,'DD/MM/YYYY'), to_char(dt_carga_sicop,'DD/MM/YYYY') FROM %s.mart_corte`, schemaAntes)).
		Scan(&r.SigefAntes, &r.SicopAntes); err != nil {
		return r, fmt.Errorf("erro ao ler mart_corte (antes): %w", err)
	}
	var anoCorte int
	if err := connDepois.QueryRow(ctx, fmt.Sprintf(`SELECT to_char(dt_carga_sigef,'DD/MM/YYYY'), to_char(dt_carga_sicop,'DD/MM/YYYY'), ano_corte FROM %s.mart_corte`, schemaDepois)).
		Scan(&r.SigefDepois, &r.SicopDepois, &anoCorte); err != nil {
		return r, fmt.Errorf("erro ao ler mart_corte (depois): %w", err)
	}

	// 2. Fora do corte
	if err := connDepois.QueryRow(ctx, fmt.Sprintf(`
		SELECT
			count(*) FILTER (WHERE sistema_origem = 'SIGEF'),
			coalesce(sum(vl_conta) FILTER (WHERE sistema_origem = 'SIGEF'), 0)::float8,
			count(*) FILTER (WHERE sistema_origem = 'SICOP'),
			coalesce(sum(vl_conta) FILTER (WHERE sistema_origem = 'SICOP'), 0)::float8
		FROM %s.mart_contrato
		WHERE fl_conta_no_total AND fl_depois_do_corte
	`, schemaDepois)).Scan(&r.ForaCorteSigefQt, &r.ForaCorteSigefVl, &r.ForaCorteSicopQt, &r.ForaCorteSicopVl); err != nil {
		return r, fmt.Errorf("erro ao contar contratos fora do corte: %w", err)
	}

	// 3. Somas por ano e manchetes
	anosMap := map[int]*LinhaAnoResumo{}
	lerAnos := func(conn *pgx.Conn, schema string, depois bool) error {
		rows, err := conn.Query(ctx, fmt.Sprintf(`
			SELECT ano, sum(qt_contratos), coalesce(sum(vl_original), 0)::float8
			FROM %s.mart_ano WHERE tipo_instrumento <> 'ata' GROUP BY ano ORDER BY ano
		`, schema))
		if err != nil {
			return fmt.Errorf("erro ao ler mart_ano (%s): %w", schema, err)
		}
		defer rows.Close()
		for rows.Next() {
			var ano int
			var qt int64
			var vl float64
			if err := rows.Scan(&ano, &qt, &vl); err != nil {
				return err
			}
			item := anosMap[ano]
			if item == nil {
				item = &LinhaAnoResumo{Ano: ano, Fechado: ano < anoCorte}
				anosMap[ano] = item
			}
			if depois {
				item.DepoisQt, item.DepoisVl = qt, vl
				r.TotalDepoisQt += qt
				r.TotalDepoisVl += vl
			} else {
				item.AntesQt, item.AntesVl = qt, vl
				r.TotalAntesQt += qt
				r.TotalAntesVl += vl
			}
		}
		return rows.Err()
	}
	if err := lerAnos(connAntes, schemaAntes, false); err != nil {
		return r, err
	}
	if err := lerAnos(connDepois, schemaDepois, true); err != nil {
		return r, err
	}
	for _, item := range anosMap {
		r.SomasPorAno = append(r.SomasPorAno, *item)
	}
	sort.Slice(r.SomasPorAno, func(i, j int) bool { return r.SomasPorAno[i].Ano < r.SomasPorAno[j].Ano })

	var err error
	if r.MancheteAntes, err = lerManchete(ctx, connAntes, schemaAntes); err != nil {
		return r, err
	}
	if r.MancheteDepois, err = lerManchete(ctx, connDepois, schemaDepois); err != nil {
		return r, err
	}

	// 3b. Pago (na soma e em todos)
	var temPag bool
	if err := connDepois.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, schemaDepois+".mart_contrato_pagamento").Scan(&temPag); err != nil {
		return r, err
	}
	if temPag {
		if err := connDepois.QueryRow(ctx, fmt.Sprintf(`
			SELECT
				coalesce(sum(p.vl_pago) FILTER (WHERE c.fl_conta_no_total AND NOT c.fl_depois_do_corte), 0)::float8,
				coalesce(sum(p.vl_pago), 0)::float8
			FROM %s.mart_contrato_pagamento p
			LEFT JOIN %s.mart_contrato c
			  ON c.cod_unidade_gestora = p.cod_unidade_gestora
			 AND c.nu_contrato = p.nu_contrato
		`, schemaDepois, schemaDepois)).Scan(&r.PagoSomaDepois, &r.PagoTodosDepois); err != nil {
			return r, fmt.Errorf("erro ao ler pago em %s.mart_contrato_pagamento: %w", schemaDepois, err)
		}
		r.PagoMedido = true
	}

	// 4. Regras: compara mart_contrato (antes vs depois) para ver quem entrou/saiu e quem mudou por vizinho
	if err := coletarMudancasRegras(ctx, connAntes, connDepois, schemaAntes, schemaDepois, &r); err != nil {
		return r, err
	}
	r.RegrasMedido = true

	// 5. Reconferir (intermediate.int_reconferir)
	var temRec bool
	if err := connDepois.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, schemaIntDepois+".int_reconferir").Scan(&temRec); err != nil {
		return r, err
	}
	if temRec {
		recRows, err := connDepois.Query(ctx, fmt.Sprintf(`
			SELECT cod_unidade_gestora, nu_contrato, tipo,
			       coalesce(vl_original_conferido, 0)::float8,
			       coalesce(vl_original_publicado, 0)::float8,
			       coalesce(fl_mudou_ano, false)
			FROM %s.int_reconferir
			ORDER BY abs(coalesce(vl_original_publicado, 0) - coalesce(vl_original_conferido, 0)) DESC, cod_unidade_gestora, nu_contrato
		`, schemaIntDepois))
		if err != nil {
			return r, fmt.Errorf("erro ao ler int_reconferir: %w", err)
		}
		defer recRows.Close()
		for recRows.Next() {
			var it ReconferirItem
			if err := recRows.Scan(&it.CodUG, &it.NuContrato, &it.Tipo, &it.AntesVl, &it.DepoisVl, &it.MudouAno); err != nil {
				return r, err
			}
			r.Reconferir = append(r.Reconferir, it)
		}
		if err := recRows.Err(); err != nil {
			return r, err
		}
	}

	// 6. Dúvidas (int_contratos_mudanca_unidade caso='duvida')
	var temMud bool
	if err := connDepois.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, schemaIntDepois+".int_contratos_mudanca_unidade").Scan(&temMud); err != nil {
		return r, err
	}
	if temMud {
		duvRows, err := connDepois.Query(ctx, fmt.Sprintf(`
			SELECT m.cod_unidade_origem, m.nu_contrato_origem, 'mudanca_unidade',
			       coalesce(c.vl_conta, 0)::float8
			FROM %s.int_contratos_mudanca_unidade m
			LEFT JOIN %s.mart_contrato c
			  ON c.cod_unidade_gestora = m.cod_unidade_origem AND c.nu_contrato = m.nu_contrato_origem
			WHERE m.caso = 'duvida'
			ORDER BY coalesce(c.vl_conta, 0) DESC, m.cod_unidade_origem, m.nu_contrato_origem
		`, schemaIntDepois, schemaDepois))
		if err != nil {
			return r, fmt.Errorf("erro ao ler dúvidas: %w", err)
		}
		defer duvRows.Close()
		for duvRows.Next() {
			var dv DuvidaItem
			if err := duvRows.Scan(&dv.CodUG, &dv.NuContrato, &dv.Regra, &dv.VlConta); err != nil {
				return r, err
			}
			r.Duvidas = append(r.Duvidas, dv)
		}
		if err := duvRows.Err(); err != nil {
			return r, err
		}
	}

	// 7. Cadastros tardios novos (inclusão > 28/12/2026) sem data de alteração para conferir (Item 1.4)
	if err := connDepois.QueryRow(ctx, fmt.Sprintf(`
		SELECT count(*)
		FROM %s.mart_contrato c
		WHERE c.sistema_origem = 'SIGEF'
		  AND c.fl_conta_no_total
		  AND c.vl_original >= 1000000
		  AND c.dt_inclusao > date '2026-12-28'
		  AND (c.dt_inclusao - c.dt_assinatura) >= 540
		  AND c.vl_atual <> c.vl_original
		  AND NOT EXISTS (
		      SELECT 1 FROM %s.mart_contrato_cadastro_tardio t
		      WHERE t.cod_unidade_gestora = c.cod_unidade_gestora AND t.nu_contrato = c.nu_contrato
		  )
	`, schemaDepois, schemaDepois)).Scan(&r.TardioSemAltData); err != nil {
		return r, fmt.Errorf("erro ao contar cadastros tardios novos sem data de alteração: %w", err)
	}

	// 8. Classificação (contratos do SIGEF sem código e códigos sem ramo)
	semRows, err := connDepois.Query(ctx, fmt.Sprintf(`
		SELECT cod_unidade_gestora || '|' || nu_contrato
		FROM %s.mart_contrato
		WHERE sistema_origem = 'SIGEF' AND fl_conta_no_total AND coalesce(cod_classificacao, '') = ''
	`, schemaDepois))
	if err != nil {
		return r, fmt.Errorf("erro ao listar contratos sem código: %w", err)
	}
	semCodigo, err := pgx.CollectRows(semRows, pgx.RowTo[string])
	if err != nil {
		return r, fmt.Errorf("erro ao listar contratos sem código: %w", err)
	}
	if err := connAntes.QueryRow(ctx, fmt.Sprintf(`
		SELECT count(*) FROM %s.mart_contrato
		WHERE cod_unidade_gestora || '|' || nu_contrato = ANY($1)
	`, schemaAntes), semCodigo).Scan(&r.SemCodigoAntigos); err != nil {
		return r, fmt.Errorf("erro ao separar contratos sem código: %w", err)
	}
	r.SemCodigoNovos = int64(len(semCodigo)) - r.SemCodigoAntigos
	var temRawClass bool
	if err := connDepois.QueryRow(ctx, `SELECT to_regclass('raw.contratos_classificacao') IS NOT NULL`).Scan(&temRawClass); err != nil {
		return r, err
	}
	if temRawClass {
		if err := connDepois.QueryRow(ctx, `
			SELECT count(DISTINCT rc.cod_classificacao)
			FROM raw.contratos_classificacao rc
			WHERE coalesce(rc.cod_classificacao, '') <> ''
			  AND NOT EXISTS (
			      SELECT 1 FROM staging.stg_classificacao_ramo sr WHERE sr.cod_classificacao = rc.cod_classificacao
			  )
		`).Scan(&r.CodigosSemRamo); err != nil {
			return r, fmt.Errorf("erro ao contar códigos sem ramo: %w", err)
		}
	}
	r.ClassificacaoMedida = true

	// 9. Destaques sem conferência (R56)
	dRows, err := connDepois.Query(ctx, fmt.Sprintf(`
		SELECT tipo_destaque, chave, coalesce(vl_diferenca, vl_original, 0)::float8, fonte_conferencia IS NULL
		FROM %s.mart_home WHERE bloco = 'destaque' ORDER BY ordem
	`, schemaDepois))
	if err != nil {
		return r, fmt.Errorf("erro ao ler destaques de mart_home: %w", err)
	}
	defer dRows.Close()
	for dRows.Next() {
		var dc DestaqueCandidato
		if err := dRows.Scan(&dc.Tipo, &dc.Chave, &dc.Valor, &dc.FaltaConf); err != nil {
			return r, err
		}
		if dc.FaltaConf {
			r.DestaquesNovos = append(r.DestaquesNovos, dc)
		}
	}
	if err := dRows.Err(); err != nil {
		return r, err
	}

	// 10. Pares candidatos de unidades sucessoras (R54)
	pares, err := DetectarUnidadesSucessorasCandidatas(ctx, connDepois, schemaDepois)
	if err != nil {
		return r, err
	}
	r.ParesUnidades = pares

	return r, nil
}

func lerManchete(ctx context.Context, conn *pgx.Conn, schema string) (string, error) {
	var ano int
	var qt int64
	var vl, vlAnt float64
	err := conn.QueryRow(ctx, fmt.Sprintf(`
		SELECT c.ano_corte, coalesce(h.qt_contratos, 0), coalesce(h.vl_original, 0)::float8, coalesce(h.vl_ano_anterior, 0)::float8
		FROM %s.mart_corte c
		LEFT JOIN %s.mart_home h ON h.bloco = 'total' AND h.ordem = 1
	`, schema, schema)).Scan(&ano, &qt, &vl, &vlAnt)
	if err != nil {
		return "", fmt.Errorf("erro ao ler manchete (%s): %w", schema, err)
	}
	if vlAnt > 0 {
		pct := math.Round(math.Abs(vl/vlAnt-1) * 100)
		dir := "a mais"
		if vl < vlAnt {
			dir = "a menos"
		}
		return fmt.Sprintf("%d: %d contratos, %s (%.0f%% %s que em %d)", ano, qt, fmtReais(vl), pct, dir, ano-1), nil
	}
	return fmt.Sprintf("%d: %d contratos, %s", ano, qt, fmtReais(vl)), nil
}

type estadoContrato struct {
	conta  bool
	motivo string
	vl     float64
	rawH   string
}

func coletarMudancasRegras(ctx context.Context, connAntes, connDepois *pgx.Conn, schemaAntes, schemaDepois string, r *ResumoAtualizacao) error {
	lerEstado := func(conn *pgx.Conn, schema string) (map[string]estadoContrato, error) {
		rows, err := conn.Query(ctx, fmt.Sprintf(`
			SELECT c.cod_unidade_gestora || '|' || c.nu_contrato,
			       (c.fl_conta_no_total AND NOT c.fl_depois_do_corte),
			       coalesce(c.motivo_fora, CASE WHEN c.fl_depois_do_corte THEN 'depois_do_corte' ELSE '' END),
			       coalesce(c.vl_conta, 0)::float8,
			       md5(coalesce(c.vl_original::text,'') || '|' || coalesce(c.vl_atual::text,'') || '|' || coalesce(c.ds_situacao,'') || '|' || coalesce(c.dt_assinatura::text,'') || '|' || coalesce(c.dt_fim::text,''))
			FROM %s.mart_contrato c
		`, schema))
		if err != nil {
			return nil, fmt.Errorf("erro ao ler estado dos contratos (%s): %w", schema, err)
		}
		defer rows.Close()
		m := make(map[string]estadoContrato, 90000)
		for rows.Next() {
			var k string
			var e estadoContrato
			if err := rows.Scan(&k, &e.conta, &e.motivo, &e.vl, &e.rawH); err != nil {
				return nil, err
			}
			m[k] = e
		}
		return m, rows.Err()
	}

	antes, err := lerEstado(connAntes, schemaAntes)
	if err != nil {
		return err
	}
	depois, err := lerEstado(connDepois, schemaDepois)
	if err != nil {
		return err
	}

	for k, d := range depois {
		a, existia := antes[k]
		if !existia {
			continue
		}
		if a.conta == d.conta {
			continue
		}
		parts := strings.SplitN(k, "|", 2)
		dir := "entrou"
		motivo := a.motivo
		vl := d.vl
		if a.conta && !d.conta {
			dir = "saiu"
			motivo = d.motivo
			vl = a.vl
		}
		if motivo == "" {
			motivo = "regra"
		}
		viz := a.rawH == d.rawH
		if viz {
			r.MudaramPorVizinho++
		}
		r.MudancasRegras = append(r.MudancasRegras, MudancaRegraItem{
			CodUG:      parts[0],
			NuContrato: parts[1],
			Direcao:    dir,
			Motivo:     motivo,
			VlConta:    vl,
			PorVizinho: viz,
		})
	}
	return nil
}

// SalvarDetalhesResumo grava resumo.txt e os CSVs detalhados sem PII na pasta da execução (Item 1.2).
func SalvarDetalhesResumo(pasta string, r ResumoAtualizacao) error {
	if err := os.WriteFile(filepath.Join(pasta, "resumo.txt"), []byte(FormatarResumo(r)), 0o600); err != nil {
		return err
	}
	escreverCSV := func(nome string, header []string, linhas [][]string) error {
		f, err := os.OpenFile(filepath.Join(pasta, nome), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return err
		}
		defer f.Close()
		w := csv.NewWriter(f)
		w.Comma = ';'
		if err := w.Write(header); err != nil {
			return err
		}
		for _, l := range linhas {
			if err := w.Write(l); err != nil {
				return err
			}
		}
		w.Flush()
		return w.Error()
	}

	var linOrig [][]string
	for _, o := range r.OriginaisTrocados {
		linOrig = append(linOrig, []string{o.CodUG, o.CodGestao, o.NuContrato, fmt.Sprintf("%.2f", o.VlMantido), fmt.Sprintf("%.2f", o.VlNovo), strconv.FormatBool(o.NaSoma), o.NotaFicha})
	}
	if err := escreverCSV("detalhes-originais.csv", []string{"cod_ug", "cod_gestao", "nu_contrato", "vl_mantido", "vl_publicado", "na_soma", "nota_ficha"}, linOrig); err != nil {
		return err
	}

	var linReg [][]string
	for _, m := range r.MudancasRegras {
		linReg = append(linReg, []string{m.CodUG, m.NuContrato, m.Direcao, m.Motivo, fmt.Sprintf("%.2f", m.VlConta), strconv.FormatBool(m.PorVizinho)})
	}
	if err := escreverCSV("detalhes-regras.csv", []string{"cod_ug", "nu_contrato", "direcao", "motivo", "vl_conta", "por_vizinho"}, linReg); err != nil {
		return err
	}

	var linRec [][]string
	for _, rc := range r.Reconferir {
		linRec = append(linRec, []string{rc.CodUG, rc.NuContrato, rc.Tipo, fmt.Sprintf("%.2f", rc.AntesVl), fmt.Sprintf("%.2f", rc.DepoisVl), strconv.FormatBool(rc.MudouAno)})
	}
	if err := escreverCSV("detalhes-reconferir.csv", []string{"cod_ug", "nu_contrato", "tipo", "vl_antes", "vl_depois", "mudou_ano"}, linRec); err != nil {
		return err
	}

	var linUni [][]string
	for _, p := range r.ParesUnidades {
		acao := "informativo"
		if p.QtContratos >= 3 {
			acao = "decidir"
		}
		linUni = append(linUni, []string{p.CodOrigem, p.CodDestino, strconv.Itoa(p.QtContratos), p.Sinal, acao})
	}
	if err := escreverCSV("detalhes-unidades.csv", []string{"cod_ug_origem", "cod_ug_destino", "qt_contratos", "sinal", "acao"}, linUni); err != nil {
		return err
	}

	var linDuv [][]string
	for _, dv := range r.Duvidas {
		linDuv = append(linDuv, []string{dv.CodUG, dv.NuContrato, dv.Regra, fmt.Sprintf("%.2f", dv.VlConta)})
	}
	return escreverCSV("detalhes-duvidas.csv", []string{"cod_ug", "nu_contrato", "regra", "vl_conta"}, linDuv)
}

func fmtValor(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := fmt.Sprintf("%.2f", v)
	parts := strings.Split(s, ".")
	intPart := parts[0]
	var out []byte
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(c))
	}
	res := string(out) + "," + parts[1]
	if neg {
		return "-" + res
	}
	return res
}

func fmtValorSinal(v float64) string {
	if v > 0 {
		return "+" + fmtValor(v)
	}
	return fmtValor(v)
}

func fmtReais(v float64) string {
	return "R$ " + fmtValor(v)
}

func fmtReaisSinal(v float64) string {
	if v < 0 {
		return "-R$ " + fmtValor(-v)
	}
	if v > 0 {
		return "+R$ " + fmtValor(v)
	}
	return "R$ 0,00"
}
