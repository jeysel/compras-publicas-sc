// Package site entrega os dados das páginas do site (spec 052), lendo só as
// tabelas da spec 051. Dinheiro sai como número, em reais.
package site

import "time"

// Corte diz até que dia os números valem, por sistema de origem.
type Corte struct {
	Ano           int    `json:"ano"`
	Data          string `json:"data" doc:"Menor das duas datas de carga (AAAA-MM-DD)"`
	Sigef         string `json:"sigef" doc:"Data da carga de bens e serviços"`
	Sicop         string `json:"sicop" doc:"Data da carga de obras"`
	Limite        string `json:"data_ano_anterior" doc:"Mesmo dia, no ano anterior"`
	Texto         string `json:"texto" doc:"As datas dos dados em uma frase, como o site mostra"`
	SistemaSemAno string `json:"sistema_sem_ano,omitempty" doc:"Sistema que ainda não tem dados do ano do corte (obras ou bens_e_servicos, R51)"`
}

// texto diz até quando vão os dados. Com cargas em dias diferentes, mostra as
// duas datas, já que cada sistema conta até a própria data (spec 057, R49).
func (c Corte) texto() string {
	if c.Sigef == "" || c.Sicop == "" || c.Sigef == c.Sicop {
		return "Dados até " + dataBR(c.Data) + "."
	}
	return "Bens e serviços até " + dataBR(c.Sigef) + ". Obras até " + dataBR(c.Sicop) + ". Cada sistema conta até a própria data."
}

// sufixo põe as datas dos dados no nome dos CSVs, com a de cada sistema quando
// são diferentes.
func (c Corte) sufixo() string {
	if c.Sigef == "" || c.Sicop == "" || c.Sigef == c.Sicop {
		return "dados-ate-" + c.Data
	}
	return "bens-ate-" + c.Sigef + "_obras-ate-" + c.Sicop
}

// dataBR troca AAAA-MM-DD por DD/MM/AAAA.
func dataBR(iso string) string {
	t, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return iso
	}
	return t.Format("02/01/2006")
}

type Periodo struct {
	Contratos         int64   `json:"contratos"`
	Valor             float64 `json:"valor"`
	ContratosAnterior int64   `json:"contratos_anterior"`
	ValorAnterior     float64 `json:"valor_anterior"`
}

type Faixa struct {
	Chave     string  `json:"chave"`
	Contratos int64   `json:"contratos"`
	Valor     float64 `json:"valor"`
}

type Bloco struct {
	Fornecedor string  `json:"fornecedor"`
	Curto      string  `json:"curto"`
	Objeto     string  `json:"objeto"`
	Orgao      string  `json:"orgao"`
	Numero     string  `json:"numero"`
	Valor      float64 `json:"valor"`
	Obra       bool    `json:"obra"`
	Href       string  `json:"href"`
}

type Destaque struct {
	Tipo        string  `json:"tipo" enum:"maior_contrato,maior_fornecedor,maior_aumento"`
	Valor       float64 `json:"valor"`
	Nome        string  `json:"nome"`
	Href        string  `json:"href"`
	Texto       string  `json:"texto"`
	Fonte       string  `json:"fonte"`
	URLFonte    string  `json:"url_fonte,omitempty"`
	ConferidoEm string  `json:"conferido_em"`
}

type Ano struct {
	Ano        int     `json:"ano"`
	Bens       float64 `json:"bens_e_servicos"`
	Obras      float64 `json:"obras"`
	Contratos  int64   `json:"contratos"`
	Incompleto bool    `json:"incompleto"`
}

// AnoGrupo junta contratado e pago dos mesmos contratos.
type AnoGrupo struct {
	Grupo        string   `json:"grupo" enum:"bens_e_servicos,obras,total"`
	Contratos    int64    `json:"contratos"`
	Contratado   float64  `json:"contratado"`
	ComPagamento *int64   `json:"com_pagamento" doc:"Contratos com pagamento encontrado"`
	Pago         *float64 `json:"pago" doc:"Pago até pago_ate, em qualquer ano. Não compare a parte paga de um ano com a de outro"`
}

