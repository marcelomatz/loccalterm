// Package osexec contem os adaptadores de sistema operacional: processos auxiliares e disco.
package osexec

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"loccalterm/internal/application"
)

// OSCommandRunner executa processos reais.
type OSCommandRunner struct{}

// Run executa `name args...` em `dir` e devolve a saida padrao.
func (OSCommandRunner) Run(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	hideWindow(cmd)
	return cmd.Output()
}

// OSFileSystem le o disco real.
type OSFileSystem struct{}

// ReadDir lista as entradas de um diretorio.
func (OSFileSystem) ReadDir(dir string) ([]application.FileEntry, error) {
	list, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]application.FileEntry, 0, len(list))
	for _, e := range list {
		fe := application.FileEntry{Name: e.Name(), IsDir: e.IsDir()}
		if e.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			// junctions e links do Windows: o destino decide se e pasta; links quebrados ou sem acesso ficam de fora
			info, err := os.Stat(filepath.Join(dir, e.Name()))
			if err != nil {
				continue
			}
			fe.IsDir = info.IsDir()
		}
		if !fe.IsDir {
			if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
				fe.SizeBytes = info.Size()
			}
		}
		out = append(out, fe)
	}
	return out, nil
}

// ReadFile le ate `limit` bytes do inicio do arquivo.
func (OSFileSystem) ReadFile(path string, limit int64) (application.FileData, error) {
	f, err := os.Open(path)
	if err != nil {
		return application.FileData{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return application.FileData{}, err
	}
	d := application.FileData{Size: info.Size(), ModMs: info.ModTime().UnixMilli(), IsDir: info.IsDir(), ReadOnly: info.Mode().Perm()&0o200 == 0}
	if d.IsDir {
		return d, nil
	}
	buf := make([]byte, min(info.Size(), limit))
	n, err := io.ReadFull(f, buf)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return application.FileData{}, err
	}
	d.Data = buf[:n]
	return d, nil
}

// WriteFile grava de forma atomica: temporario na mesma pasta e renomeio sobre o original, preservando o modo.
func (OSFileSystem) WriteFile(path string, data []byte, expectedModMs int64) (application.FileData, error) {
	info, err := os.Stat(path)
	if err != nil {
		return application.FileData{}, err
	}
	if info.IsDir() {
		return application.FileData{}, errors.New("is a directory")
	}
	if info.Mode().Perm()&0o200 == 0 {
		return application.FileData{}, os.ErrPermission
	}
	if info.ModTime().UnixMilli() != expectedModMs {
		return application.FileData{}, application.ErrFileChanged
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".loccal-*.tmp")
	if err != nil {
		return application.FileData{}, err
	}
	name := tmp.Name()
	cleanup := func() { _ = os.Remove(name) }
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return application.FileData{}, err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return application.FileData{}, err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return application.FileData{}, err
	}
	_ = os.Chmod(name, info.Mode().Perm())
	if err := os.Rename(name, path); err != nil {
		cleanup()
		return application.FileData{}, err
	}
	ni, err := os.Stat(path)
	if err != nil {
		return application.FileData{}, err
	}
	return application.FileData{Size: ni.Size(), ModMs: ni.ModTime().UnixMilli()}, nil
}

// Home devolve o diretorio do usuario.
func (OSFileSystem) Home() string {
	if h, err := os.UserHomeDir(); err == nil {
		return h
	}
	return "."
}

// MockCommandRunner e o HAL de testes: respostas fixas por comando, sem tocar no SO.
type MockCommandRunner struct {
	// Responses mapeia "name arg1 arg2" para a saida; Errors mapeia o mesmo texto para um erro.
	Responses map[string]string
	Errors    map[string]error
	Calls     []string
}

// Run registra a chamada e devolve a resposta configurada.
func (m *MockCommandRunner) Run(_ context.Context, dir, name string, args ...string) ([]byte, error) {
	key := strings.TrimSpace(name + " " + strings.Join(args, " "))
	m.Calls = append(m.Calls, dir+"> "+key)
	if err, ok := m.Errors[key]; ok {
		return nil, err
	}
	if out, ok := m.Responses[key]; ok {
		return []byte(out), nil
	}
	return nil, &exec.Error{Name: name, Err: exec.ErrNotFound}
}
