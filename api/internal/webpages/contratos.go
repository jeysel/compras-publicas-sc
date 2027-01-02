package webpages

import (
	"fmt"
	"strings"

	"github.com/jeysel/compras-publicas-sc/api/internal/site"
)

// colunas diz o que a tabela de contratos mostra: o que já é o assunto da página fica de fora.
type colunas int

const (
	comOrgao      colunas = iota // página da empresa
	comFornecedor                // página do órgão
	comOsDois                    // página do ramo
)

type tabelaContratos struct {
	Legenda       string
	Aviso         string // por que há contrato ainda fora da soma
	ComFornecedor bool
	Linhas        []linhaContrato
}

type linhaContrato struct {
	Href, Titulo, Numero, Orgao, OrgaoHref, Fornecedor, FornecedorHref string
	Assinatura, NoCelular, Valor, NaSoma                               string
	AindaFora                                                          bool
	Motivo                                                             *motivoFora
}

type motivoFora struct{ Texto, Href, Numero, Detalhe, Fonte string }

// legendaDosRecentes só fala em "por último" quando a lista não traz todos.
func legendaDosRecentes(n int, cortada bool) string {
	switch {
	case cortada:
		return fmt.Sprintf("Os %d contratos assinados por último", n)
	case n == 1:
		return "1 contrato"
	}
	return fmt.Sprintf("Os %d contratos, do mais recente ao mais antigo", n)
}

func montarContratos(legenda string, itens []site.Contrato, c site.Corte, mostra colunas) *tabelaContratos {
	if len(itens) == 0 {
		return nil
	}
	t := &tabelaContratos{Legenda: legenda, ComFornecedor: mostra != comOrgao}
	for _, i := range itens {
		l := linhaContrato{
			Href: i.Href, Titulo: i.Objeto, Numero: i.Numero,
			Assinatura: data(i.Assinatura), Valor: dinheiro(i.Assinado),
		}
		l.NoCelular = l.Assinatura
		if mostra != comFornecedor {
			l.Orgao, l.OrgaoHref = i.Orgao, "/orgaos/"+i.OrgaoSlug
		}
		if mostra != comOrgao {
			l.Fornecedor, l.FornecedorHref = i.Fornecedor, hrefFornecedor(i.RaizCNPJ)
			l.NoCelular = i.Fornecedor + ", " + l.Assinatura
		}
		if l.Titulo == "" {
			l.Titulo = i.Numero
		}
		if i.Tipo == "ata" {
			l.Valor = dinheiro(i.LimiteAta)
		}
		if i.Fora == nil && i.ValorNaSoma != nil && (i.Assinado == nil || *i.ValorNaSoma != *i.Assinado) {
			l.NaSoma = "na soma, " + reais(*i.ValorNaSoma)
		}
		if i.Fora != nil && i.Fora.Codigo == "depois_do_corte" {
			l.AindaFora = true
			t.Aviso = avisoDepoisDoCorte(c)
		} else {
			l.Motivo = montarMotivo(i)
		}
		t.Linhas = append(t.Linhas, l)
	}
	return t
}

func avisoDepoisDoCorte(c site.Corte) string {
	ate := data(c.Data)
	if duasDatas(c) {
		ate = data(c.Sigef) + " em bens e serviços e até " + data(c.Sicop) + " em obras"
	}
	return "Contratos assinados depois da data dos dados do seu sistema ainda não entram na soma. Os dados vão até " + ate + "."
}

func montarMotivo(c site.Contrato) *motivoFora {
	f := c.Fora
	if f == nil || f.Codigo == "ata" {
		return nil
	}
	m := &motivoFora{Texto: f.Texto}
	if f.Href != "" && f.Numero != "" {
		m.Texto, m.Href, m.Numero = strings.Replace(f.Texto, f.Numero, "", 1), f.Href, f.Numero
	}
	if f.Codigo == "em_conferencia" {
		m.Fonte = c.LinkOficial
		if f.Detalhe != "" {
			m.Detalhe = ": " + minuscula(strings.TrimSuffix(f.Detalhe, ".")) + "."
		}
	}
	return m
}
