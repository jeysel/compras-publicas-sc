package mensal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestConferirSitePublico(t *testing.T) {
	homeBody := `{
		"corte": {"ano": 2026, "sigef": "2026-12-27", "sicop": "2026-12-06"},
		"total": {"contratos": 4489, "valor": 4949409094.23, "valor_anterior": 3593958519.43},
		"anos": [
			{"ano": 2025, "bens_e_servicos": 1000.00, "obras": 500.00, "contratos": 10},
			{"ano": 2026, "bens_e_servicos": 4000000000.00, "obras": 949409094.23, "contratos": 4489}
		]
	}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/home/resumo" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(homeBody))
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	man := &ManifestoPreparar{
		EsperadoDataSigef: "27/12/2026",
		EsperadoDataSicop: "06/12/2026",
		EsperadoManchete:  "2026: 4489 contratos, R$ 4.949.409.094,23 (38% a mais que em 2025)",
		EsperadoPorAno: []LinhaAnoResumo{
			{Ano: 2025, DepoisQt: 10, DepoisVl: 1500.00},
			{Ano: 2026, DepoisQt: 4489, DepoisVl: 4949409094.23},
		},
	}

	if err := ConferirSitePublico(context.Background(), srv.URL, time.Millisecond, man); err != nil {
		t.Fatalf("esperava sucesso na conferência, obteve erro: %v", err)
	}

	// Data divergente
	badData := *man
	badData.EsperadoDataSigef = "28/12/2026"
	if err := ConferirSitePublico(context.Background(), srv.URL, time.Millisecond, &badData); err == nil || !strings.Contains(err.Error(), "SIGEF") {
		t.Fatalf("esperava erro na data SIGEF, obteve: %v", err)
	}

	// Manchete divergente
	badManchete := *man
	badManchete.EsperadoManchete = "2026: 4489 contratos, R$ 4.949.409.094,23 (39% a mais que em 2025)"
	if err := ConferirSitePublico(context.Background(), srv.URL, time.Millisecond, &badManchete); err == nil || !strings.Contains(err.Error(), "manchete") {
		t.Fatalf("esperava erro na manchete, obteve: %v", err)
	}

	// Ano divergente
	badAno := *man
	badAno.EsperadoPorAno = []LinhaAnoResumo{
		{Ano: 2025, DepoisQt: 11, DepoisVl: 1500.00},
		{Ano: 2026, DepoisQt: 4489, DepoisVl: 4949409094.23},
	}
	if err := ConferirSitePublico(context.Background(), srv.URL, time.Millisecond, &badAno); err == nil || !strings.Contains(err.Error(), "ano 2025") {
		t.Fatalf("esperava erro no ano 2025, obteve: %v", err)
	}

	// Endereço vazio
	if err := ConferirSitePublico(context.Background(), "", time.Millisecond, man); err == nil {
		t.Fatal("esperava erro para URL vazia")
	}
}

func TestVerificarEspacoTodosDiscos(t *testing.T) {
	dir := t.TempDir()
	// Espaço impossível (1000 TB) deve falhar no disco da estação
	if _, err := VerificarEspacoTodosDiscos(context.Background(), nil, "localhost", dir, dir, 1000<<40); err == nil || !strings.Contains(err.Error(), "insuficiente") {
		t.Fatalf("esperava erro de espaço insuficiente, obteve: %v", err)
	}
	// Sem conexão (ou host remoto), devolve NaoMedidos em vez de ignorar
	res, err := VerificarEspacoTodosDiscos(context.Background(), nil, "db.remoto.interno", dir, dir, 1024)
	if err != nil {
		t.Fatalf("não esperava erro duro com espaço pequeno, obteve: %v", err)
	}
	if len(res.NaoMedidos) == 0 {
		t.Fatal("esperava ao menos um disco em NaoMedidos quando disco do banco não pode ser medido")
	}
}
