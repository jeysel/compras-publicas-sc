//go:build integration

package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jeysel/compras-publicas-sc/ingest/internal/mensal"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/seedgen"
	"github.com/jeysel/compras-publicas-sc/ingest/internal/sink"
)

// Estes testes usam dois servidores Postgres, os dois em localhost, como na
// estação com um túnel aberto. POSTGRES_* é o local, já com a base fictícia
// montada pelo dbt; TESTE_DESTINO_PORT é a porta do que faz o papel de produção.

const (
	bancoBase    = "mensal_base"
	bancoOrigem  = "mensal_origem"
	bancoCopia   = "mensal_copia"
	bancoDestino = "mensal_destino"
	papelCarga   = "mensal_carga" // como em produção, não cria bancos
	papelLeitura = "mensal_leitura"
)

var tabelasCriadasNaGravacao = []string{
	"control.valor_original_historico", "control.conferencia_aceita", "control.unidades_sucessoras_decisao",
}

type cenario struct {
	t              *testing.T
	local, destino sink.PostgresConfig
	raiz, csv      string
	falhaDBT       string // enquanto o arquivo existir, o dbt dos esquemas *_novo falha
}

func (c *cenario) conectar(cfg sink.PostgresConfig, banco string) *pgx.Conn {
	c.t.Helper()
	cfg.DBName = banco
	conn, err := pgx.Connect(context.Background(), cfg.DSN())
	if err != nil {
		c.t.Fatalf("conectar a %s: %v", banco, err)
	}
	c.t.Cleanup(func() { conn.Close(context.Background()) })
	return conn
}

func (c *cenario) executar(conn *pgx.Conn, comandos ...string) {
	c.t.Helper()
	for _, sql := range comandos {
		if _, err := conn.Exec(context.Background(), sql); err != nil {
			c.t.Fatalf("%s: %v", sql, err)
		}
	}
}

