package csvproc

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeTempFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "arquivo.csv")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
	return p
}

func TestNextRecord(t *testing.T) {
	cases := []struct {
		nome     string
		linhas   []string
		rec      []string
		reparado bool
		next     int
		falha    bool
	}{
		{"linha simples", []string{"a;b;c\n"}, []string{"a", "b", "c"}, false, 1, false},
		{"aspas escapadas com barra", []string{`a;"x \"y\"; z";c` + "\n"}, []string{"a", `x "y"; z`, "c"}, true, 1, false},
		{"campo em duas linhas", []string{"a;\"x\n", "y\";c\n", "d;e;f\n"}, []string{"a", "x\ny", "c"}, false, 2, false},
		{"duas linhas com aspas escapadas", []string{`a;"x \"` + "\n", `y\"";c` + "\n"}, []string{"a", "x \"\ny\"", "c"}, true, 2, false},
		{"campos a mais", []string{"a;b;c;d\n", "e;f;g\n"}, []string{"a", "b", "c", "d"}, false, 1, false},
		{"aspa nunca fechada", []string{"a;\"x;c\n", "d;e;f\n"}, nil, false, 1, true},
	}
	for _, tc := range cases {
		t.Run(tc.nome, func(t *testing.T) {
			rec, reparado, next, err := NextRecord(tc.linhas, 0, 3)
			if (err != nil) != tc.falha {
				t.Fatalf("erro = %v, falha esperada = %v", err, tc.falha)
			}
			if next != tc.next || reparado != tc.reparado {
				t.Fatalf("next = %d, reparado = %v", next, reparado)
			}
			if !tc.falha && !reflect.DeepEqual(rec, tc.rec) {
				t.Fatalf("rec = %q, esperado %q", rec, tc.rec)
			}
		})
	}
}

func TestReadTextDecodedArquivoVazio(t *testing.T) {
	if _, err := ReadTextDecoded(writeTempFile(t, ""), "utf-8"); err == nil {
		t.Fatal("esperava erro para arquivo vazio")
	}
}

func TestReadTextDecodedRemoveBOM(t *testing.T) {
	got, err := ReadTextDecoded(writeTempFile(t, "\xef\xbb\xbfnucontrato;objeto\n"), "utf-8")
	if err != nil || got != "nucontrato;objeto\n" {
		t.Fatalf("texto = %q, erro = %v", got, err)
	}
}
