package mensal

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

// ResumoAtualizacao reúne todos os números comparados entre o estado anterior e
// a cópia local após dbt run + dbt test (R36 a R39, R52 a R56).
// Nunca armazena nome de fornecedor, CPF, objeto, histórico ou observação (R6).
type ResumoAtualizacao struct {
	DataReferencia string
	ColunasExtras  []string

	SigefAntes, SigefDepois string
	SicopAntes, SicopDepois string
	ForaCorteSigefQt        int64
	ForaCorteSigefVl        float64
	ForaCorteSicopQt        int64
	ForaCorteSicopVl        float64

	SigefNovos, SigefAlterados, SigefAusentes int64
	SicopNovos, SicopAlterados, SicopAusentes int64
	SicopVeioVazio                            bool
	SigefVeioVazio                            bool

	OriginaisTrocados  []OriginalResumo
	DiffOriginalTotal  float64
	DiffOriginalSoma   float64
	VoltaramOriginal   int64
	MudancasDatas      sink.MudancasDatas
	OutraGestao        []sink.OutraGestao

	SomasPorAno        []LinhaAnoResumo
	TotalAntesQt       int64
	TotalAntesVl       float64
	TotalDepoisQt      int64
	TotalDepoisVl      float64
	MancheteAntes      string
	MancheteDepois     string

	MudancasRegras     []MudancaRegraItem
	MudaramPorVizinho  int64
	Reconferir         []ReconferirItem
	RenovacoesTotal    []RenovacaoTotalItem
	Duvidas            []DuvidaItem

	DestaquesNovos     []DestaqueCandidato
	ParesUnidades      []ParUnidadeCandidato

	SemCodigoNovos     int64
	CodigosSemRamo     int64
	DocsRecarregados   bool
	DocsResumo         string
	ModelosMontados    int
	TestesPassaram     int
}

type OriginalResumo struct {
	CodUG      string
	CodGestao  string
	NuContrato string
	VlMantido  float64
	VlNovo     float64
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
	CodUG       string
	NuContrato  string
	Direcao     string // "saiu" ou "entrou"
	Motivo      string
	VlConta     float64
	PorVizinho  bool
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
	CodUG      string
	NuContrato string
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
	Tipo       string
	Chave      string
	Valor      float64
	FaltaConf  bool
}

type ParUnidadeCandidato struct {
	CodOrigem   string
	CodDestino  string
	QtContratos int
	Sinal       string
}

