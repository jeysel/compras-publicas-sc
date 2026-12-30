package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/mensal"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

func TestPrepararRecusaOrigemNaoLocal(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "db.remoto.exemplo")
	t.Setenv("LOCAL_POSTGRES_HOST", "")
	var out, errBuf bytes.Buffer
	code := run([]string{"preparar", "--ignorar-janela-contabil", "--copia-db", "copia"}, strings.NewReader(""), &out, &errBuf)
	if code == 0 {
		t.Fatalf("esperava recusa para origem não local, mas retornou código 0")
	}
	if !strings.Contains(errBuf.String(), "cópia local") {
		t.Fatalf("esperava mensagem mencionando cópia local, obteve: %s", errBuf.String())
	}
}

func TestInicializarAcervoELimparExecucoes(t *testing.T) {
	base := t.TempDir()
	raiz := filepath.Join(base, "raiz")
	if err := os.MkdirAll(raiz, 0o700); err != nil {
		t.Fatal(err)
	}
	orig := filepath.Join(base, "origem")
	if err := os.MkdirAll(orig, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(orig, "contratos.csv"), []byte("a;b\n1;2\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	if code := run([]string{"inicializar-acervo", "--raiz", raiz, "--origem", orig}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("inicializar-acervo falhou (%d): %s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(raiz, "acervo", "contratos.csv")); err != nil {
		t.Fatalf("arquivo não copiado para o acervo: %v", err)
	}

	// Cria 3 execuções concluídas
	for _, id := range []string{"2026-10-01", "2026-11-01", "2026-12-01"} {
		dir := filepath.Join(raiz, id)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := mensal.SalvarEstado(dir, mensal.EstadoExecucao{ID: id, Concluida: true, Etapa: "concluido"}); err != nil {
			t.Fatal(err)
		}
	}

	// Sem "sim", nada é apagado
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"limpar-execucoes", "--raiz", raiz}, strings.NewReader("nao\n"), &out, &errBuf); code != 0 {
		t.Fatalf("limpar-execucoes falhou (%d): %s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(raiz, "2026-10-01")); err != nil {
		t.Fatal("não deveria apagar sem 'sim'")
	}

	// Com "sim", apaga apenas a mais antiga
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"limpar-execucoes", "--raiz", raiz}, strings.NewReader("sim\n"), &out, &errBuf); code != 0 {
		t.Fatalf("limpar-execucoes com sim falhou (%d): %s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(raiz, "2026-10-01")); !os.IsNotExist(err) {
		t.Fatal("esperava remoção de 2026-10-01")
	}
	if _, err := os.Stat(filepath.Join(raiz, "2026-11-01")); err != nil {
		t.Fatal("2026-11-01 deveria permanecer")
	}
	if _, err := os.Stat(filepath.Join(raiz, "2026-12-01")); err != nil {
		t.Fatal("2026-12-01 deveria permanecer")
	}
}

func TestAplicarRecusaDestinoNaoLocalSemProducao(t *testing.T) {
	base := t.TempDir()
	raiz := filepath.Join(base, "raiz")
	pasta := filepath.Join(raiz, "2026-12-29")
	if err := os.MkdirAll(pasta, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(raiz, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := mensal.SalvarEstado(pasta, mensal.EstadoExecucao{ID: "2026-12-29", Etapa: "preparado"}); err != nil {
		t.Fatal(err)
	}
	if err := mensal.SalvarManifestoPreparar(pasta, mensal.ManifestoPreparar{ExecucaoID: "2026-12-29"}); err != nil {
		t.Fatal(err)
	}

	t.Setenv("POSTGRES_HOST", "db.remoto.exemplo")
	t.Setenv("LOCAL_POSTGRES_HOST", "")
	var out, errBuf bytes.Buffer
	code := run([]string{"aplicar", "--raiz", raiz, "--pasta", pasta}, strings.NewReader(""), &out, &errBuf)
	if code == 0 {
		t.Fatal("esperava recusa para destino não local sem --producao")
	}
	if !strings.Contains(errBuf.String(), "--producao") {
		t.Fatalf("esperava mensagem mencionando --producao, obteve: %s", errBuf.String())
	}
}

func TestResumirFichasOriginaisParaComFichaIlegivel(t *testing.T) {
	trocados := []sink.OriginalTrocado{{
		CodUnidadeGestora: "990103", CodGestao: "1", NuContrato: "2026CT900021",
		VlMantido: "500000.00", VlNovo: "650000.00", VlAtual: "700000.00",
	}}
	ficha := `{"ug":"990103","gestao":"1","numero":"2026CT900021","lida":"2026-12-30","original":%s,"atual":"700000.00",` +
		`"situacao":"Em Execução","assinatura":"2026-02-10","inicio":"2026-02-10","fim":"2026-12-31","fim_atual":"2026-12-31",` +
		`"inclusao":"2026-04-10","alteracoes":[` +
		`{"codigo":"1","tipo":"Acréscimo","data":"2026-03-10","situacao":"Aplicada","item":"","valor":"170000.00"},` +
		`{"codigo":"2","tipo":"Acréscimo","data":"2026-06-10","situacao":"Aplicada","item":"","valor":"50000.00"}]}` + "\n"
	for _, c := range []struct {
		nome, original string
		legivel        bool
	}{{"legível", `"650000.00"`, true}, {"fora do formato", `65000000`, false}} {
		t.Run(c.nome, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "fichas.jsonl"), []byte(fmt.Sprintf(ficha, c.original)), 0o600); err != nil {
				t.Fatal(err)
			}
			_, fechadas, err := resumirFichasOriginais(dir, trocados)
			if (err == nil) != c.legivel {
				t.Fatalf("erro = %v", err)
			}
			if c.legivel && fechadas["990103|1|2026CT900021"].ValorFechado != 480000 {
				t.Fatalf("a conta da ficha deveria fechar em 480.000: %+v", fechadas)
			}
		})
	}
	if _, _, err := resumirFichasOriginais(filepath.Join(t.TempDir(), "nao-existe"), trocados); err == nil {
		t.Fatal("pasta de fichas inexistente deveria parar o preparar")
	}
}

func TestOrientacaoQuandoOSiteAindaDiverge(t *testing.T) {
	msg := orientacaoSite(fmt.Errorf("%w: total", mensal.ErrSiteDiverge))
	repetir, desfazer := strings.Index(msg, "repita o mesmo 'ingest aplicar'"), strings.Index(msg, "'ingest desfazer'")
	if repetir < 0 || desfazer < repetir {
		t.Fatalf("a mensagem deveria orientar a repetir o aplicar antes do desfazer:\n%s", msg)
	}
	if msg := orientacaoSite(errors.New("HTTP 403")); strings.Contains(msg, "repita") {
		t.Fatalf("com o site recusando o pedido, não se orienta a repetir:\n%s", msg)
	}
	// 5 minutos da página inicial, mais 5 da data guardada, mais 1 do Cache-Control.
	if esperaSite.Limite < 11*time.Minute {
		t.Fatalf("a espera de %s é menor que o tempo das respostas guardadas", esperaSite.Limite)
	}
}
