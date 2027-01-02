package site

import (
	"context"
	"errors"
	"log/slog"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"golang.org/x/sync/singleflight"

	"github.com/jeysel/compras-publicas-sc/api/internal/cache"
	"github.com/jeysel/compras-publicas-sc/api/internal/sqlc"
)

const (
	orgaosPorPagina       = 100
	fornecedoresPorPagina = 50
	contratosNoSitemap    = 5
	prazoConsulta         = 15 * time.Second
	paginasGuardadas      = 256 // órgãos, ramos e anos: hoje 222, de uns 30 KB
)

// Store lê as tabelas do site e guarda em memória o que não depende de busca.
type Store struct {
	pool   sqlc.DBTX
	logger *slog.Logger
	cache  *cache.TTLCache[string, any]
	// paginas é à parte para as páginas prontas não expulsarem do outro a página inicial (spec 072).
	paginas *cache.TTLCache[string, any]
	grupo   singleflight.Group
}

func NewStore(pool sqlc.DBTX, ttl time.Duration, logger *slog.Logger) *Store {
	if logger == nil {
		logger = slog.Default()
	}
	return &Store{pool: pool, logger: logger, cache: cache.New[string, any](ttl, 64), paginas: cache.New[string, any](ttl, paginasGuardadas)}
}

// guardado devolve o valor em memória ou faz uma consulta só, mesmo com vários
// pedidos ao mesmo tempo. A consulta não morre se quem chegou primeiro desistir.
func guardado[T any](ctx context.Context, s *Store, chave string, ler func(context.Context) (T, error)) (T, error) {
	return guardadoEm(ctx, s, s.cache, chave, ler)
}

// PaginaGuardada guarda o HTML de uma página só enquanto os dados forem os mesmos: a carga troca os
// arquivos das tabelas, e a chave muda com eles. O que montar usar de guardado também fica preso a esta
// carga, para uma página nova não sair com a data de corte antiga (spec 072).
func (s *Store) PaginaGuardada(ctx context.Context, chave string, montar func(context.Context) ([]byte, error)) ([]byte, error) {
	var carga string
	err := s.pool.QueryRow(ctx, `select coalesce(md5(string_agg(relfilenode::text, ',' order by oid)), '')
from pg_class where relnamespace = 'marts'::regnamespace and relkind in ('r', 'm')`).Scan(&carga)
	if err != nil {
		return nil, err
	}
	return guardadoEm(context.WithValue(ctx, chaveDaCarga{}, carga), s, s.paginas, chave, montar)
}

type chaveDaCarga struct{}

func guardadoEm[T any](ctx context.Context, s *Store, memoria *cache.TTLCache[string, any], chave string, ler func(context.Context) (T, error)) (T, error) {
	if carga, ok := ctx.Value(chaveDaCarga{}).(string); ok {
		chave += "@" + carga
	}
	if v, ok := memoria.Get(chave); ok {
		return v.(T), nil
	}
	ch := s.grupo.DoChan(chave, func() (v any, err error) {
		// Fora da goroutine do pedido, um pânico derrubaria o processo, e não só a página.
		defer func() {
			if p := recover(); p != nil {
				s.logger.Error("pânico ao ler ou montar", "chave", chave, "panico", p, "pilha", string(debug.Stack()))
				v, err = nil, errors.New("pânico ao montar "+chave)
			}
		}()
		solto, cancel := context.WithTimeout(context.WithoutCancel(ctx), prazoConsulta)
		defer cancel()
		v, err = ler(solto)
		if err == nil {
			memoria.Set(chave, v)
		}
		return v, err
	})
	var zero T
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case r := <-ch:
		if r.Err != nil {
			return zero, r.Err
		}
		return r.Val.(T), nil
	}
}

func (s *Store) Corte(ctx context.Context) (Corte, error) {
	return guardado(ctx, s, "corte", func(ctx context.Context) (Corte, error) {
		var c Corte
		err := s.pool.QueryRow(ctx, `select ano_corte, to_char(dt_corte, 'YYYY-MM-DD'), coalesce(to_char(dt_carga_sigef, 'YYYY-MM-DD'), ''),
    coalesce(to_char(dt_carga_sicop, 'YYYY-MM-DD'), ''), to_char(dt_corte_ano_anterior, 'YYYY-MM-DD')
from marts.mart_corte`).Scan(&c.Ano, &c.Data, &c.Sigef, &c.Sicop, &c.Limite)
		if err == nil {
			c.Texto = c.texto()
			anoStr := strconv.Itoa(c.Ano)
			if len(c.Sicop) >= 4 && c.Sicop[:4] < anoStr {
				c.SistemaSemAno = "obras"
			} else if len(c.Sigef) >= 4 && c.Sigef[:4] < anoStr {
				c.SistemaSemAno = "bens_e_servicos"
			}
		}
		return c, err
	})
}

