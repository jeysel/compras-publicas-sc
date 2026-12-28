package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/fichas"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/portal"
)

func runLerFichas(args []string, stdout, stderr io.Writer, logger *slog.Logger) int {
	fs := flag.NewFlagSet("ler-fichas", flag.ContinueOnError)
	fs.SetOutput(stderr)
	base := fs.String("base", "", "Endereço da API do portal")
	pasta := fs.String("pasta", "", "Pasta de saída, fora do repositório")
	lista := fs.String("lista", "", "CSV com cod_unidade_gestora, cod_gestao e nu_contrato")
	pausa := fs.Duration("pausa", pausaMinima, "Pausa depois de cada resposta (mínimo: 2s)")
	agente := fs.String("agente", "leitura-dados-publicos/1.0", "User-Agent")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *base == "" || *pasta == "" || *lista == "" || fs.NArg() > 0 || *pausa < pausaMinima {
		fmt.Fprintln(stderr, "uso: ingest ler-fichas --base <url> --pasta <pasta> --lista <csv> [--pausa 2s]")
		return 1
	}
	chaves, err := fichas.LerLista(*lista)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	ctx, parar := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer parar()
	l := &fichas.Leitor{
		Cliente: portal.Cliente{Agente: *agente, Pausa: *pausa, HTTP: &http.Client{Timeout: 90 * time.Second}},
		Base:    strings.TrimRight(*base, "/"), Pasta: *pasta, Log: logger, Agora: time.Now,
	}
	r, err := l.Ler(ctx, chaves)
	fmt.Fprintf(stdout, "Fichas lidas: %d | já prontas: %d | sem ficha: %d | na lista: %d\n", r.Lidas, r.JaProntas, r.SemFicha, len(chaves))
	switch {
	case errors.Is(err, portal.ErrParar):
		fmt.Fprintf(stderr, "PARADO: %v\n", err)
		return 2
	case err != nil:
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	return 0
}

// runGerarAssinatura calcula o valor na assinatura das fichas lidas e grava o modelo do
// dbt e o relatório. Não usa o banco nem o portal.
func runGerarAssinatura(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gerar-assinatura", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lidas := fs.String("fichas", "", "Arquivos de fichas, separados por vírgula; a última leitura vale")
	base := fs.String("base", "", "CSV exportado do banco")
	documentos := fs.String("documentos", "", "CSV do que foi conferido nos contratos assinados (opcional)")
	modelo := fs.String("modelo", "", "Modelo do dbt a gravar")
	relatorio := fs.String("relatorio", "", "CSV com todas as fichas, fora do repositório")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *lidas == "" || *base == "" || *modelo == "" || *relatorio == "" || fs.NArg() > 0 {
		fmt.Fprintln(stderr, "uso: ingest gerar-assinatura --fichas <jsonl,...> --base <csv> [--documentos <csv>] --modelo <sql> --relatorio <csv>")
		return 1
	}
	conferidos, err := conferirFichas(strings.Split(*lidas, ","), *base, *documentos)
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	var sql, csv bytes.Buffer
	linhas, err := fichas.EscreverModelo(&sql, conferidos)
	if err = errors.Join(err, fichas.EscreverRelatorio(&csv, conferidos)); err == nil {
		err = errors.Join(os.WriteFile(*modelo, sql.Bytes(), 0o644), os.WriteFile(*relatorio, csv.Bytes(), 0o600))
	}
	if err != nil {
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	}
	contagem := map[string]int{}
	for _, c := range conferidos {
		contagem[strings.TrimSuffix(c.Resultado.Situacao+": "+c.Resultado.Motivo, ": ")]++
	}
	fmt.Fprintf(stdout, "Fichas: %d | linhas no modelo: %d\n", len(conferidos), linhas)
	for _, k := range slices.Sorted(maps.Keys(contagem)) {
		fmt.Fprintf(stdout, "  %-70s %d\n", k, contagem[k])
	}
	return 0
}

func conferirFichas(lidas []string, base, documentos string) ([]fichas.Conferido, error) {
	var todas []fichas.Ficha
	for _, caminho := range lidas {
		f, err := fichas.LerArquivo(caminho)
		if err != nil {
			return nil, err
		}
		todas = append(todas, f...)
	}
	b, err := fichas.LerBase(base)
	if err != nil {
		return nil, err
	}
	docs := map[fichas.Chave]fichas.Documento{}
	if documentos != "" {
		if docs, err = fichas.LerDocumentos(documentos); err != nil {
			return nil, err
		}
	}
	return fichas.Conferir(todas, b, docs), nil
}
