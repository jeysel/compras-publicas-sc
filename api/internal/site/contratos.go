package site

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"
)

const (
	abaFora            = "fora-da-soma"
	abaTerminam        = "terminam-em-breve"
	motivoExtinto      = "recadastro" // ainda aparece em endereços guardados
	contratosPorPagina = 50
	tamanhoResumo      = 220
	consultaGeral      = "https://www.transparencia.sc.gov.br/contratos"

	// naSoma é a única porta para somas, médias e rankings (spec 051), sempre com
	// vl_conta, o valor que conta, e no ano da assinatura. O que tem data
	// depois do corte espera os dados do seu sistema chegarem lá.
	naSoma = "c.fl_conta_no_total and not c.fl_depois_do_corte"

	// valorOrdem deixa por último o que está em conferência: um valor sem
	// confirmação não pode abrir a lista dos maiores. O mesmo vale para o que não
	// foi executado e para o que ainda está em edição na fonte.
	// Quem conta pelo final sem registro seguinte tem um original que não serve:
	// a ordem usa o valor que conta. O mesmo vale para quem conta pelo valor na
	// assinatura, que é o que a lista mostra, também depois de passar o saldo adiante.
	valorOrdem = "case when c.fl_valor_suspeito or c.motivo_fora in ('sem_execucao', 'em_edicao') then null" +
		" when c.origem_valor = 'assinatura' or (c.origem_valor = 'final' and c.nu_contrato_seguinte is null) then c.vl_conta" +
		" else coalesce(c.vl_assinatura, c.vl_original, c.vl_limite_ata) end"

	// foraDaSoma é a lista da aba de mesmo nome (spec 053). Ata e contrato
	// assinado depois do corte não têm motivo_fora e não entram nela.
	foraDaSoma = "c.motivo_fora is not null"
)

// ordens usa sempre a coluna numérica da tabela, nunca um apelido de saída, e
// desempata pela chave do contrato.
var ordens = map[string]string{
	"recentes": "c.dt_assinatura desc, c.cod_unidade_gestora, c.nu_contrato",
	"maior":    valorOrdem + " desc nulls last, c.cod_unidade_gestora, c.nu_contrato",
	"menor":    valorOrdem + " asc nulls last, c.cod_unidade_gestora, c.nu_contrato",
	"aumento":  "c.vl_diferenca desc nulls last, c.cod_unidade_gestora, c.nu_contrato",
	"reducao":  "c.vl_diferenca asc nulls last, c.cod_unidade_gestora, c.nu_contrato",
	"antigos":  "c.dt_assinatura asc, c.cod_unidade_gestora, c.nu_contrato",
	"fim":      "coalesce(c.dt_fim_atual, c.dt_fim) asc nulls last, c.cod_unidade_gestora, c.nu_contrato",
	// Nos rankings vale o que entrou na soma, não o publicado.
	"soma": "c.vl_conta desc nulls last, c.cod_unidade_gestora, c.nu_contrato",
	// Na aba fora-da-soma o valor em conferência é o assunto, e entra na ordem.
	"publicado-maior": "c.vl_original desc nulls last, c.cod_unidade_gestora, c.nu_contrato",
	"publicado-menor": "c.vl_original asc nulls last, c.cod_unidade_gestora, c.nu_contrato",
	"relevante":       "c.fl_conta_no_total desc, c.dt_assinatura desc, c.cod_unidade_gestora, c.nu_contrato",
}

// limitesDaFaixa são os de mart_home, sobre o valor que conta: 100 mil exatos
// ficam na primeira faixa, e 10 milhões exatos, na última.
var limitesDaFaixa = map[string]string{
	"ate-100-mil":            "c.vl_conta <= 100000",
	"de-100-mil-a-1-milhao":  "c.vl_conta > 100000 and c.vl_conta < 1000000",
	"de-1-a-10-milhoes":      "c.vl_conta >= 1000000 and c.vl_conta < 10000000",
	"a-partir-de-10-milhoes": "c.vl_conta >= 10000000",
}

