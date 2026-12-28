// Package portal faz os pedidos ao portal de transparência: um por vez, com pausa
// depois de cada resposta, e com parada total quando a fonte recusa o acesso.
//
// A resposta pode trazer dado pessoal. Nem os logs nem as mensagens de erro levam
// trecho dela.
package portal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"time"
)

// TentativasPorPedido vale para falha de rede e 5xx.
const (
	TentativasPorPedido = 3
	maximoDaResposta    = 32 << 20
)

// ErrParar indica que a fonte recusou o acesso ou pediu verificação humana. A
// leitura inteira para e não tenta de novo.
var ErrParar = errors.New("a fonte recusou o acesso ou pediu verificação humana")

var verificaHumano = regexp.MustCompile(`(?i)captcha|cf-chl|challenge|verifica[^ ]* humana`)

// Cliente faz um pedido por vez e espera Pausa depois de cada resposta.
type Cliente struct {
	Agente string
	Pausa  time.Duration
	HTTP   *http.Client
}

// JSON devolve o corpo de uma resposta 200 que seja um objeto JSON. Tenta de novo, com
// espera crescente, só em falha de rede e 5xx.
func (c Cliente) JSON(ctx context.Context, endereco string, log *slog.Logger) ([]byte, error) {
	var ultimo error
	for tentativa := 1; tentativa <= TentativasPorPedido; tentativa++ {
		if tentativa > 1 {
			if err := esperar(ctx, c.Pausa*time.Duration(5*(tentativa-1))); err != nil {
				return nil, err
			}
		}
		corpo, repetir, err := c.pedir(ctx, endereco)
		if errEspera := esperar(ctx, c.Pausa); errEspera != nil {
			return nil, errEspera
		}
		if err == nil {
			return corpo, nil
		}
		if !repetir {
			return nil, err
		}
		ultimo = err
		log.Warn("pedido falhou", "tentativa", tentativa, "erro", err)
	}
	return nil, ultimo
}

func (c Cliente) pedir(ctx context.Context, endereco string) (corpo []byte, repetir bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco, nil)
	if err != nil {
		return nil, false, errors.New("endereço inválido")
	}
	req.Header.Set("User-Agent", c.Agente)
	req.Header.Set("Accept", "application/json")

	// Redirecionamento não é seguido: costuma levar a login ou verificação.
	cliente := *c.HTTP
	cliente.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := cliente.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, false, ctx.Err()
		}
		return nil, true, errors.New("sem resposta da fonte")
	}
	defer resp.Body.Close()

	switch s := resp.StatusCode; {
	case s >= 500:
		// Página de verificação também chega como 503.
		inicio, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		if verificaHumano.Match(inicio) {
			return nil, false, fmt.Errorf("HTTP %d: %w", s, ErrParar)
		}
		return nil, true, fmt.Errorf("HTTP %d", s)
	case s != http.StatusOK:
		return nil, false, fmt.Errorf("HTTP %d: %w", s, ErrParar)
	}

	corpo, err = io.ReadAll(io.LimitReader(resp.Body, maximoDaResposta))
	if err != nil {
		if ctx.Err() != nil {
			return nil, false, ctx.Err()
		}
		return nil, true, errors.New("resposta interrompida")
	}
	if inicio := bytes.TrimSpace(corpo); len(inicio) == 0 || inicio[0] != '{' {
		return nil, false, fmt.Errorf("a resposta não é JSON: %w", ErrParar)
	}
	return corpo, false, nil
}

func esperar(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
