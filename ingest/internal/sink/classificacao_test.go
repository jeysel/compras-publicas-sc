//go:build integration

package sink

import (
	"context"
	"testing"
	"time"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/classificacao"
)

func TestGuardarClassificacao(t *testing.T) {
	ctx := context.Background()
	s := novaBase(t, "_classificacao")
	if _, err := s.conn.Exec(ctx, `INSERT INTO raw.contratos (cdunidadegestora, nucontrato) VALUES ('1', 'A'), ('1', 'B')`); err != nil {
		t.Fatal(err)
	}
	codigo := func(contrato, cod string, dia int) classificacao.Codigo {
		return classificacao.Codigo{UnidadeGestora: "1", Gestao: "1", Contrato: contrato, Classificacao: cod,
			Lido: time.Date(2026, 12, dia, 0, 0, 0, 0, time.UTC)}
	}
	for i, c := range []struct {
		codigos []classificacao.Codigo
		simular bool
		quero   ResumoClassificacao
	}{
		{[]classificacao.Codigo{codigo("A", "161", 10), codigo("Z", "2", 10)}, true, ResumoClassificacao{Novos: 2, ForaDaBase: 1, Total: 2}},
		{[]classificacao.Codigo{codigo("A", "161", 10)}, false, ResumoClassificacao{Novos: 1, Total: 1}},
		{[]classificacao.Codigo{codigo("A", "192", 11), codigo("B", "2", 11)}, false, ResumoClassificacao{Novos: 1, Alterados: 1, Total: 2}},
		// Leitura antiga não volta atrás, e o que não veio continua guardado.
		{[]classificacao.Codigo{codigo("A", "161", 9)}, false, ResumoClassificacao{Total: 2}},
	} {
		r, err := s.GuardarClassificacao(ctx, c.codigos, c.simular)
		if err != nil || r != c.quero {
			t.Fatalf("carga %d = %+v, %v; quero %+v", i, r, err, c.quero)
		}
	}
	var cod string
	if err := s.conn.QueryRow(ctx, `SELECT cod_classificacao FROM raw.contratos_classificacao WHERE nu_contrato = 'A'`).Scan(&cod); err != nil || cod != "192" {
		t.Fatalf("código de A = %q, %v; quero 192", cod, err)
	}
}