// Recorte são os filtros da lista de contratos e do CSV.
type Recorte struct {
	Q          string `query:"q" maxLength:"100" doc:"Trechos do número, do fornecedor ou do objeto; todos precisam aparecer"`
	Ramo       string `query:"ramo" maxLength:"80" doc:"Slug do ramo de atividade"`
	Orgao      string `query:"orgao" maxLength:"120" doc:"Slug do órgão"`
	Fornecedor string `query:"fornecedor" pattern:"^([0-9]{8})?$" doc:"Raiz do CNPJ, com 8 dígitos"`
	Ano        int    `query:"ano" minimum:"0" maximum:"2100" doc:"Ano da assinatura"`
	Tipo       string `query:"tipo" enum:"contrato,autorizacao,obra,ata" doc:"Sem este filtro, as atas de registro de preço ficam de fora"`
	Aba        string `query:"aba" enum:"todos,aumentos,reducoes,terminam-em-breve,fora-da-soma" default:"todos"`
	Motivo     string `query:"motivo" enum:"inativo,repetido,em_dobro,mudou_unidade,outro_numero,em_conferencia,teste,em_edicao,sem_execucao,recadastro" doc:"Por que o registro não é somado; só vale na aba fora-da-soma. recadastro deixou de existir e é ignorado"`
	Ordenar    string `query:"ordenar" enum:"recentes,antigos,maior,menor,aumento,reducao,fim"`
	Forma      string `query:"forma" maxLength:"40" doc:"Slug da forma de contratação"`
	Prazo      int    `query:"prazo" minimum:"0" maximum:"12" doc:"Janela em meses (3, 6 ou 12) na aba terminam-em-breve; padrão 3"`
	Faixa      string `query:"faixa" enum:"ate-100-mil,de-100-mil-a-1-milhao,de-1-a-10-milhoes,a-partir-de-10-milhoes" doc:"Faixa do valor que conta, como na página inicial. Traz só o que entra na soma e só vale na aba todos, sem atas"`
}

func (r Recorte) prazoMeses() int {
	switch r.Prazo {
	case 6, 12:
		return r.Prazo
	default:
		return 3
	}
}

func (r Recorte) semFiltro() bool {
	return r.Q == "" && r.Ramo == "" && r.Orgao == "" && r.Fornecedor == "" && r.Ano == 0 && r.Tipo == "" && r.Motivo == "" && r.Forma == "" && r.Prazo == 0 && r.Faixa == ""
}

func (r Recorte) ordem() string {
	if r.Aba == abaFora {
		switch r.Ordenar {
		case "", "maior":
			return ordens["publicado-maior"]
		case "menor":
			return ordens["publicado-menor"]
		}
	}
	if o, ok := ordens[r.Ordenar]; ok {
		return o
	}
	switch r.Aba {
	case "aumentos":
		return ordens["aumento"]
	case "reducoes":
		return ordens["reducao"]
	case abaTerminam:
		return ordens["fim"]
	}
	return ordens["recentes"]
}

// onde monta o WHERE do recorte. Só valores entram como parâmetro; os trechos
// de SQL são fixos.
func (r Recorte) onde() (string, []any) {
	var cond []string
	var args []any
	add := func(sql string, v any) {
		args = append(args, v)
		cond = append(cond, fmt.Sprintf(sql, len(args)))
	}
	if r.Tipo != "" {
		add("c.tipo_instrumento = $%d", r.Tipo)
	} else {
		cond = append(cond, "c.tipo_instrumento <> 'ata'")
	}
	switch r.Aba {
	case "aumentos":
		cond = append(cond, naSoma, "c.vl_diferenca > 0")
	case "reducoes":
		cond = append(cond, naSoma, "c.vl_diferenca < 0")
	case abaTerminam:
		cond = append(cond, naSoma, "c.fl_bens_servicos",
			"c.ds_situacao in ('Em Execução', 'Em Execução Especial')",
			"coalesce(c.dt_fim_atual, c.dt_fim) >= (select coalesce(dt_carga_sigef, dt_corte) from marts.mart_corte)")
		add("coalesce(c.dt_fim_atual, c.dt_fim) <= ((select coalesce(dt_carga_sigef, dt_corte) from marts.mart_corte) + ($%d * interval '1 month'))::date", r.prazoMeses())
	case abaFora:
		cond = append(cond, foraDaSoma)
		if r.Motivo != "" && r.Motivo != motivoExtinto {
			add("c.motivo_fora = $%d", r.Motivo)
		}
	default:
		if limites, ok := limitesDaFaixa[r.Faixa]; ok && r.Tipo != "ata" {
			cond = append(cond, naSoma, limites)
		}
	}
	if r.Forma != "" {
		add("c.slug_forma_contratacao = $%d", r.Forma)
	}
	if r.Ramo != "" {
		add("c.slug_ramo = $%d", r.Ramo)
	}
	if r.Orgao != "" {
		add("c.slug_orgao = $%d", r.Orgao)
	}
	if r.Fornecedor != "" {
		add("c.cod_fornecedor = $%d", r.Fornecedor)
	}
	if r.Ano != 0 {
		add("c.ano_assinatura = $%d", r.Ano)
	}
	if raiz := raizDaBusca(r.Q); raiz != "" {
		add("c.cod_fornecedor = $%d", raiz)
	} else {
		for _, t := range termos(r.Q) {
			add("c.texto_busca like $%d", t)
		}
	}
	return strings.Join(cond, " and "), args
}

