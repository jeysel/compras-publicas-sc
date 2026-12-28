package site

import (
	"slices"
	"testing"
)

func TestLerAlteracoes(t *testing.T) {
	got := lerAlteracoes("2022-01-11;Aditivo;Prazo;0.00|torta|2022-03-08;Ajuste;;-10.50|2022-03-09;Ajuste;Quantidade;x")
	want := []Alteracao{{"2022-01-11", "Aditivo: prazo", 0}, {"2022-03-08", "Ajuste", -10.5}}
	if !slices.Equal(got, want) {
		t.Errorf("deu %v", got)
	}
	if got := lerAlteracoes(""); got == nil || len(got) != 0 {
		t.Errorf("vazia = %v, quero lista vazia", got)
	}
}
