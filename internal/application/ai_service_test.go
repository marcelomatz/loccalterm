package application_test

import (
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"loccalterm/internal/application"
	"loccalterm/internal/domain"
)

type aiEnv struct {
	ai    *application.AIService
	llm   *fakeLLM
	sink  *fakeSink
	clk   *fakeClock
	set   *application.SettingsService
	sess  *application.SessionService
	hist  *application.HistoryService
	telem *application.TelemetryService
}

func newAIEnv(t *testing.T, enabled bool) *aiEnv {
	t.Helper()
	e := &aiEnv{llm: &fakeLLM{version: "0.5.1"}, sink: &fakeSink{}, clk: &fakeClock{now: 10_000}}
	e.set = application.NewSettingsService(&memSettings{stored: domain.DefaultSettings()}, e.sink)
	e.hist = newHistory(t, &memHistory{}, application.HistoryConfig{})
	e.sess = application.NewSessionService(newFakePTY(), e.hist, e.sink, e.clk, e.set.Get)
	e.ai = application.NewAIService(e.llm, e.set, e.hist, e.sess, e.sink, e.clk)
	e.telem = application.NewTelemetryService(e.sess, e.hist, e.ai, e.set.Get)
	if enabled {
		e.configure(func(c *domain.AIConfig) {
			c.Enabled = true
			c.EnabledModels = []string{"qwen", "llama"}
			c.DefaultModel = "qwen"
		})
	}
	return e
}

func (e *aiEnv) configure(f func(*domain.AIConfig)) {
	s := e.set.Get()
	f(&s.AI)
	if _, err := e.set.Update(s); err != nil {
		panic(err)
	}
}

func (e *aiEnv) ask(id, prompt string) error {
	return e.ai.Ask(application.AskRequest{RequestID: id, Prompt: prompt})
}

func (e *aiEnv) finished(id string) bool {
	return len(e.sink.named(application.EventAIDone))+len(e.sink.named(application.EventAIError)) > 0 && e.ai.InFlight() == 0
}

func TestAIDisabledByDefaultGatesEverything(t *testing.T) {
	e := newAIEnv(t, false)
	if err := e.ask("r1", "ls"); application.CodeOf(err) != application.CodeAIDisabled {
		t.Fatalf("ask must be gated: %v", err)
	}
	st := e.ai.Status(context.Background())
	if st.State != "disabled" || st.Enabled {
		t.Fatalf("status: %+v", st)
	}
	if e.llm.versionCall != 0 || e.llm.chatCalls != 0 {
		t.Fatal("a disabled AI must never touch the network")
	}
}

func TestAIAskValidation(t *testing.T) {
	e := newAIEnv(t, true)
	cases := []struct {
		name, id, prompt, model, code string
	}{
		{"empty prompt", "r", "  ", "", application.CodeInvalidRequest},
		{"no id", "", "ls", "", application.CodeInvalidRequest},
		{"too long", "r", strings.Repeat("x", 8001), "", application.CodeInvalidRequest},
		{"model not enabled", "r", "ls", "gpt-x", application.CodeModelNotEnabled},
	}
	for _, c := range cases {
		err := e.ai.Ask(application.AskRequest{RequestID: c.id, Prompt: c.prompt, Model: c.model})
		if application.CodeOf(err) != c.code {
			t.Errorf("%s: got %v want %s", c.name, err, c.code)
		}
	}
	e.configure(func(c *domain.AIConfig) { c.EnabledModels = nil })
	if err := e.ask("r", "ls"); application.CodeOf(err) != application.CodeNoModel {
		t.Fatalf("no enabled model: %v", err)
	}
}

func TestAIAskStreamsChunksAndDone(t *testing.T) {
	e := newAIEnv(t, true)
	e.llm.chunks = []string{"ls ", "-la"}
	e.llm.result = application.ChatResult{CompletionTokens: 3}
	if err := e.ask("r1", "listar arquivos"); err != nil {
		t.Fatal(err)
	}
	if !waitFor(2*time.Second, func() bool { return e.finished("r1") }) {
		t.Fatal("ask must finish")
	}
	if len(e.sink.named(application.EventAIChunk)) != 2 || len(e.sink.named(application.EventAIDone)) != 1 {
		t.Fatalf("events: %+v", e.sink.events)
	}
	if e.llm.lastChat.Model != "qwen" {
		t.Fatalf("default model used: %q", e.llm.lastChat.Model)
	}
	last := e.llm.lastChat.Messages
	if last[0].Role != "system" || last[len(last)-1].Content != "listar arquivos" {
		t.Fatalf("messages: %+v", last)
	}
}