const colunasContrato = `
    c.slug_orgao, c.slug_contrato, c.nu_contrato, c.cod_unidade_gestora, coalesce(c.cod_gestao, ''),
    c.nm_orgao, coalesce(c.nm_contratado, ''), coalesce(c.raiz_cnpj, ''), c.fl_pessoa_fisica,
    coalesce(left(c.ds_titulo, 400), ''), c.ramo, c.slug_ramo, c.tipo_instrumento,
    to_char(c.dt_assinatura, 'YYYY-MM-DD'),
    c.vl_original::float8, c.vl_atual::float8, c.vl_diferenca::float8,
    c.vl_limite_ata::float8, c.vl_conta::float8, c.origem_valor,
    ` + codigoFora + `,
    coalesce(outro.nu_contrato, ''), coalesce(outro.slug_orgao, ''), coalesce(outro.slug_contrato, ''),
    coalesce(conf.texto, ''), ` + regraDeValor + `, c.fl_texto_omitido,
    coalesce(c.vl_assinatura, c.vl_original)::float8, coalesce(c.fl_prorrogado, false),
    coalesce(to_char(coalesce(c.dt_fim_atual, c.dt_fim), 'YYYY-MM-DD'), ''),
    pago_c.vl_pago::float8`

// codigoFora completa motivo_fora com o que a aba não lista: a ata, que pode
// estar inativa ou em conferência, e o contrato assinado depois do corte.
const codigoFora = `
    case
        when c.motivo_fora is not null then c.motivo_fora
        when c.tipo_instrumento = 'ata' and c.fl_inativo then 'inativo'
        when c.tipo_instrumento = 'ata' and c.fl_valor_suspeito then 'em_conferencia'
        when c.tipo_instrumento = 'ata' then 'ata'
        when c.fl_depois_do_corte then 'depois_do_corte'
        else ''
    end`

// regraDeValor diz qual das regras da spec 021 pôs o valor em conferência.
const regraDeValor = `
    case
        when not c.fl_valor_suspeito then ''
        when conf.chave is not null then 'conferido'
        when c.vl_original < 0 or c.vl_atual < 0 then 'negativo'
        when c.vl_original > 100000000 and c.vl_atual = 0 then 'zerado'
        when c.vl_original > 100 * c.vl_atual or c.vl_atual > 100 * c.vl_original then 'cem_vezes'
        when c.vl_atual > 500000000 then 'muito_alto'
        else 'outra'
    end`

const juntasContrato = `
left join marts.mart_contrato as outro
    on outro.cod_unidade_gestora = case
        when c.motivo_fora = 'repetido' then coalesce(c.cod_unidade_gestora_outro_sistema, c.cod_unidade_gestora)
        when c.motivo_fora in ('mudou_unidade', 'outro_numero') then c.cod_unidade_gestora_destino
        else c.cod_unidade_gestora
    end
    and outro.nu_contrato = case c.motivo_fora
        when 'repetido' then c.nu_contrato_outro_sistema
        when 'em_dobro' then c.nu_contrato_principal
        when 'mudou_unidade' then c.nu_contrato_destino
        when 'outro_numero' then c.nu_contrato_destino
    end
left join marts.mart_conferencia as conf
    on conf.tipo = 'valor_excluido'
    and conf.chave = c.cod_unidade_gestora || '|' || c.nu_contrato
left join marts.mart_contrato_pagamento as pago_c
    on pago_c.cod_unidade_gestora = c.cod_unidade_gestora
    and pago_c.nu_contrato = c.nu_contrato`

