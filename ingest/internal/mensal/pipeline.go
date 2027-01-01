package mensal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

// ImpressaoDigitalBanco identifica o estado exato de um banco antes do aplicar,
// para impedir aplicar sobre uma produção que mudou desde o preparar (Item 1.1).
// Inclui raw.contratos, classificação, documentos e todas as tabelas de control.
type ImpressaoDigitalBanco struct {
	RawContratosQt   int64             `json:"raw_contratos_qt"`
	RawContratosHash string            `json:"raw_contratos_hash"`
	CargaSigef       string            `json:"carga_sigef"`
	CargaSicop       string            `json:"carga_sicop"`
	Tabelas          map[string]string `json:"tabelas,omitempty"`
}

// Igual compara duas impressões digitais incluindo todas as tabelas raw e control.
func (a ImpressaoDigitalBanco) Igual(b ImpressaoDigitalBanco) bool {
	if a.RawContratosQt != b.RawContratosQt ||
		a.RawContratosHash != b.RawContratosHash ||
		a.CargaSigef != b.CargaSigef ||
		a.CargaSicop != b.CargaSicop ||
		len(a.Tabelas) != len(b.Tabelas) {
		return false
	}
	for k, v := range a.Tabelas {
		if b.Tabelas[k] != v {
			return false
		}
	}
	return true
}

// ManifestoPreparar conecta preparar -> aplicar pelos mesmos arquivos e hashes (Item 1.1).
type ManifestoPreparar struct {
	ExecucaoID          string                         `json:"execucao_id"`
	DataDownload        string                         `json:"data_download"`
	PeriodoAte          string                         `json:"periodo_ate"`
	Encoding            string                         `json:"encoding"`
	CSVContratos        string                         `json:"csv_contratos"`
	CSVContratosSHA256  string                         `json:"csv_contratos_sha256"`
	ClassificacaoDir    string                         `json:"classificacao_dir,omitempty"`
	DocsManifesto       string                         `json:"docs_manifesto,omitempty"`
	DocsManifestoSHA    string                         `json:"docs_manifesto_sha256,omitempty"`
	OrigemFingerprint   ImpressaoDigitalBanco          `json:"origem_fingerprint"`
	EsperadoTotalQt     int64                          `json:"esperado_total_qt"`
	EsperadoTotalVl     float64                        `json:"esperado_total_vl"`
	EsperadoPorAno      []LinhaAnoResumo               `json:"esperado_por_ano"`
	EsperadoPagoSoma    float64                        `json:"esperado_pago_soma,omitempty"`
	EsperadoPagoTodos   float64                        `json:"esperado_pago_todos,omitempty"`
	EsperadoPagoMedido  bool                           `json:"esperado_pago_medido,omitempty"`
	EsperadoManchete    string                         `json:"esperado_manchete,omitempty"`
	EsperadoDataSigef   string                         `json:"esperado_data_sigef,omitempty"`
	EsperadoDataSicop   string                         `json:"esperado_data_sicop,omitempty"`
	ConferenciasAceitas []sink.ConferenciaAceita       `json:"conferencias_aceitas,omitempty"`
	DecisoesUnidades    []sink.DecisaoUnidadeSucessora `json:"decisoes_unidades,omitempty"`
}

