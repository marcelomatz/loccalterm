package domain

import (
	"net/url"
	"regexp"
	"strings"
)

var (
	// OSC 7 (file://host/path) e OSC 9;9 (convencao do Windows Terminal), terminados por BEL ou ESC \.
	oscCwdRe = regexp.MustCompile("\x1b\\](?:7;([^\x07\x1b]*)|9;9;([^\x07\x1b]*))(?:\x07|\x1b\\\\)")
	ansiRe   = regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]|\x1b\\][^\x07\x1b]*(?:\x07|\x1b\\\\)")
	// Prompt padrao do PowerShell: "PS C:\pasta> ".
	psPromptRe = regexp.MustCompile(`^PS ((?:[A-Za-z]:\\|\\\\)[^<>"|?*\r\n]*)> ?$`)
)

// CwdTracker descobre o diretorio atual de um shell a partir da propria saida: sequencias OSC 7 / OSC 9;9
// (qualquer shell que as emita) e o prompt padrao do PowerShell, que nao altera o diretorio do processo.
type CwdTracker struct {
	tail string
	cwd  string
}

// Cwd e o ultimo diretorio descoberto ("" se nenhuma fonte apareceu ainda).
func (c *CwdTracker) Cwd() string { return c.cwd }

// Feed consome um trecho de saida e informa se o diretorio mudou.
func (c *CwdTracker) Feed(chunk string) (string, bool) {
	data := c.tail + chunk
	if len(data) > 4096 {
		data = data[len(data)-4096:]
	}
	found := ""
	for _, m := range oscCwdRe.FindAllStringSubmatch(data, -1) {
		if p := decodeOSCPath(m[1], m[2]); p != "" {
			found = p
		}
	}
	// Prompt do PowerShell: so a ultima linha do trecho, sem ANSI.
	plain := ansiRe.ReplaceAllString(data, "")
	lines := strings.Split(strings.ReplaceAll(plain, "\r", ""), "\n")
	if m := psPromptRe.FindStringSubmatch(lines[len(lines)-1]); m != nil {
		found = m[1]
	}
	// Guarda apenas o que pode ser o comeco de uma sequencia incompleta.
	if i := strings.LastIndex(data, "\x1b"); i >= 0 && i > len(data)-512 {
		c.tail = data[i:]
	} else {
		c.tail = ""
	}
	if found == "" || found == c.cwd {
		return c.cwd, false
	}
	c.cwd = found
	return found, true
}

func decodeOSCPath(osc7, osc99 string) string {
	if osc99 != "" {
		return strings.Trim(osc99, `"`)
	}
	u, err := url.Parse(osc7)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	p := u.Path
	// file:///C:/Users/x -> C:/Users/x
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return p
}