var motivosDeValor = map[string]string{
	"negativo":   "A fonte publica um valor negativo.",
	"zerado":     "O valor original passa de R$ 100 milhões e o valor atualizado está zerado.",
	"cem_vezes":  "O valor original e o valor atualizado diferem mais de 100 vezes.",
	"muito_alto": "O valor atualizado passa de R$ 500 milhões e não combina com o valor original.",
	"outra":      "O valor publicado não passou na conferência automática.",
}

func hrefContrato(slugOrgao, slugContrato string) string {
	return "/contratos/" + slugOrgao + "/" + slugContrato
}

// linkOficial aponta para a ficha no Portal da Transparência. O detalhe de obra
// exige um número interno do SICOP que as tabelas do site não têm. Contrato com
// texto omitido também fica na consulta geral, para não levar a quem o texto protege.
func linkOficial(omitido bool, tipo, numero, ug, gestao string) (string, bool) {
	if omitido || tipo == "obra" || numero == "" || ug == "" || gestao == "" {
		return consultaGeral, false
	}
	return consultaGeral + "/extratosigef?nucontratofiltro%5B%5D=" + url.QueryEscape(numero) +
		"&unidadegestorafiltro%5B%5D=" + url.QueryEscape(ug) +
		"&gestaofiltro%5B%5D=" + url.QueryEscape(gestao), true
}

func resumir(s string) string {
	s = limparTexto(s)
	r := []rune(s)
	if len(r) <= tamanhoResumo {
		return s
	}
	corte := string(r[:tamanhoResumo])
	if i := strings.LastIndex(corte, " "); i > tamanhoResumo/2 {
		corte = corte[:i]
	}
	return strings.TrimRight(corte, " ,.;:-–") + "…"
}

type marcas struct {
	codigo, outroNumero, outroOrgao, outroSlug, conferencia, regra string
}

var textosFora = map[string]string{
	"inativo":         "Registro inativo",
	"teste":           "Cadastro de teste na fonte",
	"em_edicao":       "Registro ainda em edição na fonte",
	"sem_execucao":    "Encerrado sem execução: a fonte zerou o valor",
	"ata":             "Ata de registro de preço: fixa preços e condições, mas não obriga o órgão a comprar",
	"depois_do_corte": "Entra na soma quando os dados do seu sistema chegarem a essa data",
}

// motivo escreve a razão que a mart escolheu, com o outro registro quando há.
func (m marcas) motivo() *Motivo {
	liga := func(texto string) *Motivo {
		if m.outroNumero == "" {
			return &Motivo{Codigo: m.codigo, Texto: strings.TrimSpace(texto)}
		}
		return &Motivo{
			Codigo: m.codigo, Texto: texto + m.outroNumero, Numero: m.outroNumero,
			Href: hrefContrato(m.outroOrgao, m.outroSlug),
		}
	}
	switch m.codigo {
	case "":
		return nil
	case "repetido":
		return liga("Já contado na obra ")
	case "em_dobro":
		return liga("Mesmo contrato registrado duas vezes: conta o ")
	case "mudou_unidade":
		return liga("O mesmo contrato continuou em outra unidade: ")
	case "outro_numero":
		return liga("O mesmo contrato continuou em outro número: ")
	case "em_conferencia":
		detalhe := motivosDeValor[m.regra]
		if m.conferencia != "" {
			detalhe = m.conferencia + "."
		}
		return &Motivo{Codigo: m.codigo, Texto: "Valor em conferência", Detalhe: detalhe}
	}
	return &Motivo{Codigo: m.codigo, Texto: textosFora[m.codigo]}
}

