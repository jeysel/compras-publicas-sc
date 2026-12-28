package documentos

import (
	"bufio"
	"bytes"
	"io"
)

// registros lê CSV em fluxo, com ";" e aspas duplas. Aceita quebra de linha
// dentro de aspas e, como o leitor usado na validação dos arquivos, segue lendo
// o campo quando há texto depois da aspa de fechamento. Assim o número de cada
// registro é o mesmo que está anotado nos reparos. Linha vazia é um registro sem
// campos.
type registros struct {
	r      *bufio.Reader
	dados  []byte
	fins   []int
	campos [][]byte
}

func novosRegistros(r io.Reader) *registros {
	br := bufio.NewReaderSize(r, 256<<10)
	if bom, _ := br.Peek(3); bytes.Equal(bom, []byte("\xef\xbb\xbf")) {
		_, _ = br.Discard(3)
	}
	return &registros{r: br}
}

// proximo devolve os campos do registro. Eles só valem até a chamada seguinte.
func (l *registros) proximo() ([][]byte, error) {
	const (
		inicioDoRegistro = iota
		inicioDoCampo
		noCampo
		entreAspas
		depoisDaAspa
	)
	l.dados, l.fins = l.dados[:0], l.fins[:0]
	estado := inicioDoRegistro
	for {
		c, err := l.r.ReadByte()
		if err == io.EOF {
			if estado == inicioDoRegistro {
				return nil, io.EOF
			}
			l.fins = append(l.fins, len(l.dados))
			return l.montar(), nil
		}
		if err != nil {
			return nil, err
		}
		if (c == '\n' || c == '\r') && estado != entreAspas {
			if c == '\r' {
				if p, _ := l.r.Peek(1); len(p) == 1 && p[0] == '\n' {
					_, _ = l.r.ReadByte()
				}
			}
			if estado != inicioDoRegistro {
				l.fins = append(l.fins, len(l.dados))
			}
			return l.montar(), nil
		}
		switch estado {
		case inicioDoRegistro, inicioDoCampo:
			switch c {
			case '"':
				estado = entreAspas
			case ';':
				l.fins = append(l.fins, len(l.dados))
				estado = inicioDoCampo
			default:
				l.dados = append(l.dados, c)
				estado = noCampo
			}
		case noCampo:
			if c == ';' {
				l.fins = append(l.fins, len(l.dados))
				estado = inicioDoCampo
			} else {
				l.dados = append(l.dados, c)
			}
		case entreAspas:
			if c == '"' {
				estado = depoisDaAspa
			} else {
				l.dados = append(l.dados, c)
			}
		case depoisDaAspa:
			switch c {
			case ';':
				l.fins = append(l.fins, len(l.dados))
				estado = inicioDoCampo
			case '"':
				l.dados = append(l.dados, c)
				estado = entreAspas
			default:
				l.dados = append(l.dados, c)
				estado = noCampo
			}
		}
	}
}

func (l *registros) montar() [][]byte {
	l.campos = l.campos[:0]
	inicio := 0
	for _, fim := range l.fins {
		l.campos = append(l.campos, l.dados[inicio:fim])
		inicio = fim
	}
	return l.campos
}