// CalcularImpressaoDigital gera a impressão digital do banco cobrindo
// raw.* (contratos, classificação, documentos) e control.* (metadados,
// histórico de valor original, conferências aceitas e decisões de unidades).
func CalcularImpressaoDigital(ctx context.Context, conn *pgx.Conn) (ImpressaoDigitalBanco, error) {
	fp := ImpressaoDigitalBanco{
		Tabelas: map[string]string{},
	}
	h, n, err := HashTabela(ctx, conn, "raw", "contratos")
	if err != nil {
		return fp, fmt.Errorf("erro ao calcular hash de raw.contratos: %w", err)
	}
	fp.RawContratosQt = n
	fp.RawContratosHash = h
	fp.Tabelas["raw.contratos"] = fmt.Sprintf("%d:%s", n, h)

	for _, sch := range []string{"raw", "control"} {
		rows, err := conn.Query(ctx, `
			SELECT table_name
			FROM information_schema.tables
			WHERE table_schema = $1 AND table_type = 'BASE TABLE'
			ORDER BY table_name
		`, sch)
		if err != nil {
			return fp, fmt.Errorf("erro ao listar tabelas de %s para impressão digital: %w", sch, err)
		}
		var nomes []string
		for rows.Next() {
			var nome string
			if err := rows.Scan(&nome); err != nil {
				rows.Close()
				return fp, err
			}
			nomes = append(nomes, nome)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fp, err
		}
		for _, tbl := range nomes {
			if sch == "raw" && tbl == "contratos" {
				continue
			}
			if sch == "control" && tbl == "execucao_atualizacao" {
				continue
			}
			th, tn, err := HashTabela(ctx, conn, sch, tbl)
			if err != nil {
				return fp, fmt.Errorf("erro ao calcular hash de %s.%s: %w", sch, tbl, err)
			}
			fp.Tabelas[sch+"."+tbl] = fmt.Sprintf("%d:%s", tn, th)
		}
	}

	var temMeta bool
	if err := conn.QueryRow(ctx, `SELECT to_regclass('control.pipeline_metadata') IS NOT NULL`).Scan(&temMeta); err != nil {
		return fp, err
	}
	if temMeta {
		_ = conn.QueryRow(ctx, `SELECT coalesce(valor, '') FROM control.pipeline_metadata WHERE chave = 'carga_sigef'`).Scan(&fp.CargaSigef)
		_ = conn.QueryRow(ctx, `SELECT coalesce(valor, '') FROM control.pipeline_metadata WHERE chave = 'carga_sicop'`).Scan(&fp.CargaSicop)
	}
	return fp, nil
}

// SalvarManifestoPreparar grava manifesto-preparar.json de forma atômica.
func SalvarManifestoPreparar(pasta string, m ManifestoPreparar) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(pasta, "manifesto-preparar.json.tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(pasta, "manifesto-preparar.json"))
}

// CarregarManifestoPreparar lê manifesto-preparar.json da pasta da execução.
func CarregarManifestoPreparar(pasta string) (ManifestoPreparar, error) {
	var m ManifestoPreparar
	b, err := os.ReadFile(filepath.Join(pasta, "manifesto-preparar.json"))
	if err != nil {
		return m, fmt.Errorf("erro ao ler manifesto-preparar.json: %w", err)
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, fmt.Errorf("manifesto-preparar.json inválido: %w", err)
	}
	return m, nil
}

// ResultadoDBT guarda a contagem real extraída da saída do dbt run / dbt test.
type ResultadoDBT struct {
	Pass  int
	Warn  int
	Error int
	Dur   time.Duration
}

var reDBTDone = regexp.MustCompile(`Done\.\s+PASS=(\d+)\s+WARN=(\d+)\s+ERROR=(\d+)`)

// ComandoDBT é o comando configurável do dbt e o banco em que ele deve gravar.
type ComandoDBT struct {
	Comando string
	Alvo    string // AlvoLocal ou AlvoProducao
	Banco   sink.PostgresConfig
}

// ExecutarDBT invoca o comando configurável do dbt (processo local ou Job do infra)
// passando DBT_ALVO, DBT_DB, DBT_SCHEMA_SUFFIX e DBT_ACAO ("run" ou "test"), grava o
// log na pasta da execução e extrai PASS/WARN/ERROR reais (Item 1.1 e 1.2). As
// variáveis POSTGRES_* que o dbt lê são sempre as do banco deste passo: no preparar,
// as do ambiente seriam as do destino.
func ExecutarDBT(ctx context.Context, dbt ComandoDBT, schemaSuffix, acao, logPath string) (ResultadoDBT, error) {
	var res ResultadoDBT
	if strings.TrimSpace(dbt.Comando) == "" {
		return res, errors.New("comando do dbt não configurado (informe --dbt-cmd ou ATUALIZACAO_DBT_CMD)")
	}
	t0 := time.Now()
	cmd := exec.CommandContext(ctx, "sh", "-c", dbt.Comando)
	cmd.Env = append(os.Environ(),
		"POSTGRES_HOST="+dbt.Banco.Host,
		"POSTGRES_PORT="+dbt.Banco.Port,
		"POSTGRES_USER="+dbt.Banco.User,
		"POSTGRES_PASSWORD="+dbt.Banco.Password,
		"POSTGRES_DB="+dbt.Banco.DBName,
		"DBT_ALVO="+dbt.Alvo,
		"DBT_DB="+dbt.Banco.DBName,
		"DBT_SCHEMA_SUFFIX="+schemaSuffix,
		"DBT_ACAO="+acao,
	)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	runErr := cmd.Run()
	res.Dur = time.Since(t0)

	if logPath != "" {
		_ = os.WriteFile(logPath, out.Bytes(), 0o600)
	}
	if m := reDBTDone.FindStringSubmatch(out.String()); len(m) == 4 {
		res.Pass, _ = strconv.Atoi(m[1])
		res.Warn, _ = strconv.Atoi(m[2])
		res.Error, _ = strconv.Atoi(m[3])
	}
	if runErr != nil {
		return res, fmt.Errorf("dbt %s falhou (erro=%v; detalhes em %s)", acao, runErr, logPath)
	}
	if res.Error > 0 {
		return res, fmt.Errorf("dbt %s terminou com %d erro(s) (detalhes em %s)", acao, res.Error, logPath)
	}
	return res, nil
}

