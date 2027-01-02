package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"regexp"
	"strconv"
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
