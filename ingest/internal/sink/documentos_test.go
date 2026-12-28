//go:build integration

package sink

import (
	"context"
	"testing"
	"time"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/documentos"
)

func TestSubstituirDocumentos(t *testing.T) {
	ctx := context.Background()
	s := novaBase(t, "_documentos")
	if _, err := s.conn.Exec(ctx, `INSERT INTO raw.contratos (cdunidadegestora, nucontrato, idcontratado)
		VALUES ('1', 'A', '11.111.111/0001-11'), ('2', 'A', NULL)`); err != nil {
		t.Fatal(err)
	}
	base, err := s.BaseDeContratos(ctx)
	if err != nil || len(base["A"]) != 2 {
		t.Fatalf("base: %+v %v", base, err)
	}

	resumo := func(centavos int64) *documentos.Resumo {
		return &documentos.Resumo{
			Linhas: 3, ComContrato: 1, UltimoDocumento: "2024-01-31", SemContrato: map[string]int64{"": 2},
			Contratos: map[documentos.Chave]*documentos.Soma{
				{UnidadeDocumento: "1", UnidadeEmpenho: "2", Contrato: "A", Sistema: "SIGEF", Tipo: "Líquido",
					CredorDoDocumento: documentos.OutroCredor}: {Centavos: centavos, Linhas: 1},
			},
		}
	}
	janeiro := documentos.Arquivo{Etapa: documentos.Pagamento, Mes: "2024-01", URL: "http://x", BaixadoEm: time.Unix(1, 0), Completo: true}
	fevereiro := janeiro
	fevereiro.Mes = "2024-02"
	for _, c := range []struct {
		a        documentos.Arquivo
		centavos int64
	}{{janeiro, 100}, {fevereiro, 1000}, {janeiro, -205}, {janeiro, -205}} {
		if err := s.SubstituirDocumentos(ctx, c.a, resumo(c.centavos)); err != nil {
			t.Fatal(err)
		}
	}
	conferir := func() {
		t.Helper()
		var total string
		var linhas, meses, sem int64
		var documento, empenho *bool
		if err := s.conn.QueryRow(ctx, `SELECT sum(vl_documentos)::text, count(*), bool_or(fl_credor_ug_documento),
			bool_or(fl_credor_ug_empenho), (SELECT count(*) FROM raw.documentos_mes),
			(SELECT sum(qt_linhas) FROM raw.documentos_sem_contrato) FROM raw.documentos_contrato`,
		).Scan(&total, &linhas, &documento, &empenho, &meses, &sem); err != nil {
			t.Fatal(err)
		}
		if total != "7.95" || linhas != 2 || meses != 2 || sem != 4 || documento == nil || *documento || empenho != nil {
			t.Fatalf("total %s, linhas %d, meses %d, sem contrato %d, credor %v %v", total, linhas, meses, sem, documento, empenho)
		}
	}
	conferir()

	// Falha no meio da gravação não muda o que já estava no banco.
	ruim := resumo(1)
	ruim.Contratos[documentos.Chave{UnidadeDocumento: "\x00"}] = &documentos.Soma{Centavos: 1, Linhas: 1}
	if err := s.SubstituirDocumentos(ctx, janeiro, ruim); err == nil {
		t.Fatal("gravação inválida foi aceita")
	}
	conferir()
}