// ParcelaDistribuicao é uma linha da tabela de distribuição por ano do prazo na página do ano (spec 065).
type ParcelaDistribuicao struct {
	Chave     string  `json:"chave" doc:"Ano (AAAA), 'anteriores' ou 'futuro' (6º ano em diante)"`
	Rotulo    string  `json:"rotulo"`
	Contratos int64   `json:"contratos"`
	Valor     float64 `json:"valor"`
}

// SemDivisaoMotivo agrupa contratos de bens e serviços do ano sem divisão por motivo (spec 065).
type SemDivisaoMotivo struct {
	Motivo    string  `json:"motivo"`
	Contratos int64   `json:"contratos"`
	Valor     float64 `json:"valor"`
}

// DistribuicaoPrazo mostra para quais anos vale o valor de bens e serviços assinado no ano (spec 065).
type DistribuicaoPrazo struct {
	TotalDividido      float64               `json:"total_dividido"`
	ContratosDivididos int64                 `json:"contratos_divididos"`
	ValorAnosSeguintes float64               `json:"valor_anos_seguintes" doc:"Parte do total dividido que vale para o ano seguinte em diante"`
	Linhas             []ParcelaDistribuicao `json:"linhas" nullable:"false"`
	SemDivisao         []SemDivisaoMotivo    `json:"sem_divisao" nullable:"false"`
	TotalSemDivisao    float64               `json:"total_sem_divisao"`
	ContratosSemDiv    int64                 `json:"contratos_sem_divisao"`
}

type AnoResumo struct {
	Corte           Corte              `json:"corte"`
	Ano             int                `json:"ano"`
	Anos            []int              `json:"anos" nullable:"false"`
	PagoAte         string             `json:"pago_ate,omitempty" doc:"Vazio enquanto não houver pagamentos carregados para o ano"`
	ObrasForaDaBase bool               `json:"obras_fora_da_base" doc:"Há pagamentos de obras que ainda não estão na base de contratos"`
	Grupos          []AnoGrupo         `json:"grupos" nullable:"false"`
	Comparacao      *ComparacaoAno     `json:"comparacao,omitempty"`
	Formas          []FormaValor       `json:"formas_contratacao" nullable:"false"`
	Distribuicao    *DistribuicaoPrazo `json:"distribuicao_prazo,omitempty" doc:"Para quais anos vale o valor de bens e serviços assinado neste ano"`
	Orgaos          []OrgaoValor       `json:"principais_orgaos" nullable:"false" doc:"Os 3 de maior valor no ano"`
	Fornecedores    []FornecedorValor  `json:"principais_fornecedores" nullable:"false" doc:"As 3 empresas de maior valor no ano. Pessoas físicas não aparecem"`
	Ramos           []RamoValor        `json:"principais_ramos" nullable:"false" doc:"Os 3 de maior valor no ano"`
}

type OrgaoHome struct {
	Nome            string  `json:"nome"`
	Curto           string  `json:"curto"`
	Frase           string  `json:"frase" doc:"Nome com artigo; vazio quando o artigo não é certo"`
	Slug            string  `json:"slug"`
	Contratos       int64   `json:"contratos"`
	Valor           float64 `json:"valor"`
	ValorAnterior   float64 `json:"valor_anterior"`
	PosicaoAnterior int     `json:"posicao_anterior" doc:"Posição no mesmo período do ano anterior; 0 se não contratou"`
}

type Home struct {
	Corte      Corte       `json:"corte"`
	Total      Periodo     `json:"total"`
	Mediana    float64     `json:"mediana"`
	Obras      Periodo     `json:"obras"`
	Faixas     []Faixa     `json:"faixas" nullable:"false"`
	Grandes    []Bloco     `json:"grandes" nullable:"false"`
	Destaques  []Destaque  `json:"destaques" nullable:"false"`
	Anos       []Ano       `json:"anos" nullable:"false"`
	Orgaos     []OrgaoHome `json:"orgaos" nullable:"false"`
	PrazoLongo float64     `json:"valor_prazo_longo" doc:"Parte do total que vem de bens e serviços assinados por mais de 13 meses, com prazo confirmado"`
}

