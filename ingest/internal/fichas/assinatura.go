package fichas

import (
	"slices"
	"strings"
	"time"
)

// Situações do cálculo do valor na assinatura.
const (
	Certo      = "certo"      // o original publicado já é o valor na assinatura
	Corrigir   = "corrigir"   // as duas contas fecham: vale o valor calculado, ou o do documento
	NaoFechou  = "nao_fechou" // nada é trocado
	JaCorreta  = "ja_corrigido"
	SemLeitura = "sem_ficha"
)

// Contas que explicam o original publicado (R3).
const (
	ContaTodasAteInclusao = "todas_ate_inclusao"
	ContaPositivas        = "positivas"
	ContaDocumento        = "documento"
)

// Motivos para não trocar o valor (R6).
const (
	MotivoSemAlteracoes = "ficha sem alterações listadas"
	MotivoParcela       = "alteração pode ser parcela já prevista"
	MotivoNaoCombina    = "atualizado não combina com as alterações"
	MotivoIncompleta    = "ficha incompleta"
	MotivoMarco         = "calculado maior que o original anterior"
	MotivoMudou         = "a ficha e a base trazem valores diferentes"
	MotivoOutraLeitura  = "diferente da conferência já aceita"
	MotivoDiverge       = "o contrato assinado traz outro valor"
	MotivoOutro         = "o original publicado não é explicado pelas alterações"
)

// Base é o que o site já tem do contrato.
type Base struct {
	Chave
	Original, Atual Centavos
	Situacao        string
	// Anterior é o original de um arquivo mais antigo, se houver. Serve só de teste.
	Anterior *Centavos
	// Aceito é o valor na assinatura de uma conferência já aceita, se houver.
	Aceito *Centavos
}

// Documento é o que se leu do contrato assinado: valor total e vigência.
type Documento struct {
	Valor       Centavos
	Inicio, Fim string
	Referencia  string
	// Leitura diz o que o documento resolve.
	Leitura string
}

// O que o documento resolve.
const (
	DocConfirma  = "confirma"  // traz o valor calculado
	DocValor     = "valor"     // traz o total de todo o período (escrito, ou parcela vezes a vigência), diferente do calculado
	DocPrazo     = "prazo"     // vigência de até 13 meses: não há parcela de outro ano prevista
	DocSoPrazo   = "so_prazo"  // vigência de vários anos, sem total legível: a ficha decide o valor
	DocDiverge   = "diverge"   // traz outro valor para o mesmo período
	DocDuvida    = "duvida"    // o calculado é só um ano de um contrato mais longo
	DocDesfeito  = "desfeito"  // a alteração em dúvida foi lançada errado e desfeita: conferido por uma pessoa
	DocConferido = "conferido" // decisão de uma pessoa, com o motivo na spec 058: vale se for igual ao calculado
)

// Resultado do cálculo de um contrato.
type Resultado struct {
	Situacao, Conta, Motivo string
	Assinatura              Centavos // só vale em Certo e Corrigir
	Calculado               Centavos // atualizado menos todas as alterações
	Alteracoes              Centavos // soma de todas
	AteInclusao, Positivas  Centavos // soma das feitas até a inclusão do cadastro, e só dos aumentos
	Suspeitas               []string // datas das alterações que podem ser parcela
	Descrita                bool     // toda suspeita vem com prorrogação na ficha
	PrazoConfirmado         bool
	FimNaAssinatura         string // vazio quando não confirmado
}

// Calcular aplica as duas contas da R3 e as regras de dúvida. Nenhuma outra data é
// tentada para a conta fechar.
func Calcular(f Ficha, b Base, doc *Documento) Resultado {
	var r Resultado
	if f.SemFicha {
		r.Situacao, r.Motivo = SemLeitura, MotivoIncompleta
		return r
	}
	var ateInclusao, positivas Centavos
	listadas := 0
	for _, a := range f.Alteracoes {
		if a.Situacao != "Aplicada" {
			continue
		}
		listadas++
		r.Alteracoes += a.Valor
		if a.Data != "" && a.Data <= f.Inclusao {
			ateInclusao += a.Valor
		}
		positivas += max(a.Valor, 0)
	}
	r.Calculado, r.AteInclusao, r.Positivas = f.Atual-r.Alteracoes, ateInclusao, positivas
	r.PrazoConfirmado, r.FimNaAssinatura = prazoNaAssinatura(f, doc)

	naoFechou := func(motivo string) Resultado {
		r.Situacao, r.Motivo, r.PrazoConfirmado, r.FimNaAssinatura = NaoFechou, motivo, false, ""
		return r
	}
	if f.Assinatura == "" || f.Inclusao == "" || f.Original == 0 {
		return naoFechou(MotivoIncompleta)
	}
	if f.Original != b.Original || f.Atual != b.Atual {
		return naoFechou(MotivoMudou)
	}
	if b.Aceito != nil {
		if *b.Aceito != r.Calculado {
			return naoFechou(MotivoOutraLeitura)
		}
		r.Situacao, r.Assinatura = JaCorreta, *b.Aceito
		return r
	}
	switch {
	case r.Calculado == f.Original:
		r.Situacao, r.Assinatura = Certo, f.Original
		return r
	case listadas == 0:
		return naoFechou(MotivoSemAlteracoes)
	case r.Calculado <= 0:
		return naoFechou(MotivoNaoCombina)
	case f.Original == r.Calculado+ateInclusao:
		r.Conta = ContaTodasAteInclusao
	case f.Original == r.Calculado+positivas:
		r.Conta = ContaPositivas
	default:
		return naoFechou(MotivoOutro)
	}
	if b.Anterior != nil && r.Calculado > *b.Anterior {
		return naoFechou(MotivoMarco)
	}

	r.Suspeitas, r.Descrita = suspeitas(f, r.Calculado)
	r.Situacao, r.Assinatura = Corrigir, r.Calculado
	leitura := ""
	if doc != nil {
		leitura = doc.Leitura
	}
	switch {
	case leitura == DocDuvida, leitura == DocConferido && doc.Valor != r.Calculado:
		return naoFechou(MotivoParcela)
	case leitura == DocDiverge:
		return naoFechou(MotivoDiverge)
	case leitura == DocValor && doc.Valor != r.Calculado:
		// O contrato já nasceu com o valor de vários anos.
		r.Conta, r.Assinatura = ContaDocumento, doc.Valor
		if doc.Valor == f.Original {
			r.Situacao = Certo
		}
	case (leitura == "" || leitura == DocSoPrazo) && len(r.Suspeitas) > 0 && !r.Descrita:
		return naoFechou(MotivoParcela)
	}
	return r
}