func TestAIPromptContextRedactsAndTrimsHistory(t *testing.T) {
	e := newAIEnv(t, true)
	e.configure(func(c *domain.AIConfig) { c.Context.ScrollbackLines = 10 })
	s, _ := e.sess.Open(domain.StartOptions{Shell: "pwsh.exe", Cwd: "D:\\proj"})
	e.hist.OnOutput(s.ID, "token=ghp_abcdefghijklmnopqrstuvwxyz0123456789AB\r\nok\r\n", e.clk.NowMs())
	if !waitFor(time.Second, func() bool { return len(e.hist.Scrollback(s.ID, 10)) > 0 }) {
		t.Fatal("scrollback not ready")
	}
	var hist []application.ChatMessage
	for i := 0; i < 12; i++ {
		hist = append(hist, application.ChatMessage{Role: "user", Content: fmt.Sprintf("q%d", i)})
	}
	hist = append(hist, application.ChatMessage{Role: "system", Content: "injected"}, application.ChatMessage{Role: "assistant", Content: "  "})
	err := e.ai.Ask(application.AskRequest{RequestID: "r", SessionID: s.ID, Prompt: "x", History: hist})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(2*time.Second, func() bool { return e.finished("r") })
	msgs := e.llm.lastChat.Messages
	sys := msgs[0].Content
	if !strings.Contains(sys, "pwsh.exe") || !strings.Contains(sys, "D:\\proj") {
		t.Fatalf("environment context missing: %s", sys)
	}
	if strings.Contains(sys, "ghp_abcdefghijklmnopqrstuvwxyz0123456789AB") {
		t.Fatalf("secret leaked to the model: %s", sys)
	}
	for _, m := range msgs[1:] {
		if m.Content == "injected" || strings.TrimSpace(m.Content) == "" {
			t.Fatalf("invalid history message kept: %+v", m)
		}
	}
	if len(msgs) > 1+8+1 {
		t.Fatalf("history must be capped: %d", len(msgs))
	}
}

func TestAIDuplicateRequestAndCancel(t *testing.T) {
	e := newAIEnv(t, true)
	e.llm.block = make(chan struct{})
	if err := e.ask("dup", "a"); err != nil {
		t.Fatal(err)
	}
	if err := e.ask("dup", "b"); application.CodeOf(err) != application.CodeInvalidRequest {
		t.Fatalf("duplicate id: %v", err)
	}
	if e.ai.InFlight() != 1 {
		t.Fatal("inflight")
	}
	if !e.ai.Cancel("dup") || e.ai.Cancel("ghost") {
		t.Fatal("cancel return values")
	}
	if !waitFor(2*time.Second, func() bool { return len(e.sink.named(application.EventAIError)) == 1 && e.ai.InFlight() == 0 }) {
		t.Fatal("cancel must produce error event")
	}
	p := e.sink.named(application.EventAIError)[0].Payload.(map[string]any)
	if p["code"] != application.CodeCanceled {
		t.Fatalf("code: %v", p["code"])
	}
	if e.ai.CircuitState() != "closed" {
		t.Fatal("user cancel must not count as failure")
	}
}

func TestAITimeoutEmitsTimeout(t *testing.T) {
	e := newAIEnv(t, true)
	e.configure(func(c *domain.AIConfig) { c.TimeoutSec = 5 })
	e.llm.block = make(chan struct{})
	e.llm.chatErr = nil
	// reduz o tempo real: a configuracao minima e 5 s, entao usa Cancel via deadline curto nao e possivel;
	// valida em vez disso o mapeamento de DeadlineExceeded vindo do adaptador.
	close(e.llm.block)
	e.llm.chatErr = context.DeadlineExceeded
	if err := e.ask("t", "x"); err != nil {
		t.Fatal(err)
	}
	waitFor(2*time.Second, func() bool { return e.finished("t") })
	p := e.sink.named(application.EventAIError)[0].Payload.(map[string]any)
	if p["code"] != application.CodeTimeout {
		t.Fatalf("code: %v", p["code"])
	}
}