func novoCenario(t *testing.T) *cenario {
	t.Helper()
	porta := os.Getenv("TESTE_DESTINO_PORT")
	if porta == "" {
		t.Fatal("defina TESTE_DESTINO_PORT com a porta de um segundo Postgres (mesmo usuário e senha)")
	}
	base := sink.PostgresConfigFromEnv()
	base.Host = "127.0.0.1"
	c := &cenario{t: t, local: base, destino: base, raiz: filepath.Join(t.TempDir(), "raiz")}
	c.destino.Port = porta
	c.falhaDBT = filepath.Join(t.TempDir(), "falha-dbt")

	// Base comum: a fictícia do dbt, com datas de carga e destaques conferidos.
	adm := c.conectar(c.local, "postgres")
	for _, b := range []string{bancoBase, bancoOrigem, bancoCopia} {
		c.executar(adm, "DROP DATABASE IF EXISTS "+b+" WITH (FORCE)")
	}
	c.executar(adm, "CREATE DATABASE "+bancoBase+" TEMPLATE "+pgx.Identifier{base.DBName}.Sanitize())
	b := c.conectar(c.local, bancoBase)
	c.executar(b,
		`CREATE SCHEMA IF NOT EXISTS control`,
		`DROP TABLE IF EXISTS `+strings.Join(tabelasCriadasNaGravacao, ", ")+` CASCADE`,
		`CREATE TABLE IF NOT EXISTS control.pipeline_metadata (chave varchar primary key, valor varchar, atualizado_em timestamp)`,
		`INSERT INTO control.pipeline_metadata VALUES ('carga_sigef', '2026-12-06', '2026-12-06'), ('carga_sicop', '2026-12-06', '2026-12-06')
		 ON CONFLICT (chave) DO UPDATE SET valor = excluded.valor, atualizado_em = excluded.atualizado_em`,
		`UPDATE marts.mart_corte SET dt_carga_sigef = '2026-12-06', dt_carga_sicop = '2026-12-06'`,
		`UPDATE marts.mart_home SET fonte_conferencia = 'teste'`,
	)
	b.Close(context.Background())
	c.refazerCopias()

	// Destino em outro servidor, com um dono que não cria bancos.
	admD := c.conectar(c.destino, "postgres")
	c.executar(admD, "DROP DATABASE IF EXISTS "+bancoDestino+" WITH (FORCE)")
	for _, p := range []string{papelCarga, papelLeitura} {
		c.executar(admD, "DROP ROLE IF EXISTS "+p)
	}
	c.executar(admD,
		"CREATE ROLE "+papelCarga+" LOGIN PASSWORD 'carga'", "CREATE ROLE "+papelLeitura,
		"CREATE DATABASE "+bancoDestino+" OWNER "+papelCarga)
	c.destino.User, c.destino.Password, c.destino.DBName = papelCarga, "carga", bancoDestino
	dump := filepath.Join(t.TempDir(), "base.dump")
	for _, x := range [][]string{
		{"pg_dump", "-h", c.local.Host, "-p", c.local.Port, "-U", c.local.User, "-d", bancoBase, "-Fc", "-f", dump},
		{"pg_restore", "-h", c.destino.Host, "-p", c.destino.Port, "-U", papelCarga, "-d", bancoDestino, "--no-owner", "--no-privileges", dump},
	} {
		cmd := exec.Command(x[0], x[1:]...)
		cmd.Env = append(os.Environ(), "PGPASSWORD="+map[string]string{"pg_dump": c.local.Password, "pg_restore": "carga"}[x[0]])
		// O pg_restore novo reclama de transaction_timeout em servidor antigo.
		if out, err := cmd.CombinedOutput(); err != nil && !strings.Contains(string(out), "transaction_timeout") {
			t.Fatalf("%s: %v\n%s", x[0], err, out)
		}
	}
	t.Cleanup(func() {
		for _, b := range []string{bancoBase, bancoOrigem, bancoCopia} {
			_, _ = adm.Exec(context.Background(), "DROP DATABASE IF EXISTS "+b+" WITH (FORCE)")
		}
		_, _ = admD.Exec(context.Background(), "DROP DATABASE IF EXISTS "+bancoDestino+" WITH (FORCE)")
		_, _ = admD.Exec(context.Background(), "DROP ROLE IF EXISTS "+papelCarga+", "+papelLeitura)
	})

	// Arquivo com o valor original de um contrato trocado pela fonte: a gravação
	// cria as tabelas de control e põe uma linha nelas.
	seed := filepath.Join(t.TempDir(), "seed.csv")
	if err := seedgen.WriteSeedCSV(seed); err != nil {
		t.Fatal(err)
	}
	texto, err := os.ReadFile(seed)
	if err != nil {
		t.Fatal(err)
	}
	trocado := strings.Replace(string(texto), ";2024PROC002;40000;45000;", ";2024PROC002;45000;45000;", 1)
	if trocado == string(texto) {
		t.Fatal("a base fictícia mudou: ajuste o contrato trocado neste teste")
	}
	c.csv = filepath.Join(t.TempDir(), "contratos.csv")
	if err := os.WriteFile(c.csv, []byte(trocado), 0o600); err != nil {
		t.Fatal(err)
	}

	c.ambiente(c.local, c.destino)
	t.Setenv("ATUALIZACAO_RAIZ", c.raiz)
	t.Setenv("ATUALIZACAO_DISCO_CMD", "echo 1000000000000")
	t.Setenv("ATUALIZACAO_DBT_CMD", c.dbtDeMentira())
	t.Setenv("POSTGRES_READONLY_ROLE", "")
	t.Setenv("ATUALIZACAO_SITE_URL", "")
	antes := esperaSite
	esperaSite = mensal.EsperaSite{Pausa: time.Millisecond, Intervalo: 5 * time.Millisecond, Confirma: time.Millisecond, Limite: 30 * time.Millisecond}
	t.Cleanup(func() { esperaSite = antes })
	return c
}

func (c *cenario) refazerCopias() {
	c.t.Helper()
	adm := c.conectar(c.local, "postgres")
	for _, b := range []string{bancoOrigem, bancoCopia} {
		c.executar(adm, "DROP DATABASE IF EXISTS "+b+" WITH (FORCE)", "CREATE DATABASE "+b+" TEMPLATE "+bancoBase)
	}
}

