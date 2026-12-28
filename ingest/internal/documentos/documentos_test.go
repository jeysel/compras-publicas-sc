package documentos

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/charmap"
)

const cabecalhoPagamento = "cdtipopagamento;nmtipopagamento;ugempenhooriginal;dehistoricoempenho;dtlancamento;nucontrato;nucontratosicop;nuidentificacao;nmcredor;cdunidadegestora;vlpagamento\n"

func arquivoDePagamentos(t *testing.T, linhas string) Arquivo {
	t.Helper()
	conteudo, err := charmap.ISO8859_1.NewEncoder().String(cabecalhoPagamento + linhas)
	if err != nil {
		t.Fatal(err)
	}
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	_, _ = w.Write([]byte(conteudo))
	_ = w.Close()
	return guardar(t, "p.csv.gz", gz.Bytes(), conteudo, Pagamento)
}

func guardar(t *testing.T, nome string, b []byte, conteudo, etapa string) Arquivo {
	t.Helper()
	caminho := filepath.Join(t.TempDir(), nome)
	if err := os.WriteFile(caminho, b, 0o600); err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256([]byte(conteudo))
	return Arquivo{Caminho: caminho, Etapa: etapa, Mes: "2024-01", URL: "http://exemplo",
		BaixadoEm: time.Unix(1, 0), Tamanho: int64(len(conteudo)), SHA256: hex.EncodeToString(h[:]), Completo: true}
}

func linha(tipo, empenho, contrato, obra, credor, unidade, valor string) string {
	return fmt.Sprintf("1;%s;%s;\"texto; com \"\"aspas\"\"\ne quebra\";2024-01-05 00:00:00;%s;%s;%s;FULANO DE TAL;%s;%s\n",
		tipo, empenho, contrato, obra, credor, unidade, valor)
}

func TestResumirSomaPorUnidadesEComparaOCredor(t *testing.T) {
	base := Base{
		"2024CT000001": {{"100", "cnpj 11111111"}, {"200", "cnpj 22222222"}},
		"PJ-1/2024":    {{"300", "cnpj 33333333"}},
	}
	a := arquivoDePagamentos(t,
		linha("Líquido", "100|2024NE000001", "2024CT000001", "", "11.111.111/0001-11", "100", "10,5")+
			linha("Retenção", "100|2024NE000001", "2024CT000001", "", "11.111.111/0002-22", "100", ",25")+
			linha("Estorno", "100|2024NE000001", "2024CT000001", "", "11.111.111/0001-11", "100", "-,75")+
			linha("Líquido", "100|2024NE000002", "2024CT000001", "", "11.111.111/0001-11", "100", "1")+
			linha("Líquido", "200|2024NE000009", "2024CT000001", "", "22.222.222/0001-11", "100", "7")+
			linha("Líquido", "400|2024NE000001", "", "PJ-1/2024", "33.333.333/0001-11", "400", "3")+
			linha("Líquido", "400|2024NE000001", "", "PJ-1/2024", "44.444.444/0001-11", "400", "4")+
			linha("Líquido", "100|2024NE000001", "", "", "***.123.456-**", "100", "99"))
	r, err := Resumir(a, base)
	if err != nil {
		t.Fatal(err)
	}
	p := func(c, emp, num, sis, tipo string, d, e Comparacao, obra string) Chave {
		return Chave{UnidadeDocumento: c, UnidadeEmpenho: emp, Contrato: num, Sistema: sis, Tipo: tipo,
			CredorDoDocumento: d, CredorDoEmpenho: e, UnidadeDaObra: obra}
	}
	quer := map[Chave]Soma{
		p("100", "100", "2024CT000001", "SIGEF", "Líquido", MesmoCredor, MesmoCredor, ""):     {1150, 2},
		p("100", "100", "2024CT000001", "SIGEF", "Retenção", MesmoCredor, MesmoCredor, ""):    {25, 1},
		p("100", "100", "2024CT000001", "SIGEF", "Estorno", MesmoCredor, MesmoCredor, ""):     {-75, 1},
		p("100", "200", "2024CT000001", "SIGEF", "Líquido", OutroCredor, MesmoCredor, ""):     {700, 1},
		p("400", "400", "PJ-1/2024", "SICOP", "Líquido", SemComparacao, SemComparacao, "300"): {300, 1},
		p("400", "400", "PJ-1/2024", "SICOP", "Líquido", SemComparacao, SemComparacao, ""):    {400, 1},
	}
	tem := map[Chave]Soma{}
	for k, v := range r.Contratos {
		tem[k] = *v
	}
	if !reflect.DeepEqual(tem, quer) {
		t.Fatalf("somas:\n tem  %+v\n quer %+v", tem, quer)
	}
	if r.Linhas != 8 || r.ComContrato != 7 {
		t.Fatalf("contagens: %d %d", r.Linhas, r.ComContrato)
	}
	if n := r.SemContrato[""]; n != 1 {
		t.Fatalf("sem contrato: %d", n)
	}
	// Nada de pessoal no que sai do pacote.
	if s := fmt.Sprintf("%+v", tem); strings.Contains(s, "FULANO") || strings.Contains(s, "11111111") {
		t.Fatal("o resumo leva dado do credor")
	}
}