func lerContrato(row pgx.CollectableRow) (Contrato, error) {
	c, _, err := lerContratoCom(row)
	return c, err
}

// lerContratoCom lê as colunas de colunasContrato e, depois delas, as extras.
func lerContratoCom(row pgx.CollectableRow, extras ...any) (Contrato, bool, error) {
	var (
		c                     Contrato
		m                     marcas
		slug, ug, gestao, raz string
		pessoa                bool
	)
	dest := []any{
		&c.OrgaoSlug, &slug, &c.Numero, &ug, &gestao, &c.Orgao, &c.Fornecedor, &raz, &pessoa,
		&c.Objeto, &c.Ramo, &c.RamoSlug, &c.Tipo, &c.Assinatura,
		&c.ValorOriginal, &c.ValorAtual, &c.Diferenca, &c.LimiteAta, &c.ValorNaSoma, &c.OrigemValor,
		&m.codigo, &m.outroNumero, &m.outroOrgao, &m.outroSlug, &m.conferencia, &m.regra, &c.TextoOmitido,
		&c.Assinado, &c.Prorrogado, &c.FimEfetivo, &c.Pago,
	}
	if err := row.Scan(append(dest, extras...)...); err != nil {
		return c, false, err
	}
	c.Href = hrefContrato(c.OrgaoSlug, slug)
	c.Objeto = resumir(c.Objeto)
	c.Fornecedor = NomeEmpresa(c.Fornecedor)
	c.RaizCNPJ = raz
	if pessoa {
		c.Fornecedor, c.RaizCNPJ = "Pessoa física", ""
	}
	c.Fora = m.motivo()
	var detalhe bool
	c.LinkOficial, detalhe = linkOficial(c.TextoOmitido, c.Tipo, c.Numero, ug, gestao)
	return c, detalhe, nil
}

func sqlContratos(onde, ordem string, limite, salto int) string {
	return fmt.Sprintf(`select %s
from (select * from marts.mart_contrato as c where %s order by %s limit %d offset %d) as c%s
order by %s`, colunasContrato, onde, ordem, limite, salto, juntasContrato, ordem)
}

func (s *Store) contratos(ctx context.Context, onde, ordem string, limite, salto int, args ...any) ([]Contrato, error) {
	rows, err := s.pool.Query(ctx, sqlContratos(onde, ordem, limite, salto), args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, lerContrato)
}

// Contratos devolve uma página da lista, com o total do recorte inteiro.
func (s *Store) Contratos(ctx context.Context, r Recorte, pagina int) (ListaContratos, error) {
	corte, err := s.Corte(ctx)
	if err != nil {
		return ListaContratos{}, err
	}
	out := ListaContratos{Corte: corte, Pagina: pagina, PorPagina: contratosPorPagina, Itens: []Contrato{}}
	if r.Fornecedor != "" {
		if out.Empresa, err = s.NomeFornecedor(ctx, r.Fornecedor); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return out, err
		}
	}
	if buscaBloqueada(r.Q) {
		return out, nil
	}
	onde, args := r.onde()
	conta := naSoma
	if r.Tipo == "ata" {
		conta = "not c.fl_inativo and not c.fl_valor_suspeito and not c.fl_depois_do_corte"
	}
	err = s.pool.QueryRow(ctx, fmt.Sprintf(`select
    count(*), count(*) filter (where %[1]s), count(*) filter (where `+foraDaSoma+`),
    coalesce(sum(coalesce(c.vl_conta, c.vl_limite_ata)) filter (where %[1]s), 0)::float8,
    coalesce(sum(c.vl_diferenca) filter (where %[1]s), 0)::float8
from marts.mart_contrato as c where %[2]s`, conta, onde), args...).
		Scan(&out.Total.Registros, &out.Total.Contratos, &out.Total.Fora, &out.Total.Valor, &out.Total.Diferenca)
	if err != nil {
		return out, err
	}
	if out.Total.Registros > 0 {
		if out.Itens, err = s.contratos(ctx, onde, r.ordem(), contratosPorPagina, (pagina-1)*contratosPorPagina, args...); err != nil {
			return out, err
		}
	}
	if r.Aba == abaFora {
		out.Motivos, err = s.motivos(ctx, r)
	} else if r.Ramo != "" {
		out.Ramo, err = s.resumoRamo(ctx, r, onde, args)
	}
	return out, err
}

