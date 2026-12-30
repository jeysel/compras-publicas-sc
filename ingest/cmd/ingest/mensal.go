package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/classificacao"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/documentos"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/fichas"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/mensal"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/normalizer"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/portal"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

func runPreparar(args []string, stdin io.Reader, stdout, stderr io.Writer, logger *slog.Logger) int {
	_, code := executarPreparar(args, stdin, stdout, stderr, logger)
	return code
}

func executarPreparar(args []string, stdin io.Reader, stdout, stderr io.Writer, logger *slog.Logger) (string, int) {
	fs := flag.NewFlagSet("preparar", flag.ContinueOnError)
	fs.SetOutput(stderr)
	raizFlag := fs.String("raiz", os.Getenv("ATUALIZACAO_RAIZ"), "Pasta raiz fora do repositório (0700)")
	origemDB := fs.String("origem-db", "", "Banco de origem no servidor local (somente leitura; padrão: LOCAL_POSTGRES_DB)")
	copiaDB := fs.String("copia-db", os.Getenv("ATUALIZACAO_COPIA_DB"), "Banco de cópia local onde o preparo grava e roda o dbt (obrigatório)")
	dbtCmd := fs.String("dbt-cmd", os.Getenv("ATUALIZACAO_DBT_CMD"), "Comando para rodar o dbt (recebe DBT_ALVO, DBT_DB, DBT_SCHEMA_SUFFIX, DBT_ACAO e POSTGRES_* do banco do passo)")
	discoCmd := fs.String("disco-cmd", os.Getenv("ATUALIZACAO_DISCO_CMD"), "Comando que imprime os bytes livres no disco do banco (recebe DISCO_ALVO: local ou producao)")
	baseURL := fs.String("base", os.Getenv("PORTAL_API_BASE"), "URL base da API do portal")
	csvInformado := fs.String("csv", "", "Arquivo CSV de contratos já baixado (R18)")
	dataDownload := fs.String("data-download", "", "Data do download do CSV (AAAA-MM-DD, R18/R24)")
	periodoAte := fs.String("periodo-ate", "", "Data final do período pedido ao portal (AAAA-MM-DD, R18/R21)")
	encoding := fs.String("encoding", "windows-1252", "Encoding do CSV de contratos")
	classificar := fs.Bool("classificar", false, "Lê classificação dos meses com contratos SIGEF novos no portal (1 pedido/2s)")
	classificacaoDir := fs.String("classificacao-dir", "", "Pasta de classificação já baixada para carregar na cópia")
	lerFichasFlag := fs.Bool("ler-fichas", false, "Lê fichas dos contratos com valor original trocado no portal (1 pedido/2s)")
	fichasDirFlag := fs.String("fichas-dir", "", "Pasta de fichas já baixadas para avaliar sem consultar o portal")
	maxFichas := fs.Int("max-fichas", 20, "Limite máximo de fichas a consultar no portal neste preparo")
	docsManifesto := fs.String("docs-manifesto", "", "Manifesto JSON de empenhos/pagamentos para carregar na cópia (opcional)")
	baixarDocs := fs.Bool("baixar-docs", false, "Baixa empenhos e pagamentos do portal pelos meses da R15, valida, monta manifesto e compara com o acervo")
	docsAnoAnterior := fs.Bool("docs-ano-anterior", false, "Inclui todos os meses do ano anterior ao baixar documentos (R15)")
	docsMeses := fs.String("docs-meses", "", "Lista de meses AAAA-MM separados por vírgula para baixar documentos (substitui R15)")
	retomar := fs.Bool("retomar", true, "Retoma execução interrompida do mesmo dia (R8)")
	naoInterativo := fs.Bool("nao-interativo", false, "Não faz perguntas interativas de decisão ao fim do resumo")
	ignorarJanela := fs.Bool("ignorar-janela-contabil", false, "Prossegue sem aviso na janela de encerramento contábil (20/12 a 15/01)")

	if err := fs.Parse(args); err != nil {
		return "", 1
	}

	sc := bufio.NewScanner(stdin)
	hoje := time.Now()
	if !*ignorarJanela && mensal.EmJanelaEncerramentoContabil(hoje) {
		fmt.Fprintln(stdout, "AVISO: estamos na janela de encerramento contábil (20/12 a 15/01).")
		fmt.Fprint(stdout, "Digite \"sim\" para continuar mesmo assim: ")
		if !lerConfirmacaoSimScanner(sc) {
			fmt.Fprintln(stdout, "Preparo cancelado.")
			return "", 0
		}
	}

	cfgOrigem, err := configLocal()
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: a origem do preparar deve ser sempre uma cópia local: %v. Restaure um backup recente em duas cópias locais antes de rodar o preparar.\n", err)
		return "", 1
	}
	if strings.TrimSpace(*origemDB) != "" {
		cfgOrigem.DBName = strings.TrimSpace(*origemDB)
	}
	if cfgOrigem.DBName == "" {
		fmt.Fprintln(stderr, "ERRO: informe --origem-db (ou LOCAL_POSTGRES_DB)")
		return "", 1
	}
	if strings.TrimSpace(*copiaDB) == "" {
		fmt.Fprintln(stderr, "ERRO: informe --copia-db (ou ATUALIZACAO_COPIA_DB); o preparo nunca grava no banco de origem")
		return "", 1
	}
	if strings.TrimSpace(*copiaDB) == cfgOrigem.DBName {
		fmt.Fprintf(stderr, "ERRO: --copia-db (%s) não pode ser igual ao banco de origem (%s)\n", *copiaDB, cfgOrigem.DBName)
		return "", 1
	}
	cfgCopia := cfgOrigem
	cfgCopia.DBName = strings.TrimSpace(*copiaDB)
	dbtLocal := mensal.ComandoDBT{Comando: *dbtCmd, Alvo: mensal.AlvoLocal, Banco: cfgCopia}

	// 1. Pasta raiz e trava local (R4, R7, R8)
	fmt.Fprintln(stdout, "[1/7] Preparando pasta de execução e trava...")
	raiz, err := mensal.ValidarRaiz(*raizFlag)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return "", 1
	}
	travaLocal, err := mensal.AdquirirTravaLocal(raiz)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return "", 1
	}
	defer travaLocal.Liberar()

	pasta, estado, retomada, err := mensal.PrepararPastaExecucao(raiz, hoje, *retomar)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return "", 1
	}
	if retomada {
		fmt.Fprintf(stdout, "Retomando preparo %s (etapa anterior: %q).\n", estado.ID, estado.Etapa)
	}

	registro, err := mensal.AbrirRegistroPortal(pasta)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return "", 1
	}
	defer registro.Fechar()

	// As duas cópias são conferidas antes do download: servidor da estação e
	// conteúdo igual. Uma cópia já usada herdaria decisões de outra tentativa.
	ctx := context.Background()
	connOrigem, err := pgx.Connect(ctx, cfgOrigem.DSN())
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao conectar ao banco de origem (%s): %v\n", cfgOrigem.DBName, err)
		return "", 1
	}
	defer connOrigem.Close(ctx)
	connCopia, err := pgx.Connect(ctx, cfgCopia.DSN())
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao conectar à cópia local (%s): %v\n", cfgCopia.DBName, err)
		return "", 1
	}
	defer connCopia.Close(ctx)
	for _, c := range []*pgx.Conn{connOrigem, connCopia} {
		if err := exigirServidorLocal(ctx, c); err != nil {
			fmt.Fprintf(stderr, "ERRO: %v\n", err)
			return "", 1
		}
	}
	if err := mensal.AdquirirTravaBanco(ctx, connCopia); err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return "", 1
	}
	defer mensal.LiberarTravaBanco(ctx, connCopia)
	fpOrigem, err := mensal.CalcularImpressaoDigital(ctx, connOrigem)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao calcular impressão digital da origem: %v\n", err)
		return "", 1
	}
	fpCopia, err := mensal.CalcularImpressaoDigital(ctx, connCopia)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao calcular impressão digital da cópia: %v\n", err)
		return "", 1
	}
	if !fpCopia.Igual(fpOrigem) {
		fmt.Fprintf(stderr, "ERRO: a cópia de trabalho (%s) não está igual à origem (%s); provavelmente já foi usada em outra tentativa. Refaça as duas cópias a partir do backup e rode o preparar de novo. O que já foi baixado hoje é aproveitado.\n", cfgCopia.DBName, cfgOrigem.DBName)
		return "", 1
	}

	// 2. Obter e validar CSV de contratos (R13-R20)
	fmt.Fprintln(stdout, "[2/7] Obtendo e validando arquivo de contratos...")
	t0 := time.Now()
	csvPath := strings.TrimSpace(*csvInformado)
	dlData := strings.TrimSpace(*dataDownload)
	perAte := strings.TrimSpace(*periodoAte)
	if csvPath == "" {
		if strings.TrimSpace(*baseURL) == "" {
			fmt.Fprintln(stderr, "ERRO: informe --csv ou --base (ou PORTAL_API_BASE)")
			return "", 1
		}
		dest := filepath.Join(pasta, fmt.Sprintf("contratos-%s.csv", hoje.Format("2006-01-02")))
		cli := portal.Cliente{
			Agente: "ComprasPublicasSC/1.0",
			Pausa:  2 * time.Second,
			HTTP:   &http.Client{Timeout: 2 * time.Minute},

			Registro: registro.Pedidos("contratos"),
		}
		_, _, reaproveitado, err := mensal.BaixarContratos(context.Background(), cli, *baseURL, dest, hoje.Year(), logger)
		if err != nil {
			estado.Erro = err.Error()
			_ = mensal.SalvarEstado(pasta, estado)
			fmt.Fprintf(stderr, "ERRO no download: %v\n", err)
			return "", 2
		}
		csvPath = dest
		if reaproveitado {
			registro.Anotar(mensal.LinhaRegistroPortal{Tipo: mensal.RegistroReaproveitado, Item: "contratos", Detalhe: filepath.Base(dest)})
		}
		if dlData == "" {
			dlData = hoje.Format("2006-01-02")
		}
		if perAte == "" {
			perAte = fmt.Sprintf("%d-12-31", hoje.Year()+2)
		}
	} else {
		csvPath, err = filepath.Abs(csvPath)
		if err != nil {
			fmt.Fprintf(stderr, "ERRO no caminho do CSV: %v\n", err)
			return "", 1
		}
		registro.Anotar(mensal.LinhaRegistroPortal{Tipo: mensal.RegistroInformado, Item: "contratos", Detalhe: filepath.Base(csvPath)})
		if dlData == "" {
			dlData = hoje.Format("2006-01-02")
		}
	}

	csvHash, _, err := mensal.HashArquivo(csvPath)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao calcular hash do CSV: %v\n", err)
		return "", 1
	}

	rows, stats, err := normalizer.LoadAndPrepareCSV(csvPath, *encoding)
	if err != nil {
		estado.Erro = err.Error()
		_ = mensal.SalvarEstado(pasta, estado)
		fmt.Fprintf(stderr, "ERRO DE VALIDAÇÃO: %v\n", err)
		return "", 1
	}
	retrato, err := retratarCSV("novo", csvPath, dlData, rows, stats.TotalLidas)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao descrever o CSV: %v\n", err)
		return "", 1
	}
	registro.Anotar(mensal.LinhaRegistroPortal{Tipo: mensal.RegistroArquivo, Item: "contratos", Arquivo: &retrato})
	// O do acervo é o da última atualização aplicada. Sem ele, só não há comparação.
	anterior := filepath.Join(raiz, "acervo", "contratos.csv")
	if _, err := os.Stat(anterior); err == nil {
		rowsAnt, statsAnt, err := normalizer.LoadAndPrepareCSV(anterior, *encoding)
		var retratoAnt mensal.RetratoCSV
		if err == nil {
			retratoAnt, err = retratarCSV("anterior", anterior, dlData, rowsAnt, statsAnt.TotalLidas)
		}
		if err != nil {
			fmt.Fprintf(stdout, "AVISO: não li o arquivo da atualização anterior, e o novo fica sem comparação: %v\n", err)
		} else {
			registro.Anotar(mensal.LinhaRegistroPortal{Tipo: mensal.RegistroArquivo, Item: "contratos", Arquivo: &retratoAnt})
		}
	}
	estado.Etapa = "validado"
	estado.Tempos["download_validacao"] = time.Since(t0).Round(time.Millisecond).String()
	_ = mensal.SalvarEstado(pasta, estado)

	// 3. Conectar ao banco de origem (somente leitura) e à cópia local
	fmt.Fprintf(stdout, "[3/7] Comparando com origem (%s) e gravando na cópia local (%s)...\n", cfgOrigem.DBName, cfgCopia.DBName)
	pgOrigem, err := sink.NewPostgresSink(ctx, cfgOrigem)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao abrir sink de leitura (%s): %v\n", cfgOrigem.DBName, err)
		return "", 1
	}
	defer pgOrigem.Close(ctx)

	tamBanco, err := mensal.TamanhoBancoBytes(ctx, connOrigem)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return "", 1
	}
	resEsp, err := mensal.VerificarEspacoTodosDiscos(ctx, connCopia, mensal.DiscoBanco{Alvo: mensal.AlvoLocal, Comando: *discoCmd}, raiz, pasta, tamBanco)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return "", 1
	}
	if len(resEsp.NaoMedidos) > 0 {
		fmt.Fprintf(stdout, "AVISO: não foi possível medir o espaço livre em todos os discos (tamanho do banco: %d MB):\n", tamBanco>>20)
		for _, m := range resEsp.NaoMedidos {
			fmt.Fprintf(stdout, "  - %s\n", m)
		}
		if *naoInterativo {
			fmt.Fprintln(stderr, "ERRO: não foi possível medir espaço livre de todos os discos em modo não interativo.")
			return "", 1
		}
		fmt.Fprint(stdout, `Confirme que há espaço suficiente (pelo menos 2x o tamanho do banco) digitando "sim": `)
		if !lerConfirmacaoSimScanner(sc) {
			fmt.Fprintln(stdout, "Preparo cancelado.")
			return "", 0
		}
	}

	// Dry-run na origem (nunca grava na origem!)
	dryRes, err := pgOrigem.Upsert(ctx, rows, sink.UpsertOptions{
		DryRun:       true,
		DataDownload: dlData,
		PeriodoAte:   perAte,
	})
	if err != nil {
		fmt.Fprintf(stderr, "ERRO no preview contra origem: %v\n", err)
		return "", 1
	}

	sigefNovos, sigefAus, sicopNovos, sicopAus, mesesNovosSigef, err := contarContratosPorSistema(ctx, connOrigem, rows)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao contar contratos por sistema: %v\n", err)
		return "", 1
	}
	sigefAlt := dryRes.Preview.SigefAlterados
	sicopAlt := dryRes.Preview.SicopAlterados

	// 4. Opcionalmente consultar fichas dos originais trocados e classificação dos meses novos no portal
	notasFicha := map[string]string{}
	fichasFechadas := map[string]fichaFechadaCandidata{}
	fichasDirFinal := strings.TrimSpace(*fichasDirFlag)
	if *lerFichasFlag && len(dryRes.Preview.OriginaisTrocados) > 0 {
		if strings.TrimSpace(*baseURL) == "" {
			fmt.Fprintln(stderr, "ERRO: --ler-fichas exige --base (ou PORTAL_API_BASE)")
			return "", 1
		}
		fmt.Fprintf(stdout, "[4/7] Consultando fichas de %d contrato(s) com valor original trocado...\n", len(dryRes.Preview.OriginaisTrocados))
		fichasDirFinal = filepath.Join(pasta, "fichas")
		chaves := make([]fichas.Chave, 0, len(dryRes.Preview.OriginaisTrocados))
		for i, o := range dryRes.Preview.OriginaisTrocados {
			if i >= *maxFichas {
				break
			}
			chaves = append(chaves, fichas.Chave{
				UnidadeGestora: o.CodUnidadeGestora,
				Gestao:         o.CodGestao,
				Numero:         o.NuContrato,
			})
		}
		leitorF := &fichas.Leitor{
			Cliente: portal.Cliente{Agente: "leitura-dados-publicos/1.0", Pausa: pausaMinima, HTTP: &http.Client{Timeout: 90 * time.Second}, Registro: registro.Pedidos("fichas")},
			Base:    strings.TrimRight(*baseURL, "/"),
			Pasta:   fichasDirFinal,
			Log:     logger,
			Agora:   time.Now,
		}
		rf, err := leitorF.Ler(ctx, chaves)
		fmt.Fprintf(stdout, "  Fichas lidas: %d | já prontas: %d | sem ficha: %d\n", rf.Lidas, rf.JaProntas, rf.SemFicha)
		if rf.JaProntas > 0 {
			registro.Anotar(mensal.LinhaRegistroPortal{Tipo: mensal.RegistroReaproveitado, Item: "fichas", Detalhe: fmt.Sprintf("%d ficha(s)", rf.JaProntas)})
		}
		if err != nil {
			fmt.Fprintf(stderr, "ERRO ao ler fichas: %v\n", err)
			return "", 2
		}
	} else if fichasDirFinal != "" {
		fmt.Fprintf(stdout, "[4/7] Avaliando fichas já guardadas em %s...\n", fichasDirFinal)
	} else {
		fmt.Fprintln(stdout, "[4/7] Leitura de fichas no portal: não solicitada ou sem originais trocados.")
	}
	if fichasDirFinal != "" && len(dryRes.Preview.OriginaisTrocados) > 0 {
		if notasFicha, fichasFechadas, err = resumirFichasOriginais(fichasDirFinal, dryRes.Preview.OriginaisTrocados); err != nil {
			fmt.Fprintf(stderr, "ERRO: %v\n", err)
			return "", 1
		}
	}

	classDirFinal := strings.TrimSpace(*classificacaoDir)
	if *classificar && len(mesesNovosSigef) > 0 {
		if strings.TrimSpace(*baseURL) == "" {
			fmt.Fprintln(stderr, "ERRO: --classificar exige --base (ou PORTAL_API_BASE)")
			return "", 1
		}
		classDirFinal = filepath.Join(pasta, "classificacao")
		fmt.Fprintf(stdout, "  Consultando classificação no portal para %d mês(es): %s...\n", len(mesesNovosSigef), strings.Join(mesesNovosSigef, ", "))
		leitorC := &classificacao.Leitor{
			Base:   strings.TrimRight(*baseURL, "/"),
			Agente: "leitura-dados-publicos/1.0",
			Pasta:  classDirFinal,
			Pausa:  pausaMinima,
			HTTP:   &http.Client{Timeout: 60 * time.Second},
			Log:    logger,
			Agora:  time.Now,

			Registro: registro.Pedidos("classificacao"),
		}
		for _, ym := range mesesNovosSigef {
			mesDt, err := time.Parse("2006-01", ym)
			if err != nil {
				continue
			}
			rc, err := leitorC.LerPeriodo(ctx, mesDt, mesDt)
			fmt.Fprintf(stdout, "  Classificação %s: lidos=%d já_prontos=%d contratos=%d sem_código=%d\n",
				ym, len(rc.Lidos), len(rc.JaProntos), rc.Contratos, rc.SemCodigo)
			for _, m := range rc.JaProntos {
				registro.Anotar(mensal.LinhaRegistroPortal{Tipo: mensal.RegistroReaproveitado, Item: "classificacao", Detalhe: m})
			}
			if err != nil {
				fmt.Fprintf(stderr, "ERRO ao ler classificação (%s): %v\n", ym, err)
				return "", 2
			}
		}
	}

	// 5. Gravar na cópia local (contratos + classificação + documentos)
	pgCopia, err := sink.NewPostgresSink(ctx, cfgCopia)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao abrir sink da cópia: %v\n", err)
		return "", 1
	}
	defer pgCopia.Close(ctx)

	if _, err := pgCopia.Upsert(ctx, rows, sink.UpsertOptions{
		DataDownload: dlData,
		PeriodoAte:   perAte,
	}); err != nil {
		fmt.Fprintf(stderr, "ERRO ao gravar contratos na cópia local: %v\n", err)
		return "", 1
	}

	if classDirFinal != "" {
		codigos, _, _, err := classificacao.LerPasta(classDirFinal)
		if err != nil {
			fmt.Fprintf(stderr, "ERRO ao ler pasta de classificação (%s): %v\n", classDirFinal, err)
			return "", 1
		}
		if _, err := pgCopia.GuardarClassificacao(ctx, codigos, false); err != nil {
			fmt.Fprintf(stderr, "ERRO ao gravar classificação na cópia local: %v\n", err)
			return "", 1
		}
	}

	docsRecarregados := false
	docsResumoTxt := ""
	var docsManifestoAbs, docsManifestoSHA string
	var alertasDocs []mensal.AlertaDocumentoQueda
	if *baixarDocs && strings.TrimSpace(*docsManifesto) == "" {
		if strings.TrimSpace(*baseURL) == "" {
			fmt.Fprintln(stderr, "ERRO: --baixar-docs exige --base (ou PORTAL_API_BASE)")
			return "", 1
		}
		var meses []string
		if strings.TrimSpace(*docsMeses) != "" {
			for _, m := range strings.Split(*docsMeses, ",") {
				if m = strings.TrimSpace(m); m != "" {
					meses = append(meses, m)
				}
			}
		} else {
			meses = mensal.MesesDocumentos(hoje, *docsAnoAnterior)
		}
		fmt.Fprintf(stdout, "  Baixando e validando empenhos e pagamentos para %d mês(es): %s...\n", len(meses), strings.Join(meses, ", "))
		refsDocs, err := mensal.CarregarReferenciasDocumentosBanco(ctx, connOrigem)
		if err != nil {
			fmt.Fprintf(stderr, "ERRO ao ler referências de documentos na origem: %v\n", err)
			return "", 1
		}
		baseDocs, err := pgCopia.BaseDeContratos(ctx)
		if err != nil {
			fmt.Fprintf(stderr, "ERRO ao ler base de contratos da cópia para validar documentos: %v\n", err)
			return "", 1
		}
		cliDocs := portal.Cliente{
			Agente: "ComprasPublicasSC/1.0",
			Pausa:  2 * time.Second,
			HTTP:   &http.Client{Timeout: 3 * time.Minute},

			Registro: registro.Pedidos("documentos"),
		}
		pastaDocs := filepath.Join(pasta, "documentos")
		manPath, alertasQ, nBaix, nReap, err := mensal.BaixarEMontarManifestoDocumentos(
			ctx, cliDocs, *baseURL, pastaDocs, meses, hoje, baseDocs, refsDocs, logger,
		)
		if err != nil {
			estado.Erro = err.Error()
			_ = mensal.SalvarEstado(pasta, estado)
			fmt.Fprintf(stderr, "ERRO nos documentos: %v\n", err)
			return "", 2
		}
		fmt.Fprintf(stdout, "  Documentos: %d baixado(s), %d reaproveitado(s), %d alerta(s) de queda.\n", nBaix, nReap, len(alertasQ))
		if nReap > 0 {
			registro.Anotar(mensal.LinhaRegistroPortal{Tipo: mensal.RegistroReaproveitado, Item: "documentos", Detalhe: fmt.Sprintf("%d arquivo(s)", nReap)})
		}
		alertasDocs = alertasQ
		*docsManifesto = manPath
	}
	if strings.TrimSpace(*docsManifesto) != "" {
		docsManifestoAbs, err = filepath.Abs(strings.TrimSpace(*docsManifesto))
		if err != nil {
			fmt.Fprintf(stderr, "ERRO no caminho do manifesto de documentos: %v\n", err)
			return "", 1
		}
		docsManifestoSHA, _, err = mensal.HashArquivo(docsManifestoAbs)
		if err != nil {
			fmt.Fprintf(stderr, "ERRO ao calcular hash do manifesto de documentos: %v\n", err)
			return "", 1
		}
		docsResumoTxt, err = carregarDocumentosNoBanco(ctx, pgCopia, docsManifestoAbs, logger)
		if err != nil {
			fmt.Fprintf(stderr, "ERRO ao carregar documentos na cópia local: %v\n", err)
			return "", 1
		}
		docsRecarregados = true
	}

	// 6. Rodar dbt run + dbt test na cópia local
	fmt.Fprintf(stdout, "[5/7] Executando dbt run e dbt test na cópia local (%s)...\n", cfgCopia.DBName)
	tDBT := time.Now()
	resRun, err := mensal.ExecutarDBT(ctx, dbtLocal, "", "run", filepath.Join(pasta, "dbt-preparar-run.log"))
	if err != nil {
		estado.Erro = err.Error()
		_ = mensal.SalvarEstado(pasta, estado)
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return "", 1
	}
	resTest, err := mensal.ExecutarDBT(ctx, dbtLocal, "", "test", filepath.Join(pasta, "dbt-preparar-test.log"))
	if err != nil {
		estado.Erro = err.Error()
		_ = mensal.SalvarEstado(pasta, estado)
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return "", 1
	}
	estado.Tempos["dbt_preparar"] = time.Since(tDBT).Round(time.Millisecond).String()

	// 7. Coletar resumo real comparando origem vs cópia local
	montarResumo := func(rRun, rTest mensal.ResultadoDBT) (mensal.ResumoAtualizacao, error) {
		r, err := mensal.ColetarResumoBanco(ctx, connOrigem, connCopia, "marts", "marts", "intermediate")
		if err != nil {
			return r, err
		}
		r.DataReferencia = formatarDataBR(dlData)
		r.NadaGravadoAinda = true
		r.Pasta = pasta
		r.ColunasExtras = stats.ColunasExtras
		r.ContratosMedidos = true
		r.SigefNovos = sigefNovos
		r.SigefAlterados = sigefAlt
		r.SigefAusentes = sigefAus
		r.SicopNovos = sicopNovos
		r.SicopAlterados = sicopAlt
		r.SicopAusentes = sicopAus
		r.MudancasDatas = dryRes.Preview.MudancasDatas
		r.VoltaramOriginal = dryRes.Preview.VoltaramOriginal
		r.OutraGestao = dryRes.Preview.OutraGestao
		for _, aus := range dryRes.Preview.Ausentes {
			if strings.Contains(aus.Nome, "SICOP") {
				r.SicopVeioVazio = true
			}
			if strings.Contains(aus.Nome, "SIGEF") {
				r.SigefVeioVazio = true
			}
		}
		for _, o := range dryRes.Preview.OriginaisTrocados {
			vlMant, _ := strconv.ParseFloat(o.VlMantido, 64)
			vlNovo, _ := strconv.ParseFloat(o.VlNovo, 64)
			naSoma := contratoNaSoma(ctx, connCopia, o.CodUnidadeGestora, o.NuContrato)
			r.DiffOriginalTotal += vlNovo - vlMant
			if naSoma {
				r.DiffOriginalSoma += vlNovo - vlMant
			}
			k := o.CodUnidadeGestora + "|" + o.CodGestao + "|" + o.NuContrato
			r.OriginaisTrocados = append(r.OriginaisTrocados, mensal.OriginalResumo{
				CodUG:      o.CodUnidadeGestora,
				CodGestao:  o.CodGestao,
				NuContrato: o.NuContrato,
				VlMantido:  vlMant,
				VlNovo:     vlNovo,
				NaSoma:     naSoma,
				NotaFicha:  notasFicha[k],
			})
		}
		r.DocsRecarregados = docsRecarregados
		r.DocsResumo = docsResumoTxt
		for _, ad := range alertasDocs {
			r.AlertasDocumentos = append(r.AlertasDocumentos, ad.Mensagem)
		}
		r.TestesMedidos = true
		r.ModelosMontados = rRun.Pass
		r.TestesPassaram = rTest.Pass
		return r, nil
	}

	fmt.Fprintln(stdout, "[6/7] Montando resumo real comparando origem x cópia local...")
	resumo, err := montarResumo(resRun, resTest)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao montar resumo: %v\n", err)
		return "", 1
	}

	if err := mensal.SalvarDetalhesResumo(pasta, resumo); err != nil {
		fmt.Fprintf(stderr, "ERRO ao salvar resumo e detalhes: %v\n", err)
		return "", 1
	}

	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, mensal.FormatarResumo(resumo))

	if len(alertasDocs) > 0 {
		fmt.Fprintln(stdout, "ATENÇÃO: um ou mais arquivos de documentos vieram bem menores que os guardados:")
		for _, ad := range alertasDocs {
			fmt.Fprintf(stdout, "  - %s\n", ad.Mensagem)
		}
		if *naoInterativo {
			fmt.Fprintln(stderr, "ERRO: queda brusca em documentos exige confirmação interativa.")
			return "", 1
		}
		fmt.Fprint(stdout, `Deseja aceitar esses arquivos mesmo assim? Digite "sim" para continuar: `)
		if !lerConfirmacaoSimScanner(sc) {
			fmt.Fprintln(stdout, "Preparo cancelado por queda em documentos.")
			return "", 0
		}
	}

	// Decisões interativas no fim do preparar (Item 1.1: gravadas na cópia e no manifesto)
	var decisoesUnidades []sink.DecisaoUnidadeSucessora
	var conferenciasAceitas []sink.ConferenciaAceita
	recalcularResumo := false
	if !*naoInterativo {
		dataPadrao := hoje.Format("2006-01-02")
		// 1) Fichas cuja conta fechou
		for _, o := range dryRes.Preview.OriginaisTrocados {
			k := o.CodUnidadeGestora + "|" + o.CodGestao + "|" + o.NuContrato
			fc, ok := fichasFechadas[k]
			if !ok {
				continue
			}
			fmt.Fprintf(stdout, "Ficha UG %s %s fechou em %.2f (%s). Aceitar valor na assinatura? [sim/depois] (Enter = decidir depois): ",
				fc.CodUG, fc.NuContrato, fc.ValorFechado, fc.Nota)
			if !lerConfirmacaoSimScanner(sc) {
				continue
			}
			fmt.Fprint(stdout, "  Fonte oficial [Ficha oficial do Portal da Transparência SC]: ")
			fonte := lerLinhaPadraoScanner(sc, "Ficha oficial do Portal da Transparência SC")
			fmt.Fprintf(stdout, "  Data da conferência [%s]: ", dataPadrao)
			dtConf := lerLinhaPadraoScanner(sc, dataPadrao)
			vlStr := fmt.Sprintf("%.2f", fc.ValorFechado)
			origStr := fc.VlOriginal
			atualStr := fc.VlAtual
			conf := sink.ConferenciaAceita{
				Tipo:                "assinatura",
				CodUnidadeGestora:   fc.CodUG,
				CodGestao:           fc.CodGestao,
				NuContrato:          fc.NuContrato,
				VlConta:             &vlStr,
				VlOriginalConferido: strPtrOpt(origStr),
				VlAtualConferido:    strPtrOpt(atualStr),
				Texto:               "Valor na assinatura confirmado pela conta da ficha oficial (" + fc.Nota + ")",
				Fonte:               fonte,
				DtConferencia:       dtConf,
			}
			if fc.DtAssinatura != "" {
				dtA := fc.DtAssinatura
				conf.DtAssinaturaConferida = &dtA
			}
			// Sem a situação anotada, uma mudança futura dela passaria sem aviso.
			if conf.DsSituacaoConferida, err = situacaoPublicada(ctx, connCopia, fc.CodUG, fc.CodGestao, fc.NuContrato); err != nil {
				fmt.Fprintf(stderr, "AVISO: não li a situação do contrato na cópia: %v\n", err)
			}
			if err := pgCopia.RegistrarConferenciaAceita(ctx, conf); err != nil {
				fmt.Fprintf(stderr, "AVISO: erro ao gravar conferência de ficha na cópia: %v\n", err)
			} else {
				conferenciasAceitas = append(conferenciasAceitas, conf)
				recalcularResumo = true
			}
		}

		// 2) Destaques sem conferência
		for _, d := range resumo.DestaquesNovos {
			if !d.FaltaConf {
				continue
			}
			fmt.Fprintf(stdout, "Novo destaque sem conferência (%s): %s (%.2f). Aceitar agora? [sim/depois] (Enter = decidir depois): ",
				d.Tipo, d.Chave, d.Valor)
			if !lerConfirmacaoSimScanner(sc) {
				continue
			}
			fmt.Fprint(stdout, "  Texto do destaque (Enter = decidir depois): ")
			texto := lerLinhaPadraoScanner(sc, "")
			if texto == "" {
				continue
			}
			fmt.Fprint(stdout, "  Fonte oficial (Enter = decidir depois): ")
			fonte := lerLinhaPadraoScanner(sc, "")
			if fonte == "" {
				continue
			}
			fmt.Fprint(stdout, "  URL da fonte (opcional): ")
			urlFonte := lerLinhaPadraoScanner(sc, "")
			fmt.Fprintf(stdout, "  Data da conferência [%s]: ", dataPadrao)
			dtConf := lerLinhaPadraoScanner(sc, dataPadrao)
			conf := sink.ConferenciaAceita{
				Tipo:          d.Tipo,
				Chave:         d.Chave,
				Texto:         texto,
				Fonte:         fonte,
				URLFonte:      urlFonte,
				DtConferencia: dtConf,
			}
			if err := pgCopia.RegistrarConferenciaAceita(ctx, conf); err != nil {
				fmt.Fprintf(stderr, "AVISO: erro ao gravar conferência de destaque na cópia: %v\n", err)
			} else {
				conferenciasAceitas = append(conferenciasAceitas, conf)
				recalcularResumo = true
			}
		}

		// 3) Pares candidatos de unidades sucessoras
		for _, p := range resumo.ParesUnidades {
			if p.QtContratos < 3 {
				continue
			}
			fmt.Fprintf(stdout, "Par candidato %s -> %s (%d contratos em comum, %s). São a mesma unidade sucessora? [sim/nao/depois] (Enter = decidir depois): ",
				p.CodOrigem, p.CodDestino, p.QtContratos, p.Sinal)
			dec := lerDecisaoUnidadeScanner(sc)
			if dec == "sim" || dec == "nao" {
				d := sink.DecisaoUnidadeSucessora{
					CodUnidadeOrigem:  p.CodOrigem,
					CodUnidadeDestino: p.CodDestino,
					Decisao:           dec,
					QtContratos:       p.QtContratos,
					Prova:             p.Sinal,
				}
				if err := pgCopia.RegistrarDecisaoUnidadeSucessora(ctx, d); err != nil {
					fmt.Fprintf(stderr, "AVISO: erro ao gravar decisão na cópia: %v\n", err)
				} else {
					decisoesUnidades = append(decisoesUnidades, d)
					if dec == "sim" {
						recalcularResumo = true
					}
				}
			}
		}
	}

	if recalcularResumo {
		qtAntes := resumo.TotalDepoisQt
		vlAntes := resumo.TotalDepoisVl
		fmt.Fprintf(stdout, "Reexecutando dbt na cópia local (%s) após decisões que alteram valores...\n", cfgCopia.DBName)
		tRecalc := time.Now()
		resRun2, err := mensal.ExecutarDBT(ctx, dbtLocal, "", "run", filepath.Join(pasta, "dbt-preparar-decisoes-run.log"))
		if err != nil {
			estado.Erro = err.Error()
			_ = mensal.SalvarEstado(pasta, estado)
			fmt.Fprintf(stderr, "ERRO: %v\n", err)
			return "", 1
		}
		resTest2, err := mensal.ExecutarDBT(ctx, dbtLocal, "", "test", filepath.Join(pasta, "dbt-preparar-decisoes-test.log"))
		if err != nil {
			estado.Erro = err.Error()
			_ = mensal.SalvarEstado(pasta, estado)
			fmt.Fprintf(stderr, "ERRO: %v\n", err)
			return "", 1
		}
		estado.Tempos["dbt_preparar_decisoes"] = time.Since(tRecalc).Round(time.Millisecond).String()
		resumo, err = montarResumo(resRun2, resTest2)
		if err != nil {
			fmt.Fprintf(stderr, "ERRO ao remontar resumo após decisões: %v\n", err)
			return "", 1
		}
		if err := mensal.SalvarDetalhesResumo(pasta, resumo); err != nil {
			fmt.Fprintf(stderr, "ERRO ao salvar resumo atualizado: %v\n", err)
			return "", 1
		}
		fmt.Fprintf(stdout, "\nDiferença após decisões: %d -> %d contrato(s) (%+d), %.2f -> %.2f (%+.2f)\n\n",
			qtAntes, resumo.TotalDepoisQt, resumo.TotalDepoisQt-qtAntes,
			vlAntes, resumo.TotalDepoisVl, resumo.TotalDepoisVl-vlAntes)
		fmt.Fprintln(stdout, mensal.FormatarResumo(resumo))
	}

	if err := registro.Erro(); err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return "", 1
	}
	manifesto := mensal.ManifestoPreparar{
		ExecucaoID:          estado.ID,
		DataDownload:        dlData,
		PeriodoAte:          perAte,
		Encoding:            *encoding,
		CSVContratos:        csvPath,
		CSVContratosSHA256:  csvHash,
		ClassificacaoDir:    classDirFinal,
		DocsManifesto:       docsManifestoAbs,
		DocsManifestoSHA:    docsManifestoSHA,
		OrigemFingerprint:   fpOrigem,
		EsperadoTotalQt:     resumo.TotalDepoisQt,
		EsperadoTotalVl:     resumo.TotalDepoisVl,
		EsperadoPorAno:      resumo.SomasPorAno,
		EsperadoPagoSoma:    resumo.PagoSomaDepois,
		EsperadoPagoTodos:   resumo.PagoTodosDepois,
		EsperadoPagoMedido:  resumo.PagoMedido,
		EsperadoManchete:    resumo.MancheteDepois,
		EsperadoDataSigef:   resumo.SigefDepois,
		EsperadoDataSicop:   resumo.SicopDepois,
		ConferenciasAceitas: conferenciasAceitas,
		DecisoesUnidades:    decisoesUnidades,
	}
	if err := mensal.SalvarManifestoPreparar(pasta, manifesto); err != nil {
		fmt.Fprintf(stderr, "ERRO ao salvar manifesto-preparar.json: %v\n", err)
		return "", 1
	}

	estado.Etapa = "preparado"
	estado.Erro = ""
	_ = mensal.SalvarEstado(pasta, estado)

	fmt.Fprintf(stdout, "[7/7] Preparo concluído na pasta %s. Nada foi gravado na origem (%s).\n", pasta, cfgOrigem.DBName)
	fmt.Fprintf(stdout, "Para aplicar: ingest aplicar --raiz %s --pasta %s (com --producao, --papel-leitura e --site-url para a produção, ou --destino-db <banco> para uma cópia local)\n", raiz, pasta)
	return pasta, 0
}

