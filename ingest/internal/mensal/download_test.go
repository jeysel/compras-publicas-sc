package mensal

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/text/encoding/charmap"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/normalizer"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/portal"
)

func TestMesesDocumentos(t *testing.T) {
	casos := []struct {
		nome     string
		data     time.Time
		forcado  bool
		qtd      int
		primeiro string
		ultimo   string
	}{
		{"janeiro inclui ano anterior", time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC), false, 13, "2026-01", "2027-01"},
		{"março inclui ano anterior", time.Date(2027, 3, 15, 0, 0, 0, 0, time.UTC), false, 15, "2026-01", "2027-03"},
		{"abril só ano corrente", time.Date(2027, 4, 5, 0, 0, 0, 0, time.UTC), false, 4, "2027-01", "2027-04"},
		{"dezembro só ano corrente", time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC), false, 12, "2026-01", "2026-12"},
		{"abril com ano anterior a pedido", time.Date(2027, 4, 5, 0, 0, 0, 0, time.UTC), true, 16, "2026-01", "2027-04"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := MesesDocumentos(c.data, c.forcado)
			if len(got) != c.qtd || got[0] != c.primeiro || got[len(got)-1] != c.ultimo {
				t.Fatalf("MesesDocumentos(%s) = len %d [%s..%s], quer %d [%s..%s]",
					c.data.Format("2006-01-02"), len(got), got[0], got[len(got)-1], c.qtd, c.primeiro, c.ultimo)
			}
		})
	}
}

func TestEmJanelaEncerramentoContabil(t *testing.T) {
	if !EmJanelaEncerramentoContabil(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)) {
		t.Error("20/12 deve estar na janela")
	}
	if !EmJanelaEncerramentoContabil(time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)) {
		t.Error("10/01 deve estar na janela")
	}
	if EmJanelaEncerramentoContabil(time.Date(2027, 1, 25, 0, 0, 0, 0, time.UTC)) {
		t.Error("25/01 não deve estar na janela")
	}
}

func TestDownloadRegrasDeParadaERetentativa(t *testing.T) {
	// 5xx tenta até 3 vezes e sucesso na 3ª.
	t.Run("5xx tenta 3 vezes", func(t *testing.T) {
		var n atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if n.Add(1) < 3 {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("col1;col2\n1;2\n"))
		}))
		defer srv.Close()

		cli := portal.Cliente{Agente: "Teste/1.0", Pausa: time.Millisecond, HTTP: srv.Client()}
		dest := filepath.Join(t.TempDir(), "contratos.csv")
		hash1, tam, reap, err := BaixarContratos(context.Background(), cli, srv.URL, dest, 2026, nil)
		if err != nil || reap || tam == 0 || hash1 == "" {
			t.Fatalf("BaixarContratos = hash=%q tam=%d reap=%v err=%v", hash1, tam, reap, err)
		}
		if n.Load() != 3 {
			t.Fatalf("esperava 3 pedidos, fez %d", n.Load())
		}
		// Retomada (R19): não baixa de novo se já validado.
		hash2, _, reap2, err := BaixarContratos(context.Background(), cli, srv.URL, dest, 2026, nil)
		if err != nil || !reap2 || hash2 != hash1 {
			t.Fatalf("retomada falhou: hash=%q reap=%v err=%v", hash2, reap2, err)
		}
		if n.Load() != 3 {
			t.Fatalf("retomada fez pedido novo: total=%d", n.Load())
		}
	})

	// 401, 403, 429, 444 e verificação humana param no primeiro pedido sem nova tentativa.
	for _, caso := range []struct {
		nome   string
		status int
		corpo  string
	}{
		{"401", 401, ""},
		{"403", 403, ""},
		{"429", 429, ""},
		{"444", 444, ""},
		{"captcha_200", 200, "<html>Please complete the CAPTCHA challenge</html>"},
		{"captcha_503", 503, "<html>cf-chl verificação humana</html>"},
	} {
		t.Run(caso.nome, func(t *testing.T) {
			var n atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n.Add(1)
				w.WriteHeader(caso.status)
				_, _ = w.Write([]byte(caso.corpo))
			}))
			defer srv.Close()

			cli := portal.Cliente{Agente: "Teste/1.0", Pausa: time.Millisecond, HTTP: srv.Client()}
			dest := filepath.Join(t.TempDir(), "contratos.csv")
			_, _, _, err := BaixarContratos(context.Background(), cli, srv.URL, dest, 2026, nil)
			if !errors.Is(err, portal.ErrParar) {
				t.Fatalf("esperava ErrParar, deu %v", err)
			}
			if n.Load() != 1 {
				t.Fatalf("esperava 1 pedido sem retentativa, fez %d", n.Load())
			}
		})
	}
}