func TestResumirEmpenho(t *testing.T) {
	conteudo := "nmtipoempenho;dtlancamento;ugempenhooriginal;nmmodalidade;nucontrato;nucontratosicop;nuidentificacao;cdunidadegestora;vlempenho\n" +
		"Reforço;2024-01-02 00:00:00;100|;\"Pregão; eletrônico\";2024CT000001;;11.111.111/0001-11;100;10,5\n" +
		"Anulação;2024-01-02 00:00:00;100|2024NE000001;Pregão;;;11.111.111/0001-11;100;-3\n"
	conteudo, _ = charmap.ISO8859_1.NewEncoder().String(conteudo)
	r, err := Resumir(guardar(t, "e.csv", []byte(conteudo), conteudo, Empenho), Base{})
	if err != nil {
		t.Fatal(err)
	}
	k := Chave{UnidadeDocumento: "100", UnidadeEmpenho: "100", Contrato: "2024CT000001", Sistema: "SIGEF", Tipo: "Reforço"}
	if s := r.Contratos[k]; s == nil || s.Centavos != 1050 {
		t.Fatalf("empenho: %+v", r.Contratos)
	}
	if r.SemContrato["Pregão"] != 1 {
		t.Fatalf("modalidade: %+v", r.SemContrato)
	}
}

func TestResumirRecusa(t *testing.T) {
	boa := linha("Líquido", "100|", "2024CT000001", "", "", "100", "1")
	casos := map[string]struct {
		linhas string
		muda   func(*Arquivo)
		erro   string
	}{
		"hash":            {boa, func(a *Arquivo) { a.SHA256 = strings.Repeat("0", 64) }, "manifesto"},
		"tamanho":         {boa, func(a *Arquivo) { a.Tamanho++ }, "manifesto"},
		"malformada":      {boa + "1;2;3\n", nil, "número de colunas"},
		"linha vazia":     {boa + "\n", nil, "número de colunas"},
		"fora do período": {strings.Replace(boa, "2024-01-05", "2024-02-05", 1), nil, "período"},
		"valor":           {strings.Replace(boa, ";100;1\n", ";100;1.000,00\n", 1), nil, "valor"},
		"tipo":            {strings.Replace(boa, "Líquido", "Outro", 1), nil, "tipo"},
		"sem linhas":      {"", nil, "nenhuma linha"},
		"coluna ausente":  {boa, func(a *Arquivo) { a.Etapa = Empenho }, "faltam colunas"},
		"reparo a mais": {boa, func(a *Arquivo) {
			a.Reparo = &Reparo{Motivo: "x", Registros: []int{1}, Linhas: [][]string{{"a"}}}
		}, "número de colunas"},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			a := arquivoDePagamentos(t, c.linhas)
			if c.muda != nil {
				c.muda(&a)
			}
			if _, err := Resumir(a, Base{}); err == nil || !strings.Contains(err.Error(), c.erro) || strings.Contains(err.Error(), "FULANO") {
				t.Fatalf("erro: %v", err)
			}
		})
	}
}

