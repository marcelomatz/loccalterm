package application

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"loccalterm/internal/domain"
)

const (
	// Orcamento (em caracteres) do contexto de trabalho enviado ao modelo; o NumCtx padrao e pequeno (4096 tokens).
	maxFileContextChars  = 7000
	maxSelectionChars    = 2500
	maxFolderNames       = 30
	maxChangeNames       = 15
	workspaceContextWait = 1500 * time.Millisecond
)

// EditorContext descreve o arquivo que o usuario tem aberto no visualizador/editor da aba ativa. Vem da interface porque
// so ela conhece o texto ainda nao salvo, a selecao e a linha do cursor.
type EditorContext struct {
	Path      string `json:"path"`
	Language  string `json:"language"`
	Text      string `json:"text"`
	Selection string `json:"selection"`
	// Line e a linha (1-based) do cursor ou da linha pedida ao abrir; 0 = desconhecida.
	Line   int  `json:"line"`
	Dirty  bool `json:"dirty"`
	Editor bool `json:"editor"`
}

// SetWorkspace liga o contexto de pasta e git (opcional: sem isso o assistente so conhece sessao e arquivo).
func (a *AIService) SetWorkspace(w *WorkspaceService) { a.workspace = w }

// workspaceContext descreve a pasta da sessao: git e arquivos. Vazio quando indisponivel.
func (a *AIService) workspaceContext(cwd string) string {
	if a.workspace == nil || strings.TrimSpace(cwd) == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), workspaceContextWait)
	defer cancel()
	in, err := a.workspace.Inspect(ctx, cwd, false)
	if err != nil {
		return ""
	}
	var b strings.Builder
	if in.IsGitRepo {
		fmt.Fprintf(&b, "\nRepositorio git na branch %q com %d alteracao(oes) pendente(s)", in.GitBranch, in.ChangeCount)
		if n := min(len(in.GitChanges), maxChangeNames); n > 0 {
			names := make([]string, n)
			for i, c := range in.GitChanges[:n] {
				names[i] = fmt.Sprintf("%s %s", c.Status, c.Path)
			}
			b.WriteString(": " + strings.Join(names, ", "))
		}
		b.WriteString(".")
	}
	if n := min(len(in.Entries), maxFolderNames); n > 0 {
		names := make([]string, n)
		for i, e := range in.Entries[:n] {
			names[i] = e.Name
			if e.IsDir {
				names[i] += "/"
			}
		}
		more := ""
		if len(in.Entries) > n {
			more = fmt.Sprintf(" (+%d)", len(in.Entries)-n)
		}
		b.WriteString("\nConteudo da pasta atual: " + strings.Join(names, ", ") + more + ".")
	}
	return b.String()
}

// codeToken e um trecho continuo de caracteres de chave/token (sem pontuacao de codigo como parenteses e pontos).
var codeToken = regexp.MustCompile(`[A-Za-z0-9+/_=-]{24,}`)

// redactCode mascara segredos em codigo. A deteccao por entropia do terminal olha palavras separadas por espaco, o que
// em codigo mascararia expressoes inteiras como strings.ToLower(x); aqui so trechos longos de chave (com letras e
// digitos) entram na checagem de entropia, e os padroes conhecidos (chave=valor, tokens com prefixo) valem como sempre.
func redactCode(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		l = domain.RedactSecrets(l, nil)
		l = codeToken.ReplaceAllStringFunc(l, func(tok string) string {
			if !strings.ContainsAny(tok, "0123456789") || strings.Trim(tok, "-_=") == "" || ShannonPerChar(tok) < domain.MinEntropyBits {
				return tok
			}
			return domain.Redacted
		})
		lines[i] = l
	}
	return strings.Join(lines, "\n")
}

// fileWindow devolve o texto inteiro se couber no orcamento; senao um trecho em torno da linha (com numeros de linha).
func fileWindow(text string, line int) (out string, partial bool) {
	if len(text) <= maxFileContextChars {
		return text, false
	}
	lines := strings.Split(text, "\n")
	center := min(max(line, 1), len(lines)) - 1
	lo, hi := center, center+1
	size := len(lines[center]) + 1
	for size < maxFileContextChars && (lo > 0 || hi < len(lines)) {
		if lo > 0 && size+len(lines[lo-1])+1 <= maxFileContextChars {
			lo--
			size += len(lines[lo]) + 1
		} else if hi < len(lines) && size+len(lines[hi])+1 <= maxFileContextChars {
			size += len(lines[hi]) + 1
			hi++
		} else {
			break
		}
	}
	var b strings.Builder
	for i := lo; i < hi; i++ {
		fmt.Fprintf(&b, "%d: %s\n", i+1, lines[i])
	}
	return strings.TrimRight(b.String(), "\n"), true
}

// editorContext monta a parte do prompt sobre o arquivo aberto, sem segredos.
func editorContext(e *EditorContext) string {
	if e == nil || strings.TrimSpace(e.Path) == "" {
		return ""
	}
	var b strings.Builder
	state := "somente leitura no visualizador"
	if e.Editor {
		state = "aberto no editor"
	}
	if e.Dirty {
		state += ", com alteracoes ainda nao salvas"
	}
	fmt.Fprintf(&b, "\nArquivo %s (%s", e.Path, state)
	if e.Language != "" && e.Language != "plaintext" {
		b.WriteString(", " + e.Language)
	}
	if e.Line > 0 {
		fmt.Fprintf(&b, ", cursor na linha %d", e.Line)
	}
	b.WriteString(").")
	if sel := strings.TrimSpace(e.Selection); sel != "" {
		if len(sel) > maxSelectionChars {
			sel = sel[:maxSelectionChars] + "..."
		}
		b.WriteString("\nTrecho selecionado pelo usuario:\n" + redactCode(sel))
	}
	if e.Text != "" {
		body, partial := fileWindow(e.Text, e.Line)
		note := "Conteudo do arquivo"
		if partial {
			note = "Trecho do arquivo em torno do cursor (com numeros de linha)"
		}
		b.WriteString("\n" + note + ":\n" + redactCode(body))
	}
	return b.String()
}
