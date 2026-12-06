package application

import (
	"context"
	"errors"
	"fmt"
	"net"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/marcelomatz/matz-core/flow"

	"loccalterm/internal/domain"
)

const (
	maxPromptLen   = 8000
	maxHistoryMsgs = 8
	probeTimeout   = 4 * time.Second
)

// AIStatus e o retrato do assistente: nunca finge estar online.
type AIStatus struct {
	Enabled   bool   `json:"enabled"`
	Host      string `json:"host"`
	Loopback  bool   `json:"loopback"`
	State     string `json:"state"` // disabled | online | offline
	Version   string `json:"version"`
	LatencyMs int64  `json:"latencyMs"`
	Circuit   string `json:"circuit"`
	ErrorCode string `json:"errorCode,omitempty"`
	Error     string `json:"error,omitempty"`
}

// AskRequest e um pedido ao assistente.
type AskRequest struct {
	RequestID string
	SessionID string
	Prompt    string
	// Model vazio usa o padrao; o modelo precisa estar habilitado nas configuracoes.
	Model   string
	History []ChatMessage
	// Editor e o arquivo aberto na aba ativa (opcional).
	Editor *EditorContext
}

// AIService orquestra o assistente local: so funciona com a IA ligada, so usa modelos habilitados,
// e todas as chamadas passam por CircuitBreaker e limitador GCRA.
type AIService struct {
	llm       LLMClient
	settings  *SettingsService
	hist      *HistoryService
	sessions  *SessionService
	sink      EventSink
	clock     Clock
	breaker   *flow.CircuitBreaker
	limiter   *flow.GCRALimiter
	workspace *WorkspaceService

	mu       sync.Mutex
	inflight map[string]context.CancelFunc
}

// NewAIService cria o servico.
func NewAIService(llm LLMClient, settings *SettingsService, hist *HistoryService, sessions *SessionService, sink EventSink, clock Clock) *AIService {
	return &AIService{
		llm: llm, settings: settings, hist: hist, sessions: sessions, sink: sink, clock: clock,
		breaker:  flow.NewCircuitBreaker(flow.CircuitBreakerConfig{FailureThreshold: 3, SuccessThreshold: 1, OpenCooldownMs: 6000, HalfOpenMaxCalls: 1}),
		limiter:  flow.NewGCRA(400, 1200),
		inflight: make(map[string]context.CancelFunc),
	}
}

// CircuitState devolve o estado atual do breaker.
func (a *AIService) CircuitState() string { return string(a.breaker.State(a.clock.NowMs())) }

// Status consulta o servidor (se a IA estiver ligada) e devolve o retrato real.
func (a *AIService) Status(ctx context.Context) AIStatus {
	cfg := a.settings.Get().AI
	st := AIStatus{Enabled: cfg.Enabled, Host: cfg.Host, Loopback: domain.IsLoopbackHost(cfg.Host), State: "disabled", Circuit: a.CircuitState()}
	if !cfg.Enabled {
		return st
	}
	if !a.breaker.Allow(a.clock.NowMs()) {
		st.State, st.ErrorCode, st.Error = "offline", CodeCircuitOpen, "circuito aberto apos falhas consecutivas"
		return st
	}
	return a.probe(ctx, cfg.Host, true, st)
}

// Test verifica um servidor (inclusive um host ainda nao salvo, usado na tela de configuracao).
func (a *AIService) Test(ctx context.Context, host string) AIStatus {
	cfg := a.settings.Get().AI
	if strings.TrimSpace(host) == "" {
		host = cfg.Host
	}
	host = domain.NormalizeHost(host)
	st := AIStatus{Enabled: cfg.Enabled, Host: host, Loopback: domain.IsLoopbackHost(host), State: "offline", Circuit: a.CircuitState()}
	return a.probe(ctx, host, host == cfg.Host, st)
}

func (a *AIService) probe(ctx context.Context, host string, useBreaker bool, st AIStatus) AIStatus {
	pctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	start := a.clock.NowMs()
	version, err := a.llm.Version(pctx, host)
	st.LatencyMs = a.clock.NowMs() - start
	if err != nil {
		code, msg := classifyLLMError(err)
		if useBreaker && countsAsFailure(err) {
			a.breaker.RecordFailure(a.clock.NowMs())
		}
		st.State, st.ErrorCode, st.Error = "offline", code, msg
	} else {
		if useBreaker {
			a.breaker.RecordSuccess(a.clock.NowMs())
		}
		st.State, st.Version = "online", version
	}
	st.Circuit = a.CircuitState()
	return st
}

