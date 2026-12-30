package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/normalizer"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/seedgen"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	logger := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		printUsage(stdout)
		return 0
	}

	switch args[0] {
	case "upsert":
		return runUpsert(args[1:], stdin, stdout, stderr, logger)
	case "gen-seed":
		return runGenSeed(args[1:], stdout, stderr, logger)
	case "ler-classificacao":
		return runLerClassificacao(args[1:], stdout, stderr, logger)
	case "carregar-classificacao":
		return runCarregarClassificacao(args[1:], stdout, stderr)
	case "ler-fichas":
		return runLerFichas(args[1:], stdout, stderr, logger)
	case "gerar-assinatura":
		return runGerarAssinatura(args[1:], stdout, stderr)
	case "carregar-documentos":
		return runCarregarDocumentos(args[1:], stdout, stderr, logger)
	case "preparar":
		return runPreparar(args[1:], stdin, stdout, stderr, logger)
	case "aplicar":
		return runAplicar(args[1:], stdin, stdout, stderr, logger)
	case "atualizar-mensal":
		return runAtualizarMensal(args[1:], stdin, stdout, stderr, logger)
	case "desfazer":
		return runDesfazer(args[1:], stdin, stdout, stderr)
	case "registrar-conferencia":
		return runRegistrarConferencia(args[1:], stdout, stderr)
	case "decidir-unidade":
		return runDecidirUnidade(args[1:], stdout, stderr)
	case "inicializar-acervo":
		return runInicializarAcervo(args[1:], stdout, stderr)
	case "limpar-execucoes":
		return runLimparExecucoes(args[1:], stdin, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "subcomando desconhecido: %q\n\n", args[0])
		printUsage(stderr)
		return 1
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Uso: ingest <subcomando> [opções]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Subcomandos:")
	fmt.Fprintln(w, "  upsert <caminho_csv> [--dry-run] [--yes] [--encoding iso-8859-1]")
	fmt.Fprintln(w, "      Valida CSV, carrega via COPY e aplica upsert idempotente em raw.contratos.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  carregar-documentos <manifesto.json> [--dry-run]")
	fmt.Fprintln(w, "      Soma por contrato os arquivos de empenho e de pagamento do manifesto (spec 055).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  gen-seed <destino_csv>")
	fmt.Fprintln(w, "      Gera o CSV determinístico de seed para testes/CI (spec 033/034).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  ler-classificacao --base <url> --pasta <pasta> --de AAAA-MM [--ate AAAA-MM]")
	fmt.Fprintln(w, "      Lê a classificação oficial dos contratos, um CSV por mês, sem usar o banco (spec 056).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  carregar-classificacao <pasta> [--dry-run]")
	fmt.Fprintln(w, "      Grava os códigos lidos em raw.contratos_classificacao (spec 056).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  ler-fichas --base <url> --pasta <pasta> --lista <csv>")
	fmt.Fprintln(w, "      Lê valores, datas e alterações da ficha oficial, sem usar o banco (spec 058).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  gerar-assinatura --fichas <jsonl> --base <csv> [--documentos <csv>] --modelo <sql> --relatorio <csv>")
	fmt.Fprintln(w, "      Calcula o valor na assinatura e grava o modelo do dbt (spec 058).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  preparar --raiz <pasta> --copia-db <banco> --dbt-cmd <cmd> [--csv <arquivo>] [--base <url>] [--classificar] [--ler-fichas] [--docs-manifesto <json>]")
	fmt.Fprintln(w, "      Prepara a atualização mensal em cópia local, roda o dbt e monta o resumo real sem tocar na origem (spec 057).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  aplicar --raiz <pasta> --pasta <pasta-execucao> --dbt-cmd <cmd> [--destino-db <banco>] [--producao --papel-leitura <papel> --site-url <url>]")
	fmt.Fprintln(w, "      Aplica uma execução preparada após confirmação \"sim\": backup, gravação, dbt *_novo, troca atômica e conferência (spec 057).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  atualizar-mensal --raiz <pasta> --copia-db <banco> --dbt-cmd <cmd> [--csv <arquivo>] [--base <url>] [--so-resumo] [--producao --papel-leitura <papel> --site-url <url>]")
	fmt.Fprintln(w, "      Executa preparar e aplicar em sequência (spec 057).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  desfazer [--destino-db <banco>] [--acervo <pasta>] [--producao --papel-leitura <papel>]")
	fmt.Fprintln(w, "      Reverte a última atualização mensal inteira em uma única transação: esquemas, tabelas brutas, datas e acervo (spec 057).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  registrar-conferencia --tipo <tipo> [--ug <ug> --gestao <g> --contrato <num>] [--chave <chave>] [--valor <vl>] --texto <txt> --fonte <fonte> [--url <url>] [--producao]")
	fmt.Fprintln(w, "      Registra uma conferência aceita ou destaque sem mudança de código (spec 057).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  decidir-unidade --origem <ug> --destino <ug> --decisao sim|nao|depois [--contratos N] [--periodo <p>] [--prova <txt>] [--producao]")
	fmt.Fprintln(w, "      Guarda a decisão sobre um par candidato de unidades sucessoras (spec 057).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  inicializar-acervo --raiz <pasta> --origem <pasta>")
	fmt.Fprintln(w, "      Copia os arquivos iniciais para <raiz>/acervo conferindo SHA-256 e mantendo os originais (spec 057).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  limpar-execucoes --raiz <pasta>")
	fmt.Fprintln(w, "      Lista execuções concluídas além das duas últimas e apaga somente após confirmação \"sim\" (spec 057).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Conexões da atualização mensal: LOCAL_POSTGRES_* é o servidor desta estação (cópias e teste do backup);")
	fmt.Fprintln(w, "POSTGRES_* é o destino, usado só com --producao. Os demais subcomandos usam POSTGRES_*.")
}

