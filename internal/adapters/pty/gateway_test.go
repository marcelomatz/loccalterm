//go:build windows

package pty_test

import (
	"strings"
	"sync"
	"testing"
	"time"

	"loccalterm/internal/adapters/pty"
	"loccalterm/internal/domain"
)

func TestGatewayRunsRealShellAndReportsExitCode(t *testing.T) {
	g := pty.NewGateway()
	var mu sync.Mutex
	var out strings.Builder
	exited := make(chan int, 1)
	g.SetHandlers(func(_, chunk string) { mu.Lock(); out.WriteString(chunk); mu.Unlock() },
		func(_ string, code int, _ string) { exited <- code })

	id, shell, err := g.Start(domain.StartOptions{Shell: "cmd.exe", Cols: 80, Rows: 24})
	if err != nil || id == "" || shell != "cmd.exe" {
		t.Fatalf("start: %q %q %v", id, shell, err)
	}
	if g.Count() != 1 {
		t.Fatal("count")
	}
	if err := g.Resize(id, 100, 30); err != nil {
		t.Fatal(err)
	}
	g.Write(id, "echo loccalterm-ok\r")
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		ok := strings.Contains(out.String(), "loccalterm-ok")
		mu.Unlock()
		if ok {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	mu.Lock()
	if !strings.Contains(out.String(), "loccalterm-ok") {
		t.Fatalf("output not received: %q", out.String())
	}
	mu.Unlock()

	g.Write(id, "exit 7\r")
	select {
	case code := <-exited:
		if code != 7 {
			t.Fatalf("exit code %d", code)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("exit event never arrived")
	}
	g.Close(id)
	g.CloseAll()
	if len(g.DetectShells()) == 0 {
		t.Fatal("must detect at least one shell")
	}
}

func TestGatewayStartFailure(t *testing.T) {
	g := pty.NewGateway()
	defer g.CloseAll()
	if _, _, err := g.Start(domain.StartOptions{Shell: "Z:\\nope\\nothing.exe"}); err == nil {
		t.Fatal("invalid shell must fail")
	}
}