// ListModels lista os modelos instalados. Permitido com a IA desligada para que o usuario escolha antes de ativar.
func (a *AIService) ListModels(ctx context.Context, host string) ([]domain.ModelInfo, error) {
	cfg := a.settings.Get().AI
	useBreaker := false
	if strings.TrimSpace(host) == "" || domain.NormalizeHost(host) == cfg.Host {
		host, useBreaker = cfg.Host, true
	}
	host = domain.NormalizeHost(host)
	if useBreaker && cfg.Enabled && !a.breaker.Allow(a.clock.NowMs()) {
		return nil, NewError(CodeCircuitOpen, "servidor de IA indisponivel temporariamente")
	}
	pctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	models, err := a.llm.ListModels(pctx, host)
	if err != nil {
		if useBreaker && countsAsFailure(err) {
			a.breaker.RecordFailure(a.clock.NowMs())
		}
		code, msg := classifyLLMError(err)
		return nil, NewError(code, "%s", msg)
	}
	if useBreaker {
		a.breaker.RecordSuccess(a.clock.NowMs())
	}
	if models == nil {
		models = []domain.ModelInfo{}
	}
	return models, nil
}

// Ask valida o pedido e inicia a resposta em streaming; o resultado chega por eventos ai:*.
func (a *AIService) Ask(req AskRequest) error {
	cfg := a.settings.Get().AI
	if !cfg.Enabled {
		return NewError(CodeAIDisabled, "ative a IA local nas configuracoes")
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" || len(prompt) > maxPromptLen || strings.TrimSpace(req.RequestID) == "" {
		return NewError(CodeInvalidRequest, "pedido vazio, grande demais ou sem identificador")
	}
	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = cfg.DefaultModel
	}
	if model == "" || len(cfg.EnabledModels) == 0 {
		return NewError(CodeNoModel, "nenhum modelo habilitado")
	}
	if !cfg.ModelEnabled(model) {
		return NewError(CodeModelNotEnabled, "o modelo %q nao esta habilitado", model)
	}
	now := a.clock.NowMs()
	if !a.breaker.Allow(now) {
		return NewError(CodeCircuitOpen, "servidor de IA indisponivel temporariamente")
	}
	if ok, retry, _ := a.limiter.Allow("ask", now, 1); !ok {
		a.breaker.RecordSuccess(now) // a sonda reservada pelo Allow nao foi usada
		return NewError(CodeRateLimited, "muitos pedidos seguidos, tente em %d ms", retry)
	}

	a.mu.Lock()
	if _, dup := a.inflight[req.RequestID]; dup {
		a.mu.Unlock()
		return NewError(CodeInvalidRequest, "pedido %s ja esta em andamento", req.RequestID)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.TimeoutSec)*time.Second)
	a.inflight[req.RequestID] = cancel
	a.mu.Unlock()

	chat := ChatRequest{
		Host: cfg.Host, Model: model, Temperature: cfg.Temperature, NumCtx: cfg.NumCtx, KeepAlive: cfg.KeepAlive,
		Messages: a.buildMessages(req, prompt, a.settings.Get()),
	}
	go a.run(ctx, cancel, req.RequestID, chat)
	return nil
}

func (a *AIService) run(ctx context.Context, cancel context.CancelFunc, id string, chat ChatRequest) {
	defer func() {
		cancel()
		a.mu.Lock()
		delete(a.inflight, id)
		a.mu.Unlock()
	}()
	result, err := a.llm.Chat(ctx, chat, func(t string) {
		a.sink.Emit(EventAIChunk, map[string]any{"requestId": id, "text": t})
	})
	now := a.clock.NowMs()
	if err != nil {
		code, msg := classifyLLMError(err)
		if ctx.Err() == context.DeadlineExceeded {
			code, msg = CodeTimeout, "tempo esgotado esperando o modelo"
		}
		if countsAsFailure(err) && code != CodeCanceled {
			a.breaker.RecordFailure(now)
		} else {
			a.breaker.RecordSuccess(now)
		}
		a.sink.Emit(EventAIError, map[string]any{"requestId": id, "code": code, "message": msg})
		return
	}
	a.breaker.RecordSuccess(now)
	a.sink.Emit(EventAIDone, map[string]any{"requestId": id, "result": result})
}

