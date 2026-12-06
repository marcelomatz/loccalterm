package domain

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// CommandRecord e um comando unico no historico, com contagem de execucoes.
type CommandRecord struct {
	ID         string `json:"id"`
	SessionID  string `json:"sessionId"`
	Command    string `json:"command"`
	ExecutedMs int64  `json:"executedMs"`
	ExecCount  int    `json:"execCount"`
}

// Submitted e um comando completo reconstruido a partir das teclas.
type Submitted struct {
	Command string
	// Secret indica que a linha foi digitada em um prompt de segredo (senha, token): nao deve ser registrada.
	Secret bool
}

type escState uint8

const (
	escNone escState = iota
	escStart
	escCSI
	escSS3
	escOSC
)

// LineReconstructor reconstroi as linhas de comando a partir do fluxo cru de teclas enviado ao PTY.
//
// Limites assumidos de forma explicita: teclas que mudam a linha de um jeito que o terminal conhece e
// nos nao (setas, Home/End, Tab, Ctrl+R/P/N, Ctrl+A/E/K) marcam a linha como nao confiavel, e uma linha
// nao confiavel nao e registrada. Nunca gravamos um comando que possa estar errado.
type LineReconstructor struct {
	buf        []rune
	state      escState
	csi        strings.Builder
	inPaste    bool
	unreliable bool
	lastCR     bool
	secret     bool
}

// SetSecret liga/desliga o modo segredo (o terminal esta pedindo senha, sem eco).
func (l *LineReconstructor) SetSecret(on bool) { l.secret = on }

// Secret informa se o modo segredo esta ativo.
func (l *LineReconstructor) Secret() bool { return l.secret }

// Feed consome teclas e devolve os comandos concluidos (Enter) neste trecho.
func (l *LineReconstructor) Feed(data string) []Submitted {
	var out []Submitted
	for len(data) > 0 {
		r, size := utf8.DecodeRuneInString(data)
		data = data[size:]
		if sub, ok := l.step(r); ok {
			out = append(out, sub)
		}
	}
	return out
}

func (l *LineReconstructor) reset() {
	l.buf = l.buf[:0]
	l.unreliable = false
}

func (l *LineReconstructor) step(r rune) (Submitted, bool) {
	switch l.state {
	case escStart:
		switch r {
		case '[':
			l.state = escCSI
			l.csi.Reset()
		case 'O':
			l.state = escSS3
		case ']':
			l.state = escOSC
		default:
			l.state = escNone
		}
		return Submitted{}, false
	case escSS3:
		l.state = escNone
		l.unreliable = true // setas em modo aplicacao
		return Submitted{}, false
	case escOSC:
		if r == 0x07 || r == 0x1b {
			l.state = escNone
		}
		return Submitted{}, false
	case escCSI:
		if r >= 0x40 && r <= 0x7e {
			seq := l.csi.String() + string(r)
			l.state = escNone
			switch seq {
			case "200~":
				l.inPaste = true
			case "201~":
				l.inPaste = false
			case "I", "O":
				// relatorio de foco (modo 1004): nao altera a linha em edicao
			default:
				l.unreliable = true
			}
			return Submitted{}, false
		}
		l.csi.WriteRune(r)
		return Submitted{}, false
	}

	if r == 0x1b {
		l.state = escStart
		return Submitted{}, false
	}

	if l.inPaste {
		// Em colagem, quebras de linha fazem parte do texto; a execucao so ocorre no Enter apos o paste.
		if r == '\r' || r == '\n' {
			l.buf = append(l.buf, ' ')
		} else if r >= 0x20 || r == '\t' {
			l.buf = append(l.buf, r)
		}
		return Submitted{}, false
	}

	switch r {
	case '\r', '\n':
		if r == '\n' && l.lastCR {
			l.lastCR = false
			return Submitted{}, false
		}
		l.lastCR = r == '\r'
		cmd := strings.TrimSpace(string(l.buf))
		secret := l.secret
		reliable := !l.unreliable
		l.reset()
		l.secret = false
		if secret {
			return Submitted{Secret: true}, true
		}
		if cmd == "" || !reliable {
			return Submitted{}, false
		}
		return Submitted{Command: cmd}, true
	case 0x7f, 0x08:
		l.lastCR = false
		if n := len(l.buf); n > 0 {
			l.buf = l.buf[:n-1]
		}
	case 0x15: // Ctrl+U
		l.lastCR = false
		l.buf = l.buf[:0]
	case 0x17: // Ctrl+W
		l.lastCR = false
		i := len(l.buf)
		for i > 0 && l.buf[i-1] == ' ' {
			i--
		}
		for i > 0 && l.buf[i-1] != ' ' {
			i--
		}
		l.buf = l.buf[:i]
	case 0x03: // Ctrl+C
		l.lastCR = false
		l.reset()
	case '\t', 0x01, 0x05, 0x0b, 0x12, 0x10, 0x0e, 0x19, 0x0c:
		// Tab, Ctrl+A/E/K/R/P/N/Y/L: o terminal altera a linha por conta propria.
		l.lastCR = false
		l.unreliable = true
	default:
		l.lastCR = false
		if r >= 0x20 {
			l.buf = append(l.buf, r)
		}
	}
	return Submitted{}, false
}

var secretPromptPattern = regexp.MustCompile(`(?i)(password|passphrase|passcode|senha|contrase[nñ]a|secret|token|pin)[^\n]{0,60}[:?]\s*$`)

// LooksLikeSecretPrompt diz se o fim da saida e um pedido de segredo ("[sudo] password for ana:").
func LooksLikeSecretPrompt(outputTail string) bool {
	tail := StripANSI(outputTail)
	if i := strings.LastIndexAny(tail, "\r\n"); i >= 0 {
		tail = tail[i+1:]
	}
	tail = strings.TrimRight(tail, " \t")
	if tail == "" || len(tail) > 120 {
		return false
	}
	return secretPromptPattern.MatchString(tail + " ")
}