const sqlAnos = `select
    ano, coalesce(sum(vl_original) filter (where tipo_instrumento <> 'obra'), 0)::float8,
    coalesce(sum(vl_original) filter (where tipo_instrumento = 'obra'), 0)::float8,
    sum(qt_contratos)::bigint, bool_or(fl_incompleto)
from marts.mart_ano
where tipo_instrumento <> 'ata'
group by ano
order by ano`

func lerAno(row pgx.CollectableRow) (Ano, error) {
	var a Ano
	err := row.Scan(&a.Ano, &a.Bens, &a.Obras, &a.Contratos, &a.Incompleto)
	return a, err
}

func (s *Store) anos(ctx context.Context) ([]Ano, error) {
	return guardado(ctx, s, "anos", func(ctx context.Context) ([]Ano, error) {
		rows, err := s.pool.Query(ctx, sqlAnos)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, lerAno)
	})
}

// listaDeAnos vai do mais recente ao mais antigo, para os seletores.
func (s *Store) listaDeAnos(ctx context.Context) ([]int, error) {
	anos, err := s.anos(ctx)
	out := make([]int, 0, len(anos))
	for i := len(anos) - 1; i >= 0; i-- {
		out = append(out, anos[i].Ano)
	}
	return out, err
}

// anosDe monta a evolução anual de um órgão ou de um fornecedor.
func (s *Store) anosDe(ctx context.Context, onde string, arg any) ([]Ano, error) {
	rows, err := s.pool.Query(ctx, `select
    c.ano_assinatura, coalesce(sum(c.vl_conta) filter (where c.tipo_instrumento <> 'obra'), 0)::float8,
    coalesce(sum(c.vl_conta) filter (where c.tipo_instrumento = 'obra'), 0)::float8,
    count(*), c.ano_assinatura = (select ano_corte from marts.mart_corte)
from marts.mart_contrato as c
where `+naSoma+` and `+onde+`
group by c.ano_assinatura
order by c.ano_assinatura`, arg)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, lerAno)
}

// Home junta tudo o que a página inicial mostra.
func (s *Store) Home(ctx context.Context) (Home, error) {
	return guardado(ctx, s, "home", s.lerHome)
}

