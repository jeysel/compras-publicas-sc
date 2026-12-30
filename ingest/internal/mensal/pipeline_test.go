package mensal

import (
	"context"
	"errors"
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

	if err := ConferirSitePublico(context.Background(), srv.URL, EsperaSite{}, man); err != nil {
		t.Fatalf("esperava sucesso na conferência, obteve erro: %v", err)
	}

	// Data divergente
	badData := *man
	badData.EsperadoDataSigef = "28/12/2026"
	if err := ConferirSitePublico(context.Background(), srv.URL, EsperaSite{}, &badData); err == nil || !strings.Contains(err.Error(), "SIGEF") {
		t.Fatalf("esperava erro na data SIGEF, obteve: %v", err)
	}

	// Manchete divergente
	badManchete := *man
	badManchete.EsperadoManchete = "2026: 4489 contratos, R$ 4.949.409.094,23 (39% a mais que em 2025)"
	if err := ConferirSitePublico(context.Background(), srv.URL, EsperaSite{}, &badManchete); err == nil || !strings.Contains(err.Error(), "manchete") {
		t.Fatalf("esperava erro na manchete, obteve: %v", err)
	}

	// Ano divergente
	badAno := *man
	badAno.EsperadoPorAno = []LinhaAnoResumo{
		{Ano: 2025, DepoisQt: 11, DepoisVl: 1500.00},
		{Ano: 2026, DepoisQt: 4489, DepoisVl: 4949409094.23},
	}
	if err := ConferirSitePublico(context.Background(), srv.URL, EsperaSite{}, &badAno); err == nil || !strings.Contains(err.Error(), "ano 2025") {
		t.Fatalf("esperava erro no ano 2025, obteve: %v", err)
	}

	// Endereço vazio
	if err := ConferirSitePublico(context.Background(), "", EsperaSite{}, man); err == nil {
		t.Fatal("esperava erro para URL vazia")
	}
}

// Só três respostas certas seguidas aprovam; uma antiga zera a contagem, e uma
// recusa encerra na hora, mesmo depois de respostas certas.
func TestConferirSitePublicoExigeTresCertasSeguidas(t *testing.T) {
	for _, c := range []struct {
		nome, respostas string // c = certa, a = antiga, ou recusa; a última se repete
		recusa          int
		limite          time.Duration
		pedidos         int
		erro            string
	}{
		{nome: "tres certas", respostas: "c", limite: 100, pedidos: 3},
		{nome: "antiga zera", respostas: "ccacc" + "c", limite: 100, pedidos: 6},
		{nome: "duas copias alternando", respostas: "cacacaccc", limite: 100, pedidos: 9},
		{nome: "sempre antiga", respostas: "a", limite: 30, pedidos: 4, erro: "SIGEF"},
		{nome: "nunca estavel", respostas: strings.Repeat("ca", 50), limite: 30, pedidos: 6, erro: "SIGEF"},
		{nome: "limite durante a confirmacao", respostas: "aaacc", limite: 31, pedidos: 5, erro: "2 de 3"},
		{nome: "recusa 403", respostas: "ccr", recusa: 403, limite: 100, pedidos: 3, erro: "HTTP 403"},
		{nome: "recusa 429", respostas: "cr", recusa: 429, limite: 100, pedidos: 2, erro: "HTTP 429"},
		{nome: "recusa 444", respostas: "ar", recusa: 444, limite: 100, pedidos: 2, erro: "HTTP 444"},
	} {
		t.Run(c.nome, func(t *testing.T) {
			n := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != rotaResumo {
					return
				}
				resposta := c.respostas[min(n, len(c.respostas)-1)]
				n++
				switch resposta {
				case 'r':
					w.WriteHeader(c.recusa)
				case 'a':
					_, _ = w.Write([]byte(`{"corte":{"sigef":"2026-12-27"}}`))
				default:
					_, _ = w.Write([]byte(`{"corte":{"sigef":"2026-12-30"}}`))
				}
			}))
			defer srv.Close()
			// Intervalo de 10 e confirmação de 1, em milissegundos: o limite conta as pausas.
			espera := EsperaSite{Intervalo: 10 * time.Millisecond, Confirma: time.Millisecond, Limite: c.limite * time.Millisecond}
			err := ConferirSitePublico(context.Background(), srv.URL, espera, &ManifestoPreparar{EsperadoDataSigef: "30/12/2026"})
			if (err == nil) != (c.erro == "") || (err != nil && !strings.Contains(err.Error(), c.erro)) {
				t.Fatalf("esperava erro %q, obteve: %v", c.erro, err)
			}
			if c.recusa == 0 && err != nil && !errors.Is(err, ErrSiteDiverge) {
				t.Fatalf("deveria ser ErrSiteDiverge: %v", err)
			}
			if n != c.pedidos {
				t.Fatalf("esperava %d pedidos do resumo, foram %d", c.pedidos, n)
			}
		})
	}
}