func runGenSeed(args []string, stdout, stderr io.Writer, logger *slog.Logger) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "uso: ingest gen-seed <destino_csv>")
		return 1
	}
	if err := seedgen.WriteSeedCSV(args[0]); err != nil {
		logger.Error("gen-seed falhou", "erro", err)
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Seed determinístico gerado em %s\n", args[0])
	return 0
}

func runUpsert(args []string, stdin io.Reader, stdout, stderr io.Writer, logger *slog.Logger) int {
	fs := flag.NewFlagSet("upsert", flag.ContinueOnError)
	fs.SetOutput(stderr)
	encoding := fs.String("encoding", "iso-8859-1", "Encoding do CSV (padrão: iso-8859-1)")
	dryRun := fs.Bool("dry-run", false, "Valida e mostra preview de impacto sem gravar no banco")
	yes := fs.Bool("yes", false, "Aplica o upsert sem prompt interativo de confirmação")

	reordered := reorderFlagsFirst(args, map[string]bool{"encoding": true})
	if err := fs.Parse(reordered); err != nil {
		return 1
	}
	pos := fs.Args()
	if len(pos) != 1 {
		fmt.Fprintln(stderr, "uso: ingest upsert <caminho_csv> [--dry-run] [--yes] [--encoding iso-8859-1]")
		return 1
	}
	csvPath := pos[0]

	rows, stats, err := normalizer.LoadAndPrepareCSV(csvPath, *encoding)
	if err != nil {
		logger.Error("validação do CSV falhou", "erro", err)
		fmt.Fprintf(stderr, "ERRO DE VALIDAÇÃO: %v\n", err)
		return 1
	}

	logger.Info("CSV validado",
		"total_lidas", stats.TotalLidas,
		"reparadas", stats.Reparadas,
		"duplicadas_descartadas", stats.DuplicadasDescartadas,
		"prontas", stats.Prontas,
	)
	fmt.Fprintf(
		stdout,
		"CSV validado: %d linhas lidas | %d reparadas | %d duplicadas descartadas | %d prontas para upsert\n",
		stats.TotalLidas, stats.Reparadas, stats.DuplicadasDescartadas, stats.Prontas,
	)

	ctx := context.Background()
	pgSink, err := sink.NewPostgresSink(ctx, sink.PostgresConfigFromEnv())
	if err != nil {
		logger.Error("falha de conexão PostgreSQL", "erro", err)
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	defer pgSink.Close(ctx)

	var confirmFn func(sink.UpsertPreview) bool
	if !*yes && !*dryRun {
		confirmFn = func(p sink.UpsertPreview) bool {
			printPreview(stdout, p)
			fmt.Fprint(stdout, "Confirmar upsert em raw.contratos? [s/N] ")
			sc := bufio.NewScanner(stdin)
			if !sc.Scan() {
				return false
			}
			resp := strings.ToLower(strings.TrimSpace(sc.Text()))
			return resp == "s" || resp == "sim" || resp == "y" || resp == "yes"
		}
	}

	res, err := pgSink.Upsert(ctx, rows, sink.UpsertOptions{
		DryRun:  *dryRun,
		Confirm: confirmFn,
	})
	if err != nil {
		logger.Error("upsert falhou", "erro", err)
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}

	if confirmFn == nil {
		printPreview(stdout, res.Preview)
	}

	if *dryRun {
		fmt.Fprintln(stdout, "Dry-run concluído: nenhuma alteração aplicada.")
		return 0
	}
	if !res.Applied {
		fmt.Fprintln(stdout, "Operação cancelada pelo usuário.")
		return 0
	}

	logger.Info("upsert concluído",
		"inseridas", res.Inseridas,
		"atualizadas", res.Atualizadas,
		"total_final", res.TotalFinal,
	)
	fmt.Fprintf(
		stdout,
		"Upsert concluído com sucesso: +%d inseridas | ~%d atualizadas | total em raw.contratos=%d\n",
		res.Inseridas, res.Atualizadas, res.TotalFinal,
	)
	return 0
}

func printPreview(w io.Writer, p sink.UpsertPreview) {
	fmt.Fprintf(
		w,
		"Impacto estimado em raw.contratos (atual=%d): +%d novas | ~%d atualizadas | %d preservadas fora do CSV\n",
		p.TotalAtual, p.Novas, p.Atualizadas, p.Preservadas,
	)
	for _, a := range p.Ausentes {
		ultima := "não há data de carga anterior dele"
		if d, err := time.Parse(time.DateOnly, a.UltimaCarga); err == nil {
			ultima = "a última carga dele é de " + d.Format("02/01/2006")
		}
		fmt.Fprintf(w, "AVISO: o arquivo não traz registros do %s; %s. As somas do site param na carga mais antiga dos dois sistemas.\n", a.Nome, ultima)
	}
}

// reorderFlagsFirst permite passar flags depois dos argumentos posicionais
// (ex.: `ingest upsert arquivo.csv --dry-run`), imitando argparse do Python.
func reorderFlagsFirst(args []string, takesValue map[string]bool) []string {
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && len(arg) > 1 {
			flags = append(flags, arg)
			name := strings.TrimLeft(arg, "-")
			if !strings.Contains(name, "=") && takesValue[name] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			positional = append(positional, arg)
		}
	}
	return append(flags, positional...)
}
