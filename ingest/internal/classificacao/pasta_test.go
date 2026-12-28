package classificacao

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pastaCom(t *testing.T, arquivos map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for nome, linhas := range arquivos {
		if err := os.WriteFile(filepath.Join(dir, nome), []byte(strings.Join(cabecalho, ",")+"\n"+linhas), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLerPasta(t *testing.T) {
	dir := pastaCom(t, map[string]string{
		"2024-01.csv":   "1,1,2024CT000001,161,2026-12-28\n1,1,2024CT000002,,2026-12-28\n",
		"2024-02.csv":   "1,1,2024CT000001,161,2026-12-29\n2,1,2024CT000001,192,2026-12-28\n",
		"2024-03.csv":   "",
		"anotacoes.csv": "não é um mês",
	})
	codigos, meses, semCodigo, err := LerPasta(dir)
	if err != nil || meses != 3 || semCodigo != 1 || len(codigos) != 2 {
		t.Fatalf("LerPasta = %+v, %d meses, %d sem código, %v", codigos, meses, semCodigo, err)
	}
	if c := codigos[0]; c.Classificacao != "161" || c.Lido.Day() != 29 {
		t.Errorf("primeiro = %+v, quero o 161 lido no dia 29", c)
	}
}

func TestLerPastaRecusa(t *testing.T) {
	for nome, linhas := range map[string]string{
		"dois códigos":    "1,1,2024CT000001,161,2026-12-28\n1,1,2024CT000001,162,2026-12-28\n",
		"código com nome": "1,1,2024CT000001,Fulano,2026-12-28\n",
		"sem data":        "1,1,2024CT000001,161,\n",
		"coluna a mais":   "1,1,2024CT000001,161,2026-12-28,x\n",
		"vazia":           "",
	} {
		_, _, _, err := LerPasta(pastaCom(t, map[string]string{"2024-01.csv": linhas}))
		if err == nil || strings.Contains(err.Error(), "Fulano") {
			t.Errorf("%s: erro = %v", nome, err)
		}
	}
}
