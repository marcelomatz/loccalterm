package ollama_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"loccalterm/internal/adapters/ollama"
	"loccalterm/internal/application"
)

func serve(t *testing.T, h http.HandlerFunc) (*ollama.Client, string) {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return ollama.NewClient(), s.URL
}

func TestVersionAndModels(t *testing.T) {
	c, url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			w.Write([]byte(`{"version":"0.5.7"}`))
		case "/api/tags":
			w.Write([]byte(`{"models":[{"name":"qwen:7b","size":123,"details":{"family":"qwen","parameter_size":"7B","quantization_level":"Q4"}}]}`))
		}
	})
	v, err := c.Version(context.Background(), url)
	if err != nil || v != "0.5.7" {
		t.Fatalf("%q %v", v, err)
	}
	ms, err := c.ListModels(context.Background(), url)
	if err != nil || len(ms) != 1 || ms[0].Name != "qwen:7b" || ms[0].Family != "qwen" || ms[0].ParameterSize != "7B" || ms[0].SizeBytes != 123 {
		t.Fatalf("%+v %v", ms, err)
	}
}

func TestHTTPErrorsAreTyped(t *testing.T) {
	c, url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			w.WriteHeader(500)
			w.Write([]byte("plain failure"))
			return
		}
		w.WriteHeader(404)
		w.Write([]byte(`{"error":"model not found"}`))
	})
	var he *application.HTTPStatusError
	_, err := c.Version(context.Background(), url)
	if !errors.As(err, &he) || he.Status != 404 || he.Message != "model not found" {
		t.Fatalf("json error: %v", err)
	}
	_, err = c.ListModels(context.Background(), url)
	if !errors.As(err, &he) || he.Status != 500 || he.Message != "plain failure" {
		t.Fatalf("text error: %v", err)
	}
}

func TestInvalidBodies(t *testing.T) {
	c, url := serve(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<html>")) })
	if _, err := c.Version(context.Background(), url); err == nil {
		t.Fatal("garbage version must fail")
	}
	if _, err := c.ListModels(context.Background(), url); err == nil {
		t.Fatal("garbage tags must fail")
	}
	if _, err := c.Version(context.Background(), "http://127.0.0.1:1"); err == nil {
		t.Fatal("unreachable must fail")
	}
}

func TestChatStreamsAndReportsStats(t *testing.T) {
	var gotBody string
	c, url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 4096)
		n, _ := r.Body.Read(b)
		gotBody = string(b[:n])
		w.Write([]byte(`{"message":{"content":"ls "}}` + "\n\n" + `{"message":{"content":"-la"}}` + "\n" +
			`{"done":true,"prompt_eval_count":10,"eval_count":20,"total_duration":2000000000,"eval_duration":1000000000}` + "\n"))
	})
	var got strings.Builder
	res, err := c.Chat(context.Background(), application.ChatRequest{Host: url, Model: "m", Temperature: 0.2, NumCtx: 2048, KeepAlive: "5m",
		Messages: []application.ChatMessage{{Role: "user", Content: "hi"}}}, func(s string) { got.WriteString(s) })
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "ls -la" || res.PromptTokens != 10 || res.CompletionTokens != 20 || res.TotalMs != 2000 || res.TokensPerSecond != 20 {
		t.Fatalf("%q %+v", got.String(), res)
	}
	for _, want := range []string{`"stream":true`, `"num_ctx":2048`, `"keep_alive":"5m"`, `"model":"m"`, `"num_predict":1024`} {
		if !strings.Contains(gotBody, want) {
			t.Fatalf("request body missing %s: %s", want, gotBody)
		}
	}
}

func TestChatFailureModes(t *testing.T) {
	cases := map[string]string{
		"error line": `{"error":"out of memory"}` + "\n",
		"bad json":   "not-json\n",
		"truncated":  `{"message":{"content":"x"}}` + "\n",
	}
	for name, body := range cases {
		c, url := serve(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) })
		_, err := c.Chat(context.Background(), application.ChatRequest{Host: url, Model: "m"}, func(string) {})
		if err == nil {
			t.Errorf("%s must fail", name)
		}
	}
	c, url := serve(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"error":"out of memory"}` + "\n")) })
	_, err := c.Chat(context.Background(), application.ChatRequest{Host: url, Model: "m"}, func(string) {})
	var he *application.HTTPStatusError
	if !errors.As(err, &he) || he.Status != 500 {
		t.Fatalf("stream error must count as upstream 5xx: %v", err)
	}
}

func TestChatHonorsCancellation(t *testing.T) {
	release := make(chan struct{})
	c, url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"message":{"content":"a"}}` + "\n"))
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	defer close(release)
	ctx, cancel := context.WithCancel(context.Background())
	chunks := make(chan string, 4)
	done := make(chan error, 1)
	go func() {
		_, err := c.Chat(ctx, application.ChatRequest{Host: url, Model: "m"}, func(s string) { chunks <- s })
		done <- err
	}()
	<-chunks
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancel must interrupt the stream")
	}
}
