package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/mensal"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/normalizer"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/portal"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

func runAtualizarMensal(args []string, stdin io.Reader, stdout, stderr io.Writer, logger *slog.Logger) int {
	fs := flag.NewFlagSet("atualizar-mensal", flag.ContinueOnError)
	fs.SetOutput(stderr)
	raizFlag := fs.String("raiz", os.Getenv("ATUALIZACAO_RAIZ"), "Pasta raiz fora do repositório (0700)")
	baseURL := fs.String("base", os.Getenv("PORTAL_API_BASE"), "URL base da API do portal")
	csvInformado := fs.String("csv", "", "Arquivo CSV de contratos já baixado (R18)")
	dataDownload := fs.String("data-download", "", "Data do download do CSV (AAAA-MM-DD, R18/R24)")
	periodoAte := fs.String("periodo-ate", "", "Data final do período pedido ao portal (AAAA-MM-DD, R18/R21)")
	encoding := fs.String("encoding", "windows-1252", "Encoding do CSV de contratos")
	soResumo := fs.Bool("so-resumo", false, "Apenas baixa, valida e mostra o resumo sem gravar (R3)")
	retomar := fs.Bool("retomar", true, "Retoma execução interrompida do mesmo dia (R8)")
	papelLeitura := fs.String("papel-leitura", os.Getenv("POSTGRES_READONLY_ROLE"), "Role somente leitura da API")
	ignorarJanela := fs.Bool("ignorar-janela-contabil", false, "Prossegue sem aviso na janela de encerramento contábil (20/12 a 15/01)")

	if err := fs.Parse(args); err != nil {
		return 1
	}

	hoje := time.Now()
	if !*ignorarJanela && mensal.EmJanelaEncerramentoContabil(hoje) {
		fmt.Fprintln(stdout, "AVISO: estamos na janela de encerramento contábil (20/12 a 15/01).")
		fmt.Fprint(stdout, "Digite \"sim\" para continuar mesmo assim: ")
		if !lerConfirmacaoSim(stdin) {
			fmt.Fprintln(stdout, "Execução encerrada sem alterações.")
			return 0
		}
	}

	// 1. Preparar pasta raiz e trava local (R4, R7, R8)
	fmt.Fprintln(stdout, "[1/7] Preparando pasta de execução e trava...")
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

	if err := mensal.VerificarEspacoLivre(raiz, 256<<20); err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}

	pasta, estado, retomada, err := mensal.PrepararPastaExecucao(raiz, hoje, *retomar)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	if retomada {
		fmt.Fprintf(stdout, "Retomando execução %s a partir da etapa %q.\n", estado.ID, estado.Etapa)
	}

	// 2. Baixar ou usar CSV informado e validar (R13-R20)
	fmt.Fprintln(stdout, "[2/7] Obtendo e validando arquivo de contratos...")
	t0 := time.Now()
	csvPath := *csvInformado
	dlData := strings.TrimSpace(*dataDownload)
	perAte := strings.TrimSpace(*periodoAte)
	if csvPath == "" {
		if strings.TrimSpace(*baseURL) == "" {
			fmt.Fprintln(stderr, "ERRO: informe --csv ou --base (ou PORTAL_API_BASE)")
			return 1
		}
		dest := filepath.Join(pasta, fmt.Sprintf("contratos-%s.csv", hoje.Format("2006-01-02")))
		cli := portal.Cliente{
			Agente: "ComprasPublicasSC/1.0",
			Pausa:  2 * time.Second,
			HTTP:   &http.Client{Timeout: 2 * time.Minute},
		}
		_, _, _, err := mensal.BaixarContratos(context.Background(), cli, *baseURL, dest, hoje.Year(), logger)
		if err != nil {
			estado.Erro = err.Error()
			_ = mensal.SalvarEstado(pasta, estado)
			fmt.Fprintf(stderr, "ERRO no download: %v\n", err)
			return 2
		}
		csvPath = dest
		if dlData == "" {
			dlData = hoje.Format("2006-01-02")
		}
		if perAte == "" {
			perAte = fmt.Sprintf("%d-12-31", hoje.Year()+2)
		}
	} else if dlData == "" {
		dlData = hoje.Format("2006-01-02")
	}

	rows, stats, err := normalizer.LoadAndPrepareCSV(csvPath, *encoding)
	if err != nil {
		estado.Erro = err.Error()
		_ = mensal.SalvarEstado(pasta, estado)
		fmt.Fprintf(stderr, "ERRO DE VALIDAÇÃO: %v\n", err)
		return 1
	}
	estado.Etapa = "validado"
	estado.Tempos["download_validacao"] = time.Since(t0).Round(time.Millisecond).String()
	_ = mensal.SalvarEstado(pasta, estado)

	// 3. Conectar ao banco e adquirir trava no banco (R4)
	fmt.Fprintln(stdout, "[3/7] Conferindo impacto no banco alvo...")
	ctx := context.Background()
	cfg := sink.PostgresConfigFromEnv()
	pgSink, err := sink.NewPostgresSink(ctx, cfg)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	defer pgSink.Close(ctx)

	conn, err := pgx.Connect(ctx, cfg.DSN())
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao conectar ao banco: %v\n", err)
		return 1
	}
	defer conn.Close(ctx)

	if err := mensal.AdquirirTravaBanco(ctx, conn); err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	defer mensal.LiberarTravaBanco(ctx, conn)

	// 4. Preview (dry-run) e geração do resumo inicial (R2, R3, R37-R39)
	dryRes, err := pgSink.Upsert(ctx, rows, sink.UpsertOptions{
		DryRun:       true,
		DataDownload: dlData,
		PeriodoAte:   perAte,
	})
	if err != nil {
		fmt.Fprintf(stderr, "ERRO no preview: %v\n", err)
		return 1
	}

	resumo, _ := mensal.ColetarResumoBanco(ctx, conn, conn, "marts", "marts")
	resumo.DataReferencia = dlData
	resumo.ColunasExtras = stats.ColunasExtras
	resumo.MudancasDatas = dryRes.Preview.MudancasDatas
	resumo.VoltaramOriginal = dryRes.Preview.VoltaramOriginal
	resumo.OutraGestao = dryRes.Preview.OutraGestao
	resumo.SigefNovos = dryRes.Preview.Novas
	resumo.SigefAlterados = dryRes.Preview.Atualizadas
	for _, aus := range dryRes.Preview.Ausentes {
		if strings.Contains(aus.Nome, "SICOP") {
			resumo.SicopVeioVazio = true
		}
		if strings.Contains(aus.Nome, "SIGEF") {
			resumo.SigefVeioVazio = true
		}
	}
	for _, o := range dryRes.Preview.OriginaisTrocados {
		vlMant, _ := strconv.ParseFloat(o.VlMantido, 64)
		vlNovo, _ := strconv.ParseFloat(o.VlNovo, 64)
		resumo.DiffOriginalTotal += vlNovo - vlMant
		resumo.OriginaisTrocados = append(resumo.OriginaisTrocados, mensal.OriginalResumo{
			CodUG:      o.CodUnidadeGestora,
			CodGestao:  o.CodGestao,
			NuContrato: o.NuContrato,
			VlMantido:  vlMant,
			VlNovo:     vlNovo,
		})
	}
	txtResumo := mensal.FormatarResumo(resumo)
	_ = os.WriteFile(filepath.Join(pasta, "resumo.txt"), []byte(txtResumo), 0o600)
	fmt.Fprintln(stdout, txtResumo)

	if *soResumo {
		fmt.Fprintln(stdout, "Modo --so-resumo: nenhuma gravação realizada.")
		return 0
	}

	// 5. Confirmação estrita ("sim", R2)
	fmt.Fprint(stdout, `Digite "sim" para gravar e atualizar o banco: `)
	if !lerConfirmacaoSim(stdin) {
		fmt.Fprintln(stdout, "Atualização cancelada. Nada foi gravado.")
		return 0
	}

	// 6. Backup interno das tabelas brutas e gravação atômica (R41, R44)
	fmt.Fprintln(stdout, "[5/7] Guardando tabelas brutas anteriores e gravando contratos...")
	tGrava := time.Now()
	if _, err := mensal.GuardarTabelasBrutas(ctx, conn); err != nil {
		fmt.Fprintf(stderr, "ERRO ao guardar tabelas brutas: %v\n", err)
		return 1
	}
	if _, err := pgSink.Upsert(ctx, rows, sink.UpsertOptions{
		DataDownload: dlData,
		PeriodoAte:   perAte,
	}); err != nil {
		_, _ = mensal.RestaurarTabelasBrutas(ctx, conn)
		fmt.Fprintf(stderr, "ERRO na gravação (tabelas brutas restauradas): %v\n", err)
		return 1
	}
	estado.Etapa = "gravado"
	estado.Tempos["gravar_contratos"] = time.Since(tGrava).Round(time.Millisecond).String()
	_ = mensal.SalvarEstado(pasta, estado)

	// 7. Promover arquivo ao acervo (R9) e concluir
	acervoDir := filepath.Join(raiz, "acervo")
	if err := mensal.PromoverParaAcervo(csvPath, acervoDir, "contratos.csv"); err != nil {
		fmt.Fprintf(stderr, "AVISO: erro ao atualizar acervo: %v\n", err)
	}
	_ = papelLeitura
	estado.Etapa = "concluido"
	estado.Concluida = true
	_ = mensal.SalvarEstado(pasta, estado)
	fmt.Fprintf(stdout, "Gravação concluída (%d linhas prontas). Execute o dbt nos esquemas *_novo e troque com TrocarEsquemas.\n", stats.Prontas)
	return 0
}