// Motivo explica, em uma frase, por que um registro não entra nas somas.
type Motivo struct {
	Codigo  string `json:"codigo" enum:"inativo,repetido,em_dobro,mudou_unidade,outro_numero,em_conferencia,teste,em_edicao,sem_execucao,ata,depois_do_corte"`
	Texto   string `json:"texto"`
	Detalhe string `json:"detalhe,omitempty"`
	Numero  string `json:"numero,omitempty" doc:"Outro registro do mesmo contrato"`
	Href    string `json:"href,omitempty"`
}

// OrigemUnidade aponta o registro da unidade gestora anterior quando o contrato mudou de unidade (spec 062).
type OrigemUnidade struct {
	Numero string `json:"numero"`
	Orgao  string `json:"orgao"`
	Href   string `json:"href"`
}

type Contrato struct {
	Href          string   `json:"href"`
	Numero        string   `json:"numero"`
	Objeto        string   `json:"objeto"`
	Orgao         string   `json:"orgao"`
	OrgaoSlug     string   `json:"orgao_slug"`
	Fornecedor    string   `json:"fornecedor"`
	RaizCNPJ      string   `json:"raiz_cnpj,omitempty"`
	Ramo          string   `json:"ramo"`
	RamoSlug      string   `json:"ramo_slug"`
	Tipo          string   `json:"tipo" enum:"contrato,autorizacao,obra,ata"`
	Assinatura    string   `json:"assinatura"`
	ValorOriginal *float64 `json:"valor_original" doc:"Como a fonte publica"`
	ValorAtual    *float64 `json:"valor_atual" doc:"Valor atualizado: depois de prorrogações, reajustes, acréscimos e reduções"`
	ValorNaSoma   *float64 `json:"valor_na_soma" doc:"O que o registro soma quando conta. Difere do original quando o contrato continuou em outro número, quando o original publicado já inclui alterações ou quando ele não serve"`
	OrigemValor   string   `json:"origem_valor" enum:"original,final,empenhado,assinatura" doc:"De onde vem valor_na_soma"`
	Diferenca     *float64 `json:"diferenca" doc:"Valor atualizado menos o valor na assinatura"`
	LimiteAta     *float64 `json:"limite_ata"`
	Fora          *Motivo  `json:"fora_das_somas,omitempty"`
	LinkOficial   string   `json:"link_oficial"`
	TextoOmitido  bool     `json:"texto_omitido" doc:"O contrato trata de uma pessoa determinada: o texto da fonte não é mostrado"`
	Assinado      *float64 `json:"valor_na_assinatura" doc:"O conferido na ficha oficial ou, sem conferência, o original publicado"`
	Prorrogado    bool     `json:"prorrogado"`
	FimEfetivo    string   `json:"fim_efetivo,omitempty" doc:"Data de fim atual com prorrogações, ou data de fim publicada"`
	Pago          *float64 `json:"valor_pago,omitempty" doc:"Total pago encontrado para o contrato"`
}

// RegistroDoContrato é outro número do mesmo contrato: renovação, aditivo, lote ou unidade.
type RegistroDoContrato struct {
	Numero        string   `json:"numero"`
	Href          string   `json:"href"`
	Assinatura    string   `json:"assinatura"`
	Inicio        string   `json:"inicio"`
	Fim           string   `json:"fim"`
	ValorOriginal *float64 `json:"valor_original"`
	ValorAtual    *float64 `json:"valor_atual"`
	ValorNaSoma   *float64 `json:"valor_na_soma" doc:"Nulo quando o registro não conta"`
	Assinado      *float64 `json:"valor_na_assinatura"`
}

