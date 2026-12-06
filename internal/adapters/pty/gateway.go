// Package pty adapta matz-core/terminal (go-pty/ConPTY) a porta application.PTYGateway.
package pty

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/marcelomatz/matz-core/terminal"

	"loccalterm/internal/domain"
)

// cliName e o executavel do comando `loccal`, distribuido ao lado do app.
var cliName = func() string {
	if runtime.GOOS == "windows" {
		return "loccal.exe"
	}
	return "loccal"
}()

// BatchWindow agrupa a saida do PTY (cerca de um frame) antes de cruzar o IPC.
const BatchWindow = 8 * time.Millisecond

// Gateway implementa application.PTYGateway sobre terminal.Manager em modo unificado.
type Gateway struct {
	mgr *terminal.Manager

	mu     sync.RWMutex
	onData func(id, chunk string)
	onExit func(id string, exitCode int, errMsg string)
}

// NewGateway cria o adaptador. Os tratadores sao ligados depois por SetHandlers.
func NewGateway() *Gateway {
	g := &Gateway{}
	g.mgr = terminal.NewManagerWithOptions(g.dispatch, terminal.Options{Unified: true, BatchWindow: BatchWindow})
	return g
}

// SetHandlers registra os consumidores de saida e de termino.
func (g *Gateway) SetHandlers(onData func(id, chunk string), onExit func(id string, exitCode int, errMsg string)) {
	g.mu.Lock()
	g.onData, g.onExit = onData, onExit
	g.mu.Unlock()
}

func (g *Gateway) dispatch(name string, data any) {
	payload, ok := data.(map[string]string)
	if !ok {
		return
	}
	g.mu.RLock()
	onData, onExit := g.onData, g.onExit
	g.mu.RUnlock()
	switch name {
	case "terminal:data":
		if onData != nil {
			onData(payload["sessionID"], payload["data"])
		}
	case "terminal:exit":
		if onExit != nil {
			code := -1
			if n, err := strconv.Atoi(payload["exitCode"]); err == nil {
				code = n
			}
			onExit(payload["sessionID"], code, payload["error"])
		}
	}
}

// Start abre um PTY e devolve o id e o shell efetivamente usado.
func (g *Gateway) Start(opts domain.StartOptions) (string, string, error) {
	shell := opts.Shell
	if shell == "" {
		shell = terminal.BestShell()
	}
	id, err := g.mgr.CreateSessionWithEnv(shell, opts.Cwd, opts.Cols, opts.Rows, sessionEnv(opts.Env))
	if err != nil {
		return "", "", err
	}
	return id, shell, nil
}

func (g *Gateway) Write(id, data string) error      { return g.mgr.Write(id, data) }
func (g *Gateway) Resize(id string, c, r int) error { return g.mgr.Resize(id, c, r) }
func (g *Gateway) Close(id string) error            { return g.mgr.CloseSession(id) }
func (g *Gateway) CloseAll()                        { g.mgr.CloseAll() }
func (g *Gateway) Count() int                       { return g.mgr.Count() }
func (g *Gateway) DetectShells() []string           { return terminal.DetectShells() }

// ProcessCwd devolve o diretorio atual do processo do shell da sessao.
func (g *Gateway) ProcessCwd(id string) (string, error) {
	pid, ok := g.mgr.Pid(id)
	if !ok {
		return "", errNoProcess
	}
	return processCwd(pid)
}

// sessionEnv acrescenta ao ambiente do shell a pasta do proprio executavel no PATH: assim o comando `loccal`
// (loccal.exe ao lado do app) fica registrado em todos os terminais do loccalTERM.
func sessionEnv(extra map[string]string) map[string]string {
	env := map[string]string{}
	for k, v := range extra {
		env[k] = v
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if _, err := os.Stat(filepath.Join(dir, cliName)); err == nil {
			key := "PATH"
			if runtime.GOOS == "windows" {
				key = "Path"
			}
			env[key] = dir + string(os.PathListSeparator) + os.Getenv("PATH")
		}
	}
	return env
}