func (c *cenario) ambiente(local, destino sink.PostgresConfig) {
	for prefixo, cfg := range map[string]sink.PostgresConfig{"LOCAL_POSTGRES_": local, "POSTGRES_": destino} {
		c.t.Setenv(prefixo+"HOST", cfg.Host)
		c.t.Setenv(prefixo+"PORT", cfg.Port)
		c.t.Setenv(prefixo+"USER", cfg.User)
		c.t.Setenv(prefixo+"PASSWORD", cfg.Password)
		c.t.Setenv(prefixo+"DB", cfg.DBName)
	}
}

// dbtDeMentira copia marts para marts_novo e cria uma view que depende das
// tabelas de control, como fazem os modelos de staging.
func (c *cenario) dbtDeMentira() string {
	sql := filepath.Join(c.t.TempDir(), "novo.sql")
	conteudo := `
CREATE SCHEMA staging_novo; CREATE SCHEMA intermediate_novo; CREATE SCHEMA marts_novo;
CREATE VIEW staging_novo.stg_depende AS
  SELECT h.id FROM control.valor_original_historico AS h
  LEFT JOIN control.conferencia_aceita AS c ON c.id = h.id
  LEFT JOIN control.unidades_sucessoras_decisao AS u ON u.cod_unidade_origem = h.cod_unidade_gestora;
DO $$ DECLARE t text; BEGIN
  FOR t IN SELECT tablename FROM pg_tables WHERE schemaname = 'marts' LOOP
    EXECUTE format('CREATE TABLE marts_novo.%I AS TABLE marts.%I', t, t);
  END LOOP;
END $$;`
	if err := os.WriteFile(sql, []byte(conteudo), 0o600); err != nil {
		c.t.Fatal(err)
	}
	return fmt.Sprintf(`set -e
if [ "$DBT_SCHEMA_SUFFIX$DBT_ACAO" = _novorun ]; then
  PGPASSWORD=$POSTGRES_PASSWORD psql -q -v ON_ERROR_STOP=1 -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$DBT_DB" -f %q
fi
if [ "$DBT_SCHEMA_SUFFIX$DBT_ACAO" = _novotest ] && [ -e %q ]; then echo "Done. PASS=0 WARN=0 ERROR=1"; exit 1; fi
echo "Done. PASS=1 WARN=0 ERROR=0"`, sql, c.falhaDBT)
}

func (c *cenario) rodar(entrada string, args ...string) (int, string) {
	var out bytes.Buffer
	code := run(args, strings.NewReader(entrada), &out, &out)
	return code, out.String()
}

func (c *cenario) argsPreparar() []string {
	return []string{"preparar", "--ignorar-janela-contabil", "--origem-db", bancoOrigem, "--copia-db", bancoCopia,
		"--csv", c.csv, "--data-download", "2026-12-06", "--periodo-ate", "2028-12-31"}
}

const sins = "sim\nsim\nsim\n"

func (c *cenario) preparar() string {
	c.t.Helper()
	code, out := c.rodar(sins, c.argsPreparar()...)
	if code != 0 {
		c.t.Fatalf("preparar terminou com %d:\n%s", code, out)
	}
	pastas, _ := filepath.Glob(filepath.Join(c.raiz, "20*"))
	if len(pastas) != 1 {
		c.t.Fatalf("esperava uma pasta de execução, há %v", pastas)
	}
	return pastas[0]
}

func (c *cenario) aplicarProducao(pasta, site string) (int, string) {
	return c.rodar(sins, "aplicar", "--pasta", pasta, "--producao", "--papel-leitura", papelLeitura, "--site-url", site)
}

func (c *cenario) impressao(cfg sink.PostgresConfig, banco string) mensal.ImpressaoDigitalBanco {
	c.t.Helper()
	fp, err := mensal.CalcularImpressaoDigital(context.Background(), c.conectar(cfg, banco))
	if err != nil {
		c.t.Fatal(err)
	}
	return fp
}

func (c *cenario) existe(conn *pgx.Conn, nome string) bool {
	c.t.Helper()
	var ok bool
	if err := conn.QueryRow(context.Background(), `SELECT to_regclass($1) IS NOT NULL OR to_regnamespace($1) IS NOT NULL`, nome).Scan(&ok); err != nil {
		c.t.Fatal(err)
	}
	return ok
}

