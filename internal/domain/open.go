package domain

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// OSC privado do loccalTERM: o comando `loccal <arquivo>` escreve esta sequencia na saida do terminal e o app abre o
// arquivo no visualizador. Formato: ESC ] 7777 ; open ; <token> ; <caminho percent-encoded> [; <linha>] BEL.
// O token e secreto por sessao (variavel LOCCALTERM_TOKEN), entao texto qualquer exibido no terminal nao consegue abrir arquivos.
var oscOpenRe = regexp.MustCompile("\x1b\\]7777;open;([^;\x07\x1b]*);([^;\x07\x1b]*)(?:;([0-9]*))?(?:;(edit))?(?:\x07|\x1b\\\\)")

// OpenRequest e um pedido de abertura de arquivo (ou pasta) feito de dentro do terminal.
type OpenRequest struct {
	Path string
	Line int
	// Edit pede o arquivo ja em modo de edicao (`loccal --edit`).
	Edit bool
}

// OpenTracker extrai pedidos de abertura da saida de uma sessao, inclusive quando a sequencia chega partida em dois trechos.
type OpenTracker struct {
	Token string
	tail  string
}

// Feed consome um trecho de saida e devolve os pedidos validos (token correto) encontrados nele.
func (t *OpenTracker) Feed(chunk string) []OpenRequest {
	data := t.tail + chunk
	if len(data) > 8192 {
		data = data[len(data)-8192:]
	}
	var out []OpenRequest
	consumed := 0
	for _, m := range oscOpenRe.FindAllStringSubmatchIndex(data, -1) {
		consumed = m[1]
		tok := data[m[2]:m[3]]
		if t.Token == "" || tok != t.Token {
			continue
		}
		p, err := url.PathUnescape(data[m[4]:m[5]])
		if err != nil || strings.TrimSpace(p) == "" {
			continue
		}
		req := OpenRequest{Path: p}
		if m[6] >= 0 {
			if n, err := strconv.Atoi(data[m[6]:m[7]]); err == nil && n > 0 {
				req.Line = n
			}
		}
		req.Edit = m[8] >= 0
		out = append(out, req)
	}
	rest := data[consumed:]
	if i := strings.LastIndex(rest, "\x1b"); i >= 0 && i > len(rest)-1024 {
		t.tail = rest[i:]
	} else {
		t.tail = ""
	}
	return out
}

// EncodeOpenSequence monta a sequencia que o comando `loccal` escreve no terminal.
func EncodeOpenSequence(token, path string, line int) string {
	return EncodeOpenSequenceEdit(token, path, line, false)
}

// EncodeOpenSequenceEdit e como EncodeOpenSequence, com o pedido opcional de abrir em modo de edicao.
func EncodeOpenSequenceEdit(token, path string, line int, edit bool) string {
	s := "\x1b]7777;open;" + token + ";" + url.PathEscape(path)
	if line > 0 || edit {
		s += ";"
		if line > 0 {
			s += strconv.Itoa(line)
		}
	}
	if edit {
		s += ";edit"
	}
	return s + "\x07"
}