// Leitura é o que alguém leu na ficha oficial do contrato, com fonte e data.
type Leitura struct {
	Tipo  string `json:"tipo" enum:"empenhado,em_dobro,original,original_sem_final,final,alteracao_unica,assinatura,assinatura_sem_final,original_alterado"`
	Texto string `json:"texto"`
	Fonte string `json:"fonte"`
	Data  string `json:"data"`
}

// ExecucaoAno é o que foi empenhado e pago em um ano. O empenhado vale só para o
// ano: a soma dos anos não é uma medida do contrato e não sai daqui.
type ExecucaoAno struct {
	Ano       int      `json:"ano"`
	Empenhado *float64 `json:"empenhado_no_ano" doc:"Não some os anos: o que não foi usado em um pode ser empenhado de novo no seguinte. Nulo quando os empenhos do ano não estão todos carregados"`
	Pago      float64  `json:"pago_no_ano"`
}

// Execucao é o empenhado e o pago de um contrato (spec 055).
type Execucao struct {
	Desde    string        `json:"desde" doc:"Primeiro dia coberto pelos pagamentos"`
	Ate      string        `json:"ate" doc:"Até que dia vale o pago"`
	Completa bool          `json:"completa" doc:"Falso quando o contrato é anterior aos dados: o pago é só o do período"`
	Pago     *float64      `json:"pago" doc:"Nulo quando nenhum pagamento foi encontrado no período"`
	OutraUG  float64       `json:"pago_por_outra_unidade" doc:"Parte de pago que saiu por outra unidade gestora"`
	Anos     []ExecucaoAno `json:"anos" nullable:"false"`
}

// ParcelaAno é a parte estimada do valor na assinatura que cabe a um ano do prazo (spec 065).
type ParcelaAno struct {
	Ano     int     `json:"ano"`
	Parcela float64 `json:"parcela"`
}

// Classificacao é o código que o órgão escolheu ao cadastrar o contrato (spec 056).
type Classificacao struct {
	Codigo string `json:"codigo"`
	Nome   string `json:"nome" doc:"Como na fonte. Vazio quando o código ainda não está na tabela do site"`
}