func (s *Store) lerHome(ctx context.Context) (h Home, err error) {
	h = Home{Faixas: []Faixa{}, Destaques: []Destaque{}, Orgaos: []OrgaoHome{}}
	if h.Corte, err = s.Corte(ctx); err != nil {
		return h, err
	}
	err = s.pool.QueryRow(ctx, `select t.qt_contratos, coalesce(t.vl_original, 0)::float8, t.qt_ano_anterior,
    coalesce(t.vl_ano_anterior, 0)::float8, coalesce(t.vl_mediana, 0)::float8,
    coalesce(a.qt_contratos, 0), coalesce(a.vl_original, 0)::float8,
    coalesce(b.qt_mesmo_periodo, 0), coalesce(b.vl_original_mesmo_periodo, 0)::float8,
    coalesce((select vl_prazo_longo from marts.mart_ano_equivalente where ano = $1), 0)::float8
from marts.mart_home as t
left join marts.mart_ano as a on a.ano = $1 and a.tipo_instrumento = 'obra'
left join marts.mart_ano as b on b.ano = $1 - 1 and b.tipo_instrumento = 'obra'
where t.bloco = 'total'`, h.Corte.Ano).Scan(
		&h.Total.Contratos, &h.Total.Valor, &h.Total.ContratosAnterior, &h.Total.ValorAnterior, &h.Mediana,
		&h.Obras.Contratos, &h.Obras.Valor, &h.Obras.ContratosAnterior, &h.Obras.ValorAnterior, &h.PrazoLongo)
	if err != nil {
		return h, err
	}

	rows, err := s.pool.Query(ctx, `select chave, qt_contratos, vl_original::float8 from marts.mart_home where bloco = 'faixa' order by ordem`)
	if err != nil {
		return h, err
	}
	if h.Faixas, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Faixa, error) {
		var f Faixa
		err := row.Scan(&f.Chave, &f.Contratos, &f.Valor)
		return f, err
	}); err != nil {
		return h, err
	}

	grandes, err := s.contratos(ctx, naSoma+" and c.ano_assinatura = $1 and c.vl_conta >= 10000000", ordens["soma"], 400, 0, h.Corte.Ano)
	if err != nil {
		return h, err
	}
	h.Grandes = make([]Bloco, 0, len(grandes))
	for _, c := range grandes {
		curto, estadual := empresasEstaduais[c.RaizCNPJ]
		if !estadual {
			curto = NomeCurto(c.Fornecedor)
		}
		h.Grandes = append(h.Grandes, Bloco{
			Fornecedor: c.Fornecedor, Curto: curto, Objeto: encurtar(c.Objeto, 110),
			Orgao: c.Orgao, Numero: c.Numero, Valor: *c.ValorNaSoma, Obra: c.Tipo == "obra", Href: c.Href,
		})
	}

	if h.Anos, err = s.anos(ctx); err != nil {
		return h, err
	}
	rows, err = s.pool.Query(ctx, `with anterior as (
    select cod_unidade_gestora, row_number() over (order by vl_original_mesmo_periodo desc, cod_unidade_gestora) as posicao
    from marts.mart_orgao_ano
    where ano = $1 and vl_original_mesmo_periodo > 0
)
select h.rotulo, h.slug_orgao, h.qt_contratos, h.vl_original::float8, coalesce(h.vl_ano_anterior, 0)::float8,
    coalesce(a.posicao, 0)
from marts.mart_home as h
left join anterior as a on a.cod_unidade_gestora = h.chave
where h.bloco = 'orgao'
order by h.ordem
limit 6`, h.Corte.Ano-1)
	if err != nil {
		return h, err
	}
	if h.Orgaos, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (OrgaoHome, error) {
		var o OrgaoHome
		err := row.Scan(&o.Nome, &o.Slug, &o.Contratos, &o.Valor, &o.ValorAnterior, &o.PosicaoAnterior)
		o.Curto, o.Frase = NomeOrgao(o.Nome)
		return o, err
	}); err != nil {
		return h, err
	}
	h.Destaques, err = s.destaques(ctx, h.Corte)
	return h, err
}

func encurtar(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	corte := string(r[:n])
	// De preferência no fim de uma ideia; senão, no fim de uma palavra.
	if i := strings.LastIndexAny(corte, ",;"); i > len(corte)*3/5 {
		corte = corte[:i]
	} else if i := strings.LastIndex(corte, " "); i > len(corte)/2 {
		corte = corte[:i]
	}
	return strings.TrimRight(corte, " ,.;:-–…") + "…"
}