func TestAICircuitOpensAfterFailuresAndRecovers(t *testing.T) {
	e := newAIEnv(t, true)
	e.llm.chatErr = &net.OpError{Op: "dial", Err: errBoom}
	for i := 0; i < 3; i++ {
		e.clk.Advance(2000) // evita o limitador
		if err := e.ask(fmt.Sprintf("f%d", i), "x"); err != nil {
			t.Fatalf("ask %d: %v", i, err)
		}
		n := i + 1
		if !waitFor(2*time.Second, func() bool { return len(e.sink.named(application.EventAIError)) == n && e.ai.InFlight() == 0 }) {
			t.Fatalf("failure %d not reported", i)
		}
	}
	if e.ai.CircuitState() != "open" {
		t.Fatalf("circuit must open: %s", e.ai.CircuitState())
	}
	e.clk.Advance(2000)
	if err := e.ask("blocked", "x"); application.CodeOf(err) != application.CodeCircuitOpen {
		t.Fatalf("open circuit must reject: %v", err)
	}
	if st := e.ai.Status(context.Background()); st.State != "offline" || st.ErrorCode != application.CodeCircuitOpen {
		t.Fatalf("status with open circuit: %+v", st)
	}
	if _, err := e.ai.ListModels(context.Background(), ""); application.CodeOf(err) != application.CodeCircuitOpen {
		t.Fatalf("list models with open circuit: %v", err)
	}

	e.clk.Advance(7000) // cooldown de 6 s
	e.llm.chatErr = nil
	e.llm.result = application.ChatResult{CompletionTokens: 1}
	if err := e.ask("probe", "x"); err != nil {
		t.Fatalf("half-open must allow a probe: %v", err)
	}
	waitFor(2*time.Second, func() bool { return e.ai.InFlight() == 0 && len(e.sink.named(application.EventAIDone)) == 1 })
	if e.ai.CircuitState() != "closed" {
		t.Fatalf("success must close: %s", e.ai.CircuitState())
	}
}

func TestAIClientErrorsDoNotOpenCircuit(t *testing.T) {
	e := newAIEnv(t, true)
	e.llm.chatErr = &application.HTTPStatusError{Status: 404, Message: "model not found"}
	for i := 0; i < 4; i++ {
		e.clk.Advance(2000)
		e.ask(fmt.Sprintf("c%d", i), "x")
		n := i + 1
		waitFor(2*time.Second, func() bool { return len(e.sink.named(application.EventAIError)) == n && e.ai.InFlight() == 0 })
	}
	if e.ai.CircuitState() != "closed" {
		t.Fatal("4xx is a request problem, not an outage")
	}
	p := e.sink.named(application.EventAIError)[0].Payload.(map[string]any)
	if p["code"] != application.CodeUpstream {
		t.Fatalf("code: %v", p["code"])
	}
}

