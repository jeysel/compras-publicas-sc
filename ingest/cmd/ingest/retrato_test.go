package main

import (
	"path/filepath"
	"testing"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/normalizer"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/seedgen"
)

func TestRetratarCSV(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "c.csv")
	if err := seedgen.WriteSeedCSV(arq); err != nil {
		t.Fatal(err)
	}
	rows, stats, err := normalizer.LoadAndPrepareCSV(arq, "utf-8")
	if err != nil {
		t.Fatal(err)
	}
	tudo, err := retratarCSV("novo", arq, "9999-12-31", rows, stats.TotalLidas)
	if err != nil {
		t.Fatal(err)
	}
	if tudo.Contratos != len(rows) || tudo.Linhas != stats.TotalLidas || tudo.Bytes == 0 || len(tudo.SHA256) != 64 {
		t.Fatalf("retrato incompleto: %+v", tudo)
	}
	if len(tudo.AssinaturaMaxima) != 10 || tudo.AssinaturaAteDia != tudo.AssinaturaMaxima {
		t.Fatalf("assinatura mais recente errada: %+v", tudo)
	}
	// Assinatura no próprio dia conta; no dia seguinte ao do download, não.
	antes, err := retratarCSV("novo", arq, "2000-01-01", rows, stats.TotalLidas)
	if err != nil || antes.AssinaturaAteDia > "2000-01-01" || antes.AssinaturaMaxima != tudo.AssinaturaMaxima {
		t.Fatalf("a data do download não foi respeitada: %+v %v", antes, err)
	}
}
