package mensal

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/portal"
)

func lerRegistro(t *testing.T, pasta string) []LinhaRegistroPortal {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(pasta, ArquivoRegistroPortal))
	if err != nil {
		t.Fatal(err)
	}
	var linhas []LinhaRegistroPortal
	for _, l := range bytes.Split(bytes.TrimSpace(b), []byte("\n")) {
		var x LinhaRegistroPortal
		if err := json.Unmarshal(l, &x); err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		linhas = append(linhas, x)
	}
	return linhas
}

// O registro traz cada pedido feito, inclusive o que falhou e o recusado, e nada da resposta.
func TestRegistroPortalGuardaOQueAconteceu(t *testing.T) {
	respostas := []int{502, 200, 200, 403}
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(respostas[n])
		n++
		_, _ = io.WriteString(w, `{"nome":"PESSOA"}`)
	}))
	defer srv.Close()

	pasta := t.TempDir()
	reg, err := AbrirRegistroPortal(pasta)
	if err != nil {
		t.Fatal(err)
	}
	cli := portal.Cliente{Agente: "Teste/1.0", Pausa: time.Millisecond, HTTP: srv.Client(), Registro: reg.Pedidos("contratos")}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	dest := filepath.Join(pasta, "c.csv")
	hash, tam, _, err := BaixarContratos(context.Background(), cli, srv.URL, dest, 2026, log)
	if err != nil {
		t.Fatal(err)
	}
	// O segundo download é reaproveitado: não há pedido, logo não há linha.
	if _, _, reap, err := BaixarContratos(context.Background(), cli, srv.URL, dest, 2026, log); err != nil || !reap {
		t.Fatalf("esperava reaproveitar: %v %v", reap, err)
	}
	cli.Registro = reg.Pedidos("fichas")
	if _, err := cli.JSON(context.Background(), srv.URL+"/ficha", log); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.JSON(context.Background(), srv.URL+"/ficha", log); err == nil {
		t.Fatal("esperava a recusa")
	}
	reg.Fechar()

	linhas := lerRegistro(t, pasta)
	if len(linhas) != n || n != 4 {
		t.Fatalf("%d linhas para %d pedidos", len(linhas), n)
	}
	for i, quer := range []struct{ item, resultado string }{
		{"contratos", "HTTP 502"}, {"contratos", "HTTP 200"}, {"fichas", "HTTP 200"}, {"fichas", "HTTP 403"},
	} {
		l := linhas[i]
		if _, err := time.Parse(time.RFC3339, l.Hora); err != nil || l.Tipo != RegistroPedido || l.Item != quer.item ||
			!strings.HasPrefix(l.Resultado, quer.resultado) || !strings.HasPrefix(l.Endereco, srv.URL) {
			t.Errorf("linha %d inesperada: %+v", i, l)
		}
	}
	if linhas[1].SHA256 != hash || linhas[1].Bytes != tam {
		t.Errorf("hash ou tamanho do arquivo errados: %+v", linhas[1])
	}
	if b, _ := os.ReadFile(filepath.Join(pasta, ArquivoRegistroPortal)); bytes.Contains(b, []byte("PESSOA")) {
		t.Error("o registro levou trecho da resposta")
	}
}

func TestRegistroPortalNaoEscondeFalhaDeGravacao(t *testing.T) {
	reg, err := AbrirRegistroPortal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reg.Fechar()
	reg.Anotar(LinhaRegistroPortal{Tipo: RegistroPedido})
	if reg.Erro() == nil {
		t.Fatal("a falha de gravação deveria aparecer")
	}
}
