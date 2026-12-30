// Package portal faz os pedidos ao portal de transparência: um por vez, com pausa
// depois de cada resposta, e com parada total quando a fonte recusa o acesso.
//
// A resposta pode trazer dado pessoal. Nem os logs nem as mensagens de erro levam
// trecho dela.
package portal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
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
	// Registro, se houver, recebe cada pedido feito, inclusive os que falharam.
	Registro func(Pedido)
}

// Pedido é o que se guarda de cada pedido. O resultado nunca leva trecho da resposta.
type Pedido struct {
	Endereco  string
	Resultado string // "HTTP 200" ou o motivo da falha
	Bytes     int64
	SHA256    string // só de arquivo
}

func (c Cliente) registrar(endereco string, bytes int64, hashHex string, err error) {
	if c.Registro == nil {
		return
	}
	p := Pedido{Endereco: endereco, Resultado: "HTTP 200", Bytes: bytes, SHA256: hashHex}
	if err != nil {
		p.Resultado = err.Error()
	}
	c.Registro(p)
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
		c.registrar(endereco, int64(len(corpo)), "", err)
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

// Arquivo baixa um CSV ou arquivo binário para destPath de forma atômica,
// aplicando as mesmas regras de pausa, parada imediata (401/403/429/444/CAPTCHA)
// e até 3 tentativas para 5xx e falha de rede (spec 057, R13).
func (c Cliente) Arquivo(ctx context.Context, endereco, destPath string, log *slog.Logger) (string, int64, error) {
	var ultimo error
	for tentativa := 1; tentativa <= TentativasPorPedido; tentativa++ {
		if tentativa > 1 {
			if err := esperar(ctx, c.Pausa*time.Duration(5*(tentativa-1))); err != nil {
				return "", 0, err
			}
		}
		hashHex, tamanho, repetir, err := c.pedirArquivo(ctx, endereco, destPath)
		c.registrar(endereco, tamanho, hashHex, err)
		if errEspera := esperar(ctx, c.Pausa); errEspera != nil {
			return "", 0, errEspera
		}
		if err == nil {
			return hashHex, tamanho, nil
		}
		if !repetir {
			return "", 0, err
		}
		ultimo = err
		if log != nil {
			log.Warn("download falhou", "tentativa", tentativa, "erro", err)
		}
	}
	return "", 0, ultimo
}

func (c Cliente) pedirArquivo(ctx context.Context, endereco, destPath string) (hashHex string, tamanho int64, repetir bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco, nil)
	if err != nil {
		return "", 0, false, errors.New("endereço inválido")
	}
	req.Header.Set("User-Agent", c.Agente)
	req.Header.Set("Accept", "text/csv,application/octet-stream,*/*")

	cliente := *c.HTTP
	cliente.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := cliente.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", 0, false, ctx.Err()
		}
		return "", 0, true, errors.New("sem resposta da fonte")
	}
	defer resp.Body.Close()

	switch s := resp.StatusCode; {
	case s >= 500:
		inicio, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		if verificaHumano.Match(inicio) {
			return "", 0, false, fmt.Errorf("HTTP %d: %w", s, ErrParar)
		}
		return "", 0, true, fmt.Errorf("HTTP %d", s)
	case s != http.StatusOK:
		return "", 0, false, fmt.Errorf("HTTP %d: %w", s, ErrParar)
	}

	// Lê os primeiros bytes para detectar página de verificação humana retornada com HTTP 200.
	amostra := make([]byte, 4096)
	nAmostra, readErr := io.ReadFull(resp.Body, amostra)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return "", 0, true, errors.New("resposta interrompida")
	}
	amostra = amostra[:nAmostra]
	if verificaHumano.Match(amostra) {
		return "", 0, false, fmt.Errorf("verificação humana detectada: %w", ErrParar)
	}

	tmpPath := destPath + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", 0, false, fmt.Errorf("erro ao criar arquivo temporário: %w", err)
	}
	h := sha256.New()
	mw := io.MultiWriter(f, h)

	n1, err := mw.Write(amostra)
	if err != nil {
		f.Close()
		os.Remove(tmpPath)
		return "", 0, false, fmt.Errorf("erro ao gravar arquivo: %w", err)
	}
	n2, err := io.Copy(mw, resp.Body)
	if err != nil {
		f.Close()
		os.Remove(tmpPath)
		if ctx.Err() != nil {
			return "", 0, false, ctx.Err()
		}
		return "", 0, true, errors.New("resposta interrompida")
	}
	if err := f.Close(); err != nil {
		os.Remove(tmpPath)
		return "", 0, false, fmt.Errorf("erro ao fechar arquivo: %w", err)
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		os.Remove(tmpPath)
		return "", 0, false, fmt.Errorf("erro ao mover arquivo baixado: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil)), int64(n1) + n2, false, nil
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
