package documentos

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

// Registro é um contrato da base, o que basta para comparar o credor.
type Registro struct{ UnidadeGestora, Raiz string }

// Base liga cada número de contrato aos registros que o usam. O número se repete
// entre unidades gestoras.
type Base map[string][]Registro

// Chave é o grão da soma. As duas unidades gestoras ficam separadas porque a
// ligação com o contrato usa as duas.
type Chave struct {
	UnidadeDocumento  string
	UnidadeEmpenho    string // do empenho original; vazia quando a fonte não informa
	Contrato          string
	Sistema           string // SIGEF ou SICOP, conforme a coluna do número
	DoisNumeros       bool   // a linha traz número nos dois sistemas; vale o do SIGEF
	Tipo              string
	CredorDoDocumento Comparacao // credor x contratado do registro na unidade do documento
	CredorDoEmpenho   Comparacao // idem, na unidade do empenho original
	UnidadeDaObra     string     // única unidade com a obra, quando o credor é o contratado
}

// Comparacao diz se o credor é o contratado. Não guarda documento.
type Comparacao int8

const (
	SemComparacao Comparacao = iota
	MesmoCredor
	OutroCredor
)

// Soma em centavos, para não perder precisão.
type Soma struct {
	Centavos int64
	Linhas   int64
}

// Resumo é tudo o que sai de um arquivo.
type Resumo struct {
	Linhas, ComContrato int64
	Contratos           map[Chave]*Soma
	SemContrato         map[string]int64 // linhas sem número de contrato, por modalidade
	UltimoDocumento     string           // AAAA-MM-DD, entre os documentos com data no mês
}

var tipos = map[string][]string{
	Empenho:   {"Emissão", "Reforço", "Anulação", "Estorno"},
	Pagamento: {"Líquido", "Retenção", "Estorno"},
}

type colunas struct {
	total                                                       int
	data, unidade, unidadeEmpenho, contrato, obra, credor, tipo int
	valor, modalidade                                           int
}

func acharColunas(cabecalho [][]byte, etapa string) (colunas, error) {
	posicao := map[string]int{}
	for i, c := range cabecalho {
		posicao[strings.ToLower(string(bytes.TrimSpace(c)))] = i
	}
	c := colunas{total: len(cabecalho), modalidade: -1}
	nomes := map[string]*int{
		"dtlancamento": &c.data, "cdunidadegestora": &c.unidade, "ugempenhooriginal": &c.unidadeEmpenho,
		"nucontrato": &c.contrato, "nucontratosicop": &c.obra, "nuidentificacao": &c.credor,
		"nmtipo" + etapa: &c.tipo, "vl" + etapa: &c.valor,
	}
	if etapa == Empenho {
		nomes["nmmodalidade"] = &c.modalidade
	}
	var faltam []string
	for nome, destino := range nomes {
		i, ok := posicao[nome]
		if !ok {
			faltam = append(faltam, nome)
		}
		*destino = i
	}
	if len(faltam) > 0 {
		slices.Sort(faltam)
		return c, fmt.Errorf("faltam colunas: %s", strings.Join(faltam, ", "))
	}
	return c, nil
}

// Resumir lê o arquivo em fluxo. Qualquer problema recusa o arquivo inteiro. O
// hash é conferido no fim, e por isso nada pode ser gravado antes do retorno.
func Resumir(a Arquivo, base Base) (*Resumo, error) {
	f, err := os.Open(a.Caminho)
	if err != nil {
		return nil, fmt.Errorf("abrir o arquivo: %w", errors.Unwrap(err))
	}
	defer f.Close()
	var conteudo io.Reader = f
	if strings.HasSuffix(a.Caminho, ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			return nil, fmt.Errorf("abrir o arquivo compactado: %w", err)
		}
		defer gz.Close()
		conteudo = gz
	}
	hash, tamanho := sha256.New(), new(contador)
	conteudo = io.TeeReader(conteudo, io.MultiWriter(hash, tamanho))

	r, erroDeLeitura := resumir(conteudo, a, base)
	// O hash vem primeiro: em arquivo trocado, o resto do erro não importa.
	if _, err := io.Copy(io.Discard, conteudo); err != nil {
		return nil, fmt.Errorf("ler o arquivo: %w", err)
	}
	if hex.EncodeToString(hash.Sum(nil)) != a.SHA256 || int64(*tamanho) != a.Tamanho {
		return nil, errors.New("conteúdo diferente do manifesto (tamanho ou hash)")
	}
	return r, erroDeLeitura
}

