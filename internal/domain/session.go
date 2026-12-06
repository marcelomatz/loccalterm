package domain

// SessionStatus descreve o ciclo de vida de uma sessao de terminal.
type SessionStatus string

const (
	SessionRunning SessionStatus = "running"
	SessionExited  SessionStatus = "exited"
)

// Session e uma sessao de PTY conhecida pela aplicacao.
type Session struct {
	ID        string        `json:"id"`
	Shell     string        `json:"shell"`
	Cwd       string        `json:"cwd"`
	Cols      int           `json:"cols"`
	Rows      int           `json:"rows"`
	StartedMs int64         `json:"startedMs"`
	Status    SessionStatus `json:"status"`
	// ExitCode so e significativo quando Status == SessionExited (-1 = desconhecido).
	ExitCode int `json:"exitCode"`
}

// StartOptions reune os parametros para abrir uma sessao.
type StartOptions struct {
	Shell string
	Cwd   string
	Cols  int
	Rows  int
	// Env sao variaveis extras do processo do shell.
	Env map[string]string
}
