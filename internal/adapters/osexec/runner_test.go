package osexec_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"loccalterm/internal/adapters/osexec"
	"loccalterm/internal/application"
)

func TestMockRunner(t *testing.T) {
	m := &osexec.MockCommandRunner{
		Responses: map[string]string{"git status": "ok"},
		Errors:    map[string]error{"git boom": errors.New("bad")},
	}
	if out, err := m.Run(context.Background(), "D:\\x", "git", "status"); err != nil || string(out) != "ok" {
		t.Fatalf("%q %v", out, err)
	}
	if _, err := m.Run(context.Background(), "D:\\x", "git", "boom"); err == nil || err.Error() != "bad" {
		t.Fatal("configured error")
	}
	if _, err := m.Run(context.Background(), "D:\\x", "unknown"); err == nil {
		t.Fatal("unknown command must look like not-found")
	}
	if len(m.Calls) != 3 || m.Calls[0] != "D:\\x> git status" {
		t.Fatalf("calls: %v", m.Calls)
	}
}

func TestOSRunnerRealProcess(t *testing.T) {
	name, args := "sh", []string{"-c", "echo hi"}
	if runtime.GOOS == "windows" {
		name, args = "cmd", []string{"/c", "echo hi"}
	}
	out, err := osexec.OSCommandRunner{}.Run(context.Background(), t.TempDir(), name, args...)
	if err != nil || !strings.Contains(string(out), "hi") {
		t.Fatalf("%q %v", out, err)
	}
	if _, err := (osexec.OSCommandRunner{}).Run(context.Background(), t.TempDir(), "definitely-not-a-command-xyz"); err == nil {
		t.Fatal("missing binary must fail")
	}
}

func TestOSFileSystem(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "sub"), 0o700)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("12345"), 0o600)
	fs := osexec.OSFileSystem{}
	list, err := fs.ReadDir(dir)
	if err != nil || len(list) != 2 {
		t.Fatalf("%v %v", list, err)
	}
	for _, e := range list {
		if e.Name == "a.txt" && (e.IsDir || e.SizeBytes != 5) || e.Name == "sub" && !e.IsDir {
			t.Fatalf("entry: %+v", e)
		}
	}
	if _, err := fs.ReadDir(filepath.Join(dir, "none")); err == nil {
		t.Fatal("missing dir")
	}
	if fs.Home() == "" {
		t.Fatal("home")
	}
}

func mkLink(t *testing.T, link, target string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		// junction: nao exige privilegio de administrador
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Skip("junction indisponivel: ", string(out))
		}
		return
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlink indisponivel: ", err)
	}
}

func TestOSFileSystemFollowsDirLinksAndSkipsBroken(t *testing.T) {
	dir := t.TempDir()
	real, gone := filepath.Join(dir, "real"), filepath.Join(dir, "gone")
	os.Mkdir(real, 0o700)
	os.Mkdir(gone, 0o700)
	mkLink(t, filepath.Join(dir, "link"), real)
	mkLink(t, filepath.Join(dir, "broken"), gone)
	os.Remove(gone)
	list, err := (osexec.OSFileSystem{}).ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, e := range list {
		got[e.Name] = e.IsDir
	}
	if !got["link"] || !got["real"] {
		t.Fatalf("link para pasta deve ser pasta: %v", got)
	}
	if _, ok := got["broken"]; ok {
		t.Fatalf("link quebrado deve ser ocultado: %v", got)
	}
}

func TestOSFileSystemReadFile(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(f, []byte("0123456789"), 0o644); err != nil {
		t.Fatal(err)
	}
	fs := osexec.OSFileSystem{}
	d, err := fs.ReadFile(f, 4)
	if err != nil || string(d.Data) != "0123" || d.Size != 10 || d.IsDir || d.ModMs == 0 {
		t.Fatalf("leitura parcial: %+v %v", d, err)
	}
	if d, err = fs.ReadFile(f, 100); err != nil || string(d.Data) != "0123456789" {
		t.Fatalf("leitura completa: %+v %v", d, err)
	}
	if d, err = fs.ReadFile(dir, 10); err != nil || !d.IsDir {
		t.Fatalf("pasta: %+v %v", d, err)
	}
	if _, err = fs.ReadFile(filepath.Join(dir, "nada"), 10); !os.IsNotExist(err) {
		t.Fatalf("inexistente: %v", err)
	}
}

func TestOSFileSystemWriteFile(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	_ = os.WriteFile(f, []byte("antes"), 0o644)
	fs := osexec.OSFileSystem{}
	d0, _ := fs.ReadFile(f, 100)
	d, err := fs.WriteFile(f, []byte("depois"), d0.ModMs)
	if err != nil || d.Size != 6 {
		t.Fatalf("%+v %v", d, err)
	}
	if b, _ := os.ReadFile(f); string(b) != "depois" {
		t.Fatalf("%q", b)
	}
	if _, err = fs.WriteFile(f, []byte("x"), d0.ModMs-1000); !errors.Is(err, application.ErrFileChanged) {
		t.Fatalf("esperava conflito: %v", err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".loccal-*")); len(left) != 0 {
		t.Fatalf("temporarios sobraram: %v", left)
	}
	if _, err = fs.WriteFile(filepath.Join(dir, "nada"), nil, 0); !os.IsNotExist(err) {
		t.Fatalf("%v", err)
	}
	if _, err = fs.WriteFile(dir, nil, 0); err == nil {
		t.Fatal("pasta")
	}
	_ = os.Chmod(f, 0o444)
	cur, _ := fs.ReadFile(f, 10)
	if !cur.ReadOnly {
		t.Skip("atributo somente leitura nao reflete em 0o444 aqui")
	}
	if _, err = fs.WriteFile(f, []byte("x"), cur.ModMs); !os.IsPermission(err) {
		t.Fatalf("esperava permissao: %v", err)
	}
}

func TestOSFileSystemHome(t *testing.T) {
	fs := osexec.OSFileSystem{}
	dir := t.TempDir()
	t.Setenv("USERPROFILE", dir)
	t.Setenv("HOME", dir)
	if h := fs.Home(); h != dir {
		t.Fatalf("home: %q", h)
	}
	// Sem variavel de ambiente o adaptador cai para a pasta atual em vez de devolver vazio.
	t.Setenv("USERPROFILE", "")
	t.Setenv("HOME", "")
	if h := fs.Home(); h != "." {
		t.Fatalf("fallback: %q", h)
	}
}

func TestOSFileSystemWriteFileFailures(t *testing.T) {
	fs := osexec.OSFileSystem{}
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	_ = os.WriteFile(f, []byte("antes"), 0o644)
	cur, _ := fs.ReadFile(f, 10)
	// Pasta sem escrita: nao da para criar o temporario; o original nao pode mudar.
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Skip("chmod de pasta indisponivel")
	}
	defer os.Chmod(dir, 0o755)
	if probe, err := os.CreateTemp(dir, "probe"); err == nil {
		probe.Close()
		t.Skip("pasta continua gravavel neste sistema (ex.: Windows ou root)")
	}
	if _, err := fs.WriteFile(f, []byte("x"), cur.ModMs); err == nil {
		t.Fatal("esperava erro ao criar temporario")
	}
	if b, _ := os.ReadFile(f); string(b) != "antes" {
		t.Fatalf("original alterado: %q", b)
	}
}
