package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"runtime/debug"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/documentos"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

// runCarregarDocumentos carrega os arquivos do manifesto, um por transação. Para
// no primeiro que for recusado: os anteriores ficam, e o recusado não muda nada.
func runCarregarDocumentos(args []string, stdout, stderr io.Writer, logger *slog.Logger) int {
	fs := flag.NewFlagSet("carregar-documentos", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dryRun := fs.Bool("dry-run", false, "Lê e valida todos os arquivos sem gravar no banco")
	if err := fs.Parse(reorderFlagsFirst(args, nil)); err != nil {
		return 1
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "uso: ingest carregar-documentos <manifesto.json> [--dry-run]")
		return 1
	}
	debug.SetMemoryLimit(200 << 20) // o teto da spec 055 é 256 MiB

	m, err := documentos.LerManifesto(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	ctx := context.Background()
	pg, err := sink.NewPostgresSink(ctx, sink.PostgresConfigFromEnv())
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	defer pg.Close(ctx)
	base, err := pg.BaseDeContratos(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}

	var linhas, comContrato int64
	for _, a := range m.Arquivos {
		nome := filepath.Base(a.Caminho)
		r, err := documentos.Resumir(a, base)
		if err == nil && !*dryRun {
			err = pg.SubstituirDocumentos(ctx, a, r)
		}
		if err != nil {
			fmt.Fprintf(stderr, "RECUSADO %s: %v\n", nome, err)
			return 1
		}
		linhas, comContrato = linhas+r.Linhas, comContrato+r.ComContrato
		logger.Info("arquivo conferido", "arquivo", nome, "linhas", r.Linhas, "com_contrato", r.ComContrato, "somas", len(r.Contratos), "gravado", !*dryRun)
	}
	fmt.Fprintf(stdout, "Arquivos: %d | linhas: %d | com número de contrato: %d | gravado: %t\n",
		len(m.Arquivos), linhas, comContrato, !*dryRun)
	return 0
}