// destaques só mostra o primeiro colocado que alguém conferiu. Sem conferência,
// o bloco some e fica um aviso no log: o segundo nunca vira "o maior".
func (s *Store) destaques(ctx context.Context, corte Corte) ([]Destaque, error) {
	rows, err := s.pool.Query(ctx, `select h.tipo_destaque, h.chave, coalesce(h.rotulo, ''),
    coalesce(h.vl_diferenca, h.vl_original, 0)::float8, h.qt_contratos,
    coalesce(h.slug_orgao, ''), coalesce(h.slug_contrato, ''),
    coalesce(h.ds_conferencia, ''), coalesce(h.fonte_conferencia, ''), coalesce(h.url_conferencia, ''),
    coalesce(to_char(h.dt_conferencia, 'YYYY-MM-DD'), ''),
    coalesce(c.ds_titulo, ''), coalesce(c.nm_orgao, ''),
    coalesce(to_char(c.dt_assinatura, 'DD/MM'), ''), coalesce(f.qt, 0), coalesce(f.orgao, '')
from marts.mart_home as h
left join marts.mart_contrato as c on c.slug_orgao = h.slug_orgao and c.slug_contrato = h.slug_contrato
left join lateral (
    select count(distinct x.cod_unidade_gestora) as qt, max(x.nm_orgao) as orgao
    from marts.mart_contrato as x
    where h.tipo_destaque = 'maior_fornecedor' and x.cod_fornecedor = h.chave and x.ano_assinatura = $1
        and x.fl_conta_no_total and not x.fl_depois_do_corte
) as f on true
where h.bloco = 'destaque'
order by h.ordem`, corte.Ano)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Destaque{}
	for rows.Next() {
		var (
			d                                                     Destaque
			chave, slugO, slugC, nota, objeto, orgao, dia, orgaoF string
			qt, qtOrgaos                                          int64
		)
		if err := rows.Scan(&d.Tipo, &chave, &d.Nome, &d.Valor, &qt, &slugO, &slugC, &nota, &d.Fonte, &d.URLFonte,
			&d.ConferidoEm, &objeto, &orgao, &dia, &qtOrgaos, &orgaoF); err != nil {
			return nil, err
		}
		if d.ConferidoEm == "" {
			s.logger.Warn("destaque escondido: o primeiro colocado não está na conferência", "destaque", d.Tipo, "chave", chave)
			continue
		}
		d.Nome = NomeEmpresa(d.Nome)
		d.Href = hrefContrato(slugO, slugC)
		switch d.Tipo {
		case "maior_contrato":
			assunto := encurtar(resumir(objeto), 130)
			if !strings.HasSuffix(assunto, "…") {
				assunto = strings.TrimRight(assunto, ".") + "."
			}
			d.Texto = assunto + " " + orgao + ", assinado em " + dia + "."
		case "maior_fornecedor":
			d.Href = "/fornecedores/" + chave
			d.Texto = textoFornecedor(qt, qtOrgaos, orgaoF)
		default:
			d.Texto = nota
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func textoFornecedor(contratos, orgaos int64, orgao string) string {
	t := plural(contratos, "contrato", "contratos") + " no ano, "
	if orgaos == 1 {
		return t + "com um só órgão: " + orgao + "."
	}
	return t + "com " + plural(orgaos, "órgão", "órgãos") + "."
}

// notasDosDestaques traz a conferência completa, para a Metodologia.
func (s *Store) notasDosDestaques(ctx context.Context) ([]Destaque, error) {
	rows, err := s.pool.Query(ctx, `select h.tipo_destaque, coalesce(h.rotulo, ''), coalesce(h.vl_diferenca, h.vl_original, 0)::float8,
    case when h.tipo_destaque = 'maior_fornecedor' then '/fornecedores/' || h.chave
        else '/contratos/' || h.slug_orgao || '/' || h.slug_contrato end,
    coalesce(h.ds_conferencia, ''), coalesce(h.fonte_conferencia, ''), coalesce(h.url_conferencia, ''),
    to_char(h.dt_conferencia, 'YYYY-MM-DD')
from marts.mart_home as h
where h.bloco = 'destaque' and h.dt_conferencia is not null
order by h.ordem`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Destaque, error) {
		var d Destaque
		err := row.Scan(&d.Tipo, &d.Nome, &d.Valor, &d.Href, &d.Texto, &d.Fonte, &d.URLFonte, &d.ConferidoEm)
		d.Nome = NomeEmpresa(d.Nome)
		return d, err
	})
}

// Filtros são as opções dos seletores da lista de contratos.
func (s *Store) Filtros(ctx context.Context) (Filtros, error) {
	return guardado(ctx, s, "filtros", func(ctx context.Context) (f Filtros, err error) {
		opcoes := func(sql string) ([]Opcao, error) {
			rows, err := s.pool.Query(ctx, sql)
			if err != nil {
				return nil, err
			}
			return pgx.CollectRows(rows, pgx.RowToStructByPos[Opcao])
		}
		if f.Ramos, err = opcoes(`select slug_ramo, max(ramo) from marts.mart_contrato group by slug_ramo order by slug_ramo = 'outros', max(ramo)`); err != nil {
			return f, err
		}
		if f.Orgaos, err = opcoes(`select slug_orgao, nm_orgao_lista from marts.mart_orgao order by not fl_ativo, nm_orgao_lista`); err != nil {
			return f, err
		}
		f.Formas = []Opcao{
			{Valor: "pregao", Nome: "Pregão"},
			{Valor: "concorrencia", Nome: "Concorrência"},
			{Valor: "dispensa", Nome: "Dispensa"},
			{Valor: "inexigibilidade", Nome: "Inexigibilidade"},
			{Valor: "outras-formas", Nome: "Outras formas"},
			{Valor: "nao-informado", Nome: "Não informado"},
		}
		f.Anos, err = s.listaDeAnos(ctx)
		return f, err
	})
}

// Metodologia conta, por regra, o que fica fora das somas hoje.
func (s *Store) Metodologia(ctx context.Context) (Metodologia, error) {
	return guardado(ctx, s, "metodologia", func(ctx context.Context) (m Metodologia, err error) {
		if m.Corte, err = s.Corte(ctx); err != nil {
			return m, err
		}
		err = s.pool.QueryRow(ctx, `select count(*), count(*) filter (where `+naSoma+`),
    count(*) filter (where c.fl_conta_no_total and c.fl_depois_do_corte), count(*) filter (where c.fl_texto_omitido)
from marts.mart_contrato as c`).Scan(&m.Registros, &m.NaSoma, &m.DepoisDoCorte, &m.TextosOmitidos)
		if err != nil {
			return m, err
		}
		contar := func(sql string) ([]RegraFora, error) {
			rows, err := s.pool.Query(ctx, sql)
			if err != nil {
				return nil, err
			}
			return pgx.CollectRows(rows, pgx.RowToStructByPos[RegraFora])
		}
		if m.Regras, err = contar(`select coalesce(c.motivo_fora, 'ata'), count(*)
from marts.mart_contrato as c
where not c.fl_conta_no_total
group by 1 order by count(*) desc, 1`); err != nil {
			return m, err
		}
		if m.RegrasValor, err = contar(`select codigo, count(*) from (
    select ` + regraDeValor + ` as codigo
    from marts.mart_contrato as c` + juntasContrato + `
    where c.motivo_fora = 'em_conferencia'
) as t group by codigo order by count(*) desc, codigo`); err != nil {
			return m, err
		}
		rows, err := s.pool.Query(ctx, `select c.nu_contrato, c.slug_orgao, c.slug_contrato, c.nm_orgao, c.tipo_instrumento,
    c.cod_unidade_gestora, coalesce(c.cod_gestao, ''), k.texto, coalesce(k.fonte, ''),
    coalesce(to_char(k.dt_conferencia, 'YYYY-MM-DD'), ''), c.fl_texto_omitido
from marts.mart_conferencia as k
inner join marts.mart_contrato as c on k.chave = c.cod_unidade_gestora || '|' || c.nu_contrato
where k.tipo = 'valor_excluido'
order by c.dt_assinatura desc, c.nu_contrato
limit 100`)
		if err != nil {
			return m, err
		}
		if m.EmConferencia, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (EmConferencia, error) {
			var e EmConferencia
			var so, sc, tipo, ug, gestao string
			var omitido bool
			err := row.Scan(&e.Numero, &so, &sc, &e.Orgao, &tipo, &ug, &gestao, &e.Motivo, &e.Fonte, &e.Data, &omitido)
			e.Href = hrefContrato(so, sc)
			e.LinkOficial, _ = linkOficial(omitido, tipo, e.Numero, ug, gestao)
			return e, err
		}); err != nil {
			return m, err
		}
		m.Destaques, err = s.notasDosDestaques(ctx)
		return m, err
	})
}

// Sitemap lista órgãos ativos e empresas com cinco contratos ou mais.
func (s *Store) Sitemap(ctx context.Context) ([]string, error) {
	return guardado(ctx, s, "sitemap", func(ctx context.Context) ([]string, error) {
		rows, err := s.pool.Query(ctx, `select caminho from (
    select 1 as parte, '/orgaos/' || slug_orgao as caminho from marts.mart_orgao where fl_ativo
    union all
    select 2, '/anos/' || ano from marts.mart_ano where tipo_instrumento <> 'ata' group by ano
    union all
    select 3, '/ramos/' || slug_ramo from marts.mart_ramo
    union all
    select 4, '/fornecedores/' || raiz_cnpj from marts.mart_fornecedor where qt_contratos >= $1 and raiz_cnpj is not null
) as t order by parte, caminho`, contratosNoSitemap)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowTo[string])
	})
}

// NaoExiste diz se o erro é de registro inexistente, para virar 404.
func NaoExiste(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