// site responde com os números do banco de destino. velhas é quantas respostas
// ainda saem com a data anterior; recusa, se não for zero, é o código HTTP dado
// a partir do segundo pedido de resumo.
func (c *cenario) site(velhas int, recusa int) (string, *atomic.Int64) {
	var pedidos atomic.Int64
	conn := c.conectar(c.destino, bancoDestino)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/home/resumo" {
			return
		}
		n := int(pedidos.Add(1))
		if recusa != 0 && n > 1 {
			w.WriteHeader(recusa)
			return
		}
		sigef := "to_char(c.dt_carga_sigef, 'YYYY-MM-DD')"
		if n <= velhas {
			sigef = "'2020-01-01'"
		}
		var corpo string
		if err := conn.QueryRow(context.Background(), `
			SELECT json_build_object(
			  'corte', json_build_object('ano', c.ano_corte, 'sigef', `+sigef+`, 'sicop', to_char(c.dt_carga_sicop, 'YYYY-MM-DD')),
			  'total', (SELECT json_build_object('contratos', coalesce(max(qt_contratos), 0), 'valor', coalesce(max(vl_original), 0),
			                                     'valor_anterior', coalesce(max(vl_ano_anterior), 0))
			            FROM marts.mart_home WHERE bloco = 'total' AND ordem = 1),
			  'anos', (SELECT json_agg(a) FROM (SELECT ano, sum(vl_original) AS bens_e_servicos, 0 AS obras, sum(qt_contratos) AS contratos
			                                    FROM marts.mart_ano WHERE tipo_instrumento <> 'ata' GROUP BY ano) AS a))::text
			FROM marts.mart_corte AS c`).Scan(&corpo); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(corpo))
	}))
	c.t.Cleanup(srv.Close)
	return srv.URL, &pedidos
}

func exigirTexto(t *testing.T, code int, out string, querFalha bool, trechos ...string) {
	t.Helper()
	if (code != 0) != querFalha {
		t.Fatalf("código %d inesperado:\n%s", code, out)
	}
	for _, x := range trechos {
		if !strings.Contains(out, x) {
			t.Fatalf("faltou %q na saída:\n%s", x, out)
		}
	}
}

// 5.1: o banco temporário do backup nasce no servidor local. O dono do banco de
// destino não pode criar bancos, então criar lá faria o comando falhar.
func TestProducaoDoInicioAoFimComDoisServidores(t *testing.T) {
	c := novoCenario(t)
	antes := c.impressao(c.destino, bancoDestino)
	pasta := c.preparar()
	if !c.impressao(c.destino, bancoDestino).Igual(antes) {
		t.Fatal("o preparar gravou no destino")
	}
	site, _ := c.site(0, 0)
	code, out := c.aplicarProducao(pasta, site)
	exigirTexto(t, code, out, false, "DESTINO: PRODUÇÃO", "Backup validado", "aplicada com sucesso")

	d := c.conectar(c.destino, bancoDestino)
	var le bool
	if err := d.QueryRow(context.Background(), `SELECT has_table_privilege($1, 'marts.mart_home', 'SELECT')`, papelLeitura).Scan(&le); err != nil || !le {
		t.Fatalf("o papel de leitura não lê marts depois da troca (%v)", err)
	}

	// 5.6 e 5.7: a volta também exige o papel e diz que é produção.
	code, out = c.rodar(sins, "desfazer", "--producao")
	exigirTexto(t, code, out, true, "--papel-leitura")
	code, out = c.rodar(sins, "desfazer", "--producao", "--papel-leitura", papelLeitura)
	exigirTexto(t, code, out, false, "Destino: PRODUÇÃO", "desfeita")
	if !c.impressao(c.destino, bancoDestino).Igual(antes) {
		t.Fatal("o desfazer não devolveu o destino ao que era")
	}
	if c.existe(d, "control.conferencia_aceita") {
		t.Fatal("o desfazer deixou uma tabela criada na atualização")
	}
}