type Ficha struct {
	Contrato
	RamoOrigem                string               `json:"ramo_origem" enum:"oficial,oficial_e_texto,texto,obra" doc:"O que definiu o ramo: a classificação oficial, ela e o texto do contrato, só o texto, ou o sistema de obras"`
	Classificacao             *Classificacao       `json:"classificacao,omitempty" doc:"Classificação oficial, escolhida pelo órgão. Ausente quando não foi lida"`
	Execucao                  *Execucao            `json:"execucao,omitempty" doc:"Ausente enquanto não houver pagamentos carregados"`
	ObjetoCompleto            string               `json:"objeto_completo"`
	Modalidade                string               `json:"modalidade"`
	Regime                    string               `json:"regime_execucao"`
	Local                     string               `json:"local_execucao"`
	Processo                  string               `json:"processo"`
	Edital                    string               `json:"edital"`
	Situacao                  string               `json:"situacao"`
	Sistema                   string               `json:"sistema" enum:"SIGEF,SICOP"`
	Inicio                    string               `json:"inicio"`
	Fim                       string               `json:"fim"`
	FimAtual                  string               `json:"fim_atual"`
	PessoaFisica              bool                 `json:"pessoa_fisica"`
	Registros                 []RegistroDoContrato `json:"outros_registros" nullable:"false" doc:"Outros números do mesmo contrato"`
	Leitura                   *Leitura             `json:"leitura,omitempty"`
	DetalheOficial            bool                 `json:"detalhe_oficial" doc:"Falso quando o link leva à consulta geral do portal"`
	Corte                     Corte                `json:"corte"`
	FimAssinatura             string               `json:"fim_na_assinatura" doc:"Fim da vigência na assinatura. Vazio quando não foi confirmado: o fim publicado pode já incluir prorrogações"`
	Equivalente               *float64             `json:"equivalente_12_meses,omitempty" doc:"Conta do site, só em bens e serviços com prazo confirmado acima de 13 meses: valor na assinatura ÷ meses × 12"`
	NovaLei                   bool                 `json:"nova_lei" doc:"Bens e serviços pela Lei 14.133, com mais de 13 meses na assinatura"`
	Conta                     *ContaAssinatura     `json:"conta_da_assinatura,omitempty" doc:"Só quando o original publicado já inclui alterações e a conta da ficha oficial fecha"`
	Alteracoes                *AlteracoesFicha     `json:"alteracoes_da_ficha,omitempty" doc:"Alterações da ficha oficial quando o original publicado é o valor na assinatura e a conta fecha"`
	OrigemUnidade             *OrigemUnidade       `json:"origem_unidade,omitempty" doc:"Registro anterior quando o contrato acompanhou a mudança de unidade gestora do órgão"`
	AvisoPagamento            string               `json:"aviso_pagamento,omitempty" doc:"Aviso neutro quando a unidade publicou quase todos os pagamentos de anos anteriores sem número de contrato"`
	AvisoCadastroTardio       string               `json:"aviso_cadastro_tardio,omitempty" doc:"Aviso neutro quando o contrato entrou na base muito tempo depois da assinatura e não há documento que confirme o valor original"`
	OrigemValorCadeia         string               `json:"origem_valor_cadeia,omitempty" enum:"primeiro_cadastro,maior_cadastro,renovacao_periodo_novo" doc:"Indica quando o valor na assinatura vem do primeiro cadastro, do maior cadastro da cadeia ou só do período novo de uma renovação"`
	DiferencaOmitidaCadastros bool                 `json:"diferenca_omitida_cadastros,omitempty" doc:"Verdadeiro quando o contrato reúne cadastros anteriores e o valor atualizado não cobre o mesmo período da assinatura"`
	Recadastrado              bool                 `json:"recadastrado,omitempty" doc:"Verdadeiro quando o contrato foi recadastrado com outro número na mesma unidade gestora e conta pelo primeiro cadastro"`
	InicioPeriodoNovo         string               `json:"inicio_periodo_novo,omitempty" doc:"Início do período novo quando a renovação foi cadastrada com o valor de todo o contrato"`
	FimPeriodoNovo            string               `json:"fim_periodo_novo,omitempty" doc:"Fim do período novo quando a renovação foi cadastrada com o valor de todo o contrato"`
	Parcelas                  []ParcelaAno         `json:"parcelas_por_ano,omitempty" doc:"Valor na assinatura dividido pelos dias do prazo, só para bens e serviços com prazo confirmado acima de 13 meses e até 10 anos e 1 mês"`
	PrazoAcimaLimite          bool                 `json:"prazo_acima_limite,omitempty" doc:"Verdadeiro quando o prazo na assinatura passa de 10 anos e 1 mês e o valor não é dividido por ano"`
}

type TotalLista struct {
	Registros int64   `json:"registros"`
	Contratos int64   `json:"contratos" doc:"Registros que entram na soma"`
	Fora      int64   `json:"fora_da_soma" doc:"Registros da aba fora-da-soma"`
	Valor     float64 `json:"valor" doc:"Soma do valor que conta, ou do limite das atas"`
	Diferenca float64 `json:"diferenca"`
}

type FornecedorValor struct {
	Nome      string  `json:"nome"`
	RaizCNPJ  string  `json:"raiz_cnpj,omitempty"`
	Contratos int64   `json:"contratos"`
	Valor     float64 `json:"valor"`
}

type RamoResumo struct {
	Nome         string            `json:"nome"`
	Maior        *Contrato         `json:"maior_contrato,omitempty"`
	Fornecedores []FornecedorValor `json:"fornecedores" nullable:"false"`
}

