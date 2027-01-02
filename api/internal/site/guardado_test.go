package site

import (
	"context"
	"log/slog"
	"testing"
	"time"
)

// Um dado que a montagem não esperava pode dar pânico: vira erro, não fica guardado e o processo segue.
func TestGuardadoTransformaPanicoEmErro(t *testing.T) {
	s := NewStore(nil, time.Minute, slog.New(slog.DiscardHandler))
	_, err := guardado(context.Background(), s, "x", func(context.Context) ([]byte, error) {
		var nada *int
		return make([]byte, *nada), nil
	})
	if err == nil {
		t.Fatal("o pânico não virou erro")
	}
	v, err := guardado(context.Background(), s, "x", func(context.Context) ([]byte, error) { return []byte("ok"), nil })
	if err != nil || string(v) != "ok" {
		t.Fatalf("depois do pânico = %q, %v", v, err)
	}
}