func TestAtualizarMensalEmProducao(t *testing.T) {
	c := novoCenario(t)
	site, _ := c.site(0, 0)
	args := append([]string{"atualizar-mensal", "--producao", "--site-url", site}, c.argsPreparar()[1:]...)

	code, out := c.rodar(sins, args...)
	exigirTexto(t, code, out, true, "--papel-leitura")
	if _, err := os.Stat(c.raiz); !os.IsNotExist(err) {
		t.Fatal("a falta do papel deveria aparecer antes do preparo")
	}
	code, out = c.rodar(sins, append(args, "--papel-leitura", papelLeitura)...)
	exigirTexto(t, code, out, false, "DESTINO: PRODUÇÃO", "aplicada com sucesso em "+bancoDestino)
}

// 5.1 e 5.2: os dois caminhos atendem em localhost, e o servidor é o mesmo.
func TestRecusaQuandoLocalEDestinoSaoOMesmoServidor(t *testing.T) {
	c := novoCenario(t)
	pasta := c.preparar()
	c.refazerCopias()
	peloTunel := c.local
	peloTunel.Host, peloTunel.DBName = "localhost", bancoOrigem
	c.ambiente(c.local, peloTunel)
	origem, copia := c.impressao(c.local, bancoOrigem), c.impressao(c.local, bancoCopia)
	site, _ := c.site(0, 0)

	code, out := c.rodar(sins, c.argsPreparar()...)
	exigirTexto(t, code, out, true, "mesmo servidor")
	code, out = c.rodar(sins, "aplicar", "--pasta", pasta, "--destino-db", bancoOrigem, "--pular-site")
	exigirTexto(t, code, out, true, "mesmo servidor")
	code, out = c.aplicarProducao(pasta, site)
	exigirTexto(t, code, out, true, "mesmo servidor")
	code, out = c.rodar(sins, "desfazer", "--destino-db", bancoOrigem)
	exigirTexto(t, code, out, true, "mesmo servidor")

	if !c.impressao(c.local, bancoOrigem).Igual(origem) || !c.impressao(c.local, bancoCopia).Igual(copia) {
		t.Fatal("algo foi gravado apesar da recusa")
	}
	if _, err := os.Stat(filepath.Join(pasta, "backup-antes.dump")); !os.IsNotExist(err) {
		t.Fatal("a recusa deveria vir antes do backup")
	}
}

// 5.2: destino configurado e fora do alcance é dúvida, e na dúvida o preparo recusa.
func TestPrepararRecusaSemConferirODestino(t *testing.T) {
	c := novoCenario(t)
	fechado := c.destino
	fechado.Port = "1"
	c.ambiente(c.local, fechado)
	code, out := c.rodar(sins, c.argsPreparar()...)
	exigirTexto(t, code, out, true, "não foi possível conectar ao destino")
}

