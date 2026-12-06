//go:build windows

package pty_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"loccalterm/internal/adapters/pty"
	"loccalterm/internal/domain"
)

func TestProcessCwdFollowsCdInRealShell(t *testing.T) {
	g := pty.NewGateway()
	g.SetHandlers(func(string, string) {}, func(string, int, string) {})
	dir := t.TempDir()
	id, _, err := g.Start(domain.StartOptions{Shell: "cmd.exe", Cwd: dir, Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	defer g.CloseAll()

	got, err := g.ProcessCwd(id)
	if err != nil || !strings.EqualFold(got, dir) {
		t.Fatalf("cwd inicial %q (%v), esperado %q", got, err, dir)
	}
	g.Write(id, `cd /d C:\Windows`+"\r")
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if got, _ = g.ProcessCwd(id); strings.EqualFold(got, `C:\Windows`) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !strings.EqualFold(got, `C:\Windows`) {
		t.Fatalf("cwd apos cd: %q", got)
	}
	if _, err := g.ProcessCwd("inexistente"); err == nil {
		t.Fatal("sessao inexistente deveria falhar")
	}
}

// O Git for Windows usa um launcher (bin\bash.exe) que cria o bash real como filho: o cwd tem de ser o do filho.
func TestProcessCwdThroughGitBashLauncher(t *testing.T) {
	const bash = `C:\Program Files\Git\bin\bash.exe`
	if _, err := os.Stat(bash); err != nil {
		t.Skip("Git Bash nao instalado")
	}
	g := pty.NewGateway()
	g.SetHandlers(func(string, string) {}, func(string, int, string) {})
	id, _, err := g.Start(domain.StartOptions{Shell: bash, Cwd: t.TempDir(), Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	defer g.CloseAll()
	time.Sleep(1500 * time.Millisecond)
	g.Write(id, "cd /c/Windows\r")
	var got string
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if got, _ = g.ProcessCwd(id); strings.EqualFold(got, `C:\Windows`) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("cwd = %q", got)
}
