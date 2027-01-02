package main

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// Spec 071: o pedido em andamento termina, e nenhuma conexão nova é aceita.
func TestServirTerminaOPedidoEmAndamento(t *testing.T) {
	chegou, liberar := make(chan struct{}), make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "início ")
		_ = http.NewResponseController(w).Flush()
		close(chegou)
		<-liberar
		_, _ = io.WriteString(w, "fim")
	})}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	endereco := ln.Addr().String()
	ctx, parar := context.WithCancel(context.Background())
	defer parar()
	saiu := make(chan error, 1)
	go func() { saiu <- servir(ctx, srv, ln, slog.New(slog.DiscardHandler)) }()

	type resposta struct {
		corpo string
		erro  error
	}
	veio := make(chan resposta, 1)
	go func() {
		r, err := http.Get("http://" + endereco)
		if err != nil {
			veio <- resposta{erro: err}
			return
		}
		defer r.Body.Close()
		b, err := io.ReadAll(r.Body)
		veio <- resposta{string(b), err}
	}()
	<-chegou
	parar()

	limite := time.Now().Add(5 * time.Second)
	for {
		c, err := net.Dial("tcp", endereco)
		if err != nil {
			break
		}
		_ = c.Close()
		if time.Now().After(limite) {
			t.Fatal("ainda aceita conexões depois do sinal")
		}
		time.Sleep(5 * time.Millisecond)
	}
	select {
	case <-saiu:
		t.Fatal("encerrou com um pedido em andamento")
	default:
	}

	close(liberar)
	if r := <-veio; r.erro != nil || r.corpo != "início fim" {
		t.Fatalf("resposta cortada: %q, erro %v", r.corpo, r.erro)
	}
	if err := <-saiu; err != nil {
		t.Fatal(err)
	}
}

// Spec 071: com a resposta já escrita, mas ainda no buffer do kernel, o processo não pode sair: a
// rede do pod some com ele, e quem lê devagar ficaria sem o fim.
func TestServirEsperaAEntregaDaResposta(t *testing.T) {
	const tamanho = 1 << 20
	escreveu := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(tamanho))
		_, _ = w.Write(make([]byte, tamanho))
		close(escreveu)
	}), ConnContext: func(ctx context.Context, c net.Conn) context.Context {
		_ = c.(interface{ SetWriteBuffer(int) error }).SetWriteBuffer(2 * tamanho)
		return ctx
	}}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, parar := context.WithCancel(context.Background())
	defer parar()
	saiu := make(chan error, 1)
	go func() { saiu <- servir(ctx, srv, ln, slog.New(slog.DiscardHandler)) }()

	d := net.Dialer{Control: func(_, _ string, rc syscall.RawConn) error {
		return rc.Control(func(fd uintptr) { _ = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF, 8192) })
	}}
	c, err := d.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = io.WriteString(c, "GET / HTTP/1.1\r\nHost: x\r\n\r\n")
	select {
	case <-escreveu:
	case <-time.After(5 * time.Second):
		t.Skip("o sistema não aceitou a resposta inteira no buffer")
	}
	parar()
	select {
	case <-saiu:
		t.Fatal("saiu com a resposta ainda no buffer")
	case <-time.After(time.Second):
	}
	r, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := io.Copy(io.Discard, r.Body); err != nil || n != tamanho {
		t.Fatalf("chegaram %d bytes, erro %v", n, err)
	}
	select {
	case err := <-saiu:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("não saiu depois da entrega")
	}
}

// Spec 071: se o período do pod for menor, o kubelet mata o processo no meio.
func TestPeriodoDoPodCobreAPausaEOEncerramento(t *testing.T) {
	yaml, err := os.ReadFile("../../../deploy/k8s/base/deployment.yaml")
	if err != nil {
		t.Fatal(err)
	}
	segundos := func(padrao string) time.Duration {
		m := regexp.MustCompile(padrao).FindSubmatch(yaml)
		if m == nil {
			t.Fatalf("deployment.yaml sem %s", padrao)
		}
		n, _ := strconv.Atoi(string(m[1]))
		return time.Duration(n) * time.Second
	}
	periodo := segundos(`terminationGracePeriodSeconds: (\d+)`)
	pausa := segundos(`preStop:\s+sleep:\s+seconds: (\d+)`)
	if periodo < pausa+prazoEncerramento {
		t.Fatalf("o pod tem %s, mas a pausa (%s) e o encerramento (%s) somam mais", periodo, pausa, prazoEncerramento)
	}
}