// 5.3: falha antes da troca, retomada até o fim e volta depois da troca.
func TestVoltaRemoveTabelasCriadasNaGravacao(t *testing.T) {
	c := novoCenario(t)
	pasta := c.preparar()
	antes := c.impressao(c.destino, bancoDestino)
	d := c.conectar(c.destino, bancoDestino)
	site, _ := c.site(0, 0)

	if err := os.WriteFile(c.falhaDBT, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	code, out := c.aplicarProducao(pasta, site)
	exigirTexto(t, code, out, true, "tabelas brutas restauradas")
	for _, tb := range append([]string{"staging_novo", "marts_novo"}, tabelasCriadasNaGravacao...) {
		if c.existe(d, tb) {
			t.Fatalf("%s ficou no banco depois da volta", tb)
		}
	}
	if !c.impressao(c.destino, bancoDestino).Igual(antes) {
		t.Fatal("a impressão digital mudou depois da volta")
	}

	if err := os.Remove(c.falhaDBT); err != nil {
		t.Fatal(err)
	}
	code, out = c.aplicarProducao(pasta, site)
	exigirTexto(t, code, out, false, "aplicada com sucesso")
	var linhas int
	if err := d.QueryRow(context.Background(), `SELECT count(*) FROM control.valor_original_historico`).Scan(&linhas); err != nil || linhas == 0 {
		t.Fatalf("esperava linhas no histórico de valor original (%d, %v)", linhas, err)
	}

	code, out = c.rodar(sins, "desfazer", "--producao", "--papel-leitura", papelLeitura)
	exigirTexto(t, code, out, false, "desfeita")
	if !c.impressao(c.destino, bancoDestino).Igual(antes) {
		t.Fatal("a impressão digital mudou depois do desfazer")
	}
}

// 5.4: a cópia usada em uma tentativa não serve para a seguinte.
func TestPrepararRecusaCopiaJaUsada(t *testing.T) {
	c := novoCenario(t)
	c.preparar()
	usada := c.impressao(c.local, bancoCopia)
	code, out := c.rodar(sins, c.argsPreparar()...)
	exigirTexto(t, code, out, true, "não está igual à origem", "Refaça as duas cópias")
	if !c.impressao(c.local, bancoCopia).Igual(usada) {
		t.Fatal("o preparar gravou na cópia recusada")
	}
	c.refazerCopias()
	code, out = c.rodar(sins, c.argsPreparar()...)
	exigirTexto(t, code, out, false, "Preparo concluído")
}

// O registro diz o que aconteceu: aqui o CSV foi informado, sem pedido ao portal.
func TestPrepararRegistraAOrigemDoArquivo(t *testing.T) {
	c := novoCenario(t)
	b, err := os.ReadFile(filepath.Join(c.preparar(), mensal.ArquivoRegistroPortal))
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []string{`"tipo":"informado"`, `"tipo":"arquivo"`, `"qual":"novo"`} {
		if !strings.Contains(string(b), x) {
			t.Fatalf("faltou %s em:\n%s", x, b)
		}
	}
	if strings.Contains(string(b), `"tipo":"pedido"`) {
		t.Fatalf("não houve pedido ao portal:\n%s", b)
	}
}

// 5.5: a API ainda responde com o que tem em memória.
func TestAplicarEsperaOSiteAtualizar(t *testing.T) {
	c := novoCenario(t)
	pasta := c.preparar()
	site, pedidos := c.site(2, 0)
	code, out := c.aplicarProducao(pasta, site)
	exigirTexto(t, code, out, false, "Esperando o site", "aplicada com sucesso")
	if n := pedidos.Load(); n != 5 {
		t.Fatalf("esperava 2 respostas antigas e 3 certas, foram %d pedidos", n)
	}
}

func TestAplicarNaoInsisteQuandoOSiteRecusa(t *testing.T) {
	for _, codigo := range []int{403, 429, 444} {
		t.Run(fmt.Sprint(codigo), func(t *testing.T) {
			c := novoCenario(t)
			pasta := c.preparar()
			site, pedidos := c.site(9, codigo)
			code, out := c.aplicarProducao(pasta, site)
			exigirTexto(t, code, out, true, fmt.Sprintf("HTTP %d", codigo))
			if n := pedidos.Load(); n != 2 {
				t.Fatalf("esperava parar no segundo pedido, foram %d", n)
			}
		})
	}
}

func TestAplicarDesisteDoSiteDepoisDoLimite(t *testing.T) {
	c := novoCenario(t)
	pasta := c.preparar()
	site, pedidos := c.site(1000, 0)
	code, out := c.aplicarProducao(pasta, site)
	exigirTexto(t, code, out, true, "data SIGEF no site", "ingest aplicar", "ingest desfazer")
	if n := pedidos.Load(); n != 7 {
		t.Fatalf("esperava 1 pedido e 6 novas tentativas, foram %d", n)
	}
}

// 5.6: sem o papel, ou com um papel que não existe, nada começa.
func TestAplicarProducaoExigePapelDeLeitura(t *testing.T) {
	c := novoCenario(t)
	pasta := c.preparar()
	antes := c.impressao(c.destino, bancoDestino)
	site, _ := c.site(0, 0)
	base := []string{"aplicar", "--pasta", pasta, "--producao", "--site-url", site}
	code, out := c.rodar(sins, base...)
	exigirTexto(t, code, out, true, "--papel-leitura")
	code, out = c.rodar(sins, append(base, "--papel-leitura", "papel_que_nao_existe")...)
	exigirTexto(t, code, out, true, "não existe")
	if _, err := os.Stat(filepath.Join(pasta, "backup-antes.dump")); !os.IsNotExist(err) {
		t.Fatal("a recusa deveria vir antes do backup")
	}
	if !c.impressao(c.destino, bancoDestino).Igual(antes) {
		t.Fatal("algo foi gravado apesar da recusa")
	}
}

// 5.7: o processo morreu depois de gravar e antes de salvar o estado.
func TestAplicarIndicaDesfazerQuandoParouNoMeio(t *testing.T) {
	c := novoCenario(t)
	pasta := c.preparar()
	antes := c.impressao(c.destino, bancoDestino)
	d := c.conectar(c.destino, bancoDestino)
	id := filepath.Base(pasta)
	if _, err := mensal.GuardarTabelasBrutas(context.Background(), d, id); err != nil {
		t.Fatal(err)
	}
	c.executar(d, `UPDATE raw.contratos SET vlatual = 1`)
	site, _ := c.site(0, 0)
	code, out := c.aplicarProducao(pasta, site)
	exigirTexto(t, code, out, true, "gravada e não concluída", "ingest desfazer --producao")

	code, out = c.rodar(sins, "desfazer", "--producao", "--papel-leitura", papelLeitura)
	exigirTexto(t, code, out, false, "desfeita")
	if !c.impressao(c.destino, bancoDestino).Igual(antes) {
		t.Fatal("o desfazer não devolveu o destino ao que era")
	}
	code, out = c.aplicarProducao(pasta, site)
	exigirTexto(t, code, out, false, "aplicada com sucesso")
}

// O processo morreu depois da troca e antes de salvar o estado: a retomada não
// pode devolver raw ao que era com marts já trocado.
func TestAplicarRetomaDepoisDaTroca(t *testing.T) {
	c := novoCenario(t)
	pasta := c.preparar()
	siteFora := httptest.NewServer(http.NotFoundHandler())
	defer siteFora.Close()
	code, out := c.aplicarProducao(pasta, siteFora.URL)
	exigirTexto(t, code, out, true, "HTTP 404")
	trocado := c.impressao(c.destino, bancoDestino)
	st, err := carregarEstadoPasta(pasta)
	if err != nil {
		t.Fatal(err)
	}
	st.Etapa = "dbt_ok"
	if err := mensal.SalvarEstado(pasta, st); err != nil {
		t.Fatal(err)
	}
	site, _ := c.site(0, 0)
	code, out = c.aplicarProducao(pasta, site)
	exigirTexto(t, code, out, false, "aplicada com sucesso")
	if !c.impressao(c.destino, bancoDestino).Igual(trocado) {
		t.Fatal("a retomada mexeu nas tabelas brutas depois da troca")
	}
}

// Um ensaio na cópia local não vale como backup da produção.
func TestAplicarNaoReaproveitaExecucaoDeOutroDestino(t *testing.T) {
	c := novoCenario(t)
	pasta := c.preparar()
	antes := c.impressao(c.destino, bancoDestino)
	if err := os.WriteFile(c.falhaDBT, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	code, out := c.rodar(sins, "aplicar", "--pasta", pasta, "--destino-db", bancoOrigem, "--pular-site")
	exigirTexto(t, code, out, true, "DESTINO: cópia local")
	_ = os.Remove(c.falhaDBT)
	site, _ := c.site(0, 0)
	code, out = c.aplicarProducao(pasta, site)
	exigirTexto(t, code, out, true, "outro destino")
	if !c.impressao(c.destino, bancoDestino).Igual(antes) {
		t.Fatal("algo foi gravado apesar da recusa")
	}
}

func TestSituacaoAnotadaEhADoContrato(t *testing.T) {
	c := novoCenario(t)
	conn := c.conectar(c.local, bancoCopia)
	defer conn.Close(context.Background())
	var ug, gestao, contrato, esperada string
	if err := conn.QueryRow(context.Background(), `SELECT cod_unidade_gestora, cod_gestao, nu_contrato, ds_situacao
		FROM staging.stg_contratos WHERE cod_gestao IS NOT NULL AND ds_situacao IS NOT NULL LIMIT 1`).
		Scan(&ug, &gestao, &contrato, &esperada); err != nil {
		t.Fatal(err)
	}
	s, err := situacaoPublicada(context.Background(), conn, ug, gestao, contrato)
	if err != nil || s == nil || *s != esperada {
		t.Fatalf("situação = %v, erro = %v; esperava %q", s, err, esperada)
	}
}
