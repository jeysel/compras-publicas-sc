package fichas

import (
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// Conferido junta a ficha, a base e o resultado de um contrato.
type Conferido struct {
	Ficha
	Publicado  Base
	Resultado  Resultado
	Tipo       string // tipo da conferência já aceita em stg_conferencia_registro
	Grupo      string
	NaSoma     bool
	Referencia string
	Leitura    string // o que o documento resolveu
}

// LerBase lê o CSV exportado do banco: chave, valores publicados, situação, conferência
// já aceita (tipo e valor), original anterior, se conta na soma e grupo de leitura.
func LerBase(caminho string) (map[Chave]Conferido, error) {
	linhas, err := lerCSV(caminho, 11)
	if err != nil {
		return nil, err
	}
	out := map[Chave]Conferido{}
	for i, x := range linhas {
		c := Conferido{Tipo: x[6], NaSoma: x[9] == "t", Grupo: x[10]}
		c.Publicado = Base{Chave: Chave{x[0], x[1], x[2]}, Situacao: x[5]}
		var e [4]error
		c.Publicado.Original, e[0] = LerCentavos(x[3])
		c.Publicado.Atual, e[1] = LerCentavos(x[4])
		if strings.HasPrefix(x[6], "assinatura") {
			var v Centavos
			v, e[2] = LerCentavos(x[7])
			c.Publicado.Aceito = &v
		}
		if x[8] != "" {
			var v Centavos
			v, e[3] = LerCentavos(x[8])
			c.Publicado.Anterior = &v
		}
		if err := cmp.Or(e[0], e[1], e[2], e[3]); err != nil {
			return nil, fmt.Errorf("base: linha %d: %w", i+1, err)
		}
		out[c.Publicado.Chave] = c
	}
	return out, nil
}

// LerDocumentos lê o que foi conferido nos contratos assinados: chave, valor total,
// início, fim, referência e o que o documento resolve (DocConfirma e seguintes).
func LerDocumentos(caminho string) (map[Chave]Documento, error) {
	linhas, err := lerCSV(caminho, 8)
	if err != nil {
		return nil, err
	}
	out := map[Chave]Documento{}
	for i, x := range linhas {
		v, err := LerCentavos(x[3])
		k := Chave{x[0], x[1], x[2]}
		_, repetido := out[k]
		conhecida := slices.Contains([]string{DocConfirma, DocValor, DocPrazo, DocSoPrazo, DocDiverge, DocDuvida, DocDesfeito, DocConferido}, x[7])
		if err != nil || repetido || !conhecida || (x[7] == DocValor && v <= 0) {
			return nil, fmt.Errorf("documentos: linha %d fora do formato ou repetida", i+1)
		}
		out[k] = Documento{Valor: v, Inicio: x[4], Fim: x[5], Referencia: x[6], Leitura: x[7]}
	}
	return out, nil
}

func lerCSV(caminho string, colunas int) ([][]string, error) {
	arq, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer arq.Close()
	r := csv.NewReader(arq)
	r.FieldsPerRecord = colunas
	linhas, err := r.ReadAll()
	if err == nil && len(linhas) > 0 && linhas[0][0] == "cod_unidade_gestora" {
		linhas = linhas[1:]
	}
	return linhas, err
}

// Conferir calcula todas as fichas que estão na base. A última leitura de cada contrato
// é a que vale.
func Conferir(fichas []Ficha, base map[Chave]Conferido, docs map[Chave]Documento) []Conferido {
	ultima := map[Chave]Ficha{}
	for _, f := range fichas {
		ultima[f.Chave] = f
	}
	var out []Conferido
	for k, f := range ultima {
		c, ok := base[k]
		if !ok {
			continue
		}
		c.Ficha = f
		var doc *Documento
		if d, ok := docs[k]; ok {
			doc, c.Referencia, c.Leitura = &d, d.Referencia, d.Leitura
		}
		c.Resultado = Calcular(f, c.Publicado, doc)
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b Conferido) int {
		return cmp.Or(cmp.Compare(a.Ficha.Numero, b.Ficha.Numero), cmp.Compare(a.UG(), b.UG()))
	})
	return out
}

