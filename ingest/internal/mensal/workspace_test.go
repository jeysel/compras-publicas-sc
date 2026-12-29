package mensal

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestValidarRaizRecusaGitEPermissaoAberta(t *testing.T) {
	// Dentro de repositório git -> recusada (R7).
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	dentroGit := filepath.Join(base, "sub", "mensal")
	if _, err := ValidarRaiz(dentroGit); err == nil {
		t.Fatal("esperava recusa de raiz dentro de repositório git")
	}

	// Permissão aberta (0755) -> recusada (R7).
	aberta := filepath.Join(t.TempDir(), "aberta")
	if err := os.Mkdir(aberta, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.Chmod(aberta, 0o755)
	if _, err := ValidarRaiz(aberta); err == nil {
		t.Fatal("esperava recusa de raiz com permissão 0755")
	}

	// Permissão 0700 fora de git -> aceita.
	segura := filepath.Join(t.TempDir(), "segura")
	if err := os.Mkdir(segura, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidarRaiz(segura); err != nil {
		t.Fatalf("ValidarRaiz(0700): %v", err)
	}
}

func TestTravaLocalRecusaSegundaExecucao(t *testing.T) {
	raiz := t.TempDir()
	_ = os.Chmod(raiz, 0o700)
	t1, err := AdquirirTravaLocal(raiz)
	if err != nil {
		t.Fatalf("primeira trava: %v", err)
	}
	defer t1.Liberar()

	if _, err := AdquirirTravaLocal(raiz); err == nil {
		t.Fatal("esperava recusa na segunda trava simultânea")
	}
	t1.Liberar()

	t2, err := AdquirirTravaLocal(raiz)
	if err != nil {
		t.Fatalf("trava após liberar: %v", err)
	}
	t2.Liberar()
}

func TestPastasExecucaoRetomadaELimpeza(t *testing.T) {
	raiz := t.TempDir()
	_ = os.Chmod(raiz, 0o700)
	dia := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)

	// 1. Primeira execução interrompida em "baixar".
	p1, st1, ret1, err := PrepararPastaExecucao(raiz, dia, true)
	if err != nil || ret1 || filepath.Base(p1) != "2026-12-28" {
		t.Fatalf("p1=%q ret=%v err=%v", p1, ret1, err)
	}
	st1.Etapa = "baixar"
	if err := SalvarEstado(p1, st1); err != nil {
		t.Fatal(err)
	}

	// 2. Retomada volta exatamente para a mesma pasta e etapa.
	p1r, st1r, ret1r, err := PrepararPastaExecucao(raiz, dia, true)
	if err != nil || !ret1r || p1r != p1 || st1r.Etapa != "baixar" {
		t.Fatalf("retomada = %q %q %v %v", p1r, st1r.Etapa, ret1r, err)
	}

	// 3. Marca como concluída -> próxima do mesmo dia vira 2026-12-28-2.
	st1r.Concluida = true
	if err := SalvarEstado(p1r, st1r); err != nil {
		t.Fatal(err)
	}
	p2, st2, ret2, err := PrepararPastaExecucao(raiz, dia, true)
	if err != nil || ret2 || filepath.Base(p2) != "2026-12-28-2" {
		t.Fatalf("p2=%q ret=%v err=%v", p2, ret2, err)
	}
	st2.Concluida = true
	_ = SalvarEstado(p2, st2)

	// 4. Cria uma 3ª concluída -> limpeza lista só a 1ª (mantém as 2 últimas) e só apaga com confirmação.
	p3, st3, _, err := PrepararPastaExecucao(raiz, dia.AddDate(0, 0, 1), true)
	if err != nil {
		t.Fatal(err)
	}
	st3.Concluida = true
	_ = SalvarEstado(p3, st3)

	antigas, err := LimparExecucoesAntigas(raiz, false)
	if err != nil || len(antigas) != 1 || antigas[0] != "2026-12-28" {
		t.Fatalf("sem confirmar: antigas=%v err=%v", antigas, err)
	}
	if _, err := os.Stat(p1); err != nil {
		t.Fatal("apagou sem confirmação")
	}
	if _, err := LimparExecucoesAntigas(raiz, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p1); !os.IsNotExist(err) {
		t.Fatal("não apagou após confirmação")
	}
	if _, err := os.Stat(p2); err != nil {
		t.Fatal("apagou uma das duas últimas concluídas")
	}
}

func TestAcervoCopiaPromoveERestaura(t *testing.T) {
	origDir := t.TempDir()
	acervoDir := filepath.Join(t.TempDir(), "acervo")
	origFile := filepath.Join(origDir, "contratos.csv")
	if err := os.WriteFile(origFile, []byte("versao-1"), 0o600); err != nil {
		t.Fatal(err)
	}

	n, err := InicializarAcervo(origDir, acervoDir)
	if err != nil || n != 1 {
		t.Fatalf("InicializarAcervo = %d, %v", n, err)
	}
	// Original permanece no lugar.
	if _, err := os.Stat(origFile); err != nil {
		t.Fatal("original sumiu")
	}
	hOrig, _, _ := HashArquivo(origFile)
	hAcervo, _, _ := HashArquivo(filepath.Join(acervoDir, "contratos.csv"))
	if hOrig != hAcervo {
		t.Fatalf("hash diferente: %s != %s", hOrig, hAcervo)
	}

	// Promove versão 2 e restaura para versão 1 (R9, R46).
	novo := filepath.Join(t.TempDir(), "contratos-v2.csv")
	_ = os.WriteFile(novo, []byte("versao-2"), 0o600)
	if err := PromoverParaAcervo(novo, acervoDir, "contratos.csv"); err != nil {
		t.Fatal(err)
	}
	b2, _ := os.ReadFile(filepath.Join(acervoDir, "contratos.csv"))
	if string(b2) != "versao-2" {
		t.Fatalf("esperava versao-2, deu %q", string(b2))
	}
	rest, err := RestaurarAcervo(acervoDir)
	if err != nil || rest != 1 {
		t.Fatalf("RestaurarAcervo = %d, %v", rest, err)
	}
	b1, _ := os.ReadFile(filepath.Join(acervoDir, "contratos.csv"))
	if string(b1) != "versao-1" {
		t.Fatalf("esperava versao-1 após restaurar, deu %q", string(b1))
	}
}