// FormatarResumo gera o texto em português simples pronto para tela e arquivo (R37-R39).
func FormatarResumo(r ResumoAtualizacao) string {
	var b strings.Builder

	fmt.Fprintf(&b, "ATUALIZAÇÃO DE %s                    nada foi gravado ainda\n\n", r.DataReferencia)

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
	for _, d := range r.DestaquesNovos {
		if d.FaltaConf {
			alertas = append(alertas, fmt.Sprintf("  Novo destaque sem conferência (%s): %s (%s).", d.Tipo, d.Chave, fmtReais(d.Valor)))
		}
	}
	for _, p := range r.ParesUnidades {
		if p.QtContratos >= 3 {
			alertas = append(alertas, fmt.Sprintf("  Par candidato de unidades sucessoras: %s -> %s (%d contratos em comum; pede decisão).", p.CodOrigem, p.CodDestino, p.QtContratos))
		}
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
	fmt.Fprintf(&b, "  SIGEF                     %6d  %10d   %10d\n", r.SigefNovos, r.SigefAlterados, r.SigefAusentes)
	if r.SicopVeioVazio {
		fmt.Fprintf(&b, "  SICOP                          0           0        todos\n")
	} else {
		fmt.Fprintf(&b, "  SICOP                     %6d  %10d   %10d\n", r.SicopNovos, r.SicopAlterados, r.SicopAusentes)
	}

	// VALOR ORIGINAL TROCADO
	b.WriteString("\nVALOR ORIGINAL TROCADO PELA FONTE\n")
	fmt.Fprintf(&b, "  %d contrato(s), %s no total, %s nas somas do site\n",
		len(r.OriginaisTrocados), fmtReaisSinal(r.DiffOriginalTotal), fmtReaisSinal(r.DiffOriginalSoma))
	for i, o := range r.OriginaisTrocados {
		if i >= 15 {
			fmt.Fprintf(&b, "  ... e mais %d contrato(s) (ver arquivo na pasta da execução)\n", len(r.OriginaisTrocados)-15)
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
	for _, a := range r.SomasPorAno {
		diff := a.DepoisVl - a.AntesVl
		if a.AntesQt == a.DepoisQt && math.Abs(diff) < 0.005 {
			continue
		}
		fmt.Fprintf(&b, "  %d           %5d  %16s   %5d  %16s  %14s\n",
			a.Ano, a.AntesQt, fmtValor(a.AntesVl), a.DepoisQt, fmtValor(a.DepoisVl), fmtValorSinal(diff))
	}
	fmt.Fprintf(&b, "  Total         %5d  %16s   %5d  %16s  %14s\n",
		r.TotalAntesQt, fmtValor(r.TotalAntesVl), r.TotalDepoisQt, fmtValor(r.TotalDepoisVl),
		fmtValorSinal(r.TotalDepoisVl-r.TotalAntesVl))
	if r.MancheteDepois != "" && r.MancheteDepois != r.MancheteAntes {
		fmt.Fprintf(&b, "  Manchete antes:  %s\n", r.MancheteAntes)
		fmt.Fprintf(&b, "  Manchete depois: %s\n", r.MancheteDepois)
	}

	// REGRAS (R39, R52, R53)
	b.WriteString("\nREGRAS\n")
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
		fmt.Fprintf(&b, "  %s da soma (%s): UG %s %s — %s\n",
			strings.ToUpper(m.Direcao[:1])+m.Direcao[1:], m.Motivo, m.CodUG, m.NuContrato, fmtReais(m.VlConta))
	}
	if outrosQt > 0 {
		fmt.Fprintf(&b, "  Outros abaixo de R$ 1 milhão: %d contrato(s), %s\n", outrosQt, fmtReais(outrosVl))
	}
	fmt.Fprintf(&b, "  Mudaram por causa de um registro vizinho: %d\n", r.MudaramPorVizinho)
	fmt.Fprintf(&b, "  Correções a reconferir: %d\n", len(r.Reconferir))
	for i, rc := range r.Reconferir {
		if i >= 10 {
			fmt.Fprintf(&b, "    ... e mais %d (ver arquivo na pasta da execução)\n", len(r.Reconferir)-10)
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
				break
			}
			fmt.Fprintf(&b, "    UG %s %s (%s): %s\n", dv.CodUG, dv.NuContrato, dv.Regra, fmtReais(dv.VlConta))
		}
	}

	// UNIDADES SUCESSORAS (R54)
	if len(r.ParesUnidades) > 0 {
		b.WriteString("\nUNIDADES SUCESSORAS CANDIDATAS\n")
		for _, p := range r.ParesUnidades {
			acao := "informativo"
			if p.QtContratos >= 3 {
				acao = "decidir (sim/não/depois)"
			}
			fmt.Fprintf(&b, "  %s -> %s: %d contrato(s) em comum (%s) [%s]\n",
				p.CodOrigem, p.CodDestino, p.QtContratos, p.Sinal, acao)
		}
	}

	// CLASSIFICAÇÃO, EMPENHOS/PAGAMENTOS, TESTES
	b.WriteString("\nCLASSIFICAÇÃO\n")
	fmt.Fprintf(&b, "  Sem código: %d contrato(s). Código sem ramo: %d\n", r.SemCodigoNovos, r.CodigosSemRamo)

	b.WriteString("\nEMPENHOS E PAGAMENTOS\n")
	if !r.DocsRecarregados {
		b.WriteString("  Não recarregados nesta execução\n")
	} else {
		fmt.Fprintf(&b, "  %s\n", r.DocsResumo)
	}

	fmt.Fprintf(&b, "\nTESTES: %d tabelas montadas, %d testes sem erro\n", r.ModelosMontados, r.TestesPassaram)
	return b.String()
}

// ColetarResumoBanco consulta os bancos antes (schema marts) e depois (schema marts_novo ou banco copia)
// e preenche o ResumoAtualizacao sem ler campos pessoais (R6).
func ColetarResumoBanco(ctx context.Context, connAntes, connDepois *pgx.Conn, schemaAntes, schemaDepois string) (ResumoAtualizacao, error) {
	var r ResumoAtualizacao
	// Datas
	_ = connAntes.QueryRow(ctx, fmt.Sprintf(`SELECT to_char(dt_carga_sigef,'DD/MM/YYYY'), to_char(dt_carga_sicop,'DD/MM/YYYY') FROM %s.mart_corte`, schemaAntes)).
		Scan(&r.SigefAntes, &r.SicopAntes)
	_ = connDepois.QueryRow(ctx, fmt.Sprintf(`SELECT to_char(dt_carga_sigef,'DD/MM/YYYY'), to_char(dt_carga_sicop,'DD/MM/YYYY') FROM %s.mart_corte`, schemaDepois)).
		Scan(&r.SigefDepois, &r.SicopDepois)

	// Fora do corte
	_ = connDepois.QueryRow(ctx, fmt.Sprintf(`
		SELECT
			count(*) FILTER (WHERE sistema_origem = 'SIGEF'),
			coalesce(sum(vl_conta) FILTER (WHERE sistema_origem = 'SIGEF'), 0)::float8,
			count(*) FILTER (WHERE sistema_origem = 'SICOP'),
			coalesce(sum(vl_conta) FILTER (WHERE sistema_origem = 'SICOP'), 0)::float8
		FROM %s.mart_contrato
		WHERE fl_conta_no_total AND fl_depois_do_corte
	`, schemaDepois)).Scan(&r.ForaCorteSigefQt, &r.ForaCorteSigefVl, &r.ForaCorteSicopQt, &r.ForaCorteSicopVl)

	// Somas por ano
	anosMap := map[int]*LinhaAnoResumo{}
	var anoCorte int
	_ = connDepois.QueryRow(ctx, fmt.Sprintf(`SELECT ano_corte FROM %s.mart_corte`, schemaDepois)).Scan(&anoCorte)

	lerAnos := func(conn *pgx.Conn, schema string, depois bool) error {
		rows, err := conn.Query(ctx, fmt.Sprintf(`
			SELECT ano, sum(qt_contratos), coalesce(sum(vl_original), 0)::float8
			FROM %s.mart_ano WHERE tipo_instrumento <> 'ata' GROUP BY ano ORDER BY ano
		`, schema))
		if err != nil {
			return err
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

	// Destaques sem conferência (R56)
	dRows, err := connDepois.Query(ctx, fmt.Sprintf(`
		SELECT tipo_destaque, chave, coalesce(vl_diferenca, vl_original, 0)::float8, fonte_conferencia IS NULL
		FROM %s.mart_home WHERE bloco = 'destaque' ORDER BY ordem
	`, schemaDepois))
	if err == nil {
		defer dRows.Close()
		for dRows.Next() {
			var dc DestaqueCandidato
			if dRows.Scan(&dc.Tipo, &dc.Chave, &dc.Valor, &dc.FaltaConf) == nil && dc.FaltaConf {
				r.DestaquesNovos = append(r.DestaquesNovos, dc)
			}
		}
	}

	// Pares candidatos de unidades sucessoras (R54)
	if pares, err := DetectarUnidadesSucessorasCandidatas(ctx, connDepois, schemaDepois); err == nil {
		r.ParesUnidades = pares
	}

	return r, nil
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