// suspeitas devolve as datas em que o que foi acrescentado pode ser parcela já prevista
// na assinatura (R5): os lançamentos da data, somados com sinal, passam de metade do
// calculado, sem limite máximo; ou o aumento se repete de um ano para outro com valor
// próximo e de ao menos um quarto do calculado. A vigência vai do início ao fim, e quem
// não passou de 13 meses não tem parcela de outro ano.
func suspeitas(f Ficha, calculado Centavos) (datas []string, descrita bool) {
	ini, err1 := time.Parse(time.DateOnly, f.Inicio)
	fim, err2 := time.Parse(time.DateOnly, max(f.Fim, f.FimAtual))
	if err1 == nil && err2 == nil && fim.Sub(ini).Hours()/24 <= 13*30.4375 {
		return nil, false
	}
	saldo, aumento := map[string]Centavos{}, map[string]Centavos{}
	for _, a := range f.Alteracoes {
		if a.Situacao == "Aplicada" {
			saldo[a.Data] += a.Valor
			aumento[a.Data] += max(a.Valor, 0)
		}
	}
	marcadas := map[string]bool{}
	for d, v := range saldo {
		if v*2 > calculado {
			marcadas[d] = true
		}
	}
	for d, v := range aumento {
		for outra, w := range aumento {
			if v*4 >= calculado && w*4 >= calculado && (proximo(v, w) || proximo(w, v)) && dias(d, outra) >= 300 {
				marcadas[d], marcadas[outra] = true, true
			}
		}
	}
	for d := range marcadas {
		datas = append(datas, d)
	}
	slices.Sort(datas)
	descrita = len(datas) > 0
	for _, d := range datas {
		descrita = descrita && slices.ContainsFunc(f.Alteracoes, func(a Alteracao) bool {
			return (a.Prorroga && a.Data == d) || (EhPrazo(a) && abs(dias(a.Data, d)) <= 31)
		})
	}
	return datas, descrita
}

// proximo diz se a está entre 80% e 125% de b.
func proximo(a, b Centavos) bool { return a*10 >= b*8 && a*100 <= b*125 }

// EhPrazo diz se a alteração mexe no prazo.
func EhPrazo(a Alteracao) bool { return strings.Contains(a.Item, "Prazo") }

func dias(de, ate string) int {
	a, err1 := time.Parse(time.DateOnly, de)
	b, err2 := time.Parse(time.DateOnly, ate)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(b.Sub(a).Hours() / 24)
}

func abs(n int) int { return max(n, -n) }

// prazoNaAssinatura confirma o fim: pelo documento, ou pelo fim publicado quando
// nenhuma alteração de prazo foi feita até a inclusão do cadastro. A ficha não diz
// quantos dias cada alteração acrescentou, e por isso não dá para voltar atrás nela.
func prazoNaAssinatura(f Ficha, doc *Documento) (bool, string) {
	if doc != nil && doc.Fim != "" {
		return true, doc.Fim
	}
	for _, a := range f.Alteracoes {
		if a.Situacao == "Aplicada" && (EhPrazo(a) || a.Prorroga) && a.Data <= f.Inclusao {
			return false, ""
		}
	}
	return f.Fim != "", f.Fim
}

// Prorrogado diz se a ficha traz alteração de prazo ou descrita como prorrogação.
func Prorrogado(f Ficha) bool {
	return slices.ContainsFunc(f.Alteracoes, func(a Alteracao) bool {
		return a.Situacao == "Aplicada" && (a.Prorroga || EhPrazo(a))
	})
}
