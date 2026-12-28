package site

import (
	"regexp"
	"strings"
)

const (
	maxBusca        = 100
	palavrasDaBusca = 8
)

var (
	semAcento = strings.NewReplacer(
		"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
		"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
		"ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c", "ñ", "n", "º", "o", "ª", "a",
	)
	naoDigito      = regexp.MustCompile(`\D`)
	formatoPessoal = regexp.MustCompile(`(^|\D)\d{3}[.\s]?\d{3}[.\s]?\d{3}[-.\s]?\d{2}(\D|$)`)
	escapeCuringas = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	soNumeroDeCNPJ = regexp.MustCompile(`^[\d./\-\s]+$`)
)

// normalizar repete, em Go, a macro sem_acento do dbt: minúsculas e sem acento.
func normalizar(s string) string {
	return semAcento.Replace(strings.ToLower(strings.TrimSpace(s)))
}

// buscaBloqueada diz se o texto parece um identificador pessoal. A consulta não
// acontece, para o site não servir de confirmação de que alguém está na base.
func buscaBloqueada(q string) bool {
	if len(naoDigito.ReplaceAllString(q, "")) == 11 {
		return true
	}
	return formatoPessoal.MatchString(q)
}

// termos divide a busca em trechos já prontos para LIKE; todos precisam casar.
func termos(q string) []string {
	if r := []rune(q); len(r) > maxBusca {
		q = string(r[:maxBusca])
	}
	campos := strings.Fields(normalizar(q))
	if len(campos) > palavrasDaBusca {
		campos = campos[:palavrasDaBusca]
	}
	out := make([]string, 0, len(campos))
	for _, c := range campos {
		out = append(out, "%"+escapeCuringas.Replace(c)+"%")
	}
	return out
}

// raizDaBusca devolve a raiz do CNPJ quando a busca é um CNPJ, inteiro ou raiz.
func raizDaBusca(q string) string {
	if !soNumeroDeCNPJ.MatchString(q) {
		return ""
	}
	d := naoDigito.ReplaceAllString(q, "")
	if len(d) == 8 || len(d) == 14 {
		return d[:8]
	}
	return ""
}
