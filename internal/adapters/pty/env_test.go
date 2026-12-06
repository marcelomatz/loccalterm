package pty

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSessionEnvKeepsExtraAndPutsCliOnPath(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skip("sem executavel")
	}
	cli := filepath.Join(filepath.Dir(exe), cliName)
	if err := os.WriteFile(cli, []byte("x"), 0o755); err != nil {
		t.Skip("diretorio do teste nao e gravavel")
	}
	defer os.Remove(cli)
	env := sessionEnv(map[string]string{"LOCCALTERM_TOKEN": "t"})
	if env["LOCCALTERM_TOKEN"] != "t" {
		t.Fatalf("variavel extra perdida: %v", env)
	}
	found := false
	for k, v := range env {
		if strings.EqualFold(k, "path") && strings.HasPrefix(v, filepath.Dir(exe)+string(os.PathListSeparator)) {
			found = true
		}
	}
	if !found {
		t.Fatalf("PATH sem a pasta do app: %v", env)
	}
	os.Remove(cli)
	if env := sessionEnv(nil); len(env) != 0 {
		t.Fatalf("sem loccal ao lado do exe, o PATH nao muda: %v", env)
	}
}
