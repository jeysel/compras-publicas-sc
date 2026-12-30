package classificacao

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/portal"
)

const fiscal = "NOME DO FISCAL"

type linha struct{ ug, numero, codigo string }

// fonte imita a lista do portal: dados por mês, 2 linhas por página.
type fonte struct {
	mu       sync.Mutex
	meses    map[string][]linha
	semanas  map[string][]linha // pelo primeiro dia, quando o período pedido não é o mês
	pedidos  []string
	emCurso  int
	paralelo bool
	fim      []time.Time
	inicio   []time.Time
	antes    func(w http.ResponseWriter, mes string, pagina, pedido int) bool
}

func (f *fonte) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.emCurso++
	f.paralelo = f.paralelo || f.emCurso > 1
	f.inicio = append(f.inicio, time.Now())
	q := r.URL.Query()
	d, _ := time.Parse("2006-1-2", q.Get("dtiniciofiltro"))
	mes, pagina := d.Format("2006-01"), 0
	pagina, _ = strconv.Atoi(q.Get("page"))
	f.pedidos = append(f.pedidos, fmt.Sprintf("%s/%d", mes, pagina))
	n := len(f.pedidos)
	f.mu.Unlock()
	defer func() { f.mu.Lock(); f.emCurso--; f.fim = append(f.fim, time.Now()); f.mu.Unlock() }()

	if f.antes != nil && f.antes(w, mes, pagina, n) {
		return
	}
	linhas := f.meses[mes]
	if q.Get("dtfimfiltro") != d.AddDate(0, 1, -1).Format("2006-1-2") {
		linhas = f.semanas[q.Get("dtiniciofiltro")]
	}
	responder(w, linhas, pagina, len(linhas))
}

func responder(w http.ResponseWriter, todas []linha, pagina, total int) {
	ini, fim := min((pagina-1)*2, len(todas)), min(pagina*2, len(todas))
	data := []map[string]any{}
	for _, l := range todas[ini:fim] {
		data = append(data, map[string]any{"cdunidadegestora": l.ug, "cdgestao": "00001", "nucontrato": l.numero,
			"cdcontratoclassificacao": l.codigo, "nmfiscal": fiscal, "nmcredor": "NOME DO CREDOR"})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"lista": map[string]any{
		"current_page": pagina, "last_page": max(1, (len(todas)+1)/2), "total": total, "data": data}})
}

func montar(t *testing.T, f *fonte) (*Leitor, *bytes.Buffer) {
	t.Helper()
	s := httptest.NewServer(f)
	t.Cleanup(s.Close)
	var log bytes.Buffer
	return &Leitor{Base: s.URL, Agente: "teste/1.0", Pasta: filepath.Join(t.TempDir(), "saida"), Pausa: time.Millisecond,
		HTTP: s.Client(), Log: slog.New(slog.NewTextHandler(&log, nil)),
		Agora: func() time.Time { return time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC) }}, &log
}

func mes(s string) time.Time { d, _ := time.Parse("2006-01", s); return d }

func dados() map[string][]linha {
	return map[string][]linha{
		"2024-01": {{"450001", "2024CT000003", "161"}, {"450001", "2024CT000001", "187"}, {"480091", "2024CT000001", ""}},
		"2024-02": {{"160020", "2024CT000009", "192"}},
	}
}

