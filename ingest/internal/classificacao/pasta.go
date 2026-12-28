package classificacao

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Codigo é a classificação de um contrato, como o leitor guardou.
type Codigo struct {
	UnidadeGestora, Gestao, Contrato string
	Classificacao                    string
	Lido                             time.Time
}

// cabecalho é o dos arquivos de cada mês.
var cabecalho = []string{"cod_unidade_gestora", "cod_gestao", "nu_contrato", "cod_classificacao", "dt_leitura"}

var nomeDoMes = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])\.csv$`)

// LerPasta junta os meses que o leitor deixou na pasta. Devolve também quantos
// contratos vieram sem código, que não são gravados. Um contrato com dois
// códigos, ou uma linha fora do formato, recusa a pasta inteira.
func LerPasta(pasta string) (codigos []Codigo, meses, semCodigo int, err error) {
	entradas, err := os.ReadDir(pasta)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("não foi possível ler a pasta: %w", err)
	}
	type chave struct{ unidade, gestao, contrato string }
	posicao := map[chave]int{}
	for _, e := range entradas {
		if !nomeDoMes.MatchString(e.Name()) {
			continue
		}
		meses++
		linhas, err := lerMes(filepath.Join(pasta, e.Name()))
		if err != nil {
			return nil, 0, 0, fmt.Errorf("%s: %w", e.Name(), err)
		}
		for _, c := range linhas {
			if c.Classificacao == "" {
				semCodigo++
				continue
			}
			k := chave{c.UnidadeGestora, c.Gestao, c.Contrato}
			i, repetido := posicao[k]
			switch {
			case !repetido:
				posicao[k] = len(codigos)
				codigos = append(codigos, c)
			case codigos[i].Classificacao != c.Classificacao:
				return nil, 0, 0, fmt.Errorf("%s: o contrato %s da unidade %s tem dois códigos", e.Name(), c.Contrato, c.UnidadeGestora)
			case c.Lido.After(codigos[i].Lido):
				codigos[i] = c
			}
		}
	}
	if len(codigos) == 0 {
		return nil, meses, semCodigo, errors.New("a pasta não tem nenhum contrato com código")
	}
	return codigos, meses, semCodigo, nil
}

func lerMes(caminho string) ([]Codigo, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	cab, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("sem cabeçalho: %w", err)
	}
	if !slices.Equal(cab, cabecalho) {
		return nil, fmt.Errorf("cabeçalho diferente do esperado (%s)", strings.Join(cabecalho, ","))
	}
	var out []Codigo
	for n := 2; ; n++ {
		l, err := r.Read()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		lido, err := time.Parse(time.DateOnly, l[4])
		if err != nil || !soDigitos.MatchString(l[0]) || !soDigitos.MatchString(l[1]) || !numeroValido.MatchString(l[2]) ||
			(l[3] != "" && !soDigitos.MatchString(l[3])) {
			return nil, fmt.Errorf("linha %d fora do formato", n)
		}
		out = append(out, Codigo{UnidadeGestora: l[0], Gestao: l[1], Contrato: l[2], Classificacao: l[3], Lido: lido})
	}
}
