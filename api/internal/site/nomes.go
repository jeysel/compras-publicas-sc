package site

import (
	"regexp"
	"strings"
	"unicode"
)

// A fonte publica a maioria dos fornecedores em maiúsculas e sem acento. Estas
// funções só mudam a exibição: busca, chave e CSV seguem o texto da fonte.

var conectivos = map[string]bool{
	"a": true, "as": true, "o": true, "os": true, "e": true, "de": true, "da": true, "do": true,
	"das": true, "dos": true, "em": true, "no": true, "na": true, "para": true, "com": true, "por": true,
}

// acentos lista só palavras em que a forma sem acento não tem outra leitura.
var acentos = map[string]string{
	"solucoes": "soluções", "solucao": "solução", "servicos": "serviços", "servico": "serviço",
	"construcoes": "construções", "construcao": "construção", "administracao": "administração",
	"comercio": "comércio", "industria": "indústria", "industrias": "indústrias",
	"vigilancia": "vigilância", "seguranca": "segurança", "gestao": "gestão",
	"informatica": "informática", "automacao": "automação", "informacao": "informação",
	"informacoes": "informações", "saude": "saúde", "nutricao": "nutrição",
	"alimentacao": "alimentação", "refeicoes": "refeições", "pavimentacao": "pavimentação",
	"pavimentacoes": "pavimentações", "manutencao": "manutenção", "locacao": "locação",
	"locacoes": "locações", "distribuicao": "distribuição", "instituicao": "instituição",
	"educacao": "educação", "logistica": "logística", "comunicacao": "comunicação",
	"fundacao": "fundação", "associacao": "associação", "producao": "produção",
	"importacao": "importação", "exportacao": "exportação", "incorporacao": "incorporação",
	"incorporacoes": "incorporações", "clinica": "clínica", "laboratorio": "laboratório",
	"imoveis": "imóveis", "imobiliaria": "imobiliária", "eletrica": "elétrica", "eletricos": "elétricos",
	"eletronica": "eletrônica", "eletronicos": "eletrônicos", "medico": "médico", "medicos": "médicos",
	"medica": "médica", "farmaceutica": "farmacêutica", "farmaceuticos": "farmacêuticos",
	"veiculos": "veículos", "petroleo": "petróleo", "combustiveis": "combustíveis",
	"agropecuaria": "agropecuária", "agricola": "agrícola", "participacoes": "participações",
	"instalacoes": "instalações", "telecomunicacoes": "telecomunicações", "confeccoes": "confecções",
	"grafica": "gráfica", "moveis": "móveis", "escritorio": "escritório", "tecnicos": "técnicos",
	"tecnica": "técnica", "publica": "pública", "publicas": "públicas", "publicos": "públicos",
	"economica": "econômica", "federacao": "federação",
	"cartoes": "cartões", "cartao": "cartão", "sao": "são", "florianopolis": "florianópolis",
	"credito": "crédito", "agencia": "agência", "consorcio": "consórcio", "politica": "política",
	"rodoviaria": "rodoviária", "sinalizacao": "sinalização", "conservacao": "conservação",
	"terceirizacao": "terceirização", "inovacao": "inovação",
	"integracao": "integração", "capacitacao": "capacitação", "avaliacao": "avaliação",
	"aguas": "águas", "agua": "água", "geracao": "geração", "aereo": "aéreo", "aereos": "aéreos", "aerea": "aérea",
	"transito": "trânsito", "mutuo": "mútuo", "eolicas": "eólicas", "impressao": "impressão", "impressoes": "impressões",
	"tecnologico": "tecnológico", "tecnologicos": "tecnológicos", "tecnologicas": "tecnológicas", "texteis": "têxteis",
	"assistencia": "assistência", "cidadao": "cidadão", "emergencia": "emergência", "ambulancia": "ambulância",
	"higienizacao": "higienização", "fabricacao": "fabricação", "representacoes": "representações",
	"representacao": "representação", "climatizacao": "climatização", "refrigeracao": "refrigeração",
	"diagnostico": "diagnóstico", "odontologicos": "odontológicos", "agricolas": "agrícolas", "biologicas": "biológicas",
	"ortopedicos": "ortopédicos", "cirurgicos": "cirúrgicos", "cirurgica": "cirúrgica",
}

