package application_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"loccalterm/internal/application"
	"loccalterm/internal/domain"
)

type fakeClock struct {
	mu  sync.Mutex
	now int64
}

func (c *fakeClock) NowMs() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}
func (c *fakeClock) Advance(ms int64) {
	c.mu.Lock()
	c.now += ms
	c.mu.Unlock()
}

type recordedEvent struct {
	Name    string
	Payload any
}

type fakeSink struct {
	mu     sync.Mutex
	events []recordedEvent
}

func (s *fakeSink) Emit(name string, payload any) {
	s.mu.Lock()
	s.events = append(s.events, recordedEvent{name, payload})
	s.mu.Unlock()
}

func (s *fakeSink) named(name string) []recordedEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []recordedEvent
	for _, e := range s.events {
		if e.Name == name {
			out = append(out, e)
		}
	}
	return out
}

func waitFor(timeout time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return cond()
}

type fakePTY struct {
	mu       sync.Mutex
	started  []domain.StartOptions
	written  map[string][]string
	closed   []string
	resized  map[string][2]int
	failNext error
	onData   func(id, chunk string)
	onExit   func(id string, code int, msg string)
	seq      int
}

func newFakePTY() *fakePTY {
	return &fakePTY{written: map[string][]string{}, resized: map[string][2]int{}}
}

func (f *fakePTY) SetHandlers(d func(string, string), e func(string, int, string)) {
	f.onData, f.onExit = d, e
}
func (f *fakePTY) Start(o domain.StartOptions) (string, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failNext != nil {
		err := f.failNext
		f.failNext = nil
		return "", "", err
	}
	f.started = append(f.started, o)
	f.seq++
	shell := o.Shell
	if shell == "" {
		shell = "auto-shell"
	}
	return fmt.Sprintf("s%d", f.seq), shell, nil
}
func (f *fakePTY) Write(id, d string) error {
	f.mu.Lock()
	f.written[id] = append(f.written[id], d)
	f.mu.Unlock()
	return nil
}
func (f *fakePTY) Resize(id string, c, r int) error {
	f.mu.Lock()
	f.resized[id] = [2]int{c, r}
	f.mu.Unlock()
	return nil
}
func (f *fakePTY) Close(id string) error {
	f.mu.Lock()
	f.closed = append(f.closed, id)
	f.mu.Unlock()
	return nil
}
func (f *fakePTY) CloseAll()              { f.mu.Lock(); f.closed = append(f.closed, "ALL"); f.mu.Unlock() }
func (f *fakePTY) Count() int             { return f.seq }
func (f *fakePTY) DetectShells() []string { return []string{"pwsh.exe", "cmd.exe"} }

type memHistory struct {
	mu    sync.Mutex
	recs  []domain.CommandRecord
	saves int
	err   error
}

func (m *memHistory) Load() ([]domain.CommandRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]domain.CommandRecord(nil), m.recs...), m.err
}
func (m *memHistory) Save(r []domain.CommandRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.recs = append([]domain.CommandRecord(nil), r...)
	m.saves++
	return nil
}
func (m *memHistory) snapshot() ([]domain.CommandRecord, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]domain.CommandRecord(nil), m.recs...), m.saves
}

type memSettings struct {
	stored   domain.Settings
	loadErr  error
	saveErr  error
	saveCall int
}

func (m *memSettings) Load() (domain.Settings, error) { return m.stored, m.loadErr }
func (m *memSettings) Save(s domain.Settings) error {
	m.saveCall++
	if m.saveErr != nil {
		return m.saveErr
	}
	m.stored = s
	return nil
}

type fakeLLM struct {
	mu          sync.Mutex
	version     string
	versionErr  error
	models      []domain.ModelInfo
	modelsErr   error
	chunks      []string
	chatErr     error
	result      application.ChatResult
	block       chan struct{} // se nao nulo, Chat espera ate ser fechado ou o contexto acabar
	lastChat    application.ChatRequest
	chatCalls   int
	versionCall int
}

func (f *fakeLLM) Version(_ context.Context, _ string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.versionCall++
	return f.version, f.versionErr
}
func (f *fakeLLM) ListModels(_ context.Context, _ string) ([]domain.ModelInfo, error) {
	return f.models, f.modelsErr
}
func (f *fakeLLM) Chat(ctx context.Context, req application.ChatRequest, onChunk func(string)) (application.ChatResult, error) {
	f.mu.Lock()
	f.lastChat = req
	f.chatCalls++
	f.mu.Unlock()
	for _, c := range f.chunks {
		onChunk(c)
	}
	if f.block != nil {
		select {
		case <-f.block:
		case <-ctx.Done():
			return application.ChatResult{}, ctx.Err()
		}
	}
	return f.result, f.chatErr
}

var errBoom = errors.New("boom")