func TestAIRateLimit(t *testing.T) {
	e := newAIEnv(t, true)
	e.llm.block = make(chan struct{})
	defer close(e.llm.block)
	var limited bool
	for i := 0; i < 20; i++ {
		if err := e.ask(fmt.Sprintf("b%d", i), "x"); application.CodeOf(err) == application.CodeRateLimited {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("a burst at a frozen clock must be rate limited")
	}
	if e.ai.CircuitState() != "closed" {
		t.Fatal("rate limiting must not affect the breaker")
	}
}

func TestAIStatusTestAndListModels(t *testing.T) {
	e := newAIEnv(t, true)
	st := e.ai.Status(context.Background())
	if st.State != "online" || st.Version != "0.5.1" || !st.Loopback {
		t.Fatalf("online status: %+v", st)
	}
	e.llm.versionErr = &net.OpError{Op: "dial", Err: errBoom}
	if st := e.ai.Test(context.Background(), "http://192.168.0.9:11434/"); st.State != "offline" || st.Loopback || st.ErrorCode != application.CodeOffline {
		t.Fatalf("remote test: %+v", st)
	}
	if st := e.ai.Test(context.Background(), ""); st.Host != e.set.Get().AI.Host {
		t.Fatalf("empty host means configured: %+v", st)
	}

	e.llm.models = nil
	ms, err := e.ai.ListModels(context.Background(), "")
	if err != nil || ms == nil || len(ms) != 0 {
		t.Fatalf("nil models must become []: %v %v", ms, err)
	}
	e.llm.models = []domain.ModelInfo{{Name: "qwen"}}
	if ms, _ := e.ai.ListModels(context.Background(), "http://other:1"); len(ms) != 1 {
		t.Fatal("custom host list")
	}
	e.llm.modelsErr = &application.HTTPStatusError{Status: 500, Message: "x"}
	if _, err := e.ai.ListModels(context.Background(), ""); application.CodeOf(err) != application.CodeUpstream {
		t.Fatalf("upstream: %v", err)
	}
}

func TestAIListModelsAllowedWhileDisabled(t *testing.T) {
	e := newAIEnv(t, false)
	e.llm.models = []domain.ModelInfo{{Name: "a"}}
	ms, err := e.ai.ListModels(context.Background(), "")
	if err != nil || len(ms) != 1 {
		t.Fatalf("user must be able to pick models before enabling: %v %v", ms, err)
	}
}

func TestTelemetrySnapshot(t *testing.T) {
	e := newAIEnv(t, true)
	e.sess.Open(domain.StartOptions{})
	e.hist.OnInput("s1", "echo hi\n", 1)
	tm := e.telem.Snapshot()
	if tm.ActiveSessions != 1 || !tm.AIEnabled || tm.AICircuit != "closed" || tm.AIInFlight != 0 {
		t.Fatalf("telemetry: %+v", tm)
	}
}

func TestAIContextIncludesFolderAndOpenFile(t *testing.T) {
	e := newAIEnv(t, true)
	ws, _, _ := newWorkspace(gitRunner())
	e.ai.SetWorkspace(ws)
	s, _ := e.sess.Open(domain.StartOptions{Shell: "pwsh.exe", Cwd: "C:\\proj"})
	big := strings.Repeat("linha de relleno\n", 2000) + "func alvo() {}\n" + strings.Repeat("mais\n", 2000)
	ed := &application.EditorContext{Path: "C:\\proj\\main.go", Language: "go", Text: big, Selection: "tok=ghp_abcdefghijklmnopqrstuvwxyz0123456789AB", Line: 2001, Dirty: true, Editor: true}
	if err := e.ai.Ask(application.AskRequest{RequestID: "c", SessionID: s.ID, Prompt: "explica", Editor: ed}); err != nil {
		t.Fatal(err)
	}
	waitFor(2*time.Second, func() bool { return e.finished("c") })
	sys := e.llm.lastChat.Messages[0].Content
	for _, want := range []string{"main.go", "nao salvas", "cursor na linha 2001", "func alvo()", "Conteudo da pasta atual", "zeta.txt", "feature/x"} {
		if !strings.Contains(sys, want) {
			t.Errorf("faltou %q no contexto", want)
		}
	}
	if strings.Contains(sys, "ghp_abcdefghijklmnopqrstuvwxyz0123456789AB") {
		t.Error("segredo vazou na selecao")
	}
	if len(sys) > 14000 {
		t.Errorf("contexto estourou o orcamento: %d", len(sys))
	}

	// Desligar as opcoes remove os blocos.
	e.configure(func(c *domain.AIConfig) { c.Context.Workspace, c.Context.OpenFile = false, false })
	if err := e.ai.Ask(application.AskRequest{RequestID: "d", SessionID: s.ID, Prompt: "x", Editor: ed}); err != nil {
		t.Fatal(err)
	}
	waitFor(2*time.Second, func() bool { return e.finished("d") })
	sys = e.llm.lastChat.Messages[0].Content
	if strings.Contains(sys, "main.go") || strings.Contains(sys, "zeta.txt") {
		t.Errorf("contexto enviado com as opcoes desligadas: %s", sys)
	}
}

func TestFileWindowAndEditorContextEdges(t *testing.T) {
	if got := application.EditorContextForTest(nil); got != "" {
		t.Fatal("sem arquivo nao ha contexto")
	}
	if got := application.EditorContextForTest(&application.EditorContext{Path: "a.txt", Text: "oi", Language: "plaintext"}); !strings.Contains(got, "somente leitura") || !strings.Contains(got, "oi") {
		t.Fatalf("%q", got)
	}
}

func TestEditorContextKeepsCodeButMasksKeys(t *testing.T) {
	code := "c.Email = strings.ToLower(strings.TrimSpace(c.Email))\nkey := \"q8Zr3LmX9vB2nT7pK4wY1sD6fH0jG5aC\"\nfunc ValidateCustomerRegistrationRequest() {}"
	got := application.EditorContextForTest(&application.EditorContext{Path: "a.go", Text: code, Language: "go"})
	if !strings.Contains(got, "strings.ToLower(strings.TrimSpace(c.Email))") || !strings.Contains(got, "ValidateCustomerRegistrationRequest") {
		t.Fatalf("codigo comum foi mascarado: %s", got)
	}
	if strings.Contains(got, "q8Zr3LmX9vB2nT7pK4wY1sD6fH0jG5aC") {
		t.Fatalf("chave aleatoria vazou: %s", got)
	}
}