func TestResumirAceitaSoOReparoAnotado(t *testing.T) {
	boa := linha("Líquido", "100|", "2024CT000001", "", "", "100", "1")
	a := arquivoDePagamentos(t, boa+"1;Líquido;100|;\"abre \"fecha\n\nresto\";x\n"+boa)
	a.Reparo = &Reparo{Motivo: "aspas dentro do texto", Registros: []int{2, 3, 4},
		Linhas: [][]string{{"1", "Líquido", "100|", "", "2024-01-05 00:00:00", "2024CT000001", "", "", "", "100", "2,5"}}}
	r, err := Resumir(a, Base{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range r.Contratos {
		if s.Centavos != 450 || s.Linhas != 3 {
			t.Fatalf("soma: %+v", s)
		}
	}
	a.Reparo.Registros = []int{2, 3}
	if _, err := Resumir(a, Base{}); err == nil {
		t.Fatal("reparo incompleto foi aceito")
	}
}

func TestResumirAceitaSoAExcecaoDeDataAnotada(t *testing.T) {
	boa := linha("Líquido", "100|", "2024CT000001", "", "", "100", "1")
	vizinha := strings.Replace(linha("Estorno", "100|", "2024CT000001", "", "", "100", "-,03"), "2024-01-05", "2024-02-01", 1)
	certa := ExcecaoDeData{Registro: 2, Data: "2024-02-01 00:00:00", Valor: "-,03"}
	for nome, c := range map[string]struct {
		excecoes []ExcecaoDeData
		erro     string
	}{
		"igual ao arquivo": {[]ExcecaoDeData{certa}, ""},
		"sem anotação":     {nil, "registro 2: data fora do período"},
		"outro registro":   {[]ExcecaoDeData{{1, certa.Data, certa.Valor}}, "diferente da exceção"},
		"outra data":       {[]ExcecaoDeData{{2, "2024-02-02 00:00:00", certa.Valor}}, "diferente da exceção"},
		"outro valor":      {[]ExcecaoDeData{{2, certa.Data, ",03"}}, "diferente da exceção"},
		"anotação a mais":  {[]ExcecaoDeData{certa, {9, certa.Data, certa.Valor}}, "não estão no arquivo"},
	} {
		t.Run(nome, func(t *testing.T) {
			a := arquivoDePagamentos(t, boa+vizinha+boa)
			a.ExcecoesDeData = c.excecoes
			r, err := Resumir(a, Base{})
			if c.erro != "" {
				if err == nil || !strings.Contains(err.Error(), c.erro) {
					t.Fatalf("erro: %v", err)
				}
				return
			}
			// Vale o mês do arquivo: a linha soma, mas a data vizinha não vira o último dia.
			if err != nil || r.Linhas != 3 || r.UltimoDocumento != "2024-01-05" {
				t.Fatalf("%+v %v", r, err)
			}
			var centavos int64
			for _, s := range r.Contratos {
				centavos += s.Centavos
			}
			if centavos != 197 {
				t.Fatalf("soma: %d", centavos)
			}
		})
	}
}

func TestExcecaoDeDataNoManifesto(t *testing.T) {
	a := Arquivo{Caminho: "a.csv", Etapa: Empenho, Mes: "2021-12", URL: "http://x",
		BaixadoEm: time.Unix(1, 0), Tamanho: 1, SHA256: strings.Repeat("a", 64)}
	boa := ExcecaoDeData{Registro: 5, Data: "2021-11-30 00:00:00", Valor: "-1,20"}
	for nome, c := range map[string]struct {
		excecoes []ExcecaoDeData
		aceita   bool
	}{
		"mesmo ano":    {[]ExcecaoDeData{boa}, true},
		"outro ano":    {[]ExcecaoDeData{{5, "2022-01-01 00:00:00", "1"}}, false},
		"mesmo mês":    {[]ExcecaoDeData{{5, "2021-12-01 00:00:00", "1"}}, false},
		"sem registro": {[]ExcecaoDeData{{0, boa.Data, "1"}}, false},
		"sem valor":    {[]ExcecaoDeData{{5, boa.Data, ""}}, false},
		"repetida":     {[]ExcecaoDeData{boa, boa}, false},
	} {
		a.ExcecoesDeData = c.excecoes
		if err := a.valida(); (err == nil) != c.aceita {
			t.Errorf("%s: %v", nome, err)
		}
	}
}

func TestLerCentavos(t *testing.T) {
	for s, quer := range map[string]int64{"1": 100, "-,05": -5, "12,3": 1230, "0,07": 7, "-36": -3600, "4442,73": 444273} {
		if n, err := lerCentavos([]byte(s)); err != nil || n != quer {
			t.Errorf("%q: %d, %v", s, n, err)
		}
	}
	for _, s := range []string{"", "-", ",", "1,234", "1.2", "1e5", " 1", "99999999999999999999"} {
		if _, err := lerCentavos([]byte(s)); err == nil {
			t.Errorf("%q foi aceito", s)
		}
	}
}

func TestRaizDoDocumento(t *testing.T) {
	for _, par := range [][2]string{
		{"12.345.678/0001-90", "12345678000271"}, {"***.456.789-**", "12345678900"}, {"999", "999"},
	} {
		if a, b := RaizDoDocumento(par[0]), RaizDoDocumento(par[1]); a == "" || a != b {
			t.Errorf("%v: %q e %q", par, a, b)
		}
	}
	if RaizDoDocumento("") != "" || RaizDoDocumento("999") == RaizDoDocumento("99") {
		t.Error("código ou vazio")
	}
}

func TestLerManifesto(t *testing.T) {
	um := Arquivo{Caminho: "a.csv", Etapa: Empenho, Mes: "2021-12", URL: "http://x",
		BaixadoEm: time.Unix(1, 0), Tamanho: 1, SHA256: strings.Repeat("a", 64)}
	ler := func(as ...Arquivo) (*Manifesto, error) {
		b, _ := json.Marshal(Manifesto{Arquivos: as})
		p := filepath.Join(t.TempDir(), "m.json")
		_ = os.WriteFile(p, b, 0o600)
		return LerManifesto(p)
	}
	if m, err := ler(um); err != nil || !filepath.IsAbs(m.Arquivos[0].Caminho) {
		t.Fatalf("%+v %v", m, err)
	}
	dobro := um
	dobro.Caminho = "b.csv"
	if _, err := ler(um, dobro); err == nil || !strings.Contains(err.Error(), "dois arquivos") {
		t.Fatalf("mês em dobro: %v", err)
	}
	dobro.Etapa = Pagamento
	if _, err := ler(um, dobro); err != nil {
		t.Fatalf("outra etapa no mesmo mês: %v", err)
	}
	ruim := um
	ruim.SHA256 = "abc"
	if _, err := ler(ruim); err == nil {
		t.Fatal("hash inválido foi aceito")
	}
}