// CompararTotaisComResumo verifica no centavo se schemaNovo.mart_ano (total e
// ano a ano) e o pago em schemaNovo.mart_contrato_pagamento batem com o resumo
// aprovado no preparar (R42, Item 1.1).
func CompararTotaisComResumo(ctx context.Context, conn *pgx.Conn, schemaNovo string, m ManifestoPreparar) error {
	var qt int64
	var vl float64
	if err := conn.QueryRow(ctx, fmt.Sprintf(`
		SELECT coalesce(sum(qt_contratos), 0)::bigint, coalesce(sum(vl_original), 0)::float8
		FROM %s.mart_ano WHERE tipo_instrumento <> 'ata'
	`, schemaNovo)).Scan(&qt, &vl); err != nil {
		return fmt.Errorf("erro ao ler totais de %s.mart_ano: %w", schemaNovo, err)
	}
	if qt != m.EsperadoTotalQt || math.Abs(vl-m.EsperadoTotalVl) >= 0.005 {
		return fmt.Errorf("totais de %s divergem do resumo: obtido %d contratos (%s), esperado %d (%s)",
			schemaNovo, qt, fmtReais(vl), m.EsperadoTotalQt, fmtReais(m.EsperadoTotalVl))
	}

	// Compara quantidade e valor por ano.
	if len(m.EsperadoPorAno) > 0 {
		rows, err := conn.Query(ctx, fmt.Sprintf(`
			SELECT ano, coalesce(sum(qt_contratos), 0)::bigint, coalesce(sum(vl_original), 0)::float8
			FROM %s.mart_ano WHERE tipo_instrumento <> 'ata'
			GROUP BY ano ORDER BY ano
		`, schemaNovo))
		if err != nil {
			return fmt.Errorf("erro ao ler totais por ano de %s.mart_ano: %w", schemaNovo, err)
		}
		defer rows.Close()
		obtidos := map[int]struct {
			qt int64
			vl float64
		}{}
		for rows.Next() {
			var ano int
			var aQt int64
			var aVl float64
			if err := rows.Scan(&ano, &aQt, &aVl); err != nil {
				return err
			}
			obtidos[ano] = struct {
				qt int64
				vl float64
			}{qt: aQt, vl: aVl}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		esperados := map[int]LinhaAnoResumo{}
		for _, esp := range m.EsperadoPorAno {
			if esp.DepoisQt == 0 && math.Abs(esp.DepoisVl) < 0.005 {
				continue
			}
			esperados[esp.Ano] = esp
			obt, ok := obtidos[esp.Ano]
			if !ok {
				return fmt.Errorf("ano %d ausente em %s.mart_ano (esperado %d contratos, %s)",
					esp.Ano, schemaNovo, esp.DepoisQt, fmtReais(esp.DepoisVl))
			}
			if obt.qt != esp.DepoisQt || math.Abs(obt.vl-esp.DepoisVl) >= 0.005 {
				return fmt.Errorf("ano %d em %s diverge do resumo: obtido %d contratos (%s), esperado %d (%s)",
					esp.Ano, schemaNovo, obt.qt, fmtReais(obt.vl), esp.DepoisQt, fmtReais(esp.DepoisVl))
			}
		}
		for ano, obt := range obtidos {
			if _, ok := esperados[ano]; !ok && (obt.qt != 0 || math.Abs(obt.vl) >= 0.005) {
				return fmt.Errorf("ano inesperado %d em %s.mart_ano (%d contratos, %s)",
					ano, schemaNovo, obt.qt, fmtReais(obt.vl))
			}
		}
	}

	// Compara pago (na soma e em todos).
	if m.EsperadoPagoMedido {
		var pagoSoma, pagoTodos float64
		if err := conn.QueryRow(ctx, fmt.Sprintf(`
			SELECT
				coalesce(sum(p.vl_pago) FILTER (WHERE c.fl_conta_no_total AND NOT c.fl_depois_do_corte), 0)::float8,
				coalesce(sum(p.vl_pago), 0)::float8
			FROM %s.mart_contrato_pagamento p
			LEFT JOIN %s.mart_contrato c
			  ON c.cod_unidade_gestora = p.cod_unidade_gestora
			 AND c.nu_contrato = p.nu_contrato
		`, schemaNovo, schemaNovo)).Scan(&pagoSoma, &pagoTodos); err != nil {
			return fmt.Errorf("erro ao ler pago em %s.mart_contrato_pagamento: %w", schemaNovo, err)
		}
		if math.Abs(pagoSoma-m.EsperadoPagoSoma) >= 0.005 {
			return fmt.Errorf("pago na soma em %s diverge do resumo: obtido %s, esperado %s",
				schemaNovo, fmtReais(pagoSoma), fmtReais(m.EsperadoPagoSoma))
		}
		if math.Abs(pagoTodos-m.EsperadoPagoTodos) >= 0.005 {
			return fmt.Errorf("pago total em %s diverge do resumo: obtido %s, esperado %s",
				schemaNovo, fmtReais(pagoTodos), fmtReais(m.EsperadoPagoTodos))
		}
	}
	return nil
}

// rotaResumo traz a manchete, os totais por ano e as duas datas.
const rotaResumo = "/api/v1/home/resumo"

// ErrSiteDiverge marca números do site diferentes dos do resumo aprovado.
var ErrSiteDiverge = errors.New("o site ainda não mostra os números do resumo")

// respostasCertas é quantas respostas certas seguidas aprovam o site. Cada cópia
// da API tem a própria memória, e uma só resposta certa pode vir da cópia que já
// se atualizou enquanto outra ainda mostra os números antigos.
const respostasCertas = 3

// EsperaSite controla o ritmo da conferência do site.
type EsperaSite struct {
	Pausa     time.Duration // entre as rotas
	Intervalo time.Duration // entre as novas tentativas quando os números divergem
	Confirma  time.Duration // entre uma resposta certa e a seguinte
	Limite    time.Duration // por quanto tempo tentar de novo
	Aviso     func(string)
}

// ConferirSitePublico consulta as rotas principais do site, um pedido por vez,
// exigindo HTTP 200 em todas e conferindo manchete, totais por ano e as duas
// datas contra o manifesto (R45). A API guarda respostas em memória por alguns
// minutos: se os números divergirem, espera e pergunta de novo até o limite. Só
// aprova depois de respostasCertas respostas certas seguidas; uma resposta
// antiga zera a contagem.
func ConferirSitePublico(ctx context.Context, baseURL string, e EsperaSite, m *ManifestoPreparar) error {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		return errors.New("endereço do site não informado para conferência")
	}
	cli := &http.Client{Timeout: 20 * time.Second}
	var resumo []byte
	var err error
	for i, rota := range []string{"/", "/orgaos", "/ramos", "/metodologia", rotaResumo} {
		if i > 0 {
			if err := esperar(ctx, e.Pausa); err != nil {
				return err
			}
		}
		if resumo, err = lerRota(ctx, cli, base, rota); err != nil {
			return err
		}
	}
	if m == nil {
		return nil
	}
	certas, esperado := 0, time.Duration(0)
	for {
		err := conferirHomeResumoJSON(resumo, *m)
		var pausa time.Duration
		var aviso string
		switch {
		case err == nil:
			if certas++; certas == respostasCertas {
				return nil
			}
			pausa = e.Confirma
			if esperado+pausa > e.Limite {
				return fmt.Errorf("%w de forma estável: só %d de %d respostas certas seguidas até o limite de %s",
					ErrSiteDiverge, certas, respostasCertas, e.Limite)
			}
			aviso = fmt.Sprintf("resposta certa %d de %d. Próxima em %s.", certas, respostasCertas, pausa)
		case !errors.Is(err, ErrSiteDiverge) || e.Intervalo <= 0 || esperado+e.Intervalo > e.Limite:
			return err
		default:
			certas, pausa = 0, e.Intervalo
			aviso = fmt.Sprintf("%v. A API pode estar com a resposta antiga em memória. Nova tentativa em %s (já esperei %s de %s).",
				err, pausa, esperado, e.Limite)
		}
		if e.Aviso != nil {
			e.Aviso(aviso)
		}
		if err := esperar(ctx, pausa); err != nil {
			return err
		}
		esperado += pausa
		if resumo, err = lerRota(ctx, cli, base, rotaResumo); err != nil {
			return err
		}
	}
}