// motivos conta os registros de cada motivo com os outros filtros da lista.
func (s *Store) motivos(ctx context.Context, r Recorte) ([]RegraFora, error) {
	r.Motivo = ""
	onde, args := r.onde()
	rows, err := s.pool.Query(ctx, `select c.motivo_fora, count(*) from marts.mart_contrato as c where `+onde+`
group by c.motivo_fora order by count(*) desc, c.motivo_fora`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[RegraFora])
}

func (s *Store) resumoRamo(ctx context.Context, r Recorte, onde string, args []any) (*RamoResumo, error) {
	res := &RamoResumo{Fornecedores: []FornecedorValor{}}
	err := s.pool.QueryRow(ctx, `select coalesce((select ramo from marts.mart_contrato where slug_ramo = $1 limit 1), '')`, r.Ramo).Scan(&res.Nome)
	if err != nil || res.Nome == "" {
		return nil, err
	}
	if r.Tipo == "ata" {
		return res, nil
	}
	ondeSoma := onde + " and " + naSoma
	maior, err := s.contratos(ctx, ondeSoma, ordens["soma"], 1, 0, args...)
	if err != nil {
		return nil, err
	}
	if len(maior) == 1 {
		res.Maior = &maior[0]
	}
	res.Fornecedores, err = s.maioresFornecedores(ctx, ondeSoma, 5, args...)
	return res, err
}

// maioresFornecedores soma por empresa. Pessoa física não tem código e fica fora.
func (s *Store) maioresFornecedores(ctx context.Context, onde string, n int, args ...any) ([]FornecedorValor, error) {
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`select f.nm_fornecedor, coalesce(f.raiz_cnpj, ''), t.qt, t.vl::float8
from (
    select c.cod_fornecedor, count(*) as qt, sum(c.vl_conta) as vl
    from marts.mart_contrato as c
    where %s and c.cod_fornecedor is not null
    group by c.cod_fornecedor
    order by sum(c.vl_conta) desc nulls last, c.cod_fornecedor
    limit %d
) as t
inner join marts.mart_fornecedor as f on f.cod_fornecedor = t.cod_fornecedor
order by t.vl desc nulls last, t.cod_fornecedor`, onde, n), args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (FornecedorValor, error) {
		var f FornecedorValor
		var valor *float64
		err := row.Scan(&f.Nome, &f.RaizCNPJ, &f.Contratos, &valor)
		f.Nome = NomeEmpresa(f.Nome)
		if valor != nil {
			f.Valor = *valor
		}
		return f, err
	})
}