type contador int64

func (c *contador) Write(p []byte) (int, error) { *c += contador(len(p)); return len(p), nil }

type leitura struct {
	a      Arquivo
	base   Base
	col    colunas
	textos map[string]string
	r      *Resumo

	excecoes map[int]ExcecaoDeData // ainda não encontradas no arquivo
}

func resumir(conteudo io.Reader, a Arquivo, base Base) (*Resumo, error) {
	regs := novosRegistros(conteudo)
	cabecalho, err := regs.proximo()
	if err != nil {
		return nil, fmt.Errorf("ler o cabeçalho: %w", err)
	}
	col, err := acharColunas(cabecalho, a.Etapa)
	if err != nil {
		return nil, err
	}
	l := &leitura{a: a, base: base, col: col, textos: map[string]string{}, r: &Resumo{
		Contratos: map[Chave]*Soma{}, SemContrato: map[string]int64{},
	}, excecoes: map[int]ExcecaoDeData{}}
	for _, e := range a.ExcecoesDeData {
		l.excecoes[e.Registro] = e
	}

	var malformados []int
	for n := 1; ; n++ {
		campos, err := regs.proximo()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("ler o registro %d: %w", n, err)
		}
		if len(campos) != col.total {
			malformados = append(malformados, n)
			continue
		}
		if err := l.somar(n, campos, true); err != nil {
			return nil, fmt.Errorf("registro %d: %w", n, err)
		}
	}
	if err := l.reparar(malformados); err != nil {
		return nil, err
	}
	if len(l.excecoes) > 0 {
		return nil, fmt.Errorf("exceções de data que não estão no arquivo: %d", len(l.excecoes))
	}
	if l.r.Linhas == 0 {
		return nil, errors.New("nenhuma linha no arquivo")
	}
	return l.r, nil
}

// reparar só aceita registro malformado que esteja no reparo do manifesto, e
// recusa reparo que não corresponda ao arquivo.
func (l *leitura) reparar(malformados []int) error {
	var anotados []int
	var linhas [][]string
	if l.a.Reparo != nil {
		anotados = slices.Sorted(slices.Values(l.a.Reparo.Registros))
		linhas = l.a.Reparo.Linhas
	}
	if !slices.Equal(malformados, anotados) {
		return fmt.Errorf("registros com número de colunas diferente: %d; anotados no reparo: %d", len(malformados), len(anotados))
	}
	for i, linha := range linhas {
		if len(linha) != l.col.total {
			return fmt.Errorf("linha reparada %d com número de colunas diferente", i+1)
		}
		campos := make([][]byte, len(linha))
		for j, c := range linha {
			campos[j] = []byte(c)
		}
		if err := l.somar(0, campos, false); err != nil {
			return fmt.Errorf("linha reparada %d: %w", i+1, err)
		}
	}
	return nil
}

