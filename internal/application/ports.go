// Package application orquestra os casos de uso do loccalTERM. Depende apenas de domain e das portas
// declaradas aqui; nenhuma dependencia de SO, rede ou Wails.
package application

import (
	"errors"

	"github.com/marcelomatz/matz-core/integrity"

	"context"

	"loccalterm/internal/domain"
)

// Nomes dos eventos emitidos para a interface.
const (
	EventPTYData    = "pty:data"
	EventViewerOpen = "viewer:open"
	EventPTYExit    = "pty:exit"
	EventAIChunk    = "ai:chunk"
	EventAIDone     = "ai:done"
	EventAIError    = "ai:error"
	EventSettings   = "settings:changed"
)

// EventSink entrega eventos a interface (Wails em producao, gravador nos testes).
type EventSink interface {
	Emit(name string, payload any)
}

// Clock fornece o tempo; injetavel para testes deterministicos.
type Clock interface {
	NowMs() int64
}

// PTYGateway abstrai o gerenciador de pseudo-terminais.
type PTYGateway interface {
	Start(opts domain.StartOptions) (id string, resolvedShell string, err error)
	Write(id, data string) error
	Resize(id string, cols, rows int) error
	Close(id string) error
	CloseAll()
	Count() int
	DetectShells() []string
	// SetHandlers registra os consumidores de saida e de termino de processo.
	SetHandlers(onData func(id, chunk string), onExit func(id string, exitCode int, errMsg string))
}

// ProcessCwdProvider e opcional: um PTYGateway que o implemente informa o diretorio atual do processo do shell.
type ProcessCwdProvider interface {
	ProcessCwd(id string) (string, error)
}

// SettingsStore persiste as configuracoes.
type SettingsStore interface {
	Load() (domain.Settings, error)
	Save(domain.Settings) error
}

// HistoryStore persiste o historico completo de comandos.
type HistoryStore interface {
	Load() ([]domain.CommandRecord, error)
	Save([]domain.CommandRecord) error
}

// ForensicStore persiste a cadeia de auditoria em modo somente-acrescimo. E opcional: um HistoryStore que
// tambem a implemente ganha trilha forense duravel e verificavel entre execucoes.
type ForensicStore interface {
	LoadForensic() ([]integrity.ForensicRecord, error)
	AppendForensic([]integrity.ForensicRecord) error
	// QuarantineForensic move o arquivo atual (por exemplo, adulterado) para um .bak e recomeca vazio.
	QuarantineForensic() error
}

// FileEntry e uma entrada de diretorio.
type FileEntry struct {
	Name      string
	IsDir     bool
	SizeBytes int64
}

// FileData e o conteudo (possivelmente parcial) de um arquivo.
type FileData struct {
	Data  []byte
	Size  int64
	ModMs int64
	IsDir bool
	// ReadOnly indica que o arquivo nao aceita escrita (atributo somente leitura).
	ReadOnly bool
}

// FileSystem abstrai o acesso ao disco usado pelo explorer e pelo visualizador.
type FileSystem interface {
	ReadDir(dir string) ([]FileEntry, error)
	// ReadFile le no maximo `limit` bytes do inicio do arquivo; Size e o tamanho real.
	ReadFile(path string, limit int64) (FileData, error)
	// WriteFile grava o arquivo de forma atomica (temporario + renomeio). Se expectedModMs for diferente da
	// data atual do arquivo, devolve ErrFileChanged sem gravar. Devolve a nova data e tamanho.
	WriteFile(path string, data []byte, expectedModMs int64) (FileData, error)
	Home() string
}

// ErrFileChanged indica que o arquivo mudou no disco desde que foi aberto.
var ErrFileChanged = errors.New("file changed on disk")

// CommandRunner executa processos auxiliares (git). Em testes e substituido por um mock.
type CommandRunner interface {
	Run(ctx context.Context, dir, name string, args ...string) ([]byte, error)
}

// ChatMessage e uma mensagem da conversa com o modelo.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest e um pedido de conversa em streaming.
type ChatRequest struct {
	Host        string
	Model       string
	Messages    []ChatMessage
	Temperature float64
	NumCtx      int
	KeepAlive   string
}

// ChatResult resume uma resposta concluida.
type ChatResult struct {
	PromptTokens     int     `json:"promptTokens"`
	CompletionTokens int     `json:"completionTokens"`
	TotalMs          int64   `json:"totalMs"`
	TokensPerSecond  float64 `json:"tokensPerSecond"`
}

// LLMClient abstrai o servidor de modelos locais (Ollama).
type LLMClient interface {
	Version(ctx context.Context, host string) (string, error)
	ListModels(ctx context.Context, host string) ([]domain.ModelInfo, error)
	// Chat envia o pedido e chama onChunk para cada trecho de texto ate o fim ou cancelamento do contexto.
	Chat(ctx context.Context, req ChatRequest, onChunk func(text string)) (ChatResult, error)
}
