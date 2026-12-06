package domain

import (
	"net"
	"net/url"
	"strings"
)

// DefaultOllamaHost e o endereco padrao do daemon local.
const DefaultOllamaHost = "http://127.0.0.1:11434"

// AIContextShare define o que pode ser enviado ao modelo junto com o pedido.
type AIContextShare struct {
	// Cwd e o shell atuais.
	Environment bool `json:"environment"`
	// Workspace envia a pasta atual da sessao: branch e alteracoes do git e os nomes dos arquivos.
	Workspace bool `json:"workspace"`
	// OpenFile envia o arquivo aberto no visualizador/editor da aba (trecho, selecao e linha, sem segredos).
	OpenFile bool `json:"openFile"`
	// ScrollbackLines e quantas linhas recentes (sem ANSI e sem segredos) o modelo recebe; 0 desliga.
	ScrollbackLines int `json:"scrollbackLines"`
}

// AIConfig e a configuracao do assistente local (Ollama). Desligado por padrao.
type AIConfig struct {
	Enabled       bool           `json:"enabled"`
	Host          string         `json:"host"`
	DefaultModel  string         `json:"defaultModel"`
	EnabledModels []string       `json:"enabledModels"`
	Temperature   float64        `json:"temperature"`
	NumCtx        int            `json:"numCtx"`
	KeepAlive     string         `json:"keepAlive"`
	TimeoutSec    int            `json:"timeoutSec"`
	Context       AIContextShare `json:"context"`
}

// DefaultAIConfig devolve a configuracao segura de fabrica.
func DefaultAIConfig() AIConfig {
	return AIConfig{
		Host:        DefaultOllamaHost,
		Temperature: 0.2,
		NumCtx:      4096,
		KeepAlive:   "5m",
		TimeoutSec:  120,
		Context:     AIContextShare{Environment: true, Workspace: true, OpenFile: true},
	}
}

// Normalize corrige valores invalidos sem rejeitar a configuracao inteira.
func (c *AIConfig) Normalize() {
	c.Host = NormalizeHost(c.Host)
	if c.Temperature < 0 {
		c.Temperature = 0
	}
	if c.Temperature > 2 {
		c.Temperature = 2
	}
	c.NumCtx = clampInt(c.NumCtx, 512, 131072, 4096)
	c.TimeoutSec = clampInt(c.TimeoutSec, 5, 900, 120)
	if strings.TrimSpace(c.KeepAlive) == "" {
		c.KeepAlive = "5m"
	}
	c.Context.ScrollbackLines = clampInt(c.Context.ScrollbackLines, 0, 200, 0)

	seen := make(map[string]bool, len(c.EnabledModels))
	models := make([]string, 0, len(c.EnabledModels))
	for _, m := range c.EnabledModels {
		m = strings.TrimSpace(m)
		if m != "" && !seen[m] {
			seen[m] = true
			models = append(models, m)
		}
	}
	c.EnabledModels = models
	// O modelo padrao precisa estar entre os habilitados.
	if !seen[c.DefaultModel] {
		c.DefaultModel = ""
		if len(models) > 0 {
			c.DefaultModel = models[0]
		}
	}
}

// ModelEnabled informa se o modelo foi liberado pelo usuario.
func (c AIConfig) ModelEnabled(name string) bool {
	for _, m := range c.EnabledModels {
		if m == name {
			return true
		}
	}
	return false
}

// NormalizeHost aceita "host", "host:porta" ou URL completa e devolve uma URL http(s) sem barra final.
func NormalizeHost(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultOllamaHost
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return DefaultOllamaHost
	}
	if u.Port() == "" && u.Scheme == "http" {
		u.Host = net.JoinHostPort(u.Hostname(), "11434")
	}
	return strings.TrimRight(u.Scheme+"://"+u.Host+u.Path, "/")
}

// IsLoopbackHost diz se o host aponta para esta maquina (nada sai da rede local).
func IsLoopbackHost(host string) bool {
	u, err := url.Parse(NormalizeHost(host))
	if err != nil {
		return false
	}
	name := u.Hostname()
	if strings.EqualFold(name, "localhost") {
		return true
	}
	ip := net.ParseIP(name)
	return ip != nil && ip.IsLoopback()
}

// ModelInfo descreve um modelo instalado no servidor.
type ModelInfo struct {
	Name          string `json:"name"`
	SizeBytes     int64  `json:"sizeBytes"`
	Family        string `json:"family,omitempty"`
	ParameterSize string `json:"parameterSize,omitempty"`
	Quantization  string `json:"quantization,omitempty"`
}

func clampInt(v, lo, hi, fallback int) int {
	if v == 0 && fallback != 0 && lo > 0 {
		return fallback
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
