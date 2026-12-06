// Package domain contem as entidades e regras puras do loccalTERM: sem SO, rede, Wails ou disco.
package domain

import "regexp"

var ansiPattern = regexp.MustCompile("\x1b(?:\\][^\x07\x1b]*(?:\x07|\x1b\\\\)|\\[[0-?]*[ -/]*[@-~]|[@-Z\\\\-_])")

// StripANSI remove sequencias de escape (CSI, OSC e escapes simples) de uma saida de terminal.
func StripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}