var (
	espacos = regexp.MustCompile(`\s+`)
	sufixoS = regexp.MustCompile(`(?i)[\s,-]+(ltda\.?|s\s*[./]?\s*a\.?|eireli|epp|me|mei|ss|unipessoal|em recuperação judicial|em recuperacao judicial)\s*(-\s*)?$`)
	soVogal = regexp.MustCompile(`(?i)[aeiouáéíóúâêôãõàüy]`)
)

func limparTexto(s string) string {
	s = strings.ReplaceAll(s, "¿", "–")
	return strings.TrimSpace(espacos.ReplaceAllString(s, " "))
}

func maiuscula(s string) string {
	for i, r := range s {
		return string(unicode.ToUpper(r)) + s[i+len(string(r)):]
	}
	return s
}

// NomeEmpresa troca o nome todo em maiúsculas por uma forma legível.
func NomeEmpresa(s string) string {
	s = limparTexto(s)
	if s == "" {
		return s
	}
	misto := strings.ContainsFunc(s, unicode.IsLower)
	palavras := strings.Split(s, " ")
	for i, p := range palavras {
		// Em nome misto, só mexe na palavra longa toda em maiúsculas.
		if misto && (len([]rune(p)) < 5 || p != strings.ToUpper(p)) && !strings.EqualFold(strings.Trim(p, "."), "ltda") {
			continue
		}
		palavras[i] = nomePalavra(p, i == 0)
	}
	nome := strings.Join(palavras, " ")
	for _, fim := range []string{" S A", " S/A", " S.A"} {
		if corte, ok := strings.CutSuffix(nome, fim); ok {
			return corte + " S.A."
		}
	}
	return nome
}

// curtas são palavras de até três letras que não são sigla.
var curtas = map[string]bool{
	"sul": true, "são": true, "sao": true, "mar": true, "luz": true, "air": true, "rio": true, "sol": true, "bom": true,
	"boa": true, "via": true, "rei": true, "paz": true, "lar": true, "pro": true, "pró": true, "max": true, "top": true,
}

func nomePalavra(p string, primeira bool) string {
	min := strings.ToLower(p)
	nu := strings.Trim(min, ".,;:()\"'")
	switch {
	case !primeira && len(nu) > 0 && conectivos[nu]:
		// "A" e "E" soltos no fim de "S A" são tratados por NomeEmpresa.
		if nu == "a" {
			return p
		}
		return min
	case nu == "ltda":
		return "Ltda."
	case nu == "eireli":
		return "Eireli"
	case nu == "me" || nu == "epp" || nu == "sc" || nu == "ti":
		return p
	case primeira && len([]rune(nu)) <= 3 && !curtas[nu]:
		return p
	case strings.ContainsAny(p, "/.&0123456789") || !soVogal.MatchString(nu):
		return p
	}
	if certo, ok := acentos[nu]; ok {
		min = strings.Replace(min, nu, certo, 1)
	}
	partes := strings.Split(min, "-")
	for i := range partes {
		partes[i] = maiuscula(partes[i])
	}
	nome := strings.Join(partes, "-")
	if resto, ok := strings.CutPrefix(nome, "("); ok {
		nome = "(" + maiuscula(resto)
	}
	return nome
}

// genericas são palavras de setor: depois do nome próprio, não ajudam a
// reconhecer a empresa no espaço curto de um bloco do mapa.
var genericas = map[string]bool{
	"tecnologia": true, "tecnologias": true, "monitoramento": true, "construção": true, "construções": true, "construtora": true,
	"serviços": true, "serviço": true, "administração": true, "administradora": true, "engenharia": true,
	"vigilância": true, "segurança": true, "comércio": true, "indústria": true, "soluções": true,
	"terraplenagem": true, "terraplanagem": true, "pavimentação": true, "pavimentações": true,
	"nutrição": true, "alimentação": true, "refeições": true, "infraestrutura": true, "distribuidora": true,
	"distribuição": true, "transportes": true, "informática": true, "consultoria": true, "limpeza": true,
	"empreendimentos": true, "instituição": true, "sistemas": true, "produtos": true, "locação": true,
	"locações": true, "incorporações": true, "incorporadora": true, "equipamentos": true, "empresa": true,
	"desenvolvimento": true, "industria": true, "comercio": true, "gestão": true, "participações": true,
	"medicamentos": true, "materiais": true, "comercial": true, "telecomunicações": true, "saneamento": true,
}

