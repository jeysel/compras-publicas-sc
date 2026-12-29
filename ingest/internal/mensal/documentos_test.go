package mensal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/text/encoding/charmap"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/documentos"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/portal"
)

func TestBaixarEMontarManifestoDocumentos(t *testing.T) {
	var pedidos atomic.Int32
	empCSV, _ := charmap.ISO8859_1.NewEncoder().String("nmtipoempenho;dtlancamento;ugempenhooriginal;nmmodalidade;nucontrato;nucontratosicop;nuidentificacao;cdunidadegestora;vlempenho\n" +
		"Reforço;2026-06-10 00:00:00;160001|;Pregão;2026CT000001;;12345678000199;160001;1000,00\n")
	pagCSV, _ := charmap.ISO8859_1.NewEncoder().String("cdtipopagamento;nmtipopagamento;ugempenhooriginal;dehistoricoempenho;dtlancamento;nucontrato;nucontratosicop;nuidentificacao;nmcredor;cdunidadegestora;vlpagamento\n" +
		"1;Líquido;160001|;ok;2026-06-15 00:00:00;2026CT000001;;12345678000199;EMPRESA;160001;500,00\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pedidos.Add(1)
		visao := r.URL.Query().Get("visao")
		switch visao {
		case "empenho":
			_, _ = w.Write([]byte(empCSV))
		case "pagamento":
			_, _ = w.Write([]byte(pagCSV))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cli := portal.Cliente{
		Agente: "teste/1.0",
		Pausa:  time.Millisecond,
		HTTP:   srv.Client(),
	}
	dir := t.TempDir()
	refs := map[string]ReferenciaDocumento{
		"empenho|2026-06":   {Linhas: 100, Valor: 100000.00},
		"pagamento|2026-06": {Linhas: 1, Valor: 500.00},
	}

	manPath, alertas, baix, reap, err := BaixarEMontarManifestoDocumentos(
		context.Background(), cli, srv.URL, dir, []string{"2026-06"},
		time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
		documentos.Base{}, refs, nil,
	)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if baix != 2 || reap != 0 || pedidos.Load() != 2 {
		t.Fatalf("esperava 2 baixados / 0 reaproveitados / 2 pedidos, obteve %d / %d / %d", baix, reap, pedidos.Load())
	}
	if len(alertas) != 1 || alertas[0].Etapa != "empenho" || !strings.Contains(alertas[0].Mensagem, "bem menor") {
		t.Fatalf("esperava 1 alerta de queda no empenho, obteve: %+v", alertas)
	}
	m, err := documentos.LerManifesto(manPath)
	if err != nil || len(m.Arquivos) != 2 {
		t.Fatalf("manifesto inválido: %v (%d arquivos)", err, len(m.Arquivos))
	}

	// Segunda chamada deve reaproveitar sem fazer novos pedidos HTTP
	_, _, baix2, reap2, err := BaixarEMontarManifestoDocumentos(
		context.Background(), cli, srv.URL, dir, []string{"2026-06"},
		time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
		documentos.Base{}, refs, nil,
	)
	if err != nil {
		t.Fatalf("erro na retomada: %v", err)
	}
	if baix2 != 0 || reap2 != 2 || pedidos.Load() != 2 {
		t.Fatalf("esperava 0 baixados / 2 reaproveitados / 2 pedidos totais, obteve %d / %d / %d", baix2, reap2, pedidos.Load())
	}
}
