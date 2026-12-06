package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"loccalterm/internal/domain"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestRunEmitsSequenceAndParsesLine(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a b.go")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := run([]string{f + ":42"}, env(map[string]string{"LOCCALTERM_TOKEN": "tk"}), &out, &errb); code != 0 {
		t.Fatalf("codigo %d: %s", code, errb.String())
	}
	tr := &domain.OpenTracker{Token: "tk"}
	got := tr.Feed(out.String())
	if len(got) != 1 || got[0].Path != f || got[0].Line != 42 {
		t.Fatalf("%+v (saida %q)", got, out.String())
	}
	out.Reset()
	if code := run([]string{"--line", "7", f}, env(map[string]string{"LOCCALTERM_TOKEN": "tk"}), &out, &errb); code != 0 {
		t.Fatal(code)
	}
	if got := (&domain.OpenTracker{Token: "tk"}).Feed(out.String()); len(got) != 1 || got[0].Line != 7 {
		t.Fatalf("%+v", got)
	}
}

func TestRunErrors(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"x"}, env(nil), &out, &errb); code != 2 || !strings.Contains(errb.String(), "loccalTERM") {
		t.Fatalf("fora do loccalTERM: %d %q", code, errb.String())
	}
	errb.Reset()
	e := env(map[string]string{"LOCCALTERM_TOKEN": "t", "LANG": "pt_BR.UTF-8"})
	if code := run([]string{filepath.Join(t.TempDir(), "nao-existe")}, e, &out, &errb); code != 1 || !strings.Contains(errb.String(), "inexistente") || out.Len() != 0 {
		t.Fatalf("arquivo inexistente: %d %q", code, errb.String())
	}
	for _, args := range [][]string{nil, {"--line"}, {"--line", "x", "a"}, {"--line", "0", "a"}} {
		if code := run(args, e, &out, &errb); code != 2 {
			t.Errorf("%v: codigo %d", args, code)
		}
	}
	if code := run([]string{"-h"}, e, &out, &errb); code != 0 {
		t.Fatal("ajuda deve sair com 0")
	}
}

func TestRunEditFlag(t *testing.T) {
	f := filepath.Join(t.TempDir(), "a.go")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := run([]string{"-e", f + ":3"}, env(map[string]string{"LOCCALTERM_TOKEN": "tk"}), &out, &errb); code != 0 {
		t.Fatal(code, errb.String())
	}
	got := (&domain.OpenTracker{Token: "tk"}).Feed(out.String())
	if len(got) != 1 || !got[0].Edit || got[0].Line != 3 {
		t.Fatalf("%+v", got)
	}
}