// UG é a unidade gestora do contrato.
func (c Conferido) UG() string { return c.Ficha.UnidadeGestora }

// tipoNoModelo diz o que a linha do modelo faz: corrige o valor, avisa que o original já
// inclui alterações, informa prazo e prorrogação, ou guarda só as alterações quando o
// original publicado já é o valor na assinatura (spec 060). Vazio: nada a guardar.
func (c Conferido) tipoNoModelo() string {
	switch {
	case c.Resultado.Situacao == Corrigir || c.Resultado.Situacao == JaCorreta:
		return "assinatura"
	case c.Resultado.Situacao == NaoFechou && c.Resultado.Calculado != c.Ficha.Original:
		return "original_alterado"
	case !c.Resultado.PrazoConfirmado, c.Resultado.FimNaAssinatura != c.Ficha.Fim, Prorrogado(c.Ficha) && c.FimAtual <= c.Ficha.Fim:
		return "prazo"
	case c.Resultado.Situacao == Certo && c.Resultado.Conta != ContaDocumento && listaDeAlteracoes(c.Ficha) != "":
		return "alteracoes"
	}
	return ""
}

const cabecalhoDoModelo = `{{ config(materialized='table') }}

-- ─────────────────────────────────────────────────────────────────────────────
-- stg_ficha_assinatura.sql
-- Arquivo gerado por ` + "`ingest gerar-assinatura`" + `: não editar à mão (spec 058).
-- O que a ficha oficial mostrou nos contratos lidos. É modelo, e não seed, porque
-- ` + "`dbt seed`" + ` nunca roda em base real.
--   assinatura         o original publicado já inclui alterações: vale vl_assinatura
--   original_alterado  o original publicado não é o da assinatura, mas não dá para trocar
--   prazo              só informa o prazo na assinatura e se houve prorrogação
--   alteracoes         o original publicado é o da assinatura; guarda só as alterações (spec 060)
-- conta: todas_ate_inclusao, positivas ou documento (o valor é o do contrato assinado).
-- dt_fim_assinatura nula: o prazo na assinatura não foi confirmado.
-- alteracoes: data;tipo;item;valor, separadas por "|". Só as que mudam valor ou prazo.
-- ─────────────────────────────────────────────────────────────────────────────

select
    cod_unidade_gestora::varchar as cod_unidade_gestora,
    cod_gestao::varchar as cod_gestao,
    nu_contrato::varchar as nu_contrato,
    tipo::text as tipo,
    vl_original::numeric(18, 2) as vl_original_conferido,
    vl_atual::numeric(18, 2) as vl_atual_conferido,
    ds_situacao::text as ds_situacao_conferida,
    dt_assinatura::date as dt_assinatura_conferida,
    vl_assinatura::numeric(18, 2) as vl_assinatura,
    conta::text as conta,
    dt_fim_assinatura::date as dt_fim_assinatura,
    fl_prorrogado::boolean as fl_prorrogado,
    documento::text as documento,
    dt_leitura::date as dt_leitura,
    alteracoes::text as alteracoes
from (
    values
`

const rodapeDoModelo = `
) as fichas (
    cod_unidade_gestora, cod_gestao, nu_contrato, tipo, vl_original, vl_atual, ds_situacao, dt_assinatura,
    vl_assinatura, conta, dt_fim_assinatura, fl_prorrogado, documento, dt_leitura, alteracoes
)
`