// esperaSite é o ritmo da conferência do site. As guardas se somam: a página
// inicial guarda por 5 minutos (CACHE_TTL_SECONDS) uma data de carga que já podia
// estar guardada havia quase 5, e a resposta ainda vale mais 1 minuto fora da API
// (Cache-Control). São até 11 minutos; o limite passa um pouco disso.
var esperaSite = mensal.EsperaSite{Pausa: 2 * time.Second, Intervalo: time.Minute, Confirma: 20 * time.Second, Limite: 12 * time.Minute}

// orientacaoSite diz o que fazer quando a conferência do site falha depois da troca.
func orientacaoSite(err error) string {
	if errors.Is(err, mensal.ErrSiteDiverge) {
		return "A atualização já está aplicada. Primeiro, espere alguns minutos e repita o mesmo 'ingest aplicar': ele só confere o site de novo, sem gravar os dados outra vez.\n" +
			"Se os números continuarem diferentes, a segunda opção é reverter com 'ingest desfazer'."
	}
	return "Use 'ingest desfazer' se precisar reverter."
}

func runAplicar(args []string, stdin io.Reader, stdout, stderr io.Writer, logger *slog.Logger) int {
	fs := flag.NewFlagSet("aplicar", flag.ContinueOnError)
	fs.SetOutput(stderr)
	raizFlag := fs.String("raiz", os.Getenv("ATUALIZACAO_RAIZ"), "Pasta raiz fora do repositório (0700)")
	pastaFlag := fs.String("pasta", "", "Pasta da execução preparada pelo comando preparar")
	destinoDB := fs.String("destino-db", "", "Banco de destino (padrão: POSTGRES_DB com --producao, LOCAL_POSTGRES_DB sem)")
	producao := fs.Bool("producao", false, "Confirma explicitamente que o destino é PRODUÇÃO")
	dbtCmd := fs.String("dbt-cmd", os.Getenv("ATUALIZACAO_DBT_CMD"), "Comando para rodar o dbt (recebe DBT_ALVO, DBT_DB, DBT_SCHEMA_SUFFIX, DBT_ACAO e POSTGRES_* do banco do passo)")
	discoCmd := fs.String("disco-cmd", os.Getenv("ATUALIZACAO_DISCO_CMD"), "Comando que imprime os bytes livres no disco do banco (recebe DISCO_ALVO: local ou producao)")
	papelLeitura := fs.String("papel-leitura", os.Getenv("POSTGRES_READONLY_ROLE"), "Role somente leitura da API")
	siteURL := fs.String("site-url", os.Getenv("ATUALIZACAO_SITE_URL"), "URL do site para conferência automática após a troca (1 pedido/2s)")
	backupDirFlag := fs.String("backup-dir", "", "Pasta do backup (padrão: pasta da execução)")
	pularSite := fs.Bool("pular-site", false, "Pula a conferência HTTP do site")
	lockTimeout := fs.Duration("lock-timeout", 5*time.Second, "Tempo máximo de espera por trava na troca de esquemas")

	if err := fs.Parse(args); err != nil {
		return 1
	}

	if *producao && (*pularSite || strings.TrimSpace(*siteURL) == "") {
		fmt.Fprintln(stderr, "ERRO: aplicar --producao exige --site-url (ou ATUALIZACAO_SITE_URL) e não permite --pular-site")
		return 1
	}
	if !*producao {
		if _, err := configLocal(); err != nil {
			fmt.Fprintf(stderr, "ERRO: sem --producao, o destino é sempre uma cópia local: %v. Para a produção, informe --producao, --papel-leitura e --site-url.\n", err)
			return 1
		}
	}

	raiz, err := mensal.ValidarRaiz(*raizFlag)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	travaLocal, err := mensal.AdquirirTravaLocal(raiz)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	defer travaLocal.Liberar()

	pasta := strings.TrimSpace(*pastaFlag)
	if pasta == "" {
		fmt.Fprintln(stderr, "ERRO: informe --pasta <pasta-da-execucao> gerada pelo comando preparar")
		return 1
	}
	manifesto, err := mensal.CarregarManifestoPreparar(pasta)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	estado, err := carregarEstadoPasta(pasta)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	if estado.Etapa == "falha_restauracao" {
		fmt.Fprintln(stderr, "============================================================")
		fmt.Fprintln(stderr, "ATENÇÃO: EXECUÇÃO BLOQUEADA POR FALHA ANTERIOR NA RESTAURAÇÃO")
		fmt.Fprintf(stderr, "Erro registrado: %s\n", estado.Erro)
		fmt.Fprintln(stderr, "Esta etapa NÃO é retomável automaticamente. O esquema backup_anterior foi mantido.")
		fmt.Fprintf(stderr, "Próximo passo: confira o estado de raw.* e control.*, restaure manualmente de backup_anterior ou de %s/backup-antes.dump, e só então inicie um novo preparar.\n", pasta)
		fmt.Fprintln(stderr, "============================================================")
		return 1
	}

	// Destino: servidor certo e papel da API, antes de qualquer gravação ou backup.
	ctx := context.Background()
	al, err := abrirAlvo(ctx, *producao, true, *destinoDB, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	conn, cfg := al.conn, al.cfg
	defer conn.Close(ctx)
	if err := al.exigirPapel(ctx, *papelLeitura); err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	if estado.Destino != "" && estado.Destino != al.chave() {
		fmt.Fprintln(stderr, "ERRO: esta execução já começou em outro destino, e o backup guardado é de lá. Rode preparar de novo para aplicar neste.")
		return 1
	}
	noBanco, err := mensal.LerExecucaoNoBanco(ctx, conn, manifesto.ExecucaoID)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	if estado.Concluida {
		if noBanco.Etapa == "desfeito" {
			fmt.Fprintf(stderr, "ERRO: a execução %s foi concluída e depois desfeita. Rode preparar de novo.\n", estado.ID)
			return 1
		}
		fmt.Fprintf(stdout, "A execução %s já foi concluída anteriormente.\n", estado.ID)
		return 0
	}
	// O processo pode ter morrido entre a gravação no banco e a do estado.json.
	switch {
	case noBanco.Etapa == "trocado" && estado.Etapa == "dbt_ok":
		estado.Etapa = "trocado"
	case noBanco.Etapa == "desfeito" && (estado.Etapa == "gravado" || estado.Etapa == "dbt_ok" || estado.Etapa == "trocado"):
		fmt.Fprintf(stdout, "A execução %s foi desfeita no banco; recomeça da gravação.\n", estado.ID)
		estado.Etapa = "backup"
	}

	alvoLabel := "DESTINO: " + al.rotulo()
	fmt.Fprintln(stdout, "============================================================")
	fmt.Fprintln(stdout, alvoLabel)
	fmt.Fprintf(stdout, "EXECUÇÃO: %s (etapa atual: %s)\n", manifesto.ExecucaoID, estado.Etapa)
	fmt.Fprintln(stdout, "============================================================")

	// 1. Conferir hashes dos arquivos do preparo
	hashAtual, _, err := mensal.HashArquivo(manifesto.CSVContratos)
	if err != nil || hashAtual != manifesto.CSVContratosSHA256 {
		fmt.Fprintf(stderr, "ERRO: o arquivo CSV (%s) mudou ou sumiu desde o preparar\n", manifesto.CSVContratos)
		return 1
	}
	if manifesto.DocsManifesto != "" {
		dh, _, err := mensal.HashArquivo(manifesto.DocsManifesto)
		if err != nil || dh != manifesto.DocsManifestoSHA {
			fmt.Fprintf(stderr, "ERRO: o manifesto de documentos (%s) mudou desde o preparar\n", manifesto.DocsManifesto)
			return 1
		}
	}

	// 2. Trava no banco de destino
	if err := mensal.AdquirirTravaBanco(ctx, conn); err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	defer mensal.LiberarTravaBanco(ctx, conn)

	// 3. Conferir se o destino mudou desde o preparar (apenas se ainda não gravou nesta execução)
	if estado.Etapa == "preparado" || estado.Etapa == "backup" {
		fpAtual, err := mensal.CalcularImpressaoDigital(ctx, conn)
		if err != nil {
			fmt.Fprintf(stderr, "ERRO ao verificar estado do banco de destino: %v\n", err)
			return 1
		}
		if !fpAtual.Igual(manifesto.OrigemFingerprint) {
			ultima, err := mensal.LerExecucaoNoBanco(ctx, conn, "")
			if err != nil {
				fmt.Fprintf(stderr, "ERRO: %v\n", err)
				return 1
			}
			if ultima.Aberta() {
				comando := "ingest desfazer --destino-db " + cfg.DBName
				if *producao {
					comando = "ingest desfazer --producao --papel-leitura <papel>"
				}
				fmt.Fprintf(stderr, "ERRO: o banco de destino tem a execução %s gravada e não concluída (etapa %q); ela parou no meio. Rode %q para voltar ao que era e depois repita o aplicar.\n", ultima.ID, ultima.Etapa, comando)
				return 1
			}
			fmt.Fprintln(stderr, "ERRO: o banco de destino mudou desde o preparar (contratos, classificação, documentos, tabelas de control ou datas diferem). Rode preparar novamente.")
			return 1
		}
	}

	// 4. Mostrar resumo e exigir "sim" exato (R2)
	scAplicar := bufio.NewScanner(stdin)
	if b, err := os.ReadFile(filepath.Join(pasta, "resumo.txt")); err == nil {
		fmt.Fprintln(stdout, string(b))
	}
	fmt.Fprintf(stdout, "%s\nDigite \"sim\" para aplicar esta atualização: ", alvoLabel)
	if !lerConfirmacaoSimScanner(scAplicar) {
		fmt.Fprintln(stdout, "Aplicação cancelada. Nada foi gravado.")
		return 0
	}

	// 5. Conferir espaço livre real (estação, backup e banco) com base no tamanho do banco (R40a)
	tamBanco, err := mensal.TamanhoBancoBytes(ctx, conn)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	backupDir := strings.TrimSpace(*backupDirFlag)
	if backupDir == "" {
		backupDir = pasta
	}
	resEsp, err := mensal.VerificarEspacoTodosDiscos(ctx, conn, al.disco(*discoCmd), raiz, backupDir, tamBanco)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	if len(resEsp.NaoMedidos) > 0 {
		fmt.Fprintf(stdout, "AVISO: não foi possível medir o espaço livre em todos os discos (tamanho do banco: %d MB):\n", tamBanco>>20)
		for _, m := range resEsp.NaoMedidos {
			fmt.Fprintf(stdout, "  - %s\n", m)
		}
		fmt.Fprint(stdout, `Confirme que há espaço suficiente (pelo menos 2x o tamanho do banco) digitando "sim": `)
		if !lerConfirmacaoSimScanner(scAplicar) {
			fmt.Fprintln(stdout, "Aplicação cancelada. Nada foi gravado.")
			return 0
		}
	}

	// 6. Backup testado com pg_dump + SHA-256 + restauração em banco local temporário (R40)
	if estado.Etapa == "preparado" {
		fmt.Fprintln(stdout, "[1/5] Gerando e testando backup (pg_dump + SHA-256 + restauração em banco temporário)...")
		tBkp := time.Now()
		dumpPath := filepath.Join(backupDir, "backup-antes.dump")
		hashBkp, tamBkp, err := mensal.FazerETestarBackup(ctx, conn, cfg, al.local, dumpPath)
		if err != nil {
			estado.Erro = err.Error()
			_ = mensal.SalvarEstado(pasta, estado)
			fmt.Fprintf(stderr, "ERRO no backup: %v\n", err)
			return 1
		}
		estado.Etapa = "backup"
		estado.Destino = al.chave()
		estado.Tempos["backup"] = time.Since(tBkp).Round(time.Millisecond).String()
		_ = mensal.SalvarEstado(pasta, estado)
		fmt.Fprintf(stdout, "  Backup validado: %d MB (SHA-256 %s...)\n", tamBkp>>20, hashBkp[:12])
	}

	// 7. Guardar tabelas brutas e gravar no destino (R41, R44)
	if estado.Etapa == "backup" {
		fmt.Fprintln(stdout, "[2/5] Guardando tabelas brutas anteriores e gravando dados...")
		tGrava := time.Now()
		rows, _, err := normalizer.LoadAndPrepareCSV(manifesto.CSVContratos, manifesto.Encoding)
		if err != nil {
			fmt.Fprintf(stderr, "ERRO ao reler CSV validado: %v\n", err)
			return 1
		}
		if _, err := mensal.GuardarTabelasBrutas(ctx, conn, manifesto.ExecucaoID); err != nil {
			fmt.Fprintf(stderr, "ERRO ao guardar tabelas brutas: %v\n", err)
			return 1
		}
		pgDestino, err := sink.NewPostgresSink(ctx, cfg)
		if err != nil {
			reverterAntesDaTroca(ctx, conn, pasta, &estado, stderr, "abrir sink de destino", err)
			return 1
		}
		defer pgDestino.Close(ctx)

		gravarErr := func() error {
			if _, err := pgDestino.Upsert(ctx, rows, sink.UpsertOptions{
				DataDownload: manifesto.DataDownload,
				PeriodoAte:   manifesto.PeriodoAte,
			}); err != nil {
				return fmt.Errorf("upsert de contratos: %w", err)
			}
			if manifesto.ClassificacaoDir != "" {
				codigos, _, _, err := classificacao.LerPasta(manifesto.ClassificacaoDir)
				if err != nil {
					return fmt.Errorf("ler classificação: %w", err)
				}
				if _, err := pgDestino.GuardarClassificacao(ctx, codigos, false); err != nil {
					return fmt.Errorf("gravar classificação: %w", err)
				}
			}
			if manifesto.DocsManifesto != "" {
				if _, err := carregarDocumentosNoBanco(ctx, pgDestino, manifesto.DocsManifesto, logger); err != nil {
					return fmt.Errorf("gravar documentos: %w", err)
				}
			}
			for _, c := range manifesto.ConferenciasAceitas {
				if err := pgDestino.RegistrarConferenciaAceita(ctx, c); err != nil {
					return fmt.Errorf("gravar conferência aceita: %w", err)
				}
			}
			for _, d := range manifesto.DecisoesUnidades {
				if err := pgDestino.RegistrarDecisaoUnidadeSucessora(ctx, d); err != nil {
					return fmt.Errorf("gravar decisão de unidade: %w", err)
				}
			}
			return nil
		}()
		if gravarErr != nil {
			reverterAntesDaTroca(ctx, conn, pasta, &estado, stderr, "gravação", gravarErr)
			return 1
		}
		estado.Etapa = "gravado"
		estado.Tempos["gravar"] = time.Since(tGrava).Round(time.Millisecond).String()
		_ = mensal.SalvarEstado(pasta, estado)
	}

	// 8. Rodar dbt nos esquemas *_novo + comparar totais com o resumo (R42, R44)
	if estado.Etapa == "gravado" {
		fmt.Fprintln(stdout, "[3/5] Montando esquemas *_novo com dbt run + dbt test e conferindo totais...")
		tDBT := time.Now()
		_, runErr := mensal.ExecutarDBT(ctx, al.dbt(*dbtCmd), "_novo", "run", filepath.Join(pasta, "dbt-aplicar-run.log"))
		var testErr, cmpErr error
		if runErr == nil {
			_, testErr = mensal.ExecutarDBT(ctx, al.dbt(*dbtCmd), "_novo", "test", filepath.Join(pasta, "dbt-aplicar-test.log"))
		}
		if runErr == nil && testErr == nil {
			cmpErr = mensal.CompararTotaisComResumo(ctx, conn, "marts_novo", manifesto)
		}
		if falhou := primeiroErro(runErr, testErr, cmpErr); falhou != nil {
			reverterAntesDaTroca(ctx, conn, pasta, &estado, stderr, "dbt/comparação antes da troca", falhou)
			return 1
		}
		estado.Etapa = "dbt_ok"
		estado.Tempos["dbt_novo"] = time.Since(tDBT).Round(time.Millisecond).String()
		_ = mensal.SalvarEstado(pasta, estado)
	}

	// 9. Troca atômica dos esquemas (R42, R43)
	if estado.Etapa == "dbt_ok" {
		fmt.Fprintln(stdout, "[4/5] Executando troca atômica dos esquemas...")
		tTroca := time.Now()
		if err := mensal.TrocarEsquemas(ctx, conn, manifesto.ExecucaoID, *papelLeitura, *lockTimeout); err != nil {
			reverterAntesDaTroca(ctx, conn, pasta, &estado, stderr, "troca de esquemas", err)
			return 1
		}
		estado.Etapa = "trocado"
		estado.Tempos["troca"] = time.Since(tTroca).Round(time.Millisecond).String()
		_ = mensal.SalvarEstado(pasta, estado)
	}

	// 10. Conferência do site, acervo e fechamento (R9, R11, R45)
	fmt.Fprintln(stdout, "[5/5] Conferindo site e atualizando acervo...")
	if *producao && (*pularSite || strings.TrimSpace(*siteURL) == "") {
		estado.Erro = "conferência do site obrigatória em --producao"
		_ = mensal.SalvarEstado(pasta, estado)
		fmt.Fprintln(stderr, "ERRO: aplicar --producao não pode concluir sem endereço do site (--site-url).")
		return 1
	}
	if !*pularSite && strings.TrimSpace(*siteURL) != "" {
		espera := esperaSite
		espera.Aviso = func(msg string) { fmt.Fprintf(stdout, "  Esperando o site: %s\n", msg) }
		if err := mensal.ConferirSitePublico(ctx, *siteURL, espera, &manifesto); err != nil {
			estado.Erro = err.Error()
			_ = mensal.SalvarEstado(pasta, estado)
			fmt.Fprintf(stderr, "ERRO na conferência do site (%s): %v\n%s\n", *siteURL, err, orientacaoSite(err))
			return 1
		}
		fmt.Fprintf(stdout, "  Conferência do site (%s): rotas HTTP 200, manchete, totais por ano e datas conferem.\n", *siteURL)
	}

	_, _ = conn.Exec(ctx, `UPDATE control.execucao_atualizacao SET etapa = 'concluido' WHERE execucao_id = $1`, manifesto.ExecucaoID)

	acervoDir := filepath.Join(raiz, "acervo")
	if err := mensal.PromoverParaAcervo(manifesto.CSVContratos, acervoDir, "contratos.csv"); err != nil {
		fmt.Fprintf(stderr, "AVISO: erro ao atualizar acervo: %v\n", err)
	}

	estado.Etapa = "concluido"
	estado.Concluida = true
	estado.Erro = ""
	_ = mensal.SalvarEstado(pasta, estado)

	if antigas, err := mensal.ListarExecucoesAntigas(raiz); err == nil && len(antigas) > 0 {
		fmt.Fprintf(stdout, "Execuções antigas disponíveis para limpeza manual: %s\n", strings.Join(antigas, ", "))
	}
	fmt.Fprintf(stdout, "Atualização %s aplicada com sucesso em %s.\n", manifesto.ExecucaoID, cfg.DBName)
	return 0
}

func runAtualizarMensal(args []string, stdin io.Reader, stdout, stderr io.Writer, logger *slog.Logger) int {
	fs := flag.NewFlagSet("atualizar-mensal", flag.ContinueOnError)
	fs.SetOutput(stderr)
	raizFlag := fs.String("raiz", os.Getenv("ATUALIZACAO_RAIZ"), "Pasta raiz fora do repositório (0700)")
	origemDB := fs.String("origem-db", "", "Banco de origem no servidor local (padrão: LOCAL_POSTGRES_DB)")
	copiaDB := fs.String("copia-db", os.Getenv("ATUALIZACAO_COPIA_DB"), "Banco de cópia local")
	destinoDB := fs.String("destino-db", "", "Banco de destino para aplicar (padrão: POSTGRES_DB com --producao, o de --origem-db sem)")
	producao := fs.Bool("producao", false, "Confirma que o destino é PRODUÇÃO")
	dbtCmd := fs.String("dbt-cmd", os.Getenv("ATUALIZACAO_DBT_CMD"), "Comando para rodar o dbt")
	discoCmd := fs.String("disco-cmd", os.Getenv("ATUALIZACAO_DISCO_CMD"), "Comando que imprime os bytes livres no disco do banco (recebe DISCO_ALVO: local ou producao)")
	baseURL := fs.String("base", os.Getenv("PORTAL_API_BASE"), "URL base da API do portal")
	csvInformado := fs.String("csv", "", "Arquivo CSV de contratos já baixado")
	dataDownload := fs.String("data-download", "", "Data do download (AAAA-MM-DD)")
	periodoAte := fs.String("periodo-ate", "", "Data final do período pedido (AAAA-MM-DD)")
	encoding := fs.String("encoding", "windows-1252", "Encoding do CSV")
	classificar := fs.Bool("classificar", false, "Lê classificação dos meses novos no portal")
	classificacaoDir := fs.String("classificacao-dir", "", "Pasta de classificação já baixada")
	lerFichasFlag := fs.Bool("ler-fichas", false, "Lê fichas dos originais trocados no portal")
	docsManifesto := fs.String("docs-manifesto", "", "Manifesto JSON de empenhos/pagamentos")
	papelLeitura := fs.String("papel-leitura", os.Getenv("POSTGRES_READONLY_ROLE"), "Role somente leitura da API")
	siteURL := fs.String("site-url", os.Getenv("ATUALIZACAO_SITE_URL"), "URL do site para conferência")
	soResumo := fs.Bool("so-resumo", false, "Executa apenas o preparar sem chamar aplicar")
	naoInterativo := fs.Bool("nao-interativo", false, "Não faz perguntas de decisão no preparar")
	ignorarJanela := fs.Bool("ignorar-janela-contabil", false, "Ignora aviso da janela contábil")

	if err := fs.Parse(args); err != nil {
		return 1
	}

	stdin = leitorPorLinha{stdin}

	// Com --producao, o que faria o aplicar recusar aparece antes do download.
	if *producao && !*soResumo {
		if strings.TrimSpace(*siteURL) == "" {
			fmt.Fprintln(stderr, "ERRO: --producao exige --site-url (ou ATUALIZACAO_SITE_URL)")
			return 1
		}
		ctx := context.Background()
		al, err := abrirAlvo(ctx, true, true, *destinoDB, stderr)
		if err == nil {
			err = al.exigirPapel(ctx, *papelLeitura)
			al.conn.Close(ctx)
		}
		if err != nil {
			fmt.Fprintf(stderr, "ERRO: %v\n", err)
			return 1
		}
	}

	prepArgs := []string{"--raiz", *raizFlag, "--copia-db", *copiaDB, "--dbt-cmd", *dbtCmd, "--disco-cmd", *discoCmd, "--encoding", *encoding}
	if *origemDB != "" {
		prepArgs = append(prepArgs, "--origem-db", *origemDB)
	}
	if *baseURL != "" {
		prepArgs = append(prepArgs, "--base", *baseURL)
	}
	if *csvInformado != "" {
		prepArgs = append(prepArgs, "--csv", *csvInformado)
	}
	if *dataDownload != "" {
		prepArgs = append(prepArgs, "--data-download", *dataDownload)
	}
	if *periodoAte != "" {
		prepArgs = append(prepArgs, "--periodo-ate", *periodoAte)
	}
	if *classificar {
		prepArgs = append(prepArgs, "--classificar")
	}
	if *classificacaoDir != "" {
		prepArgs = append(prepArgs, "--classificacao-dir", *classificacaoDir)
	}
	if *lerFichasFlag {
		prepArgs = append(prepArgs, "--ler-fichas")
	}
	if *docsManifesto != "" {
		prepArgs = append(prepArgs, "--docs-manifesto", *docsManifesto)
	}
	if *naoInterativo {
		prepArgs = append(prepArgs, "--nao-interativo")
	}
	if *ignorarJanela {
		prepArgs = append(prepArgs, "--ignorar-janela-contabil")
	}

	pasta, code := executarPreparar(prepArgs, stdin, stdout, stderr, logger)
	if code != 0 || *soResumo || pasta == "" {
		return code
	}

	apArgs := []string{"--raiz", *raizFlag, "--pasta", pasta, "--dbt-cmd", *dbtCmd, "--disco-cmd", *discoCmd}
	if *destinoDB != "" {
		apArgs = append(apArgs, "--destino-db", *destinoDB)
	} else if *origemDB != "" && !*producao {
		apArgs = append(apArgs, "--destino-db", *origemDB)
	}
	if *producao {
		apArgs = append(apArgs, "--producao")
	}
	if *papelLeitura != "" {
		apArgs = append(apArgs, "--papel-leitura", *papelLeitura)
	}
	if *siteURL != "" {
		apArgs = append(apArgs, "--site-url", *siteURL)
	}
	return runAplicar(apArgs, stdin, stdout, stderr, logger)
}

func runDesfazer(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("desfazer", flag.ContinueOnError)
	fs.SetOutput(stderr)
	destinoDB := fs.String("destino-db", "", "Banco alvo (padrão: POSTGRES_DB com --producao, LOCAL_POSTGRES_DB sem)")
	producao := fs.Bool("producao", false, "Confirma explicitamente que o alvo é PRODUÇÃO")
	acervoDir := fs.String("acervo", "", "Pasta acervo/ local para restaurar arquivos (opcional)")
	papelLeitura := fs.String("papel-leitura", os.Getenv("POSTGRES_READONLY_ROLE"), "Role somente leitura da API")
	lockTimeout := fs.Duration("lock-timeout", 5*time.Second, "Tempo máximo de espera por trava")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	ctx := context.Background()
	al, err := abrirAlvo(ctx, *producao, false, *destinoDB, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	conn := al.conn
	defer conn.Close(ctx)
	if err := al.exigirPapel(ctx, *papelLeitura); err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}

	plano, err := mensal.InspecionarDesfazer(ctx, conn)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	if plano.JaDesfeita {
		fmt.Fprintf(stdout, "A última execução (%s) já foi desfeita anteriormente. Nada a fazer.\n", plano.ExecucaoID)
		return 0
	}

	fmt.Fprintf(stdout, "PLANO DE DESFAZER\n  Destino: %s\n", al.rotulo())
	fmt.Fprintf(stdout, "  Execução: %s (etapa: %s)\n", plano.ExecucaoID, plano.Etapa)
	fmt.Fprintf(stdout, "  Voltar esquemas (*_anterior -> ativos): %t\n", plano.VoltaEsquemas)
	fmt.Fprintf(stdout, "  Voltar tabelas brutas e controle (backup_anterior): %t\n", plano.VoltaBrutas)
	if len(plano.ConferenciasPosteriores) > 0 {
		fmt.Fprintf(stdout, "AVISO: existem %d conferência(s) aceita(s) DEPOIS desta execução que serão perdidas ao desfazer:\n", len(plano.ConferenciasPosteriores))
		for _, c := range plano.ConferenciasPosteriores {
			fmt.Fprintf(stdout, "  - %s | %s (%s)\n", c.Tipo, c.Chave, c.Data)
		}
	}
	fmt.Fprint(stdout, `Digite "sim" para desfazer esta atualização: `)
	if !lerConfirmacaoSim(stdin) {
		fmt.Fprintln(stdout, "Operação cancelada. Nada foi alterado.")
		return 0
	}

	res, err := mensal.DesfazerAtualizacao(ctx, conn, *papelLeitura, *acervoDir, *lockTimeout)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao desfazer: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Atualização %s desfeita: %d esquemas, %d tabelas brutas e %d arquivos do acervo restaurados.\n",
		res.ExecucaoID, res.EsquemasVoltaram, res.TabelasBrutasVoltaram, res.ArquivosAcervoVoltaram)
	return 0
}