func TestLeMesesEGuardaSoOsCamposPermitidos(t *testing.T) {
	f := &fonte{meses: dados()}
	l, log := montar(t, f)
	r, err := l.LerPeriodo(context.Background(), mes("2024-01"), mes("2024-03"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Contratos != 4 || r.SemCodigo != 1 || len(r.Lidos) != 3 || len(r.Pendentes) != 0 {
		t.Fatalf("resumo: %+v", r)
	}
	quer := "cod_unidade_gestora,cod_gestao,nu_contrato,cod_classificacao,dt_leitura\n" +
		"450001,00001,2024CT000001,187,2026-12-28\n450001,00001,2024CT000003,161,2026-12-28\n480091,00001,2024CT000001,,2026-12-28\n"
	if tem, _ := os.ReadFile(l.arquivo("2024-01")); string(tem) != quer {
		t.Fatalf("arquivo:\n%s", tem)
	}
	entradas, _ := os.ReadDir(l.Pasta)
	for _, e := range entradas {
		b, _ := os.ReadFile(filepath.Join(l.Pasta, e.Name()))
		if strings.Contains(string(b), "NOME DO") {
			t.Fatalf("%s guarda nome", e.Name())
		}
	}
	if len(entradas) != 4 { // três meses e a trava
		t.Fatalf("sobrou arquivo: %v", entradas)
	}
	if strings.Contains(log.String(), "NOME DO") {
		t.Fatal("o log guarda nome")
	}
}

func TestUmPedidoPorVezComPausaDepoisDaResposta(t *testing.T) {
	f := &fonte{meses: dados()}
	l, _ := montar(t, f)
	l.Pausa = 40 * time.Millisecond
	registrados := 0
	l.Registro = func(portal.Pedido) { registrados++ }
	if _, err := l.LerPeriodo(context.Background(), mes("2024-01"), mes("2024-02")); err != nil {
		t.Fatal(err)
	}
	if registrados != len(f.pedidos) {
		t.Fatalf("%d pedidos feitos e %d registrados", len(f.pedidos), registrados)
	}
	if f.paralelo {
		t.Fatal("houve pedidos ao mesmo tempo")
	}
	for i := 1; i < len(f.inicio); i++ {
		if d := f.inicio[i].Sub(f.fim[i-1]); d < 35*time.Millisecond {
			t.Fatalf("pausa de %v antes do pedido %d", d, i+1)
		}
	}
}

func TestParaSemTentarDeNovo(t *testing.T) {
	html := func(status int, corpo string) func(http.ResponseWriter) {
		return func(w http.ResponseWriter) { w.WriteHeader(status); fmt.Fprint(w, corpo) }
	}
	casos := map[string]func(http.ResponseWriter){
		"401": html(401, "{}"), "403": html(403, "{}"), "429": html(429, "{}"), "444": html(444, "{}"), "404": html(404, "{}"),
		"verificação com 200": html(200, "<html>captcha</html>"),
		"verificação com 503": html(503, "<html>captcha</html>"),
		"redirecionamento": func(w http.ResponseWriter) {
			w.Header().Set("Location", "/login")
			w.WriteHeader(302)
		},
	}
	for nome, bloqueio := range casos {
		t.Run(nome, func(t *testing.T) {
			f := &fonte{meses: dados()}
			f.antes = func(w http.ResponseWriter, _ string, _, n int) bool {
				if n < 2 {
					return false
				}
				bloqueio(w)
				return true
			}
			l, _ := montar(t, f)
			_, err := l.LerPeriodo(context.Background(), mes("2024-01"), mes("2024-02"))
			if !errors.Is(err, ErrParar) {
				t.Fatalf("erro: %v", err)
			}
			if len(f.pedidos) != 2 {
				t.Fatalf("continuou depois do bloqueio: %v", f.pedidos)
			}
			if _, err := os.Stat(l.arquivo("2024-01")); err == nil {
				t.Fatal("gravou mês incompleto")
			}
		})
	}
}

func TestContinuaDeOndeParou(t *testing.T) {
	f := &fonte{meses: dados()}
	f.antes = func(w http.ResponseWriter, m string, _, _ int) bool {
		if m == "2024-02" {
			w.WriteHeader(429)
			return true
		}
		return false
	}
	l, _ := montar(t, f)
	if _, err := l.LerPeriodo(context.Background(), mes("2024-01"), mes("2024-02")); !errors.Is(err, ErrParar) {
		t.Fatalf("erro: %v", err)
	}
	f.antes, f.pedidos = nil, nil
	r, err := l.LerPeriodo(context.Background(), mes("2024-01"), mes("2024-02"))
	if err != nil || len(r.JaProntos) != 1 || len(r.Lidos) != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	if len(f.pedidos) != 1 || f.pedidos[0] != "2024-02/1" {
		t.Fatalf("releu mês pronto: %v", f.pedidos)
	}
}

func TestReleOMesQuandoNaoBate(t *testing.T) {
	repetida := []linha{{"450001", "2024CT000001", "187"}, {"450001", "2024CT000003", "161"}, {"450001", "2024CT000001", "187"}}
	t.Run("bate na segunda leitura", func(t *testing.T) {
		f := &fonte{meses: dados()}
		f.antes = func(w http.ResponseWriter, _ string, pagina, n int) bool {
			if n > 2 {
				return false
			}
			responder(w, repetida, pagina, 3)
			return true
		}
		l, _ := montar(t, f)
		r, err := l.LerPeriodo(context.Background(), mes("2024-01"), mes("2024-01"))
		if err != nil || r.Contratos != 3 || len(f.pedidos) != 4 {
			t.Fatalf("%+v %v %v", r, err, f.pedidos)
		}
	})
	t.Run("nunca bate e fica pendente", func(t *testing.T) {
		f := &fonte{meses: map[string][]linha{"2024-01": repetida, "2024-02": dados()["2024-02"]}}
		l, _ := montar(t, f)
		r, err := l.LerPeriodo(context.Background(), mes("2024-01"), mes("2024-02"))
		if err != nil || len(r.Pendentes) != 1 || len(r.Lidos) != 1 || len(f.pedidos) != 2*leiturasPorMes+5+1 {
			t.Fatalf("%+v %v %v", r, err, f.pedidos)
		}
		if _, err := os.Stat(l.arquivo("2024-01")); err == nil {
			t.Fatal("gravou mês que não bate")
		}
	})
	t.Run("total muda no meio da leitura", func(t *testing.T) {
		f := &fonte{meses: dados()}
		f.antes = func(w http.ResponseWriter, m string, pagina, n int) bool {
			if n != 2 {
				return false
			}
			responder(w, f.meses[m], pagina, 4)
			return true
		}
		l, _ := montar(t, f)
		r, err := l.LerPeriodo(context.Background(), mes("2024-01"), mes("2024-01"))
		if err != nil || r.Contratos != 3 || len(f.pedidos) != 4 {
			t.Fatalf("%+v %v %v", r, err, f.pedidos)
		}
	})
}

func TestSeparaRepeticaoDaFonteDeContratoEscondido(t *testing.T) {
	a, b, c := linha{"450001", "2024CT000001", "187"}, linha{"450001", "2024CT000003", "161"}, linha{"450001", "2024CT000005", "192"}
	outro := linha{a.ug, a.numero, "161"}
	for _, x := range []struct {
		nome      string
		mes       []linha
		semanas   map[string][]linha
		contratos int // 0: fica pendente
		excecao   bool
	}{
		{"a fonte repete na mesma página", []linha{a, a, b}, map[string][]linha{"2024-1-1": {a, a}, "2024-1-29": {b}}, 2, true},
		{"a paginação escondeu um contrato", []linha{a, b, a}, map[string][]linha{"2024-1-1": {a, b}, "2024-1-8": {c}}, 3, false},
		{"dois códigos no mesmo contrato", []linha{a, outro, b}, map[string][]linha{"2024-1-1": {a, outro}, "2024-1-8": {b}}, 0, false},
		{"repete em páginas diferentes", []linha{a, b, a}, map[string][]linha{"2024-1-1": {a, b, a}}, 0, false},
		{"semanas sem um contrato do mês", []linha{a, a, b}, map[string][]linha{"2024-1-1": {a, a}}, 0, false},
		{"repete em semanas diferentes", []linha{a, b, a}, map[string][]linha{"2024-1-1": {a, b}, "2024-1-8": {a}}, 0, false},
	} {
		t.Run(x.nome, func(t *testing.T) {
			l, log := montar(t, &fonte{meses: map[string][]linha{"2024-01": x.mes}, semanas: x.semanas})
			r, err := l.LerPeriodo(context.Background(), mes("2024-01"), mes("2024-01"))
			if err != nil || r.Contratos != x.contratos || (len(r.Pendentes) == 1) != (x.contratos == 0) {
				t.Fatalf("%+v %v", r, err)
			}
			if strings.Contains(log.String(), "repetido na fonte") != x.excecao || strings.Contains(log.String(), "NOME DO") {
				t.Fatalf("log: %s", log)
			}
		})
	}
}

func TestTentaDeNovoSoEmFalhaDoServidor(t *testing.T) {
	f := &fonte{meses: dados()}
	f.antes = func(w http.ResponseWriter, _ string, _, n int) bool {
		if n <= 2 {
			w.WriteHeader(502)
			return true
		}
		return false
	}
	l, _ := montar(t, f)
	if r, err := l.LerPeriodo(context.Background(), mes("2024-02"), mes("2024-02")); err != nil || r.Contratos != 1 {
		t.Fatalf("%+v %v", r, err)
	}

	f = &fonte{antes: func(w http.ResponseWriter, _ string, _, _ int) bool { w.WriteHeader(502); return true }}
	l, _ = montar(t, f)
	if _, err := l.LerPeriodo(context.Background(), mes("2024-02"), mes("2024-02")); err == nil || len(f.pedidos) != portal.TentativasPorPedido {
		t.Fatalf("%v %v", err, f.pedidos)
	}
}

func TestFormatoDiferenteFalhaSemMostrarAResposta(t *testing.T) {
	casos := map[string]string{
		"sem lista":      `{"nmfiscal":"` + fiscal + `"}`,
		"sem total":      `{"lista":{"current_page":1,"last_page":1,"data":[]}}`,
		"outra página":   `{"lista":{"current_page":7,"last_page":9,"total":1,"data":[]}}`,
		"sem o código":   `{"lista":{"current_page":1,"last_page":1,"total":1,"data":[{"cdunidadegestora":"1","cdgestao":"1","nucontrato":"2024CT000001"}]}}`,
		"código textual": `{"lista":{"current_page":1,"last_page":1,"total":1,"data":[{"cdunidadegestora":"1","cdgestao":"1","nucontrato":"2024CT000001","cdcontratoclassificacao":"` + fiscal + `"}]}}`,
		"JSON cortado":   `{"lista":{"data":[{"nmfiscal":"` + fiscal,
	}
	for nome, corpo := range casos {
		t.Run(nome, func(t *testing.T) {
			f := &fonte{antes: func(w http.ResponseWriter, _ string, _, _ int) bool { fmt.Fprint(w, corpo); return true }}
			l, log := montar(t, f)
			_, err := l.LerPeriodo(context.Background(), mes("2024-01"), mes("2024-01"))
			if !errors.Is(err, ErrFormato) || len(f.pedidos) != 1 {
				t.Fatalf("%v %v", err, f.pedidos)
			}
			if strings.Contains(err.Error()+log.String(), fiscal) {
				t.Fatal("a mensagem traz trecho da resposta")
			}
		})
	}
}

func TestDuasLeiturasNaMesmaPastaNaoRodamJuntas(t *testing.T) {
	entrou, solta := make(chan struct{}), make(chan struct{})
	f := &fonte{meses: dados()}
	f.antes = func(http.ResponseWriter, string, int, int) bool { close(entrou); <-solta; return false }
	l, _ := montar(t, f)
	fim := make(chan error)
	go func() {
		_, err := l.LerPeriodo(context.Background(), mes("2024-02"), mes("2024-02"))
		fim <- err
	}()
	<-entrou
	_, err := l.LerPeriodo(context.Background(), mes("2024-02"), mes("2024-02"))
	close(solta)
	if err == nil {
		t.Fatal("a segunda leitura deveria ser recusada")
	}
	if err := <-fim; err != nil {
		t.Fatal(err)
	}
}