func TestCSVWindows1252ColunaExtraESemValorNoErro(t *testing.T) {
	dir := t.TempDir()

	// 1. Windows-1252 com travessão (0x96) e aspas curvas (0x93/0x94) + coluna extra (R20).
	header := append(append([]string{}, normalizer.ExpectedColumns...), "coluna_nova_portal")
	row := make([]string, len(header))
	row[normalizer.ColumnIndex("cdunidadegestora")] = "150001"
	row[normalizer.ColumnIndex("cdgestao")] = "1"
	row[normalizer.ColumnIndex("nucontrato")] = "2026CT000001"
	row[normalizer.ColumnIndex("objeto")] = "Serviço – “teste”"
	row[normalizer.ColumnIndex("vloriginal")] = "1000,00"
	row[len(header)-1] = "extra"

	rawText := strings.Join(header, ";") + "\n" + strings.Join(row, ";") + "\n"
	encoded, err := charmap.Windows1252.NewEncoder().Bytes([]byte(rawText))
	if err != nil {
		t.Fatal(err)
	}
	csvOK := filepath.Join(dir, "win1252.csv")
	if err := os.WriteFile(csvOK, encoded, 0o600); err != nil {
		t.Fatal(err)
	}

	rows, stats, err := normalizer.LoadAndPrepareCSV(csvOK, "windows-1252")
	if err != nil {
		t.Fatalf("LoadAndPrepareCSV: %v", err)
	}
	if len(rows) != 1 || len(stats.ColunasExtras) != 1 || stats.ColunasExtras[0] != "coluna_nova_portal" {
		t.Fatalf("stats inesperado: %+v", stats)
	}
	obj, _ := rows[0][normalizer.ColumnIndex("objeto")].(string)
	if obj != "Serviço – “teste”" {
		t.Fatalf("Windows-1252 decodificado errado: %q", obj)
	}

	// 2. Erro de validação não pode vazar o valor da célula (R6).
	rowBad := append([]string{}, row...)
	rowBad[normalizer.ColumnIndex("vloriginal")] = "SEGREDO_CPF_12345678901"
	badText := strings.Join(header, ";") + "\n" + strings.Join(rowBad, ";") + "\n"
	csvBad := filepath.Join(dir, "bad.csv")
	if err := os.WriteFile(csvBad, []byte(badText), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err = normalizer.LoadAndPrepareCSV(csvBad, "utf-8")
	if err == nil {
		t.Fatal("esperava erro em valor numérico inválido")
	}
	if strings.Contains(err.Error(), "SEGREDO") || strings.Contains(err.Error(), "12345678901") {
		t.Fatalf("mensagem de erro vazou valor da célula: %v", err)
	}

	// 3. Coluna obrigatória ausente impede leitura (R20).
	csvMissing := filepath.Join(dir, "missing.csv")
	if err := os.WriteFile(csvMissing, []byte("cdunidadegestora;nucontrato\n1;2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := normalizer.LoadAndPrepareCSV(csvMissing, "utf-8"); err == nil {
		t.Fatal("esperava erro com coluna obrigatória ausente")
	}
}
