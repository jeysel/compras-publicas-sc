package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCLIHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--help"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if !strings.Contains(stdout.String(), "gen-seed") || !strings.Contains(stdout.String(), "upsert") {
		t.Fatalf("unexpected help output: %s", stdout.String())
	}
}

func TestCLISubcomandoDesconhecido(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"process"}, strings.NewReader(""), &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
}