type ListaContratos struct {
	Corte     Corte       `json:"corte"`
	Total     TotalLista  `json:"total"`
	Pagina    int         `json:"pagina"`
	PorPagina int         `json:"por_pagina"`
	Empresa   string      `json:"empresa,omitempty" doc:"Com o filtro fornecedor, o nome da empresa, como na página dela"`
	Ramo      *RamoResumo `json:"ramo,omitempty"`
	Motivos   []RegraFora `json:"motivos,omitempty" doc:"Na aba fora-da-soma, quantos registros há por motivo com os outros filtros"`
	Itens     []Contrato  `json:"itens" nullable:"false"`
}

type Opcao struct {
	Valor string `json:"valor"`
	Nome  string `json:"nome"`
}

type Filtros struct {
	Ramos  []Opcao `json:"ramos" nullable:"false"`
	Orgaos []Opcao `json:"orgaos" nullable:"false"`
	Anos   []int   `json:"anos" nullable:"false"`
	Formas []Opcao `json:"formas" nullable:"false"`
}

type OrgaoLinha struct {
	Nome       string   `json:"nome"`
	Sigla      string   `json:"sigla"`
	Slug       string   `json:"slug"`
	Frase      string   `json:"frase"`
	Ativo      bool     `json:"ativo"`
	Ultimo     string   `json:"ultimo_contrato"`
	Contratos  int64    `json:"contratos"`
	Valor      float64  `json:"valor"`
	Mediana    *float64 `json:"mediana"`
	Maior      *float64 `json:"maior_valor"`
	MaiorNum   string   `json:"maior_numero"`
	MaiorHref  string   `json:"maior_href"`
	Incompleto bool     `json:"-"`
}

type ListaOrgaos struct {
	Corte     Corte        `json:"corte"`
	Ano       int          `json:"ano" doc:"0 quando soma todos os anos"`
	Anos      []int        `json:"anos" nullable:"false"`
	Total     float64      `json:"total"`
	Contratos int64        `json:"contratos"`
	Registros int          `json:"registros"`
	Inativos  int          `json:"sem_contratos_recentes"`
	Pagina    int          `json:"pagina"`
	PorPagina int          `json:"por_pagina"`
	Itens     []OrgaoLinha `json:"itens" nullable:"false"`
}

type OrgaoResumo struct {
	Corte          Corte             `json:"corte"`
	Nome           string            `json:"nome"`
	Sigla          string            `json:"sigla"`
	Slug           string            `json:"slug"`
	Ativo          bool              `json:"ativo"`
	Primeiro       string            `json:"primeiro_contrato"`
	Ultimo         string            `json:"ultimo_contrato"`
	Fora           int64             `json:"fora_da_soma" doc:"Registros da aba fora-da-soma"`
	Contratos      int64             `json:"contratos"`
	Valor          float64           `json:"valor"`
	NoAno          Periodo           `json:"no_ano"`
	Mediana        *float64          `json:"mediana_no_ano"`
	Anos           []Ano             `json:"anos" nullable:"false"`
	Maior          *Contrato         `json:"maior_contrato,omitempty"`
	Fornecedores   []FornecedorValor `json:"fornecedores" nullable:"false"`
	Recentes       []Contrato        `json:"recentes" nullable:"false"`
	BensNoAno      BensServicos      `json:"bens_e_servicos_no_ano"`
	Pago           *Pago             `json:"pago,omitempty" doc:"Só dos contratos que entram na soma. Ausente enquanto não houver pagamentos carregados"`
	PorAno         []AssinadoPagoAno `json:"assinado_e_pago_por_ano" nullable:"false" doc:"Do primeiro ano com contrato ao ano em curso, sem pular nenhum"`
	AvisoPagamento string            `json:"aviso_pagamento,omitempty" doc:"Aviso neutro quando a unidade publicou quase todos os pagamentos de anos anteriores sem número de contrato"`
	Formas         []FormaValor      `json:"formas_contratacao" nullable:"false"`
	Ramos          []RamoValor       `json:"principais_ramos" nullable:"false" doc:"Os 3 de maior valor desde 2016"`

	RecentesCortados bool `json:"-"` // há mais contratos do que Recentes traz
}