func esperar(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// lerRota faz um pedido só. Qualquer resposta diferente de 200 encerra a
// conferência; 403, 429 e 444 são recusas do site e nunca se repetem.
func lerRota(ctx context.Context, cli *http.Client, base, rota string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+rota, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "AceiteProducao/1.0")
	resp, err := cli.Do(req)
	if err != nil {
		return nil, fmt.Errorf("conferência do site falhou em %s: %w", rota, err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusForbidden, http.StatusTooManyRequests, 444:
		return nil, fmt.Errorf("o site recusou o pedido (HTTP %d em %s); não insista agora", resp.StatusCode, rota)
	default:
		return nil, fmt.Errorf("conferência do site retornou HTTP %d em %s", resp.StatusCode, rota)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("conferência do site falhou em %s: %w", rota, err)
	}
	return body, nil
}

// conferirHomeResumoJSON devolve ErrSiteDiverge quando a resposta é válida e os
// números não são os esperados.
func conferirHomeResumoJSON(body []byte, m ManifestoPreparar) error {
	var home struct {
		Corte struct {
			Ano   int    `json:"ano"`
			Sigef string `json:"sigef"`
			Sicop string `json:"sicop"`
		} `json:"corte"`
		Total struct {
			Contratos     int64   `json:"contratos"`
			Valor         float64 `json:"valor"`
			ValorAnterior float64 `json:"valor_anterior"`
		} `json:"total"`
		Anos []struct {
			Ano       int     `json:"ano"`
			Bens      float64 `json:"bens_e_servicos"`
			Obras     float64 `json:"obras"`
			Contratos int64   `json:"contratos"`
		} `json:"anos"`
	}
	if err := json.Unmarshal(body, &home); err != nil {
		return fmt.Errorf("resposta inválida de /api/v1/home/resumo: %w", err)
	}

	// 1. Confere as duas datas (SIGEF e SICOP)
	fmtData := func(iso string) string {
		if t, err := time.Parse("2006-01-02", strings.TrimSpace(iso)); err == nil {
			return t.Format("02/01/2006")
		}
		return strings.TrimSpace(iso)
	}
	if m.EsperadoDataSigef != "" && fmtData(home.Corte.Sigef) != m.EsperadoDataSigef {
		return fmt.Errorf("%w: data SIGEF no site (%s) diverge do resumo (%s)", ErrSiteDiverge, fmtData(home.Corte.Sigef), m.EsperadoDataSigef)
	}
	if m.EsperadoDataSicop != "" && fmtData(home.Corte.Sicop) != m.EsperadoDataSicop {
		return fmt.Errorf("%w: data SICOP no site (%s) diverge do resumo (%s)", ErrSiteDiverge, fmtData(home.Corte.Sicop), m.EsperadoDataSicop)
	}

	// 2. Confere manchete
	if m.EsperadoManchete != "" {
		var mancheteSite string
		if home.Total.ValorAnterior > 0 {
			pct := math.Round(math.Abs(home.Total.Valor/home.Total.ValorAnterior-1) * 100)
			dir := "a mais"
			if home.Total.Valor < home.Total.ValorAnterior {
				dir = "a menos"
			}
			mancheteSite = fmt.Sprintf("%d: %d contratos, %s (%.0f%% %s que em %d)",
				home.Corte.Ano, home.Total.Contratos, fmtReais(home.Total.Valor), pct, dir, home.Corte.Ano-1)
		} else {
			mancheteSite = fmt.Sprintf("%d: %d contratos, %s", home.Corte.Ano, home.Total.Contratos, fmtReais(home.Total.Valor))
		}
		if mancheteSite != m.EsperadoManchete {
			return fmt.Errorf("%w: manchete no site (%q) diverge do resumo (%q)", ErrSiteDiverge, mancheteSite, m.EsperadoManchete)
		}
	}

	// 3. Confere totais por ano
	if len(m.EsperadoPorAno) > 0 {
		obtidos := map[int]struct {
			qt int64
			vl float64
		}{}
		for _, a := range home.Anos {
			obtidos[a.Ano] = struct {
				qt int64
				vl float64
			}{qt: a.Contratos, vl: a.Bens + a.Obras}
		}
		for _, esp := range m.EsperadoPorAno {
			if esp.DepoisQt == 0 && math.Abs(esp.DepoisVl) < 0.005 {
				continue
			}
			obt, ok := obtidos[esp.Ano]
			if !ok {
				return fmt.Errorf("%w: ano %d ausente em /api/v1/home/resumo (esperado %d contratos, %s)", ErrSiteDiverge,
					esp.Ano, esp.DepoisQt, fmtReais(esp.DepoisVl))
			}
			if obt.qt != esp.DepoisQt || math.Abs(obt.vl-esp.DepoisVl) >= 0.005 {
				return fmt.Errorf("%w: ano %d no site diverge do resumo: obtido %d contratos (%s), esperado %d (%s)", ErrSiteDiverge,
					esp.Ano, obt.qt, fmtReais(obt.vl), esp.DepoisQt, fmtReais(esp.DepoisVl))
			}
		}
	}
	return nil
}

// FazerETestarBackup executa pg_dump em formato customizado, calcula SHA-256,
// valida o índice com pg_restore --list, restaura o dump em um banco local
// temporário e compara quantidade e hash de todas as tabelas raw.* e control.*
// com o banco original, apagando o temporário ao fim (R40).
func FazerETestarBackup(ctx context.Context, connOrig *pgx.Conn, cfgDestino, cfgLocal sink.PostgresConfig, dumpPath string) (string, int64, error) {
	cmd := exec.CommandContext(ctx, "pg_dump",
		"-h", cfgDestino.Host, "-p", cfgDestino.Port, "-U", cfgDestino.User, "-d", cfgDestino.DBName,
		"-Fc", "-f", dumpPath,
	)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+cfgDestino.Password)
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return "", 0, fmt.Errorf("pg_dump falhou: %w (%s)", err, strings.TrimSpace(errBuf.String()))
	}
	hashHex, tam, err := HashArquivo(dumpPath)
	if err != nil {
		return "", 0, err
	}
	if err := os.WriteFile(dumpPath+".sha256", []byte(hashHex+"\n"), 0o600); err != nil {
		return "", 0, err
	}
	if err := VerificarBackupPorRestauracao(ctx, connOrig, cfgLocal, dumpPath); err != nil {
		return "", 0, err
	}
	return hashHex, tam, nil
}

