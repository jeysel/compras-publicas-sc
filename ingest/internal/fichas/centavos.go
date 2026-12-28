package fichas

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// Centavos guarda dinheiro sem arredondar. No arquivo, é texto com duas casas.
type Centavos int64

// LerCentavos aceita "1234.5" e "-0.07". Vazio é zero. Mais de duas casas só passa
// quando sobram zeros.
func LerCentavos(s string) (Centavos, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return 0, errors.New("valor fora do formato")
	}
	r.Mul(r, big.NewRat(100, 1))
	if !r.IsInt() || !r.Num().IsInt64() {
		return 0, errors.New("valor com fração de centavo")
	}
	return Centavos(r.Num().Int64()), nil
}

func (c Centavos) String() string {
	sinal := ""
	if c < 0 {
		sinal, c = "-", -c
	}
	return fmt.Sprintf("%s%d.%02d", sinal, int64(c)/100, int64(c)%100)
}

// MarshalJSON grava como texto, para nenhum leitor passar por ponto flutuante.
func (c Centavos) MarshalJSON() ([]byte, error) { return json.Marshal(c.String()) }

// UnmarshalJSON lê o texto gravado por MarshalJSON.
func (c *Centavos) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	v, err := LerCentavos(s)
	*c = v
	return err
}