func TestVerificarEspacoTodosDiscos(t *testing.T) {
	dir := t.TempDir()
	// Espaço impossível (1000 TB) deve falhar no disco da estação
	if _, err := VerificarEspacoTodosDiscos(context.Background(), nil, DiscoBanco{Alvo: AlvoLocal}, dir, dir, 1000<<40); err == nil || !strings.Contains(err.Error(), "insuficiente") {
		t.Fatalf("esperava erro de espaço insuficiente, obteve: %v", err)
	}
	// Banco em outro servidor sem comando de medida: não medido, e nunca lê a
	// pasta de dados daqui (a conexão nula faria a consulta quebrar).
	res, err := VerificarEspacoTodosDiscos(context.Background(), nil, DiscoBanco{Alvo: AlvoProducao}, dir, dir, 1024)
	if err != nil {
		t.Fatalf("não esperava erro duro com espaço pequeno, obteve: %v", err)
	}
	if len(res.NaoMedidos) == 0 {
		t.Fatal("esperava ao menos um disco em NaoMedidos quando disco do banco não pode ser medido")
	}
	// Com o comando, vale a medida dele, e ele sabe de que disco se trata.
	so := func(cmd string) (ResultadoEspacoDiscos, error) {
		return VerificarEspacoTodosDiscos(context.Background(), nil, DiscoBanco{Alvo: AlvoProducao, Comando: cmd}, dir, dir, 1024)
	}
	if r, err := so(`[ "$DISCO_ALVO" = producao ] && echo 2048`); err != nil || len(r.NaoMedidos) != 0 {
		t.Fatalf("2048 bytes bastam para 1024: %v %v", err, r.NaoMedidos)
	}
	if _, err := so("echo 2047"); err == nil || !strings.Contains(err.Error(), "insuficiente") {
		t.Fatalf("esperava espaço insuficiente, obteve: %v", err)
	}
	for _, ruim := range []string{"exit 1", "echo 57G", "true"} {
		if r, err := so(ruim); err != nil || len(r.NaoMedidos) != 1 {
			t.Fatalf("%q deveria contar como não medido: %v %v", ruim, err, r.NaoMedidos)
		}
	}
}

func TestSoErroDeTransactionTimeout(t *testing.T) {
	timeout := `pg_restore: error: could not execute query: ERROR:  unrecognized configuration parameter "transaction_timeout"
Command was: SET transaction_timeout = 0;
pg_restore: warning: errors ignored on restore: 1`
	if !soErroDeTransactionTimeout(timeout) {
		t.Fatal("só o transaction_timeout deveria ser aceito")
	}
	for _, s := range []string{"", timeout + "\npg_restore: error: could not execute query: ERROR:  relation does not exist"} {
		if soErroDeTransactionTimeout(s) {
			t.Fatalf("não deveria aceitar %q", s)
		}
	}
}
