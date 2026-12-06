package domain

import (
	"regexp"
	"strings"
)

// Redacted substitui qualquer valor sensivel mascarado.
const Redacted = "[REDACTED]"

// EntropyFunc devolve a entropia de Shannon por caractere (bits). Pode ser nula.
type EntropyFunc func(token string) float64

var (
	flagSecret = regexp.MustCompile(`(?i)(--?(?:password|passwd|pwd|pass|token|secret|api[-_]?key|apikey|auth|key)(?:=|\s+))("[^"]*"|'[^']*'|\S+)`)
	kvSecret   = regexp.MustCompile(`(?i)\b((?:[a-z0-9_]*(?:password|passwd|pwd|token|secret|api[_-]?key|apikey|authorization))\s*[=:]\s*)("[^"]*"|'[^']*'|\S+)`)
	bearer     = regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._~+/=-]{8,}`)
	knownToken = regexp.MustCompile(`\b(?:ghp_|gho_|ghs_|github_pat_|sk-|xox[baprs]-|AKIA|AIza)[A-Za-z0-9_\-]{8,}`)
	urlCreds   = regexp.MustCompile(`(://[^/\s:@]+:)[^/\s@]+(@)`)
)

// minEntropyBits e o limite de entropia (bits/caractere) para tratar um token longo como segredo.
const (
	minEntropyBits = 3.6
	minEntropyLen  = 24
)

// RedactSecrets mascara segredos conhecidos (flags, pares chave=valor, Bearer, tokens com prefixo,
// credenciais em URL) e, se `entropy` for informado, tokens longos de alta entropia.
func RedactSecrets(s string, entropy EntropyFunc) string {
	s = flagSecret.ReplaceAllString(s, "${1}"+Redacted)
	s = bearer.ReplaceAllString(s, "${1}"+Redacted) // antes de kv: "Authorization: Bearer x"
	s = kvSecret.ReplaceAllString(s, "${1}"+Redacted)
	s = urlCreds.ReplaceAllString(s, "${1}"+Redacted+"${2}")
	s = knownToken.ReplaceAllString(s, Redacted)
	if entropy == nil {
		return s
	}
	fields := strings.Fields(s)
	for _, tok := range fields {
		if len(tok) < minEntropyLen || tok == Redacted || strings.Contains(tok, Redacted) {
			continue
		}
		if isPathLike(tok) {
			continue
		}
		if entropy(tok) >= minEntropyBits {
			s = strings.ReplaceAll(s, tok, Redacted)
		}
	}
	return s
}

// isPathLike evita mascarar caminhos e URLs comuns: varios separadores e nenhum trecho longo.
// Limite conhecido: um segredo base64 com varias barras e trechos curtos pode ser tratado como caminho.
func isPathLike(tok string) bool {
	parts := strings.FieldsFunc(tok, func(r rune) bool { return r == '/' || r == 0x5c })
	if len(parts) < 3 {
		return false
	}
	for _, p := range parts {
		if len(p) >= 24 {
			return false
		}
	}
	return true
}

// MinEntropyBits expoe o limite de entropia para quem redige trechos de codigo com outra tokenizacao.
const MinEntropyBits = minEntropyBits
