package domain

import (
	"math"
	"strings"
	"testing"
)

func feedAll(l *LineReconstructor, chunks ...string) []Submitted {
	var out []Submitted
	for _, c := range chunks {
		out = append(out, l.Feed(c)...)
	}
	return out
}

func TestLineReconstructorBasics(t *testing.T) {
	cases := []struct {
		name   string
		input  []string
		expect []string
	}{
		{"simples", []string{"git status\r"}, []string{"git status"}},
		{"teclas em pedacos", []string{"gi", "t ", "log", "\r"}, []string{"git log"}},
		{"backspace", []string{"gitt\x7f status\r"}, []string{"git status"}},
		{"backspace antigo", []string{"lss\b\r"}, []string{"ls"}},
		{"ctrl+u limpa", []string{"lixo\x15ls -la\r"}, []string{"ls -la"}},
		{"ctrl+w apaga palavra", []string{"git status foo\x17\r"}, []string{"git status"}},
		{"ctrl+c descarta", []string{"rm -rf x\x03ls\r"}, []string{"ls"}},
		{"crlf conta uma vez", []string{"ls\r\n"}, []string{"ls"}},
		{"dois comandos", []string{"a\rb\r"}, []string{"a", "b"}},
		{"linha vazia ignorada", []string{"\r\r"}, nil},
		{"utf8", []string{"echo ação\r"}, []string{"echo ação"}},
		{"colagem com quebra vira espaco", []string{"\x1b[200~echo a\necho b\x1b[201~\r"}, []string{"echo a echo b"}},
		{"seta nao vira texto mas invalida a linha", []string{"ls\x1b[A\r"}, nil},
		{"depois da invalida volta ao normal", []string{"ls\x1b[D\r", "pwd\r"}, []string{"pwd"}},
		{"tab invalida", []string{"gi\t\r"}, nil},
		{"osc ignorado", []string{"\x1b]0;titulo\x07ls\r"}, []string{"ls"}},
		{"ss3 invalida", []string{"ls\x1bOA\r"}, nil},
		{"esc solto nao quebra", []string{"\x1bxls\r"}, []string{"ls"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var l LineReconstructor
			var got []string
			for _, s := range feedAll(&l, c.input...) {
				got = append(got, s.Command)
			}
			if strings.Join(got, "|") != strings.Join(c.expect, "|") {
				t.Fatalf("got %q want %q", got, c.expect)
			}
		})
	}
}

func TestLineReconstructorSecretMode(t *testing.T) {
	var l LineReconstructor
	l.SetSecret(true)
	if !l.Secret() {
		t.Fatal("secret mode must be on")
	}
	subs := l.Feed("hunter2\r")
	if len(subs) != 1 || !subs[0].Secret || subs[0].Command != "" {
		t.Fatalf("secret line must be flagged and empty, got %+v", subs)
	}
	if l.Secret() {
		t.Fatal("secret mode must end after the line")
	}
	subs = l.Feed("ls\r")
	if len(subs) != 1 || subs[0].Command != "ls" {
		t.Fatalf("normal input must resume, got %+v", subs)
	}
}

func TestLooksLikeSecretPrompt(t *testing.T) {
	yes := []string{"[sudo] password for ana: ", "Password:", "Enter passphrase for key '/home/a/.ssh/id': ", "Senha: ", "\x1b[1mPassword\x1b[0m: ", "ls\r\nPassword: "}
	no := []string{"", "C:\\> ", "$ ", "the password is stored in vault\n", "Downloading token list..."}
	for _, s := range yes {
		if !LooksLikeSecretPrompt(s) {
			t.Errorf("should detect secret prompt: %q", s)
		}
	}
	for _, s := range no {
		if LooksLikeSecretPrompt(s) {
			t.Errorf("should not detect secret prompt: %q", s)
		}
	}
	if LooksLikeSecretPrompt(strings.Repeat("x", 300) + " password:") {
		t.Error("very long lines are not prompts")
	}
}

func TestStripANSI(t *testing.T) {
	in := "\x1b[32mok\x1b[0m \x1b]0;title\x07done\x1b[?25h"
	if got := StripANSI(in); got != "ok done" {
		t.Fatalf("got %q", got)
	}
}

func fakeEntropy(tok string) float64 {
	counts := map[rune]float64{}
	for _, r := range tok {
		counts[r]++
	}
	n := float64(len([]rune(tok)))
	h := 0.0
	for _, c := range counts {
		p := c / n
		h -= p * math.Log2(p)
	}
	return h
}