// NomeCurto tira o sufixo societário e o que vem depois da primeira palavra de
// setor, se antes dela houver um nome próprio que se sustente sozinho.
func NomeCurto(s string) string {
	nome := NomeEmpresa(s)
	for {
		sem := strings.TrimSpace(sufixoS.ReplaceAllString(nome, ""))
		if sem == nome || sem == "" {
			break
		}
		nome = sem
	}
	if i := strings.Index(nome, " - "); i >= 3 {
		nome = nome[:i]
	}
	palavras := strings.Split(nome, " ")
	if len(palavras) > 1 && normalizar(palavras[0]) == "consorcio" {
		palavras = palavras[1:]
		for len(palavras) > 1 && (conectivos[strings.ToLower(palavras[0])] || strings.EqualFold(palavras[0], "construtor")) {
			palavras = palavras[1:]
		}
		return strings.Join(palavras, " ")
	}
	for i, p := range palavras {
		if !genericas[strings.ToLower(strings.Trim(p, ".,"))] {
			continue
		}
		antes := strings.TrimRight(strings.Join(palavras[:i], " "), " ,-.")
		if len([]rune(antes)) >= 3 && !conectivos[strings.ToLower(palavras[i-1])] {
			palavras = palavras[:i]
		}
		break
	}
	nome = strings.TrimRight(strings.Join(palavras, " "), " ,-.")
	if len([]rune(nome)) > 4 && !strings.Contains(nome, " ") && nome == strings.ToUpper(nome) {
		return nomePalavra(nome, true)
	}
	return nome
}

var secretaria = regexp.MustCompile(`^Secretaria de Estado (d[aoe]s?) (.+)$`)

// NomeOrgao é o nome curto de um órgão e a forma com artigo, para frases.
// Frase vazia quer dizer que o artigo não é certo: a tela usa texto neutro.
func NomeOrgao(nome string) (curto, frase string) {
	nome = limparTexto(nome)
	if m := secretaria.FindStringSubmatch(nome); m != nil {
		switch m[1] {
		case "da":
			return m[2], "a " + m[2]
		case "do":
			return m[2], "o " + m[2]
		}
		return m[2], "a Secretaria de " + m[2]
	}
	curto = nome
	for _, fim := range []string{" do Estado de Santa Catarina", " de Santa Catarina"} {
		if corte, ok := strings.CutSuffix(curto, fim); ok {
			curto = corte
			break
		}
	}
	switch strings.SplitN(nome, " ", 2)[0] {
	case "Fundo", "Instituto", "Departamento", "Corpo", "Gabinete", "Centro":
		return curto, "o " + curto
	case "Fundação", "Companhia", "Empresa", "Defensoria", "Procuradoria-Geral", "Controladoria-Geral",
		"Junta", "Agência", "Superintendência", "Secretaria":
		return curto, "a " + curto
	}
	return curto, ""
}

// empresasEstaduais marca, pela raiz do CNPJ, as empresas públicas do próprio
// Estado que vendem a outros órgãos. A lista é fechada: só entra empresa cuja
// natureza está no ato de criação ou no estatuto (spec 052, R21). Sociedade de
// economia mista, como Celesc e Casan, não entra.
var empresasEstaduais = map[string]string{
	"83043745": "Ciasc",
	"83052191": "Epagri",
}

// raizEstadual acha a empresa pública pelo nome conhecido, que não é o do registro.
func raizEstadual(q string) string {
	for raiz, nome := range empresasEstaduais {
		if normalizar(nome) == normalizar(q) {
			return raiz
		}
	}
	return ""
}
