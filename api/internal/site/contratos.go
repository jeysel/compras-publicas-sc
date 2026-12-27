package site

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"
)

const (
	contratosPorPagina = 50
	tamanhoResumo      = 220
	consultaGeral      = "https://www.transparencia.sc.gov.br/contratos"

	// naSoma é a única porta para somas, médias e rankings (spec 051). No ano do
	// corte, o que foi assinado depois dele espera os dois sistemas chegarem lá.
	naSoma = "c.fl_conta_no_total and not c.fl_depois_do_corte"

	// valorOrdem deixa por último o que está em conferência: um valor sem
	// confirmação não pode abrir a lista dos maiores.
	valorOrdem = "case when not c.fl_valor_suspeito then coalesce(c.vl_original, c.vl_limite_ata) end"
)

// ordens usa sempre a coluna numérica da tabela, nunca um apelido de saída, e
// desempata pela chave do contrato.
var ordens = map[string]string{
	"recentes":  "c.dt_assinatura desc, c.cod_unidade_gestora, c.nu_contrato",
	"maior":     valorOrdem + " desc nulls last, c.cod_unidade_gestora, c.nu_contrato",
	"menor":     valorOrdem + " asc nulls last, c.cod_unidade_gestora, c.nu_contrato",
	"aumento":   "c.vl_diferenca desc nulls last, c.cod_unidade_gestora, c.nu_contrato",
	"reducao":   "c.vl_diferenca asc nulls last, c.cod_unidade_gestora, c.nu_contrato",
	"antigos":   "c.dt_assinatura asc, c.cod_unidade_gestora, c.nu_contrato",
	"relevante": "c.fl_conta_no_total desc, c.dt_assinatura desc, c.cod_unidade_gestora, c.nu_contrato",
}

// Recorte são os filtros da lista de contratos e do CSV.
type Recorte struct {
	Q          string `query:"q" maxLength:"100" doc:"Trechos do número, do fornecedor ou do objeto; todos precisam aparecer"`
	Ramo       string `query:"ramo" maxLength:"80" doc:"Slug do ramo de atividade"`
	Orgao      string `query:"orgao" maxLength:"120" doc:"Slug do órgão"`
	Fornecedor string `query:"fornecedor" pattern:"^([0-9]{8})?$" doc:"Raiz do CNPJ, com 8 dígitos"`
	Ano        int    `query:"ano" minimum:"0" maximum:"2100" doc:"Ano da assinatura"`
	Tipo       string `query:"tipo" enum:"contrato,autorizacao,obra,ata" doc:"Sem este filtro, as atas de registro de preço ficam de fora"`
	Aba        string `query:"aba" enum:"todos,aumentos,reducoes" default:"todos"`
	Ordenar    string `query:"ordenar" enum:"recentes,antigos,maior,menor,aumento,reducao"`
}

func (r Recorte) semFiltro() bool {
	return r.Q == "" && r.Ramo == "" && r.Orgao == "" && r.Fornecedor == "" && r.Ano == 0 && r.Tipo == ""
}

