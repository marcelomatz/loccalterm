// Package wails e a fachada de apresentacao: valida a entrada, delega aos servicos e nunca contem regra de negocio.
package wails

import (
	"context"

	"github.com/marcelomatz/matz-core/suite"

	"loccalterm/internal/application"
	"loccalterm/internal/bootstrap"
	"loccalterm/internal/domain"
)

// Version do aplicativo (sobrescrita com -ldflags no build de release).
var Version = "0.1.0"

// App e o servico exposto ao frontend via Wails v3.
type App struct {
	c *bootstrap.Container
}

// NewApp cria a fachada sobre os servicos ja compostos.
func NewApp(c *bootstrap.Container) *App { return &App{c: c} }

// AskInput e o pedido ao assistente vindo da interface.
type AskInput struct {
	RequestID string                    `json:"requestId"`
	SessionID string                    `json:"sessionId"`
	Prompt    string                    `json:"prompt"`
	Model     string                    `json:"model"`
	History   []application.ChatMessage `json:"history"`
	// Editor e o arquivo aberto na aba ativa (nil quando nao ha).
	Editor *application.EditorContext `json:"editor"`
}

// GetVersion devolve a versao.
func (a *App) GetVersion() string { return Version }

// CheckForUpdates consulta as releases do GitHub.
func (a *App) CheckForUpdates() suite.UpdateInfo {
	return suite.CheckGitHubUpdate("marcelomatz/loccalterm", Version, "https://marcelomatz.com.br")
}

// LaunchSuiteApp abre outro aplicativo da suite.
func (a *App) LaunchSuiteApp(appID string) error { return suite.LaunchSuiteApp(suite.ProductID(appID)) }

// Shutdown e chamado no fechamento da aplicacao.
func (a *App) Shutdown() { a.c.Shutdown() }

// --- Sessoes -------------------------------------------------------------------------------------

// DetectShells lista os shells disponiveis.
func (a *App) DetectShells() []string { return a.c.Sessions.DetectShells() }

// OpenSession abre uma sessao de terminal.
func (a *App) OpenSession(shell, cwd string, cols, rows int) (domain.Session, error) {
	return a.c.Sessions.Open(domain.StartOptions{Shell: shell, Cwd: cwd, Cols: cols, Rows: rows})
}

// Write envia teclas ao terminal.
func (a *App) Write(id, data string) error { return a.c.Sessions.Write(id, data) }

// Resize ajusta o tamanho do terminal.
func (a *App) Resize(id string, cols, rows int) error { return a.c.Sessions.Resize(id, cols, rows) }

// CloseSession encerra uma sessao.
func (a *App) CloseSession(id string) error { return a.c.Sessions.Close(id) }

// ListSessions devolve as sessoes abertas.
func (a *App) ListSessions() []domain.Session { return a.c.Sessions.List() }

// SessionCwd devolve o diretorio atual da sessao (acompanha cd, mesmo dentro de subshells que informem OSC 7).
func (a *App) SessionCwd(id string) (string, error) { return a.c.Sessions.Cwd(id) }

// GetScrollback devolve as ultimas linhas (sem ANSI) da sessao.
func (a *App) GetScrollback(id string, lines int) []string { return a.c.History.Scrollback(id, lines) }

// --- Workspace -----------------------------------------------------------------------------------

// InspectDir lista um diretorio com o estado do git.
func (a *App) InspectDir(dir string, force bool) (application.Inspection, error) {
	return a.c.Workspace.Inspect(context.Background(), dir, force)
}

// OpenFile le um arquivo para o visualizador (texto, imagem ou trecho binario).
func (a *App) OpenFile(path string) (application.FileContent, error) { return a.c.Files.Open(path) }

// SaveFile grava o texto editado no visualizador (atomico, com checagem de alteracao externa).
func (a *App) SaveFile(req application.SaveRequest) (application.FileContent, error) {
	return a.c.Files.Save(req)
}

// --- Historico -----------------------------------------------------------------------------------

// SearchHistory busca comandos (BM25 + fuzzy); consulta vazia devolve os mais recentes.
func (a *App) SearchHistory(query string, limit int) []domain.CommandRecord {
	return a.c.History.Search(query, limit)
}

// AutocompleteCommand sugere comandos pelo prefixo.
func (a *App) AutocompleteCommand(prefix string, limit int) []string {
	return a.c.History.Autocomplete(prefix, limit)
}

// ClearHistory apaga o historico de comandos.
func (a *App) ClearHistory() { a.c.History.Clear(application.SystemClock{}.NowMs()) }

// --- Configuracoes -------------------------------------------------------------------------------

// GetSettings devolve as configuracoes atuais.
func (a *App) GetSettings() domain.Settings { return a.c.Settings.Get() }

// UpdateSettings valida, grava e devolve as configuracoes normalizadas.
func (a *App) UpdateSettings(s domain.Settings) (domain.Settings, error) {
	return a.c.Settings.Update(s)
}

// DefaultSettings devolve os padroes de fabrica (para "restaurar padroes").
func (a *App) DefaultSettings() domain.Settings { return domain.DefaultSettings() }

// --- IA local ------------------------------------------------------------------------------------

// AIStatus devolve o estado do assistente.
func (a *App) AIStatus() application.AIStatus { return a.c.AI.Status(context.Background()) }

// AITest verifica um servidor Ollama (host em branco usa o configurado).
func (a *App) AITest(host string) application.AIStatus {
	return a.c.AI.Test(context.Background(), host)
}

// AIListModels lista os modelos instalados no servidor.
func (a *App) AIListModels(host string) ([]domain.ModelInfo, error) {
	return a.c.AI.ListModels(context.Background(), host)
}

// AIAsk inicia uma resposta em streaming; o texto chega pelos eventos ai:chunk, ai:done e ai:error.
func (a *App) AIAsk(in AskInput) error {
	return a.c.AI.Ask(application.AskRequest{RequestID: in.RequestID, SessionID: in.SessionID, Prompt: in.Prompt, Model: in.Model, History: in.History, Editor: in.Editor})
}

// AICancel interrompe uma resposta em andamento.
func (a *App) AICancel(requestID string) bool { return a.c.AI.Cancel(requestID) }

// --- Telemetria ----------------------------------------------------------------------------------

// GetTelemetry devolve as metricas reais do runtime.
func (a *App) GetTelemetry() application.Telemetry { return a.c.Telemetry.Snapshot() }

// VerifyForensics recalcula a cadeia SHA-256 da memoria e do disco e devolve o resultado.
func (a *App) VerifyForensics() application.ForensicReport {
	return a.c.Telemetry.VerifyForensics(application.SystemClock{}.NowMs())
}
