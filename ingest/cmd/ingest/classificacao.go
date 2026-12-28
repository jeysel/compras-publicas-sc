package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/classificacao"
)

// pausaMinima vale para a fonte real; não há opção para diminuir.
const pausaMinima = 2 * time.Second

func runLerClassificacao(args []string, stdout, stderr io.Writer, logger *slog.Logger) int {
	fs := flag.NewFlagSet("ler-classificacao", flag.ContinueOnError)
	fs.SetOutput(stderr)
	base := fs.String("base", "", "Endereço da API do portal")
	pasta := fs.String("pasta", "", "Pasta de saída, fora do repositório")
	de := fs.String("de", "", "Primeiro mês, AAAA-MM")
	ate := fs.String("ate", "", "Último mês, AAAA-MM (padrão: o mesmo de --de)")
	pausa := fs.Duration("pausa", pausaMinima, "Pausa depois de cada resposta (mínimo: 2s)")
	agente := fs.String("agente", "leitura-dados-publicos/1.0", "User-Agent")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *ate == "" {
		*ate = *de
	}
	inicio, err1 := time.Parse("2006-01", *de)
	fim, err2 := time.Parse("2006-01", *ate)
	if *base == "" || *pasta == "" || fs.NArg() > 0 || err1 != nil || err2 != nil || fim.Before(inicio) || *pausa < pausaMinima {
		fmt.Fprintln(stderr, "uso: ingest ler-classificacao --base <url> --pasta <pasta> --de AAAA-MM [--ate AAAA-MM] [--pausa 2s]")
		return 1
	}

	ctx, parar := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer parar()
	l := &classificacao.Leitor{
		Base: strings.TrimRight(*base, "/"), Agente: *agente, Pasta: *pasta, Pausa: *pausa,
		HTTP: &http.Client{Timeout: 60 * time.Second}, Log: logger, Agora: time.Now,
	}
	r, err := l.LerPeriodo(ctx, inicio, fim)
	fmt.Fprintf(stdout, "Meses lidos: %d | já prontos: %d | pendentes: %s | contratos: %d | sem código: %d\n",
		len(r.Lidos), len(r.JaProntos), listaOuNenhum(r.Pendentes), r.Contratos, r.SemCodigo)
	switch {
	case errors.Is(err, classificacao.ErrParar):
		fmt.Fprintf(stderr, "PARADO: %v\n", err)
		return 2
	case err != nil:
		fmt.Fprintf(stderr, "ERRO: %v\n", err)
		return 1
	case len(r.Pendentes) > 0:
		return 3
	}
	return 0
}

func listaOuNenhum(meses []string) string {
	if len(meses) == 0 {
		return "nenhum"
	}
	return strings.Join(meses, ", ")
}