// EscreverModelo grava o modelo do dbt, uma linha por contrato.
func EscreverModelo(w io.Writer, conferidos []Conferido) (int, error) {
	var linhas []string
	for _, c := range conferidos {
		tipo := c.tipoNoModelo()
		if tipo == "" {
			continue
		}
		valor, conta, alteracoes := "null", "null", "null"
		if tipo == "assinatura" {
			valor = c.Resultado.Assinatura.String()
			alteracoes = aspas(listaDeAlteracoes(c.Ficha))
			if c.Resultado.Conta != "" {
				conta = aspas(c.Resultado.Conta)
			}
		} else if c.Resultado.Situacao == Certo && c.Resultado.Conta != ContaDocumento {
			alteracoes = aspas(listaDeAlteracoes(c.Ficha))
		}
		fim, prorrogado := aspas(c.Resultado.FimNaAssinatura), fmt.Sprint(Prorrogado(c.Ficha))
		if tipo == "alteracoes" {
			fim, prorrogado = "null", "false"
		}
		linhas = append(linhas, "    ("+strings.Join([]string{
			aspas(c.Ficha.UnidadeGestora), aspas(c.Ficha.Gestao), aspas(c.Ficha.Numero), aspas(tipo),
			c.Ficha.Original.String(), c.Ficha.Atual.String(), aspas(c.Ficha.Situacao), aspas(c.Ficha.Assinatura),
			valor, conta, fim, prorrogado, aspas(c.Referencia), aspas(c.Lida), alteracoes,
		}, ", ")+")")
	}
	_, err := io.WriteString(w, cabecalhoDoModelo+strings.Join(linhas, ",\n")+rodapeDoModelo)
	return len(linhas), err
}

// aspas escreve o texto como literal SQL. Vazio vira null. As chaves saem porque o dbt
// as leria como código.
func aspas(s string) string {
	if s == "" {
		return "null"
	}
	return "'" + strings.NewReplacer("'", "''", "{", "(", "}", ")").Replace(s) + "'"
}

func listaDeAlteracoes(f Ficha) string {
	ordenadas := slices.Clone(f.Alteracoes)
	slices.SortStableFunc(ordenadas, func(a, b Alteracao) int { return cmp.Compare(a.Data, b.Data) })
	var out []string
	for _, a := range ordenadas {
		if a.Situacao == "Aplicada" && (a.Valor != 0 || EhPrazo(a)) {
			out = append(out, strings.Join([]string{a.Data, a.Tipo, a.Item, a.Valor.String()}, ";"))
		}
	}
	return strings.Join(out, "|")
}

// EscreverRelatorio grava o CSV de todas as fichas, sem dado pessoal.
func EscreverRelatorio(w io.Writer, conferidos []Conferido) error {
	out := csv.NewWriter(w)
	_ = out.Write([]string{
		"cod_unidade_gestora", "cod_gestao", "nu_contrato", "grupo", "conta_na_soma", "resultado", "conta", "motivo",
		"original_publicado", "atualizado", "soma_das_alteracoes", "atualizado_menos_alteracoes", "valor_na_assinatura",
		"original_em_marco", "dt_assinatura", "dt_inclusao", "dt_inicio", "fim_original_publicado", "fim_na_assinatura",
		"prazo_confirmado", "alteracoes_que_podem_ser_parcela", "prorrogacao_descrita", "documento", "leitura_do_documento", "conferencia_ja_aceita", "dt_leitura",
		"soma_ate_a_inclusao", "soma_das_positivas", "alteracoes",
	})
	for _, c := range conferidos {
		valor, anterior := "", ""
		if c.Resultado.Situacao != NaoFechou && c.Resultado.Situacao != SemLeitura {
			valor = c.Resultado.Assinatura.String()
		}
		if c.Publicado.Anterior != nil {
			anterior = c.Publicado.Anterior.String()
		}
		_ = out.Write([]string{
			c.Ficha.UnidadeGestora, c.Ficha.Gestao, c.Ficha.Numero, c.Grupo, simNao(c.NaSoma), c.Resultado.Situacao, c.Resultado.Conta, c.Resultado.Motivo,
			c.Ficha.Original.String(), c.Ficha.Atual.String(), c.Resultado.Alteracoes.String(), c.Resultado.Calculado.String(), valor,
			anterior, c.Ficha.Assinatura, c.Inclusao, c.Inicio, c.Ficha.Fim, c.Resultado.FimNaAssinatura,
			simNao(c.Resultado.PrazoConfirmado), strings.Join(c.Resultado.Suspeitas, " "), simNao(c.Resultado.Descrita), c.Referencia, c.Leitura, c.Tipo, c.Lida,
			c.Resultado.AteInclusao.String(), c.Resultado.Positivas.String(), listaDeAlteracoes(c.Ficha),
		})
	}
	out.Flush()
	return out.Error()
}

func simNao(b bool) string {
	if b {
		return "sim"
	}
	return "não"
}