func (r Recorte) ordem() string {
	if o, ok := ordens[r.Ordenar]; ok {
		return o
	}
	switch r.Aba {
	case "aumentos":
		return ordens["aumento"]
	case "reducoes":
		return ordens["reducao"]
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
    coalesce(nullif(c.ds_resumo, ''), left(c.ds_objeto, 400), ''), c.ramo, c.slug_ramo, c.tipo_instrumento,
    to_char(c.dt_assinatura, 'YYYY-MM-DD'),
    c.vl_original::float8, coalesce(c.vl_atual_recente, c.vl_atual)::float8, c.vl_diferenca::float8,
    c.vl_limite_ata::float8,
    c.fl_inativo, c.fl_repetido_outro_sistema, c.fl_recadastrado, c.fl_valor_suspeito, c.fl_depois_do_corte,
    coalesce(outro.nu_contrato, ''), coalesce(outro.slug_contrato, ''),
    coalesce(conf.texto, ''), ` + regraDeValor + `, c.fl_texto_omitido`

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
    on outro.cod_unidade_gestora = c.cod_unidade_gestora
    and outro.nu_contrato = case
        when c.fl_inativo then null
        when c.fl_repetido_outro_sistema then c.nu_contrato_outro_sistema
        when c.fl_recadastrado then c.nu_contrato_principal
    end
left join marts.mart_conferencia as conf
    on conf.tipo = 'valor_excluido'
    and conf.chave = c.cod_unidade_gestora || '|' || c.nu_contrato`

var motivosDeValor = map[string]string{
	"negativo":   "A fonte publica um valor negativo.",
	"zerado":     "O valor original passa de R$ 100 milhões e o valor atual está zerado.",
	"cem_vezes":  "O valor original e o valor atual diferem mais de 100 vezes.",
	"muito_alto": "O valor atual passa de R$ 500 milhões e não combina com o valor original.",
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
	inativo, repetido, recadastrado, valor, depois bool
	outroNumero, outroSlug, conferencia, regra     string
}

// motivo escolhe uma razão só, na mesma ordem usada na contagem da Metodologia.
func (m marcas) motivo(slugOrgao, tipo string) *Motivo {
	liga := func(codigo, texto string) *Motivo {
		if m.outroNumero == "" {
			return &Motivo{Codigo: codigo, Texto: strings.TrimSpace(texto)}
		}
		return &Motivo{
			Codigo: codigo, Texto: texto + m.outroNumero, Numero: m.outroNumero,
			Href: hrefContrato(slugOrgao, m.outroSlug),
		}
	}
	switch {
	case m.inativo:
		return &Motivo{Codigo: "inativo", Texto: "Registro inativo"}
	case m.repetido:
		return liga("repetido", "Já contado na obra ")
	case m.recadastrado:
		return liga("recadastro", "Recadastro do contrato ")
	case m.valor:
		detalhe := motivosDeValor[m.regra]
		if m.conferencia != "" {
			detalhe = m.conferencia + "."
		}
		return &Motivo{Codigo: "em_conferencia", Texto: "Valor em conferência", Detalhe: detalhe}
	case tipo == "ata":
		return &Motivo{Codigo: "ata", Texto: "Ata de registro de preço: é limite de compra, não contrato"}
	case m.depois:
		return &Motivo{Codigo: "depois_do_corte", Texto: "Entra na soma quando os dois sistemas chegarem a essa data"}
	}
	return nil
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
		&c.ValorOriginal, &c.ValorAtual, &c.Diferenca, &c.LimiteAta,
		&m.inativo, &m.repetido, &m.recadastrado, &m.valor, &m.depois,
		&m.outroNumero, &m.outroSlug, &m.conferencia, &m.regra, &c.TextoOmitido,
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
	c.Fora = m.motivo(c.OrgaoSlug, c.Tipo)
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
	if buscaBloqueada(r.Q) {
		return out, nil
	}
	onde, args := r.onde()
	conta := naSoma
	if r.Tipo == "ata" {
		conta = "not c.fl_inativo and not c.fl_valor_suspeito and not c.fl_depois_do_corte"
	}
	err = s.pool.QueryRow(ctx, fmt.Sprintf(`select
    count(*), count(*) filter (where %[1]s),
    coalesce(sum(coalesce(c.vl_original, c.vl_limite_ata)) filter (where %[1]s), 0)::float8,
    coalesce(sum(c.vl_diferenca) filter (where %[1]s), 0)::float8
from marts.mart_contrato as c where %[2]s`, conta, onde), args...).
		Scan(&out.Total.Registros, &out.Total.Contratos, &out.Total.Valor, &out.Total.Diferenca)
	if err != nil {
		return out, err
	}
	if out.Total.Registros > 0 {
		if out.Itens, err = s.contratos(ctx, onde, r.ordem(), contratosPorPagina, (pagina-1)*contratosPorPagina, args...); err != nil {
			return out, err
		}
	}
	if r.Ramo != "" {
		out.Ramo, err = s.resumoRamo(ctx, r, onde, args)
	}
	return out, err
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
	maior, err := s.contratos(ctx, ondeSoma, ordens["maior"], 1, 0, args...)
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
    select c.cod_fornecedor, count(*) as qt, sum(c.vl_original) as vl
    from marts.mart_contrato as c
    where %s and c.cod_fornecedor is not null
    group by c.cod_fornecedor
    order by sum(c.vl_original) desc nulls last, c.cod_fornecedor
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
    coalesce(novo.nu_contrato, ''), coalesce(novo.slug_contrato, '')
from marts.mart_contrato as c`+juntasContrato+`
left join marts.mart_contrato as novo
    on novo.cod_unidade_gestora = c.cod_unidade_gestora
    and novo.nu_contrato = c.nu_contrato_recente
    and novo.nu_contrato <> c.nu_contrato
where c.slug_orgao = $1 and c.slug_contrato = $2`, slugOrgao, slugContrato)
	if err != nil {
		return Ficha{}, err
	}
	return pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Ficha, error) {
		f := Ficha{Corte: corte}
		var novoNum, novoSlug string
		c, detalhe, err := lerContratoCom(row,
			&f.ObjetoCompleto, &f.Modalidade, &f.Regime, &f.Local, &f.Processo, &f.Edital, &f.Situacao, &f.Sistema,
			&f.Inicio, &f.Fim, &f.FimAtual, &novoNum, &novoSlug)
		if err != nil {
			return f, err
		}
		f.Contrato, f.DetalheOficial = c, detalhe
		f.PessoaFisica = c.Fornecedor == "Pessoa física"
		f.ObjetoCompleto = limparTexto(f.ObjetoCompleto)
		f.Local, f.Modalidade = limparTexto(f.Local), limparTexto(f.Modalidade)
		if novoNum != "" {
			f.Recente = &Motivo{
				Codigo: "recadastro", Texto: "O registro mais recente deste contrato é o " + novoNum,
				Numero: novoNum, Href: hrefContrato(c.OrgaoSlug, novoSlug),
			}
		}
		return f, nil
	})
}