// Ficha devolve um contrato inteiro; pgx.ErrNoRows quando não existe.
func (s *Store) Ficha(ctx context.Context, slugOrgao, slugContrato string) (Ficha, error) {
	corte, err := s.Corte(ctx)
	if err != nil {
		return Ficha{}, err
	}
	rows, err := s.pool.Query(ctx, `select `+colunasContrato+`,
    coalesce(c.ds_objeto, ''), coalesce(c.nm_modalidade, ''), coalesce(c.nm_regime_execucao, ''),
    coalesce(c.nm_local_execucao, ''), coalesce(c.nu_processo, ''), coalesce(c.nu_edital, ''),
    coalesce(c.ds_situacao, ''), c.sistema_origem,
    coalesce(to_char(c.dt_inicio, 'YYYY-MM-DD'), ''), coalesce(to_char(c.dt_fim, 'YYYY-MM-DD'), ''),
    coalesce(to_char(c.dt_fim_atual, 'YYYY-MM-DD'), ''),
    coalesce(c.cod_grupo, ''), c.origem_ramo, coalesce(c.cod_classificacao, ''), coalesce(c.nm_classificacao, ''),
    coalesce(lido.tipo, ''), coalesce(lido.texto, ''), coalesce(lido.fonte, ''),
    coalesce(to_char(lido.dt_conferencia, 'YYYY-MM-DD'), ''),
    coalesce(to_char(c.dt_fim_assinatura, 'YYYY-MM-DD'), ''),
    case when c.vl_equivalente < c.vl_conta and not c.fl_valor_suspeito then c.vl_equivalente end::float8, `+novaLei+`,
    c.cod_unidade_gestora, c.ano_assinatura,
    coalesce(orig_ug.cod_unidade_gestora, ''), coalesce(orig_ug.nu_contrato, ''), coalesce(orig_ug.nm_orgao, ''), coalesce(orig_ug.slug_orgao, ''), coalesce(orig_ug.slug_contrato, ''),
    coalesce(c.origem_valor_cadeia, ''), coalesce(c.fl_juntou_cadastros, false), coalesce(c.fl_recadastrado, false),
    coalesce(to_char(c.dt_inicio_periodo_novo, 'YYYY-MM-DD'), ''),
    coalesce(to_char(c.dt_fim_periodo_novo, 'YYYY-MM-DD'), ''),
    (c.fl_conta_no_total and c.fl_bens_servicos and c.fl_prazo_confirmado
        and c.origem_valor in ('original', 'assinatura')
        and c.dt_inicio_assinatura is not null
        and c.dt_fim_assinatura > (c.dt_inicio_assinatura + interval '10 years 1 month')::date),
    coalesce(c.qt_meses_assinatura > 13, false)
from marts.mart_contrato as c`+juntasContrato+`
left join marts.mart_contrato as orig_ug
    on orig_ug.cod_unidade_gestora = c.cod_unidade_gestora_origem
    and orig_ug.nu_contrato = c.nu_contrato_origem
left join marts.mart_conferencia as lido
    on lido.tipo in ('empenhado', 'em_dobro', 'original', 'original_sem_final', 'final', 'alteracao_unica', 'assinatura', 'assinatura_sem_final', 'original_alterado')
    and lido.chave = c.cod_unidade_gestora || '|' || c.nu_contrato
where c.slug_orgao = $1 and c.slug_contrato = $2`, slugOrgao, slugContrato)
	if err != nil {
		return Ficha{}, err
	}
	var grupo string
	var codUGFicha, origUGFicha, origNumFicha string
	var prazoLongo bool
	f, err := pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Ficha, error) {
		f := Ficha{Corte: corte}
		var lido Leitura
		var oficial Classificacao
		var codUG, origUG, origNum, origOrgao, origSlugOrgao, origSlugContrato string
		var anoAss int
		c, detalhe, err := lerContratoCom(row,
			&f.ObjetoCompleto, &f.Modalidade, &f.Regime, &f.Local, &f.Processo, &f.Edital, &f.Situacao, &f.Sistema,
			&f.Inicio, &f.Fim, &f.FimAtual, &grupo, &f.RamoOrigem, &oficial.Codigo, &oficial.Nome, &lido.Tipo, &lido.Texto, &lido.Fonte, &lido.Data,
			&f.FimAssinatura, &f.Equivalente, &f.NovaLei,
			&codUG, &anoAss, &origUG, &origNum, &origOrgao, &origSlugOrgao, &origSlugContrato, &f.OrigemValorCadeia, &f.DiferencaOmitidaCadastros, &f.Recadastrado, &f.InicioPeriodoNovo, &f.FimPeriodoNovo,
			&f.PrazoAcimaLimite, &prazoLongo)
		if err != nil {
			return f, err
		}
		codUGFicha, origUGFicha, origNumFicha = codUG, origUG, origNum
		f.Contrato, f.DetalheOficial = c, detalhe
		f.PessoaFisica = c.Fornecedor == "Pessoa física"
		f.ObjetoCompleto = limparTexto(f.ObjetoCompleto)
		f.Local, f.Modalidade = limparTexto(f.Local), limparTexto(f.Modalidade)
		if oficial.Codigo != "" {
			f.Classificacao = &oficial
		}
		if lido.Tipo != "" {
			f.Leitura = &lido
		}
		if origNum != "" && origSlugOrgao != "" && origSlugContrato != "" {
			f.OrigemUnidade = &OrigemUnidade{
				Numero: origNum,
				Orgao:  origOrgao,
				Href:   hrefContrato(origSlugOrgao, origSlugContrato),
			}
		}
		f.AvisoPagamento = avisoPagamentoContrato(codUG, anoAss)
		return f, nil
	})
	if err != nil {
		return f, err
	}
	if f.Fora == nil {
		switch f.OrigemValorCadeia {
		case "maior_cadastro", "renovacao_periodo_novo":
			f.AvisoCadastroTardio = ""
		case "primeiro_cadastro":
			f.AvisoCadastroTardio = s.avisoCadastroTardioDB(ctx, origUGFicha, origNumFicha)
		default:
			f.AvisoCadastroTardio = s.avisoCadastroTardioDB(ctx, codUGFicha, f.Numero)
		}
	}
	if f.Registros, err = s.doMesmoContrato(ctx, grupo, slugContrato); err != nil {
		return f, err
	}
	if f.Leitura != nil && f.Leitura.Tipo == "assinatura" {
		if f.Conta, err = s.contaDaAssinatura(ctx, slugOrgao, slugContrato); err != nil {
			return f, err
		}
	} else {
		if f.Alteracoes, err = s.alteracoesDaFicha(ctx, slugOrgao, slugContrato); err != nil {
			return f, err
		}
	}
	f.Execucao, err = s.execucao(ctx, slugOrgao, slugContrato)
	if err != nil {
		return f, err
	}
	if prazoLongo && !f.PrazoAcimaLimite {
		if f.Parcelas, err = s.parcelasDoContrato(ctx, codUGFicha, f.Numero); err != nil {
			return f, err
		}
	}
	return f, err
}