// soErroDeTransactionTimeout reconhece o único erro aceito na restauração: o
// pg_restore 17 ou mais novo liga transaction_timeout, que um servidor anterior
// não conhece. Isso não muda nada no banco restaurado.
func soErroDeTransactionTimeout(saida string) bool {
	erros := 0
	for _, l := range strings.Split(saida, "\n") {
		if !strings.Contains(l, "pg_restore: error:") {
			continue
		}
		if !strings.Contains(l, `"transaction_timeout"`) {
			return false
		}
		erros++
	}
	return erros > 0
}

// VerificarBackupPorRestauracao valida um arquivo de backup (.dump) listando
// seu índice, restaurando-o em um banco temporário local e comparando
// quantidade e hash de todas as tabelas raw.* e control.* com connOrig.
func VerificarBackupPorRestauracao(ctx context.Context, connOrig *pgx.Conn, cfgLocal sink.PostgresConfig, dumpPath string) error {
	chk := exec.CommandContext(ctx, "pg_restore", "--list", dumpPath)
	if out, err := chk.CombinedOutput(); err != nil {
		return fmt.Errorf("validação do backup (pg_restore --list) falhou: %w (%s)", err, strings.TrimSpace(string(out)))
	}

	// Lista e calcula hash das tabelas brutas (raw.* e control.*) no banco original.
	type tabelaHash struct {
		schema, tabela, hash string
		qt                   int64
	}
	var originais []tabelaHash
	for _, sch := range []string{"raw", "control"} {
		rows, err := connOrig.Query(ctx, `
			SELECT table_name
			FROM information_schema.tables
			WHERE table_schema = $1 AND table_type = 'BASE TABLE'
			ORDER BY table_name
		`, sch)
		if err != nil {
			return fmt.Errorf("erro ao listar tabelas de %s no banco original: %w", sch, err)
		}
		var nomes []string
		for rows.Next() {
			var nome string
			if err := rows.Scan(&nome); err != nil {
				rows.Close()
				return err
			}
			nomes = append(nomes, nome)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, tbl := range nomes {
			h, n, err := HashTabela(ctx, connOrig, sch, tbl)
			if err != nil {
				return fmt.Errorf("erro ao calcular hash de %s.%s no original: %w", sch, tbl, err)
			}
			originais = append(originais, tabelaHash{schema: sch, tabela: tbl, hash: h, qt: n})
		}
	}

	// Cria banco local temporário para restaurar o dump.
	cfgAdmin := cfgLocal
	cfgAdmin.DBName = "postgres"
	adminConn, err := pgx.Connect(ctx, cfgAdmin.DSN())
	if err != nil {
		return fmt.Errorf("erro ao conectar ao Postgres local para testar backup: %w", err)
	}
	defer adminConn.Close(ctx)

	tmpDB := fmt.Sprintf("tmp_bkp_verify_%d", time.Now().UnixNano())
	if _, err := adminConn.Exec(ctx, fmt.Sprintf(`CREATE DATABASE %s`, pgx.Identifier{tmpDB}.Sanitize())); err != nil {
		return fmt.Errorf("erro ao criar banco temporário de verificação do backup: %w", err)
	}
	defer func() {
		dropCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, _ = adminConn.Exec(dropCtx, fmt.Sprintf(`DROP DATABASE IF EXISTS %s WITH (FORCE)`, pgx.Identifier{tmpDB}.Sanitize()))
	}()

	rest := exec.CommandContext(ctx, "pg_restore",
		"-h", cfgLocal.Host, "-p", cfgLocal.Port, "-U", cfgLocal.User, "-d", tmpDB,
		"--no-owner", "--no-privileges", dumpPath,
	)
	rest.Env = append(os.Environ(), "PGPASSWORD="+cfgLocal.Password, "LC_ALL=C")
	var restErr bytes.Buffer
	rest.Stderr = &restErr
	if err := rest.Run(); err != nil && !soErroDeTransactionTimeout(restErr.String()) {
		return fmt.Errorf("restauração de teste do backup falhou: %w (%s)", err, strings.TrimSpace(restErr.String()))
	}

	cfgTmp := cfgLocal
	cfgTmp.DBName = tmpDB
	tmpConn, err := pgx.Connect(ctx, cfgTmp.DSN())
	if err != nil {
		return fmt.Errorf("erro ao conectar ao banco temporário restaurado: %w", err)
	}
	defer tmpConn.Close(ctx)

	for _, o := range originais {
		h, n, err := HashTabela(ctx, tmpConn, o.schema, o.tabela)
		if err != nil {
			return fmt.Errorf("erro ao verificar %s.%s no backup restaurado: %w", o.schema, o.tabela, err)
		}
		if n != o.qt || h != o.hash {
			return fmt.Errorf("backup restaurado diverge em %s.%s: obtido %d linhas (%s), esperado %d (%s)",
				o.schema, o.tabela, n, h, o.qt, o.hash)
		}
	}
	return nil
}
