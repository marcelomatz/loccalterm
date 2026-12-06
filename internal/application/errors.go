package application

import "fmt"

// Codigos de erro estaveis que a interface traduz para mensagens localizadas.
const (
	CodeAIDisabled      = "ai_disabled"
	CodeNoModel         = "no_model"
	CodeModelNotEnabled = "model_not_enabled"
	CodeCircuitOpen     = "circuit_open"
	CodeRateLimited     = "rate_limited"
	CodeOffline         = "offline"
	CodeInvalidRequest  = "invalid_request"
	CodeSessionNotFound = "session_not_found"
	CodeFileNotFound    = "file_not_found"
	CodeIsDirectory     = "is_directory"
	CodeFileChanged     = "file_changed"
	CodeReadOnly        = "read_only"
	CodeTimeout         = "timeout"
	CodeCanceled        = "canceled"
	CodeUpstream        = "upstream_error"
	CodeInternal        = "internal"
)

// AppError e um erro com codigo estavel. Error() tem a forma "codigo: mensagem" para que o frontend
// consiga separar o codigo mesmo depois de a camada de IPC achatar o erro em texto.
type AppError struct {
	Code    string
	Message string
}

func (e *AppError) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// NewError cria um AppError.
func NewError(code, format string, args ...any) *AppError {
	return &AppError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// CodeOf extrai o codigo de um erro (CodeInternal se nao for AppError).
func CodeOf(err error) string {
	if ae, ok := err.(*AppError); ok {
		return ae.Code
	}
	return CodeInternal
}

// HTTPStatusError e devolvido pelos adaptadores quando o servidor responde com status de erro.
type HTTPStatusError struct {
	Status  int
	Message string
}

func (e *HTTPStatusError) Error() string { return fmt.Sprintf("http %d: %s", e.Status, e.Message) }