// RamoValor é um ramo citado no resumo de outra página (spec 072).
type RamoValor struct {
	Nome      string  `json:"nome"`
	Slug      string  `json:"slug"`
	Contratos int64   `json:"contratos"`
	Valor     float64 `json:"valor"`
}

// FormaValor soma contratos e valor por grupo de forma de contratação (spec 063).
type FormaValor struct {
	Forma     string  `json:"forma"`
	Slug      string  `json:"slug"`
	Contratos int64   `json:"contratos"`
	Valor     float64 `json:"valor"`
	TemObras  bool    `json:"tem_obras,omitempty" doc:"Verdadeiro quando o grupo inclui obras cujo sistema não informa a forma de contratação"`
}

// RamoLinha representa um ramo na lista /ramos (spec 063).
type RamoLinha struct {
	Nome              string   `json:"nome"`
	Slug              string   `json:"slug"`
	Contratos         int64    `json:"contratos"`
	Valor             float64  `json:"valor"`
	ContratosAnterior int64    `json:"contratos_anterior"`
	ValorAnterior     float64  `json:"valor_anterior"`
	Mediana           *float64 `json:"mediana"`
	Maior             *float64 `json:"maior_valor"`
	MaiorNum          string   `json:"maior_numero"`
	MaiorHref         string   `json:"maior_href"`
}

type ListaRamos struct {
	Corte     Corte       `json:"corte"`
	Ano       int         `json:"ano" doc:"0 quando soma todos os anos"`
	Anos      []int       `json:"anos" nullable:"false"`
	Total     float64     `json:"total"`
	Contratos int64       `json:"contratos"`
	Itens     []RamoLinha `json:"itens" nullable:"false"`
}

type RamoPagina struct {
	Corte        Corte             `json:"corte"`
	Nome         string            `json:"nome"`
	Slug         string            `json:"slug"`
	Primeiro     string            `json:"primeiro_contrato"`
	Ultimo       string            `json:"ultimo_contrato"`
	Contratos    int64             `json:"contratos"`
	Valor        float64           `json:"valor"`
	NoAno        Periodo           `json:"no_ano"`
	Mediana      *float64          `json:"mediana_no_ano"`
	Anos         []Ano             `json:"anos" nullable:"false"`
	Orgaos       []OrgaoValor      `json:"orgaos" nullable:"false"`
	Fornecedores []FornecedorValor `json:"fornecedores" nullable:"false"`
	MaioresNoAno []Contrato        `json:"maiores_no_ano" nullable:"false"`
	BensNoAno    BensServicos      `json:"bens_e_servicos_no_ano"`
	Formas       []FormaValor      `json:"formas_contratacao" nullable:"false"`
}

type Fornecedor struct {
	Posicao   int     `json:"posicao" doc:"Posição no ranking do período, antes da busca"`
	Nome      string  `json:"nome"`
	RaizCNPJ  string  `json:"raiz_cnpj,omitempty"`
	Estadual  bool    `json:"empresa_publica_estadual"`
	Contratos int64   `json:"contratos"`
	Orgaos    int64   `json:"orgaos"`
	Valor     float64 `json:"valor"`
}

type ListaFornecedores struct {
	Corte     Corte        `json:"corte"`
	Ano       int          `json:"ano" doc:"0 quando soma todos os anos"`
	Anos      []int        `json:"anos" nullable:"false"`
	Total     float64      `json:"total" doc:"Soma de todos os contratos do período, com pessoas físicas"`
	Dez       float64      `json:"dez_maiores"`
	Empresas  int64        `json:"empresas"`
	Registros int64        `json:"registros" doc:"Empresas que atendem à busca"`
	Pagina    int          `json:"pagina"`
	PorPagina int          `json:"por_pagina"`
	Itens     []Fornecedor `json:"itens" nullable:"false"`
}

