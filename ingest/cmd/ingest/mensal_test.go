package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrepararRecusaOrigemNaoLocal(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "db.remoto.exemplo")
	var out, errBuf bytes.Buffer
	code := run([]string{"preparar", "--ignorar-janela-contabil", "--copia-db", "copia"}, strings.NewReader(""), &out, &errBuf)
	if code == 0 {
		t.Fatalf("esperava recusa para origem não local, mas retornou código 0")
	}
	if !strings.Contains(errBuf.String(), "cópia local") {
		t.Fatalf("esperava mensagem mencionando cópia local, obteve: %s", errBuf.String())
	}
}
