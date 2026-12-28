package fichas

import (
	"bytes"
	"context"
	"errors"
	"fmt"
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

const fichaDeTeste = `{"contrato":{"cdunidadegestora":"470001","cdgestao":"00001","nucontrato":"%s",
"vlcontratooriginal":"150.10","vlcontratooriginalatual":170.1,"desituacaocontrato":"Vencido","nudocumentolegal":"1/2020",
"nucpfrepug":"11111111111","nmrepug":"NOME DO REPRESENTANTE","dtassinatura":"2020-12-15 00:00:00",
"dtinivigencia":"2021-01-01 00:00:00","dtinclusao":"2025-10-17 00:00:00","dtfimvigencia":"2025-12-31 00:00:00","dtfimvigenciaatual":null},
"contratoAlteracaoContratual":[
{"cdalteracao":"1","detipoalteracaocontratual":"Aditivo","dtassinatura":"2022-01-11 00:00:00","desituacaoaltcontratual":"Aplicada","tipoitemac":"Prazo","vlalteracao":"0","nudocumentooriginal":"1º Termo"},
{"cdalteracao":"2","detipoalteracaocontratual":"Ajuste","dtassinatura":"2022-01-11 00:00:00","desituacaoaltcontratual":"Aplicada","tipoitemac":"Quantidade","vlalteracao":"-0.1","nudocumentooriginal":"Prorrogação de FULANO"}],
"contratoDocumento":[
{"cdalteracao":"0","detipoalteracaocontratual":"Contrato","dearquivo":"Contrato","nmcaminho":"470001_1","nmarquivo":"c.pdf"},
{"cdalteracao":"1","detipoalteracaocontratual":"Aditivo","dearquivo":"Termo de renovação","nmcaminho":"470001_1","nmarquivo":"a.pdf"}],
"contratoFiscal":[{"nucpffiscal":"22222222222","nmfiscal":"NOME DO FISCAL"}]}`

func montar(t *testing.T, h http.HandlerFunc) (*Leitor, *bytes.Buffer) {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	var log bytes.Buffer
	return &Leitor{
		Cliente: portal.Cliente{Agente: "teste/1.0", Pausa: time.Millisecond, HTTP: s.Client()},
		Base:    s.URL, Pasta: filepath.Join(t.TempDir(), "saida"), Log: slog.New(slog.NewTextHandler(&log, nil)),
		Agora: func() time.Time { return time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC) },
	}, &log
}

func lista(numeros ...string) (out []Chave) {
	for _, n := range numeros {
		out = append(out, Chave{"470001", "1", n})
	}
	return out
}

func TestLeGuardaSoOPermitidoERetoma(t *testing.T) {
	var pedidos []string
	l, log := montar(t, func(w http.ResponseWriter, r *http.Request) {
		n := r.URL.Query().Get("nucontratofiltro[]")
		pedidos = append(pedidos, n)
		fmt.Fprintf(w, fichaDeTeste, n)
	})
	if _, err := l.Ler(context.Background(), lista("2021CT000206")); err != nil {
		t.Fatal(err)
	}
	r, err := l.Ler(context.Background(), lista("2021CT000206", "2021CT000207"))
	if err != nil || r.JaProntas != 1 || r.Lidas != 1 || strings.Join(pedidos, " ") != "2021CT000206 2021CT000207" {
		t.Fatalf("%+v %v %v", r, err, pedidos)
	}
	bruto, _ := os.ReadFile(filepath.Join(l.Pasta, Arquivo))
	for _, proibido := range []string{"NOME", "FULANO", "11111111111", "22222222222"} {
		if strings.Contains(string(bruto)+log.String(), proibido) {
			t.Errorf("guardou %q", proibido)
		}
	}
	if info, _ := os.Stat(filepath.Join(l.Pasta, Arquivo)); info.Mode().Perm() != 0o600 {
		t.Errorf("permissão %v", info.Mode())
	}
	lidas, err := LerArquivo(filepath.Join(l.Pasta, Arquivo))
	if err != nil || len(lidas) != 2 {
		t.Fatal(lidas, err)
	}
	f := lidas[0]
	if f.Original != 15010 || f.Atual != 17010 || f.Inclusao != "2025-10-17" || f.FimAtual != "" || f.Alteracoes[1].Valor != -10 ||
		!f.Alteracoes[0].Prorroga || !f.Alteracoes[1].Prorroga || len(f.Arquivos) != 1 || f.Arquivos[0] != "470001_1/c.pdf" {
		t.Errorf("%+v", f)
	}
}

func TestParaSemTentarDeNovo(t *testing.T) {
	for _, status := range []int{401, 403, 429, 444, 302} {
		n := 0
		l, _ := montar(t, func(w http.ResponseWriter, _ *http.Request) { n++; w.WriteHeader(status) })
		if _, err := l.Ler(context.Background(), lista("2021CT000206", "2021CT000207")); !errors.Is(err, portal.ErrParar) || n != 1 {
			t.Errorf("%d: %v, %d pedidos", status, err, n)
		}
	}
	n := 0
	l, _ := montar(t, func(w http.ResponseWriter, _ *http.Request) { n++; fmt.Fprint(w, "<html>captcha") })
	if _, err := l.Ler(context.Background(), lista("2021CT000206")); !errors.Is(err, portal.ErrParar) || n != 1 {
		t.Errorf("verificação: %v, %d pedidos", err, n)
	}
}

func TestTentaDeNovoSoEm5xx(t *testing.T) {
	n := 0
	l, _ := montar(t, func(w http.ResponseWriter, _ *http.Request) {
		if n++; n < 3 {
			w.WriteHeader(502)
			return
		}
		fmt.Fprintf(w, fichaDeTeste, "2021CT000206")
	})
	if r, err := l.Ler(context.Background(), lista("2021CT000206")); err != nil || r.Lidas != 1 || n != 3 {
		t.Fatalf("%+v %v %d", r, err, n)
	}
}

func TestFichaDeOutroContratoEFichasVazias(t *testing.T) {
	l, _ := montar(t, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintf(w, fichaDeTeste, "2020CT999999") })
	if _, err := l.Ler(context.Background(), lista("2021CT000206")); !errors.Is(err, ErrFormato) {
		t.Error(err)
	}
	l, _ = montar(t, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{"contrato":null}`) })
	r, err := l.Ler(context.Background(), lista("2021CT000001", "2021CT000002", "2021CT000003", "2021CT000004"))
	if !errors.Is(err, ErrFormato) || r.SemFicha != 3 {
		t.Errorf("%+v %v", r, err)
	}
}

func TestCentavos(t *testing.T) {
	for entrada, quer := range map[string]Centavos{"": 0, "6840000": 684000000, "-0.07": -7, "134713.96": 13471396, "10.500": 1050} {
		if v, err := LerCentavos(entrada); err != nil || v != quer {
			t.Errorf("%q: %v %v", entrada, v, err)
		}
	}
	for _, ruim := range []string{"abc", "1.001", "1,50"} {
		if _, err := LerCentavos(ruim); err == nil {
			t.Errorf("%q passou", ruim)
		}
	}
	if s := Centavos(-7).String(); s != "-0.07" {
		t.Error(s)
	}
}
