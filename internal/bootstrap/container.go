// Package bootstrap e a raiz de composicao: liga adaptadores concretos aos servicos de aplicacao.
package bootstrap

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/marcelomatz/matz-core/suite"

	"loccalterm/internal/adapters/ollama"
	"loccalterm/internal/adapters/osexec"
	"loccalterm/internal/adapters/pty"
	"loccalterm/internal/adapters/store"
	"loccalterm/internal/application"
)

// Container reune os servicos prontos para uso pela camada de apresentacao.
type Container struct {
	Sink      *SwitchSink
	Settings  *application.SettingsService
	History   *application.HistoryService
	Sessions  *application.SessionService
	Workspace *application.WorkspaceService
	Files     *application.FileService
	AI        *application.AIService
	Telemetry *application.TelemetryService
}

// DataDir e o diretorio de dados do app dentro da pasta da suite (~/.matz/loccalterm).
// LOCCALTERM_DATA_DIR sobrescreve o diretorio (usado pelo E2E para nao tocar nos dados do usuario).
func DataDir() string {
	if d := os.Getenv("LOCCALTERM_DATA_DIR"); d != "" {
		return d
	}
	dir := filepath.Join(suite.GetSuiteDir(), "loccalterm")
	migrateLegacyDir(filepath.Join(suite.GetSuiteDir(), "localterm"), dir)
	return dir
}

// migrateLegacyDir move os dados da pasta com o nome antigo (localterm) para a nova, uma unica vez e sem sobrescrever nada.
func migrateLegacyDir(old, dir string) {
	if _, err := os.Stat(dir); err == nil {
		return
	}
	if _, err := os.Stat(old); err != nil {
		return
	}
	_ = os.Rename(old, dir)
}

// Build monta o grafo de dependencias de producao em `dataDir`.
func Build(dataDir string) (*Container, error) {
	files, err := store.NewFiles(dataDir)
	if err != nil {
		return nil, err
	}
	sink := &SwitchSink{}
	clock := application.SystemClock{}

	settings := application.NewSettingsService(files.Settings(), sink)
	hist := application.NewHistoryService(application.HistoryConfig{ScrollbackLines: settings.Get().Terminal.Scrollback}, files.History())
	sessions := application.NewSessionService(pty.NewGateway(), hist, sink, clock, settings.Get)
	workspace := application.NewWorkspaceService(osexec.OSFileSystem{}, osexec.OSCommandRunner{}, clock)
	fileSvc := application.NewFileService(osexec.OSFileSystem{})
	ai := application.NewAIService(ollama.NewClient(), settings, hist, sessions, sink, clock)
	ai.SetWorkspace(workspace)
	tel := application.NewTelemetryService(sessions, hist, ai, settings.Get)

	return &Container{Sink: sink, Settings: settings, History: hist, Sessions: sessions, Workspace: workspace, Files: fileSvc, AI: ai, Telemetry: tel}, nil
}

// Shutdown encerra sessoes e grava o historico pendente.
func (c *Container) Shutdown() {
	c.Sessions.CloseAll()
	c.History.Close()
}

// SwitchSink e um EventSink cujo destino e definido depois da criacao da janela.
type SwitchSink struct {
	mu   sync.RWMutex
	emit func(name string, payload any)
}

// Set define o emissor real (Wails).
func (s *SwitchSink) Set(fn func(name string, payload any)) {
	s.mu.Lock()
	s.emit = fn
	s.mu.Unlock()
}

// Emit repassa o evento, se houver emissor.
func (s *SwitchSink) Emit(name string, payload any) {
	s.mu.RLock()
	fn := s.emit
	s.mu.RUnlock()
	if fn != nil {
		fn(name, payload)
	}
}
