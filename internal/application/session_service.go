package application

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"sync"

	"loccalterm/internal/domain"
)

const (
	defaultCols = 100
	defaultRows = 30
)

// SessionService gerencia o ciclo de vida das sessoes de terminal e liga o PTY ao historico e a interface.
type SessionService struct {
	pty      PTYGateway
	hist     *HistoryService
	sink     EventSink
	clock    Clock
	settings func() domain.Settings

	mu       sync.RWMutex
	sessions map[string]*domain.Session
	trackers map[string]*domain.CwdTracker
	opens    map[string]*domain.OpenTracker
}

// NewSessionService conecta as portas e registra os tratadores de saida/termino do PTY.
func NewSessionService(pty PTYGateway, hist *HistoryService, sink EventSink, clock Clock, settings func() domain.Settings) *SessionService {
	s := &SessionService{pty: pty, hist: hist, sink: sink, clock: clock, settings: settings, sessions: make(map[string]*domain.Session), trackers: make(map[string]*domain.CwdTracker), opens: make(map[string]*domain.OpenTracker)}
	pty.SetHandlers(s.handleData, s.handleExit)
	return s
}

// DetectShells lista os shells disponiveis.
func (s *SessionService) DetectShells() []string { return s.pty.DetectShells() }

// Open abre uma sessao aplicando os padroes das configuracoes quando shell/cwd/tamanho nao sao informados.
func (s *SessionService) Open(opts domain.StartOptions) (domain.Session, error) {
	cfg := s.settings()
	if strings.TrimSpace(opts.Shell) == "" {
		opts.Shell = cfg.Terminal.DefaultShell
	}
	if strings.TrimSpace(opts.Cwd) == "" {
		opts.Cwd = cfg.Terminal.StartupPath
	}
	if opts.Cols <= 0 {
		opts.Cols = defaultCols
	}
	if opts.Rows <= 0 {
		opts.Rows = defaultRows
	}
	// Variaveis que identificam o loccalTERM ao comando `loccal`; o token autentica os pedidos de abertura da sessao.
	token := newToken()
	opts.Env = map[string]string{"LOCCALTERM": "1", "LOCCALTERM_TOKEN": token}
	id, shell, err := s.pty.Start(opts)
	if err != nil {
		return domain.Session{}, NewError(CodeInvalidRequest, "%v", err)
	}
	sess := domain.Session{ID: id, Shell: shell, Cwd: opts.Cwd, Cols: opts.Cols, Rows: opts.Rows, StartedMs: s.clock.NowMs(), Status: domain.SessionRunning, ExitCode: -1}
	s.mu.Lock()
	s.sessions[id] = &sess
	s.trackers[id] = &domain.CwdTracker{}
	s.opens[id] = &domain.OpenTracker{Token: token}
	s.mu.Unlock()
	s.hist.OnOpen(id, sess.StartedMs)
	return sess, nil
}

// Write envia teclas ao processo; o historico as interpreta em paralelo (nunca atrasa o terminal).
func (s *SessionService) Write(id, data string) error {
	if !s.known(id) {
		return NewError(CodeSessionNotFound, "sessao %s", id)
	}
	s.hist.OnInput(id, data, s.clock.NowMs())
	return s.pty.Write(id, data)
}

// Resize ajusta o tamanho do PTY.
func (s *SessionService) Resize(id string, cols, rows int) error {
	if !s.known(id) {
		return nil
	}
	s.mu.Lock()
	if sess := s.sessions[id]; sess != nil {
		sess.Cols, sess.Rows = cols, rows
	}
	s.mu.Unlock()
	return s.pty.Resize(id, cols, rows)
}

// Close encerra a sessao (arvore de processos incluida) e libera seus buffers.
func (s *SessionService) Close(id string) error {
	s.mu.Lock()
	_, ok := s.sessions[id]
	delete(s.sessions, id)
	delete(s.trackers, id)
	delete(s.opens, id)
	s.mu.Unlock()
	if !ok {
		return nil
	}
	err := s.pty.Close(id)
	s.hist.OnClose(id, s.clock.NowMs())
	return err
}

// CloseAll encerra todas as sessoes (fechamento do app).
func (s *SessionService) CloseAll() {
	s.mu.Lock()
	ids := make([]string, 0, len(s.sessions))
	for id := range s.sessions {
		ids = append(ids, id)
	}
	s.sessions = make(map[string]*domain.Session)
	s.trackers = make(map[string]*domain.CwdTracker)
	s.opens = make(map[string]*domain.OpenTracker)
	s.mu.Unlock()
	s.pty.CloseAll()
	now := s.clock.NowMs()
	for _, id := range ids {
		s.hist.OnClose(id, now)
	}
}

// List devolve as sessoes conhecidas.
func (s *SessionService) List() []domain.Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Session, 0, len(s.sessions))
	for _, sess := range s.sessions {
		out = append(out, *sess)
	}
	return out
}

// Get devolve uma sessao.
func (s *SessionService) Get(id string) (domain.Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if sess := s.sessions[id]; sess != nil {
		return *sess, true
	}
	return domain.Session{}, false
}

// Count e o numero de sessoes abertas.
func (s *SessionService) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.sessions)
}

func (s *SessionService) known(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.sessions[id]
	return ok
}

func (s *SessionService) handleData(id, chunk string) {
	s.mu.Lock()
	if t := s.trackers[id]; t != nil {
		t.Feed(chunk)
	}
	var opens []domain.OpenRequest
	if o := s.opens[id]; o != nil {
		opens = o.Feed(chunk)
	}
	s.mu.Unlock()
	for _, r := range opens {
		s.sink.Emit(EventViewerOpen, map[string]any{"sessionId": id, "path": r.Path, "line": r.Line, "edit": r.Edit})
	}
	s.sink.Emit(EventPTYData, map[string]string{"sessionId": id, "data": chunk})
	s.hist.OnOutput(id, chunk, s.clock.NowMs())
}

func (s *SessionService) handleExit(id string, exitCode int, errMsg string) {
	s.mu.Lock()
	if sess := s.sessions[id]; sess != nil {
		sess.Status = domain.SessionExited
		sess.ExitCode = exitCode
	}
	s.mu.Unlock()
	s.hist.OnExit(id, exitCode, s.clock.NowMs())
	s.sink.Emit(EventPTYExit, map[string]any{"sessionId": id, "exitCode": exitCode, "error": errMsg})
}

// Cwd devolve o diretorio atual da sessao. Fontes, da mais confiavel a menos: o que o proprio shell informou
// (OSC 7, OSC 9;9, prompt do PowerShell), o diretorio do processo do shell e, por fim, o de abertura.
func (s *SessionService) Cwd(id string) (string, error) {
	s.mu.RLock()
	sess := s.sessions[id]
	var tracked string
	if t := s.trackers[id]; t != nil {
		tracked = t.Cwd()
	}
	s.mu.RUnlock()
	if sess == nil {
		return "", NewError(CodeSessionNotFound, "sessao %s", id)
	}
	cwd := tracked
	if cwd == "" {
		if pc, ok := s.pty.(ProcessCwdProvider); ok {
			if p, err := pc.ProcessCwd(id); err == nil && p != "" {
				cwd = p
			}
		}
	}
	s.mu.Lock()
	if cur := s.sessions[id]; cur != nil {
		if cwd == "" {
			cwd = cur.Cwd
		}
		cur.Cwd = cwd
	}
	s.mu.Unlock()
	return cwd, nil
}

// newToken gera o segredo por sessao usado pelo comando `loccal`.
func newToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}