func (s *Store) avisoCadastroTardioDB(ctx context.Context, codUG, nuContrato string) string {
	if codUG == "" || nuContrato == "" {
		return ""
	}
	var flPosterior bool
	var dtInicio string
	err := s.pool.QueryRow(ctx, `
		SELECT fl_vigencia_posterior_assinatura, coalesce(to_char(dt_inicio, 'DD/MM/YYYY'), '')
		FROM marts.mart_contrato_cadastro_tardio
		WHERE cod_unidade_gestora = $1 AND nu_contrato = $2
	`, codUG, nuContrato).Scan(&flPosterior, &dtInicio)
	if err != nil {
		return ""
	}
	return formatarAvisoCadastroTardio(flPosterior, dtInicio)
}

func formatarAvisoCadastroTardio(vigenciaPosterior bool, dtInicioBR string) string {
	if vigenciaPosterior && dtInicioBR != "" {
		return fmt.Sprintf("Este registro traz a data da assinatura do contrato original e um período que começa em %s. Ele conta no ano da assinatura.", dtInicioBR)
	}
	return "Este contrato entrou na base muito tempo depois da assinatura. O valor pode já incluir renovações."
}

// doMesmoContrato lista os outros registros do grupo, do primeiro ao último.
func (s *Store) doMesmoContrato(ctx context.Context, grupo, slugContrato string) ([]RegistroDoContrato, error) {
	if grupo == "" {
		return []RegistroDoContrato{}, nil
	}
	rows, err := s.pool.Query(ctx, `select c.nu_contrato, c.slug_orgao, c.slug_contrato, to_char(c.dt_assinatura, 'YYYY-MM-DD'),
    coalesce(to_char(c.dt_inicio, 'YYYY-MM-DD'), ''), coalesce(to_char(coalesce(c.dt_fim_atual, c.dt_fim), 'YYYY-MM-DD'), ''),
    c.vl_original::float8, c.vl_atual::float8, case when c.fl_conta_no_total then c.vl_conta end::float8,
    coalesce(c.vl_assinatura, c.vl_original)::float8
from marts.mart_contrato as c
where c.cod_grupo = $1 and c.slug_contrato <> $2
order by left(c.nu_contrato, 4), c.dt_inicio, c.nu_contrato`, grupo, slugContrato)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (RegistroDoContrato, error) {
		var r RegistroDoContrato
		var so, sc string
		err := row.Scan(&r.Numero, &so, &sc, &r.Assinatura, &r.Inicio, &r.Fim, &r.ValorOriginal, &r.ValorAtual, &r.ValorNaSoma, &r.Assinado)
		r.Href = hrefContrato(so, sc)
		return r, err
	})
}