func runRegistrarConferencia(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("registrar-conferencia", flag.ContinueOnError)
	fs.SetOutput(stderr)
	tipo := fs.String("tipo", "", "Tipo (assinatura, original, final, renovacao_valor_total, valor_excluido, maior_contrato, maior_fornecedor, maior_aumento, excecao_cadastro_tardio)")
	ug := fs.String("ug", "", "Código da unidade gestora")
	gestao := fs.String("gestao", "", "Código da gestão")
	contrato := fs.String("contrato", "", "Número do contrato")
	contratoRel := fs.String("contrato-relacionado", "", "Número do contrato relacionado (obrigatório em renovacao_valor_total)")
	chave := fs.String("chave", "", "Chave (para destaques: UG|numero ou raiz CNPJ)")
	valor := fs.String("valor", "", "Valor conferido (ex: 12345.67)")
	vlOrig := fs.String("original", "", "Valor original publicado na data da conferência (opcional)")
	vlAtual := fs.String("atual", "", "Valor atual publicado na data da conferência (opcional)")
	situacao := fs.String("situacao", "", "Situação publicada na data da conferência (opcional)")
	assinatura := fs.String("assinatura", "", "Data de assinatura publicada AAAA-MM-DD (opcional)")
	inicioPeriodo := fs.String("inicio-periodo", "", "Início do período novo AAAA-MM-DD (obrigatório em renovacao_valor_total)")
	fimPeriodo := fs.String("fim-periodo", "", "Fim do período novo AAAA-MM-DD (obrigatório em renovacao_valor_total)")
	texto := fs.String("texto", "", "Texto/motivo da conferência")
	fonte := fs.String("fonte", "", "Fonte oficial da conferência")
	urlFonte := fs.String("url", "", "URL da fonte (opcional)")
	dataConf := fs.String("data", "", "Data da conferência AAAA-MM-DD (padrão: hoje)")
	destinoDB := fs.String("destino-db", "", "Banco em que registrar (padrão: POSTGRES_DB com --producao, LOCAL_POSTGRES_DB sem)")
	producao := fs.Bool("producao", false, "Registra em PRODUÇÃO")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	ctx := context.Background()
	al, err := abrirAlvo(ctx, *producao, false, *destinoDB, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	defer al.conn.Close(ctx)
	pgSink, err := sink.NewPostgresSink(ctx, al.cfg)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	defer pgSink.Close(ctx)

	strPtr := func(s string) *string {
		s = strings.TrimSpace(s)
		if s == "" {
			return nil
		}
		return &s
	}

	err = pgSink.RegistrarConferenciaAceita(ctx, sink.ConferenciaAceita{
		Tipo:                  *tipo,
		CodUnidadeGestora:     *ug,
		CodGestao:             *gestao,
		NuContrato:            *contrato,
		NuContratoRelacionado: strPtr(*contratoRel),
		Chave:                 *chave,
		VlConta:               strPtr(*valor),
		VlOriginalConferido:   strPtr(*vlOrig),
		VlAtualConferido:      strPtr(*vlAtual),
		DsSituacaoConferida:   strPtr(*situacao),
		DtAssinaturaConferida: strPtr(*assinatura),
		DtInicioPeriodo:       strPtr(*inicioPeriodo),
		DtFimPeriodo:          strPtr(*fimPeriodo),
		Texto:                 *texto,
		Fonte:                 *fonte,
		URLFonte:              *urlFonte,
		DtConferencia:         *dataConf,
	})
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Conferência registrada em control.conferencia_aceita: %s.\n", al.rotulo())
	return 0
}

func runDecidirUnidade(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("decidir-unidade", flag.ContinueOnError)
	fs.SetOutput(stderr)
	origem := fs.String("origem", "", "Código da unidade gestora de origem")
	destino := fs.String("destino", "", "Código da unidade gestora de destino")
	decisao := fs.String("decisao", "", "Decisão: sim, nao ou depois")
	qt := fs.Int("contratos", 0, "Quantidade de contratos em comum")
	periodo := fs.String("periodo", "", "Período aproximado")
	prova := fs.String("prova", "", "Descrição curta da evidência")
	destinoDB := fs.String("destino-db", "", "Banco em que registrar (padrão: POSTGRES_DB com --producao, LOCAL_POSTGRES_DB sem)")
	producao := fs.Bool("producao", false, "Registra em PRODUÇÃO")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	dec := strings.ToLower(strings.TrimSpace(*decisao))
	if *origem == "" || *destino == "" || (dec != "sim" && dec != "nao" && dec != "depois") {
		fmt.Fprintln(stderr, "ERRO: informe --origem, --destino e --decisao (sim|nao|depois)")
		return 1
	}
	ctx := context.Background()
	al, err := abrirAlvo(ctx, *producao, false, *destinoDB, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	defer al.conn.Close(ctx)
	pgSink, err := sink.NewPostgresSink(ctx, al.cfg)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	defer pgSink.Close(ctx)

	if err := pgSink.RegistrarDecisaoUnidadeSucessora(ctx, sink.DecisaoUnidadeSucessora{
		CodUnidadeOrigem:  *origem,
		CodUnidadeDestino: *destino,
		Decisao:           dec,
		QtContratos:       *qt,
		Periodo:           *periodo,
		Prova:             *prova,
	}); err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Decisão %q registrada para %s -> %s: %s.\n", dec, *origem, *destino, al.rotulo())
	return 0
}

func runInicializarAcervo(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("inicializar-acervo", flag.ContinueOnError)
	fs.SetOutput(stderr)
	raizFlag := fs.String("raiz", os.Getenv("ATUALIZACAO_RAIZ"), "Pasta raiz fora do repositório (0700)")
	origemFlag := fs.String("origem", "", "Pasta de origem cujos arquivos serão copiados para o acervo")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if strings.TrimSpace(*origemFlag) == "" {
		fmt.Fprintln(stderr, "ERRO: informe --origem <pasta>")
		return 1
	}
	raiz, err := mensal.ValidarRaiz(*raizFlag)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	acervoDir := filepath.Join(raiz, "acervo")
	n, err := mensal.InicializarAcervo(*origemFlag, acervoDir)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao inicializar acervo: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Acervo inicializado em %s: %d arquivo(s) copiado(s) com SHA-256 conferido.\n", acervoDir, n)
	return 0
}

func runLimparExecucoes(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("limpar-execucoes", flag.ContinueOnError)
	fs.SetOutput(stderr)
	raizFlag := fs.String("raiz", os.Getenv("ATUALIZACAO_RAIZ"), "Pasta raiz fora do repositório (0700)")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	raiz, err := mensal.ValidarRaiz(*raizFlag)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	antigas, err := mensal.ListarExecucoesAntigas(raiz)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao listar execuções antigas: %v\n", err)
		return 1
	}
	if len(antigas) == 0 {
		fmt.Fprintln(stdout, "Nenhuma execução antiga para limpar (as duas últimas concluídas ficam).")
		return 0
	}
	fmt.Fprintln(stdout, "Execuções antigas candidatas à remoção (as duas últimas concluídas ficam):")
	for _, nome := range antigas {
		fmt.Fprintf(stdout, "  - %s\n", nome)
	}
	fmt.Fprint(stdout, `Digite "sim" para apagar estas execuções antigas: `)
	if !lerConfirmacaoSim(stdin) {
		fmt.Fprintln(stdout, "Limpeza cancelada. Nada foi apagado.")
		return 0
	}
	removidas, err := mensal.LimparExecucoesAntigas(raiz, true)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao apagar execuções antigas: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Removida(s) %d execução(ões) antiga(s): %s\n", len(removidas), strings.Join(removidas, ", "))
	return 0
}

// --- Helpers internos ---

func lerConfirmacaoSim(r io.Reader) bool {
	return lerConfirmacaoSimScanner(bufio.NewScanner(r))
}

func lerConfirmacaoSimScanner(sc *bufio.Scanner) bool {
	if !sc.Scan() {
		return false
	}
	return strings.TrimSpace(sc.Text()) == "sim"
}

func lerDecisaoUnidadeScanner(sc *bufio.Scanner) string {
	if !sc.Scan() {
		return "depois"
	}
	v := strings.ToLower(strings.TrimSpace(sc.Text()))
	if v == "sim" || v == "nao" || v == "não" {
		if v == "não" {
			return "nao"
		}
		return v
	}
	return "depois"
}

func lerLinhaPadraoScanner(sc *bufio.Scanner, padrao string) string {
	if !sc.Scan() {
		return padrao
	}
	v := strings.TrimSpace(sc.Text())
	if v == "" {
		return padrao
	}
	return v
}

func strPtrOpt(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func formatarDataBR(iso string) string {
	if t, err := time.Parse("2006-01-02", strings.TrimSpace(iso)); err == nil {
		return t.Format("02/01/2006")
	}
	return iso
}

func primeiroErro(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

// reverterAntesDaTroca tenta restaurar raw.* e control.* a partir de backup_anterior
// após uma falha antes da troca. Se a restauração falhar, destaca o erro, mantém
// backup_anterior intacto, orienta o próximo passo e marca a etapa como não retomável.
func reverterAntesDaTroca(ctx context.Context, conn *pgx.Conn, pasta string, estado *mensal.EstadoExecucao, stderr io.Writer, motivo string, errOrig error) {
	_, errRest := mensal.RestaurarTabelasBrutas(ctx, conn)
	if errRest != nil {
		estado.Etapa = "falha_restauracao"
		estado.Erro = fmt.Sprintf("erro em %s: %v | FALHA AO RESTAURAR TABELAS BRUTAS: %v", motivo, errOrig, errRest)
		_ = mensal.SalvarEstado(pasta, *estado)
		fmt.Fprintln(stderr, "============================================================")
		fmt.Fprintln(stderr, "ATENÇÃO: FALHA AO RESTAURAR TABELAS BRUTAS APÓS ERRO!")
		fmt.Fprintf(stderr, "Erro original (%s): %v\n", motivo, errOrig)
		fmt.Fprintf(stderr, "Erro na restauração: %v\n", errRest)
		fmt.Fprintln(stderr, "O esquema backup_anterior foi mantido e esta etapa NÃO foi marcada como retomável.")
		fmt.Fprintln(stderr, "Os esquemas ativos do site não foram trocados, mas raw.* e control.* podem estar parciais.")
		fmt.Fprintf(stderr, "Próximo passo: restaure raw.* e control.* manualmente a partir de backup_anterior ou do arquivo %s/backup-antes.dump antes de rodar qualquer nova atualização.\n", pasta)
		fmt.Fprintln(stderr, "============================================================")
		return
	}
	estado.Etapa = "backup"
	estado.Erro = errOrig.Error()
	_ = mensal.SalvarEstado(pasta, *estado)
	fmt.Fprintf(stderr, "ERRO em %s (tabelas brutas restauradas e *_novo descartados; site intacto): %v\n", motivo, errOrig)
}

func carregarEstadoPasta(pasta string) (mensal.EstadoExecucao, error) {
	var st mensal.EstadoExecucao
	b, err := os.ReadFile(filepath.Join(pasta, "estado.json"))
	if err != nil {
		return st, fmt.Errorf("erro ao ler estado.json em %s: %w", pasta, err)
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return st, fmt.Errorf("estado.json inválido: %w", err)
	}
	if st.Tempos == nil {
		st.Tempos = map[string]string{}
	}
	return st, nil
}

var reSigefNum = regexp.MustCompile(`^[0-9]{4}CT[0-9]`)

func colString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(x)
	case time.Time:
		return x.Format("2006-01-02")
	default:
		return strings.TrimSpace(fmt.Sprint(x))
	}
}

func contarContratosPorSistema(ctx context.Context, conn *pgx.Conn, rows []normalizer.Row) (
	sigefNovos, sigefAus, sicopNovos, sicopAus int64,
	mesesNovosSigef []string, err error,
) {
	idxCol := map[string]int{}
	for i, c := range normalizer.ExpectedColumns {
		idxCol[c] = i
	}
	iUG, iGestao, iNum, iAss := idxCol["cdunidadegestora"], idxCol["cdgestao"], idxCol["nucontrato"], idxCol["dtassinatura"]

	type infoExist struct {
		sistema string
		visto   bool
	}
	existentes := make(map[string]infoExist, 100000)
	dbRows, err := conn.Query(ctx, `
		SELECT cdunidadegestora || '|' || coalesce(cdgestao, '') || '|' || nucontrato,
		       CASE WHEN nucontrato ~ '^[0-9]{4}CT[0-9]' THEN 'SIGEF' ELSE 'SICOP' END
		FROM raw.contratos
	`)
	if err != nil {
		return 0, 0, 0, 0, nil, err
	}
	defer dbRows.Close()
	for dbRows.Next() {
		var k, sis string
		if err := dbRows.Scan(&k, &sis); err != nil {
			return 0, 0, 0, 0, nil, err
		}
		existentes[k] = infoExist{sistema: sis}
	}
	if err := dbRows.Err(); err != nil {
		return 0, 0, 0, 0, nil, err
	}

	mesesSet := map[string]bool{}
	for _, r := range rows {
		if len(r) <= iAss {
			continue
		}
		ug := colString(r[iUG])
		gestao := colString(r[iGestao])
		num := colString(r[iNum])
		dtAss := colString(r[iAss])
		k := ug + "|" + gestao + "|" + num
		sis := "SICOP"
		if reSigefNum.MatchString(num) {
			sis = "SIGEF"
		}
		ex, ok := existentes[k]
		if !ok {
			if sis == "SIGEF" {
				sigefNovos++
				if len(dtAss) >= 7 {
					mesesSet[dtAss[:7]] = true
				}
			} else {
				sicopNovos++
			}
		} else {
			ex.visto = true
			existentes[k] = ex
		}
	}
	for _, ex := range existentes {
		if !ex.visto {
			if ex.sistema == "SIGEF" {
				sigefAus++
			} else {
				sicopAus++
			}
		}
	}
	for m := range mesesSet {
		mesesNovosSigef = append(mesesNovosSigef, m)
	}
	sort.Strings(mesesNovosSigef)
	return sigefNovos, sigefAus, sicopNovos, sicopAus, mesesNovosSigef, nil
}

func contratoNaSoma(ctx context.Context, conn *pgx.Conn, ug, num string) bool {
	var ok bool
	_ = conn.QueryRow(ctx, `
		SELECT coalesce(fl_conta_no_total AND NOT fl_depois_do_corte, false)
		FROM marts.mart_contrato
		WHERE cod_unidade_gestora = $1 AND nu_contrato = $2
	`, ug, num).Scan(&ok)
	return ok
}

// situacaoPublicada lê a situação como o dbt a compara depois, com o mesmo tratamento.
func situacaoPublicada(ctx context.Context, conn *pgx.Conn, ug, gestao, contrato string) (*string, error) {
	var sit *string
	err := conn.QueryRow(ctx, `
		SELECT ds_situacao FROM staging.stg_contratos
		WHERE cod_unidade_gestora = $1 AND cod_gestao = $2 AND nu_contrato = $3
		ORDER BY ds_situacao LIMIT 1`, ug, gestao, contrato).Scan(&sit)
	return sit, err
}

type fichaFechadaCandidata struct {
	CodUG        string
	CodGestao    string
	NuContrato   string
	ValorFechado float64
	VlOriginal   string
	VlAtual      string
	DtAssinatura string
	Nota         string
}

func resumirFichasOriginais(fichasDir string, trocados []sink.OriginalTrocado) (map[string]string, map[string]fichaFechadaCandidata, error) {
	out := map[string]string{}
	fechadas := map[string]fichaFechadaCandidata{}
	entries, err := os.ReadDir(fichasDir)
	if err != nil {
		return nil, nil, fmt.Errorf("pasta de fichas: %w", err)
	}
	porChave := map[string]fichas.Ficha{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".jsonl") {
			continue
		}
		lista, err := fichas.LerArquivo(filepath.Join(fichasDir, e.Name()))
		if err != nil {
			return nil, nil, fmt.Errorf("ficha guardada não pôde ser lida: %w", err)
		}
		for _, f := range lista {
			k := f.UnidadeGestora + "|" + f.Gestao + "|" + f.Numero
			porChave[k] = f
		}
	}
	for _, o := range trocados {
		k := o.CodUnidadeGestora + "|" + o.CodGestao + "|" + o.NuContrato
		f, ok := porChave[k]
		if !ok {
			continue
		}
		if f.SemFicha {
			out[k] = "sem ficha no portal"
			continue
		}
		vlMant, _ := strconv.ParseFloat(o.VlMantido, 64)
		vlNovo, _ := strconv.ParseFloat(o.VlNovo, 64)
		vlAtual, _ := strconv.ParseFloat(o.VlAtual, 64)
		base := fichas.Base{
			Chave:    fichas.Chave{UnidadeGestora: o.CodUnidadeGestora, Gestao: o.CodGestao, Numero: o.NuContrato},
			Original: fichas.Centavos(math.Round(vlNovo * 100)),
			Atual:    fichas.Centavos(math.Round(vlAtual * 100)),
		}
		calc := fichas.Calcular(f, base, nil)
		fechado := float64(calc.Calculado) / 100.0
		switch {
		case calc.Situacao == fichas.Corrigir:
			nota := fmt.Sprintf("conta %s fechou em %.2f (%d alterações)", calc.Conta, float64(calc.Assinatura)/100.0, len(f.Alteracoes))
			out[k] = nota
			fechadas[k] = fichaFechadaCandidata{
				CodUG:        o.CodUnidadeGestora,
				CodGestao:    o.CodGestao,
				NuContrato:   o.NuContrato,
				ValorFechado: float64(calc.Assinatura) / 100.0,
				VlOriginal:   o.VlNovo,
				VlAtual:      o.VlAtual,
				DtAssinatura: f.Assinatura,
				Nota:         nota,
			}
		case math.Abs(fechado-vlMant) < 0.01 && fechado > 0:
			nota := fmt.Sprintf("fecha em %.2f (%d alterações), igual ao mantido", fechado, len(f.Alteracoes))
			out[k] = nota
			fechadas[k] = fichaFechadaCandidata{
				CodUG:        o.CodUnidadeGestora,
				CodGestao:    o.CodGestao,
				NuContrato:   o.NuContrato,
				ValorFechado: fechado,
				VlOriginal:   o.VlNovo,
				VlAtual:      o.VlAtual,
				DtAssinatura: f.Assinatura,
				Nota:         nota,
			}
		case math.Abs(fechado-vlNovo) < 0.01 && fechado > 0:
			out[k] = fmt.Sprintf("fecha em %.2f (%d alterações), igual ao publicado", fechado, len(f.Alteracoes))
		default:
			out[k] = fmt.Sprintf("%d alterações; atual=%.2f, fechado=%.2f (conferir: %s)", len(f.Alteracoes), float64(f.Atual)/100.0, fechado, calc.Motivo)
		}
	}
	return out, fechadas, nil
}

func carregarDocumentosNoBanco(ctx context.Context, pg *sink.PostgresSink, manifestoPath string, logger *slog.Logger) (string, error) {
	debug.SetMemoryLimit(200 << 20)
	m, err := documentos.LerManifesto(manifestoPath)
	if err != nil {
		return "", err
	}
	base, err := pg.BaseDeContratos(ctx)
	if err != nil {
		return "", err
	}
	var linhas, comContrato int64
	for _, a := range m.Arquivos {
		r, err := documentos.Resumir(a, base)
		if err != nil {
			return "", err
		}
		if err := pg.SubstituirDocumentos(ctx, a, r); err != nil {
			return "", err
		}
		linhas += r.Linhas
		comContrato += r.ComContrato
		logger.Info("documentos carregados", "arquivo", filepath.Base(a.Caminho), "linhas", r.Linhas, "com_contrato", r.ComContrato)
	}
	return fmt.Sprintf("%d arquivo(s), %d linhas (%d com contrato)", len(m.Arquivos), linhas, comContrato), nil
}