// somar recebe o número do registro no original, ou zero em linha reparada, que
// não pode ter exceção de data.
func (l *leitura) somar(n int, campos [][]byte, latin1 bool) error {
	campo := func(i int) string { return l.texto(campos[i], latin1) }

	data := campo(l.col.data)
	centavos, err := lerCentavos(bytes.TrimSpace(campos[l.col.valor]))
	if err != nil {
		return err
	}
	if e, anotado := l.excecoes[n]; anotado {
		if valor, _ := lerCentavos([]byte(e.Valor)); data != e.Data || centavos != valor {
			return errors.New("data ou valor diferente da exceção anotada")
		}
		delete(l.excecoes, n)
	} else if len(data) < 10 || data[:7] != l.a.Mes {
		return errors.New("data fora do período")
	} else {
		l.r.UltimoDocumento = max(l.r.UltimoDocumento, data[:10])
	}
	l.r.Linhas++

	tipo := campo(l.col.tipo)
	if !slices.Contains(tipos[l.a.Etapa], tipo) {
		return errors.New("tipo de documento desconhecido")
	}

	contrato, obra := campo(l.col.contrato), campo(l.col.obra)
	if contrato == "" && obra == "" {
		modalidade := ""
		if l.col.modalidade >= 0 {
			modalidade = campo(l.col.modalidade)
		}
		l.r.SemContrato[modalidade]++
		return nil
	}
	l.r.ComContrato++

	unidade := campo(l.col.unidade)
	if unidade == "" {
		return errors.New("documento sem unidade gestora")
	}
	k := Chave{
		UnidadeDocumento: unidade, Contrato: contrato, Sistema: "SIGEF",
		DoisNumeros: contrato != "" && obra != "", Tipo: tipo,
	}
	antes, _, _ := bytes.Cut(campos[l.col.unidadeEmpenho], []byte("|"))
	k.UnidadeEmpenho = l.texto(antes, latin1)
	if contrato == "" {
		k.Contrato, k.Sistema = obra, "SICOP"
	}
	raiz := RaizDoDocumento(string(campos[l.col.credor]))
	registros := l.base[k.Contrato]
	for _, r := range registros {
		if r.UnidadeGestora == k.UnidadeDocumento {
			k.CredorDoDocumento = comparar(raiz, r.Raiz)
		}
		if r.UnidadeGestora == k.UnidadeEmpenho {
			k.CredorDoEmpenho = comparar(raiz, r.Raiz)
		}
	}
	if k.Sistema == "SICOP" && len(registros) == 1 && comparar(raiz, registros[0].Raiz) == MesmoCredor {
		k.UnidadeDaObra = registros[0].UnidadeGestora
	}
	s := l.r.Contratos[k]
	if s == nil {
		s = &Soma{}
		l.r.Contratos[k] = s
	}
	s.Centavos += centavos
	s.Linhas++
	return nil
}

// texto devolve sempre a mesma string para o mesmo conteúdo: os valores se
// repetem muito, e assim a memória não cresce com o arquivo.
func (l *leitura) texto(b []byte, latin1 bool) string {
	b = bytes.TrimSpace(b)
	if s, ok := l.textos[string(b)]; ok {
		return s
	}
	bruto := string(b)
	s := bruto
	if latin1 {
		s, _ = charmap.ISO8859_1.NewDecoder().String(bruto)
	}
	l.textos[strings.Clone(bruto)] = s
	return s
}

func comparar(a, b string) Comparacao {
	switch {
	case a == "" || b == "":
		return SemComparacao
	case a == b:
		return MesmoCredor
	default:
		return OutroCredor
	}
}

// RaizDoDocumento reduz o documento ao que arquivos e contratos têm em comum: os oito
// primeiros dígitos do CNPJ, os seis do meio do CPF, que a fonte mascara, ou o
// código da fonte como veio.
func RaizDoDocumento(s string) string {
	s = strings.TrimSpace(s)
	digitos := strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, s)
	switch {
	case len(digitos) == 14:
		return "cnpj " + digitos[:8]
	case len(digitos) == 11:
		return "cpf " + digitos[3:9]
	case strings.HasPrefix(s, "***") && len(digitos) == 6:
		return "cpf " + digitos
	case digitos == s && s != "":
		return "codigo " + s
	default:
		return ""
	}
}

// lerCentavos aceita vírgula decimal, sem separador de milhar e com até duas
// casas: é assim que a fonte escreve. Vazio é erro.
func lerCentavos(b []byte) (int64, error) {
	invalido := errors.New("valor em formato inesperado")
	negativo := len(b) > 0 && b[0] == '-'
	if negativo {
		b = b[1:]
	}
	var n int64
	casas, digitos := -1, 0
	for _, c := range b {
		switch {
		case c == ',' && casas < 0:
			casas = 0
		case c >= '0' && c <= '9' && casas < 2 && n < math.MaxInt64/1000:
			n = n*10 + int64(c-'0')
			digitos++
			if casas >= 0 {
				casas++
			}
		default:
			return 0, invalido
		}
	}
	if digitos == 0 {
		return 0, invalido
	}
	for i := max(casas, 0); i < 2; i++ {
		n *= 10
	}
	if negativo {
		n = -n
	}
	return n, nil
}