func TestRedactSecrets(t *testing.T) {
	cases := []struct{ in, mustNotContain string }{
		{"mysql -u root --password hunter2", "hunter2"},
		{"mysql --password=hunter2 db", "hunter2"},
		{"curl -H 'Authorization: Bearer abcdef123456789' x", "abcdef123456789"},
		{"export API_KEY=s3cr3tvalue", "s3cr3tvalue"},
		{"export GITHUB_TOKEN=\"abc def\"", "abc def"},
		{"git clone https://user:p4ss@host/repo.git", "p4ss"},
		{"echo ghp_abcdefghijklmnopqrstuvwxyz0123456789", "ghp_abcdefghijklmnopqrstuvwxyz0123456789"},
		{"aws s3 ls --profile x AKIAABCDEFGHIJKLMNOP", "AKIAABCDEFGHIJKLMNOP"},
		{"deploy Zx9fQ2LmP7vB3nK8tR5yW1cH6jD4aS0g", "Zx9fQ2LmP7vB3nK8tR5yW1cH6jD4aS0g"},
	}
	for _, c := range cases {
		out := RedactSecrets(c.in, fakeEntropy)
		if strings.Contains(out, c.mustNotContain) {
			t.Errorf("secret leaked: in=%q out=%q", c.in, out)
		}
		if !strings.Contains(out, Redacted) {
			t.Errorf("expected marker in %q", out)
		}
	}
	keep := []string{
		"git status", "ls -la /usr/local/bin", "cd C:\\Users\\ana\\Documents\\projetos\\longo\\caminho",
		"cat /home/ana/projetos/loccalterm/internal/domain/redact_test.go", "go test ./... -cover",
		"curl https://example.com/a/very/long/path/that/is/not/secret/at/all",
	}
	for _, in := range keep {
		if out := RedactSecrets(in, fakeEntropy); out != in {
			t.Errorf("must not change %q, got %q", in, out)
		}
	}
	if out := RedactSecrets("deploy Zx9fQ2LmP7vB3nK8tR5yW1cH6jD4aS0g", nil); strings.Contains(out, Redacted) {
		t.Error("without entropy func only pattern rules apply")
	}
}

func TestAIConfigNormalize(t *testing.T) {
	c := AIConfig{Host: "  ", Temperature: 9, NumCtx: 1, TimeoutSec: 99999, EnabledModels: []string{" a ", "a", "", "b"}, DefaultModel: "zzz"}
	c.Normalize()
	if c.Host != DefaultOllamaHost || c.Temperature != 2 || c.NumCtx != 512 || c.TimeoutSec != 900 {
		t.Fatalf("unexpected normalize: %+v", c)
	}
	if len(c.EnabledModels) != 2 || c.DefaultModel != "a" {
		t.Fatalf("models/default wrong: %+v", c)
	}
	if !c.ModelEnabled("b") || c.ModelEnabled("zzz") {
		t.Fatal("ModelEnabled mismatch")
	}
	c.EnabledModels = nil
	c.Normalize()
	if c.DefaultModel != "" {
		t.Fatal("no models means no default")
	}
	if d := DefaultAIConfig(); d.Enabled {
		t.Fatal("AI must be off by default")
	}
	z := AIConfig{}
	z.Normalize()
	if z.NumCtx != 4096 || z.TimeoutSec != 120 || z.KeepAlive != "5m" {
		t.Fatalf("zero values must take defaults, got %+v", z)
	}
}

func TestHostNormalization(t *testing.T) {
	cases := map[string]string{
		"":                        DefaultOllamaHost,
		"localhost":               "http://localhost:11434",
		"192.168.0.5:8080":        "http://192.168.0.5:8080",
		"http://127.0.0.1:11434/": "http://127.0.0.1:11434",
		"https://ollama.lan":      "https://ollama.lan",
		"ftp://x":                 DefaultOllamaHost,
		"http://":                 DefaultOllamaHost,
	}
	for in, want := range cases {
		if got := NormalizeHost(in); got != want {
			t.Errorf("NormalizeHost(%q)=%q want %q", in, got, want)
		}
	}
	for _, h := range []string{"localhost", "127.0.0.1:11434", "http://[::1]:11434"} {
		if !IsLoopbackHost(h) {
			t.Errorf("%q should be loopback", h)
		}
	}
	for _, h := range []string{"192.168.0.5", "https://ollama.lan", "10.0.0.1:11434"} {
		if IsLoopbackHost(h) {
			t.Errorf("%q should not be loopback", h)
		}
	}
}

func TestSettingsNormalize(t *testing.T) {
	s := Settings{Locale: "xx", Terminal: TerminalSettings{Scrollback: 5, FontSize: 99, LineHeight: 9, TreeFontSize: 1}}
	s.Normalize()
	d := DefaultSettings()
	if s.SchemaVersion != CurrentSettingsSchema || s.Locale != "pt-BR" {
		t.Fatalf("schema/locale: %+v", s)
	}
	if s.Terminal.Scrollback != 500 || s.Terminal.FontSize != 28 || s.Terminal.LineHeight != d.Terminal.LineHeight || s.Terminal.TreeFontSize != 10 {
		t.Fatalf("clamps wrong: %+v", s.Terminal)
	}
	if s.Terminal.FontFamily == "" || s.Terminal.PresetID == "" || s.Terminal.StartupPath == "" || s.Terminal.EditorCmd == "" {
		t.Fatalf("empty strings must take defaults: %+v", s.Terminal)
	}
	if d.AI.Enabled {
		t.Fatal("default settings must keep AI off")
	}
}
