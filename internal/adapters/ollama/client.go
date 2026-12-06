// Package ollama implementa application.LLMClient sobre a API HTTP do Ollama.
package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"loccalterm/internal/application"
	"loccalterm/internal/domain"
)

// maxResponseTokens e o teto de tokens por resposta do assistente.
const maxResponseTokens = 1024

// Client fala com o daemon do Ollama. Sem timeout global: o contexto de cada chamada controla o prazo.
type Client struct {
	http *http.Client
}

// NewClient cria o cliente com dial curto e conexoes reaproveitadas.
func NewClient() *Client {
	return &Client{http: &http.Client{Transport: &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 4 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns:          4,
		IdleConnTimeout:       90 * time.Second,
		ResponseHeaderTimeout: 0,
	}}}
}

// NewClientWith permite injetar um http.Client (testes).
func NewClientWith(c *http.Client) *Client { return &Client{http: c} }

func (c *Client) do(ctx context.Context, method, url string, body any) (*http.Response, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rd)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		return nil, &application.HTTPStatusError{Status: resp.StatusCode, Message: errorMessage(resp.Body)}
	}
	return resp, nil
}

func errorMessage(r io.Reader) string {
	raw, _ := io.ReadAll(io.LimitReader(r, 2048))
	var e struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(raw, &e) == nil && e.Error != "" {
		return e.Error
	}
	return strings.TrimSpace(string(raw))
}

// Version consulta GET /api/version.
func (c *Client) Version(ctx context.Context, host string) (string, error) {
	resp, err := c.do(ctx, http.MethodGet, host+"/api/version", nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var v struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&v); err != nil {
		return "", fmt.Errorf("resposta invalida do servidor: %w", err)
	}
	return v.Version, nil
}

// ListModels consulta GET /api/tags.
func (c *Client) ListModels(ctx context.Context, host string) ([]domain.ModelInfo, error) {
	resp, err := c.do(ctx, http.MethodGet, host+"/api/tags", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var tags struct {
		Models []struct {
			Name    string `json:"name"`
			Size    int64  `json:"size"`
			Details struct {
				Family        string `json:"family"`
				ParameterSize string `json:"parameter_size"`
				Quantization  string `json:"quantization_level"`
			} `json:"details"`
		} `json:"models"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&tags); err != nil {
		return nil, fmt.Errorf("resposta invalida do servidor: %w", err)
	}
	out := make([]domain.ModelInfo, 0, len(tags.Models))
	for _, m := range tags.Models {
		out = append(out, domain.ModelInfo{Name: m.Name, SizeBytes: m.Size, Family: m.Details.Family, ParameterSize: m.Details.ParameterSize, Quantization: m.Details.Quantization})
	}
	return out, nil
}

type chatLine struct {
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
	Done            bool   `json:"done"`
	Error           string `json:"error"`
	PromptEvalCount int    `json:"prompt_eval_count"`
	EvalCount       int    `json:"eval_count"`
	TotalDuration   int64  `json:"total_duration"`
	EvalDuration    int64  `json:"eval_duration"`
}

// Chat envia POST /api/chat em streaming NDJSON e chama onChunk a cada trecho.
func (c *Client) Chat(ctx context.Context, req application.ChatRequest, onChunk func(string)) (application.ChatResult, error) {
	// num_predict limita respostas descontroladas (modelos que nao emitem token de parada); um comando cabe em muito menos.
	opts := map[string]any{"temperature": req.Temperature, "num_predict": maxResponseTokens}
	if req.NumCtx > 0 {
		opts["num_ctx"] = req.NumCtx
	}
	body := map[string]any{"model": req.Model, "messages": req.Messages, "stream": true, "options": opts}
	if req.KeepAlive != "" {
		body["keep_alive"] = req.KeepAlive
	}
	resp, err := c.do(ctx, http.MethodPost, req.Host+"/api/chat", body)
	if err != nil {
		return application.ChatResult{}, err
	}
	defer resp.Body.Close()

	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 4<<20)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var cl chatLine
		if err := json.Unmarshal(line, &cl); err != nil {
			return application.ChatResult{}, fmt.Errorf("linha invalida no stream: %w", err)
		}
		if cl.Error != "" {
			return application.ChatResult{}, &application.HTTPStatusError{Status: http.StatusInternalServerError, Message: cl.Error}
		}
		if cl.Message.Content != "" {
			onChunk(cl.Message.Content)
		}
		if cl.Done {
			res := application.ChatResult{PromptTokens: cl.PromptEvalCount, CompletionTokens: cl.EvalCount, TotalMs: cl.TotalDuration / 1_000_000}
			if cl.EvalDuration > 0 {
				res.TokensPerSecond = float64(cl.EvalCount) / (float64(cl.EvalDuration) / 1e9)
			}
			return res, nil
		}
	}
	if err := sc.Err(); err != nil {
		if ctx.Err() != nil {
			return application.ChatResult{}, ctx.Err()
		}
		return application.ChatResult{}, err
	}
	if ctx.Err() != nil {
		return application.ChatResult{}, ctx.Err()
	}
	return application.ChatResult{}, fmt.Errorf("stream encerrado antes do fim da resposta")
}