func runDesfazer(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("desfazer", flag.ContinueOnError)
	fs.SetOutput(stderr)
	acervoDir := fs.String("acervo", "", "Pasta acervo/ local para restaurar arquivos (opcional)")
	papelLeitura := fs.String("papel-leitura", os.Getenv("POSTGRES_READONLY_ROLE"), "Role somente leitura da API")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	ctx := context.Background()
	cfg := sink.PostgresConfigFromEnv()
	conn, err := pgx.Connect(ctx, cfg.DSN())
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao conectar ao banco: %v\n", err)
		return 1
	}
	defer conn.Close(ctx)

	res, err := mensal.DesfazerAtualizacao(ctx, conn, *papelLeitura, *acervoDir, 5*time.Second)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO ao desfazer: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Atualização desfeita: %d esquemas, %d tabelas brutas e %d arquivos do acervo restaurados.\n",
		res.EsquemasVoltaram, res.TabelasBrutasVoltaram, res.ArquivosAcervoVoltaram)
	return 0
}

func runRegistrarConferencia(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("registrar-conferencia", flag.ContinueOnError)
	fs.SetOutput(stderr)
	tipo := fs.String("tipo", "", "Tipo (assinatura, original, final, renovacao_valor_total, valor_excluido, maior_contrato, maior_fornecedor, maior_aumento, excecao_cadastro_tardio)")
	ug := fs.String("ug", "", "Código da unidade gestora")
	gestao := fs.String("gestao", "", "Código da gestão")
	contrato := fs.String("contrato", "", "Número do contrato")
	chave := fs.String("chave", "", "Chave (para destaques: UG|numero ou raiz CNPJ)")
	valor := fs.String("valor", "", "Valor conferido (ex: 12345.67)")
	texto := fs.String("texto", "", "Texto/motivo da conferência")
	fonte := fs.String("fonte", "", "Fonte oficial da conferência")
	urlFonte := fs.String("url", "", "URL da fonte (opcional)")
	dataConf := fs.String("data", "", "Data da conferência AAAA-MM-DD (padrão: hoje)")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if strings.TrimSpace(*tipo) == "" || strings.TrimSpace(*fonte) == "" {
		fmt.Fprintln(stderr, "ERRO: --tipo e --fonte são obrigatórios")
		return 1
	}
	ctx := context.Background()
	pgSink, err := sink.NewPostgresSink(ctx, sink.PostgresConfigFromEnv())
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	defer pgSink.Close(ctx)

	var vlPtr *string
	if v := strings.TrimSpace(*valor); v != "" {
		vlPtr = &v
	}
	err = pgSink.RegistrarConferenciaAceita(ctx, sink.ConferenciaAceita{
		Tipo:              *tipo,
		CodUnidadeGestora: *ug,
		CodGestao:         *gestao,
		NuContrato:        *contrato,
		Chave:             *chave,
		VlConta:           vlPtr,
		Texto:             *texto,
		Fonte:             *fonte,
		URLFonte:          *urlFonte,
		DtConferencia:     *dataConf,
	})
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, "Conferência registrada em control.conferencia_aceita.")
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
	if err := fs.Parse(args); err != nil {
		return 1
	}
	dec := strings.ToLower(strings.TrimSpace(*decisao))
	if *origem == "" || *destino == "" || (dec != "sim" && dec != "nao" && dec != "depois") {
		fmt.Fprintln(stderr, "ERRO: informe --origem, --destino e --decisao (sim|nao|depois)")
		return 1
	}
	ctx := context.Background()
	pgSink, err := sink.NewPostgresSink(ctx, sink.PostgresConfigFromEnv())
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
	fmt.Fprintf(stdout, "Decisão %q registrada para %s -> %s.\n", dec, *origem, *destino)
	return 0
}

func lerConfirmacaoSim(r io.Reader) bool {
	sc := bufio.NewScanner(r)
	if !sc.Scan() {
		return false
	}
	return strings.TrimSpace(sc.Text()) == "sim"
}
