package domain

import (
	"bytes"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Tipos de conteudo que o visualizador sabe exibir.
const (
	FileKindText   = "text"
	FileKindImage  = "image"
	FileKindBinary = "binary"
	FileKindEmpty  = "empty"
)

var imageMimes = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif", ".webp": "image/webp",
	".bmp": "image/bmp", ".ico": "image/x-icon", ".svg": "image/svg+xml", ".avif": "image/avif",
}

// ImageMime devolve o tipo MIME de uma imagem pela extensao ("" se nao for imagem).
func ImageMime(name string) string { return imageMimes[strings.ToLower(filepath.Ext(name))] }

// TextEncoding identifica a codificacao de um texto pelo BOM e pelo conteudo. ok=false indica conteudo binario.
// Retorna "utf-8", "utf-16le" ou "utf-16be" e o tamanho do BOM a descartar.
func TextEncoding(head []byte) (enc string, bom int, ok bool) {
	switch {
	case bytes.HasPrefix(head, []byte{0xEF, 0xBB, 0xBF}):
		return "utf-8", 3, true
	case bytes.HasPrefix(head, []byte{0xFF, 0xFE}):
		return "utf-16le", 2, true
	case bytes.HasPrefix(head, []byte{0xFE, 0xFF}):
		return "utf-16be", 2, true
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return "", 0, false
	}
	control := 0
	for _, b := range head {
		if b < 0x20 && b != '\t' && b != '\n' && b != '\r' && b != '\f' && b != 0x1b {
			control++
		}
	}
	if len(head) > 0 && control*100/len(head) > 2 {
		return "", 0, false
	}
	// UTF-8 invalido em excesso (ignorando um caractere cortado no fim) indica binario.
	bad := 0
	for i := 0; i < len(head); {
		r, n := utf8.DecodeRune(head[i:])
		if r == utf8.RuneError && n == 1 {
			if len(head)-i < utf8.UTFMax && !utf8.FullRune(head[i:]) {
				break
			}
			bad++
		}
		i += n
	}
	if len(head) > 0 && bad*100/len(head) > 10 {
		return "", 0, false
	}
	return "utf-8", 0, true
}

// DecodeText converte os bytes para UTF-8 conforme a codificacao detectada. Bytes invalidos viram U+FFFD.
func DecodeText(data []byte, enc string, bom int) string {
	data = data[min(bom, len(data)):]
	switch enc {
	case "utf-16le", "utf-16be":
		n := len(data) / 2
		u := make([]uint16, n)
		for i := 0; i < n; i++ {
			if enc == "utf-16le" {
				u[i] = uint16(data[2*i]) | uint16(data[2*i+1])<<8
			} else {
				u[i] = uint16(data[2*i])<<8 | uint16(data[2*i+1])
			}
		}
		return string(utf16.Decode(u))
	}
	return strings.ToValidUTF8(string(data), "�")
}

// DetectEOL devolve "crlf" quando a maioria das quebras de linha e CRLF, senao "lf".
func DetectEOL(s string) string {
	crlf := strings.Count(s, "\r\n")
	lf := strings.Count(s, "\n") - crlf
	if crlf > lf {
		return "crlf"
	}
	return "lf"
}

// NormalizeEOL converte todas as quebras de linha para LF.
func NormalizeEOL(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// EncodeText e o inverso de DecodeText: aplica o fim de linha, a codificacao e o BOM. enc desconhecido vira utf-8.
func EncodeText(text, enc string, bom bool, eol string) []byte {
	text = NormalizeEOL(text)
	if eol == "crlf" {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	switch enc {
	case "utf-16le", "utf-16be":
		u := utf16.Encode([]rune(text))
		out := make([]byte, 0, 2+2*len(u))
		{ // UTF-16 so e detectado por BOM: sempre o reescrevemos
			if enc == "utf-16le" {
				out = append(out, 0xFF, 0xFE)
			} else {
				out = append(out, 0xFE, 0xFF)
			}
		}
		for _, v := range u {
			if enc == "utf-16le" {
				out = append(out, byte(v), byte(v>>8))
			} else {
				out = append(out, byte(v>>8), byte(v))
			}
		}
		return out
	}
	out := []byte(text)
	if bom {
		out = append([]byte{0xEF, 0xBB, 0xBF}, out...)
	}
	return out
}