type OrgaoValor struct {
	Nome      string  `json:"nome"`
	Slug      string  `json:"slug"`
	Contratos int64   `json:"contratos"`
	Valor     float64 `json:"valor"`
}

type FornecedorResumo struct {
	Corte            Corte             `json:"corte"`
	Nome             string            `json:"nome"`
	RaizCNPJ         string            `json:"raiz_cnpj"`
	Estadual         bool              `json:"empresa_publica_estadual"`
	Estabelecimentos int64             `json:"estabelecimentos"`
	OutrosNomes      []string          `json:"outros_nomes" nullable:"false" doc:"Nomes que a fonte publica com esta raiz e que não parecem variação do nome da empresa"`
	Registros        int64             `json:"registros"`
	Fora             int64             `json:"fora_da_soma" doc:"Registros da aba fora-da-soma"`
	Contratos        int64             `json:"contratos"`
	Valor            float64           `json:"valor"`
	Primeiro         string            `json:"primeiro_contrato"`
	Ultimo           string            `json:"ultimo_contrato"`
	QtOrgaos         int64             `json:"qt_orgaos"`
	NoAno            Periodo           `json:"no_ano"`
	Orgaos           []OrgaoValor      `json:"orgaos" nullable:"false"`
	Anos             []Ano             `json:"anos" nullable:"false"`
	Recentes         []Contrato        `json:"recentes" nullable:"false"`
	RecentesCortados bool              `json:"-"` // há mais contratos do que Recentes traz
	BensNoAno        BensServicos      `json:"bens_e_servicos_no_ano"`
	Pago             *Pago             `json:"pago,omitempty" doc:"Só dos contratos que entram na soma. Ausente enquanto não houver pagamentos carregados"`
	PorAno           []AssinadoPagoAno `json:"assinado_e_pago_por_ano" nullable:"false" doc:"Do primeiro ano com contrato ao ano em curso, sem pular nenhum"`
	Maiores          []Contrato        `json:"maiores_contratos" nullable:"false" doc:"Os 5 maiores pelo valor que entrou na soma. Vazio quando a empresa não tem mais contratos na soma do que a lista recentes mostra"`
	Ramos            []RamoValor       `json:"principais_ramos" nullable:"false" doc:"Os 3 de maior valor desde 2016"`
}

type ItemBusca struct {
	Titulo string `json:"titulo"`
	Apoio  string `json:"apoio"`
	Href   string `json:"href"`
}

type Busca struct {
	Orgaos       []ItemBusca `json:"orgaos" nullable:"false"`
	Fornecedores []ItemBusca `json:"fornecedores" nullable:"false"`
	Contratos    []ItemBusca `json:"contratos" nullable:"false"`
}

type RegraFora struct {
	Codigo    string `json:"codigo"`
	Registros int64  `json:"registros"`
}

type EmConferencia struct {
	Numero      string `json:"numero"`
	Href        string `json:"href"`
	Orgao       string `json:"orgao"`
	Motivo      string `json:"motivo"`
	Fonte       string `json:"fonte"`
	LinkOficial string `json:"link_oficial"`
	Data        string `json:"data"`
}

type Metodologia struct {
	Corte          Corte           `json:"corte"`
	Registros      int64           `json:"registros"`
	NaSoma         int64           `json:"na_soma"`
	DepoisDoCorte  int64           `json:"depois_do_corte"`
	TextosOmitidos int64           `json:"textos_omitidos" doc:"Contratos de atendimento a uma pessoa, com o texto omitido"`
	Regras         []RegraFora     `json:"regras" nullable:"false" doc:"Cada registro conta em uma regra só"`
	RegrasValor    []RegraFora     `json:"regras_de_valor" nullable:"false"`
	EmConferencia  []EmConferencia `json:"em_conferencia" nullable:"false"`
	Destaques      []Destaque      `json:"destaques" nullable:"false"`
}
