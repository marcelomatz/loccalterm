//go:build windows

package pty_test

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"loccalterm/internal/adapters/pty"
	"loccalterm/internal/domain"
)

// Medicao real (ConPTY + cmd.exe): latencia de eco de teclado e vazao de saida.
// Roda so com LOCCALTERM_PERF=1 para nao deixar a suite dependente de maquina:
//
//	$env:LOCCALTERM_PERF="1"; go test -run TestPerf -v ./internal/adapters/pty
func TestPerfKeyboardLatencyAndThroughput(t *testing.T) {
	if os.Getenv("LOCCALTERM_PERF") != "1" {
		t.Skip("defina LOCCALTERM_PERF=1 para medir")
	}
	g := pty.NewGateway()
	var mu sync.Mutex
	var out strings.Builder
	total := 0
	g.SetHandlers(func(_, c string) {
		mu.Lock()
		out.WriteString(c)
		total += len(c)
		if out.Len() > 8192 {
			tail := out.String()[out.Len()-1024:]
			out.Reset()
			out.WriteString(tail)
		}
		mu.Unlock()
	}, func(string, int, string) {})
	id, _, err := g.Start(domain.StartOptions{Shell: "cmd.exe", Cols: 120, Rows: 30})
	if err != nil {
		t.Fatal(err)
	}
	defer g.CloseAll()
	waitFor := func(s string, d time.Duration) bool {
		end := time.Now().Add(d)
		for time.Now().Before(end) {
			mu.Lock()
			ok := strings.Contains(out.String(), s)
			mu.Unlock()
			if ok {
				return true
			}
			time.Sleep(200 * time.Microsecond)
		}
		return false
	}
	g.Write(id, "echo ready\r")
	if !waitFor("ready", 8*time.Second) {
		t.Fatal("shell nao respondeu")
	}

	// Latencia: cada tecla e um caractere distinto no fim do buffer; mede ate o eco aparecer.
	const n = 100
	lat := make([]time.Duration, 0, n)
	for i := 0; i < n; i++ {
		mu.Lock()
		before := total
		mu.Unlock()
		start := time.Now()
		g.Write(id, "x")
		end := time.Now().Add(2 * time.Second)
		for time.Now().Before(end) {
			mu.Lock()
			grew := total > before
			mu.Unlock()
			if grew {
				break
			}
			time.Sleep(100 * time.Microsecond)
		}
		lat = append(lat, time.Since(start))
		time.Sleep(5 * time.Millisecond)
	}
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	t.Logf("latencia do eco (n=%d): p50=%v p95=%v max=%v", n, lat[n/2], lat[n*95/100], lat[n-1])
	g.Write(id, "\x03\r")
	time.Sleep(300 * time.Millisecond)

	// Vazao: imprime um arquivo de 16 MiB e espera o marcador final.
	f := filepath.Join(t.TempDir(), "big.txt")
	line := strings.Repeat("0123456789abcdef", 7) + "\r\n"
	if err := os.WriteFile(f, []byte(strings.Repeat(line, (16<<20)/len(line))), 0o600); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	out.Reset()
	startBytes := total
	mu.Unlock()
	start := time.Now()
	g.Write(id, "type \""+f+"\" & echo FIM-VA^ZAO\r")
	if !waitFor("FIM-VAZAO", 120*time.Second) {
		mu.Lock()
		t.Fatalf("saida nao terminou: total=%d cauda=%q", total-startBytes, out.String())
		mu.Unlock()
	}
	el := time.Since(start)
	mu.Lock()
	got := total - startBytes
	mu.Unlock()
	t.Logf("vazao: %.1f MiB recebidos em %v = %.1f MiB/s", float64(got)/(1<<20), el.Round(time.Millisecond), float64(got)/(1<<20)/el.Seconds())
}
