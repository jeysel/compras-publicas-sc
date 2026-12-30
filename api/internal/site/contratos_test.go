package site

import "testing"

// A lista sem filtro fica guardada em memória: um filtro esquecido em semFiltro
// receberia a lista inteira.
func TestRecorteComFaixaNaoUsaAListaGuardada(t *testing.T) {
	if !(Recorte{Aba: "todos", Ordenar: "maior"}).semFiltro() {
		t.Error("aba e ordem não são filtro")
	}
	if (Recorte{Faixa: "ate-100-mil"}).semFiltro() {
		t.Error("a faixa é filtro")
	}
}