// Cancel interrompe um pedido em andamento. Devolve false se ele ja terminou.
func (a *AIService) Cancel(requestID string) bool {
	a.mu.Lock()
	cancel, ok := a.inflight[requestID]
	a.mu.Unlock()
	if ok {
		cancel()
	}
	return ok
}

// InFlight informa quantos pedidos estao em andamento.
func (a *AIService) InFlight() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.inflight)
}

func (a *AIService) buildMessages(req AskRequest, prompt string, s domain.Settings) []ChatMessage {
	cfg := s.AI
	var sys strings.Builder
	sys.WriteString("Voce e um assistente de linha de comando. Responda com o comando exato dentro de UM bloco de codigo cercado por tres crases e uma explicacao de uma linha. ")
	sys.WriteString("Nao inclua comandos destrutivos sem avisar claramente. Responda no idioma do usuario (" + s.Locale + ").")
	if cfg.Context.Environment {
		sys.WriteString("\nSistema operacional: " + runtime.GOOS + ".")
		if sess, ok := a.sessions.Get(req.SessionID); ok {
			sys.WriteString("\nShell: " + sess.Shell + ".\nDiretorio atual: " + sess.Cwd + ".")
		}
	}
	if cfg.Context.Workspace {
		if sess, ok := a.sessions.Get(req.SessionID); ok {
			sys.WriteString(a.workspaceContext(sess.Cwd))
		}
	}
	if cfg.Context.OpenFile {
		if ec := editorContext(req.Editor); ec != "" {
			sys.WriteString("\nO usuario esta trabalhando neste arquivo; use-o como contexto. Se pedir uma mudanca no arquivo, mostre apenas o trecho alterado em um bloco de codigo com a linguagem indicada (nao e um comando de terminal)." + ec)
		}
	}
	if n := cfg.Context.ScrollbackLines; n > 0 && req.SessionID != "" {
		lines := a.hist.Scrollback(req.SessionID, n)
		if len(lines) > 0 {
			redacted := make([]string, len(lines))
			for i, l := range lines {
				redacted[i] = domain.RedactSecrets(l, ShannonPerChar)
			}
			sys.WriteString("\nUltimas linhas do terminal (podem estar incompletas):\n" + strings.Join(redacted, "\n"))
		}
	}
	msgs := []ChatMessage{{Role: "system", Content: sys.String()}}
	hist := req.History
	if len(hist) > maxHistoryMsgs {
		hist = hist[len(hist)-maxHistoryMsgs:]
	}
	for _, m := range hist {
		if (m.Role == "user" || m.Role == "assistant") && strings.TrimSpace(m.Content) != "" {
			msgs = append(msgs, ChatMessage{Role: m.Role, Content: m.Content})
		}
	}
	return append(msgs, ChatMessage{Role: "user", Content: prompt})
}

// classifyLLMError traduz erros do adaptador para codigo estavel e mensagem.
func classifyLLMError(err error) (code, msg string) {
	var he *HTTPStatusError
	var ne net.Error
	switch {
	case errors.Is(err, context.Canceled):
		return CodeCanceled, "cancelado"
	case errors.Is(err, context.DeadlineExceeded):
		return CodeTimeout, "tempo esgotado"
	case errors.As(err, &he):
		return CodeUpstream, fmt.Sprintf("o servidor respondeu %d: %s", he.Status, he.Message)
	case errors.As(err, &ne):
		return CodeOffline, "nao foi possivel conectar ao servidor"
	default:
		return CodeOffline, err.Error()
	}
}

// countsAsFailure define quais erros contam para abrir o circuito (servidor fora do ar, lento ou com 5xx).
func countsAsFailure(err error) bool {
	if errors.Is(err, context.Canceled) {
		return false
	}
	var he *HTTPStatusError
	if errors.As(err, &he) {
		return he.Status >= 500
	}
	return true
}
