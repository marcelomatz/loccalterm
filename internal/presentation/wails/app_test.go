package wails_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"loccalterm/internal/application"
	"loccalterm/internal/bootstrap"
	"loccalterm/internal/domain"
	"loccalterm/internal/presentation/wails"
)

func newApp(t *testing.T) *wails.App {
	t.Helper()
	c, err := bootstrap.Build(filepath.Join(t.TempDir(), "lt"))
	if err != nil {
		t.Fatal(err)
	}
	a := wails.NewApp(c)
	t.Cleanup(a.Shutdown)
	return a
}

func TestFacadeSettingsAndAIGate(t *testing.T) {
	a := newApp(t)
	if a.GetVersion() == "" {
		t.Fatal("version")
	}
	if a.DefaultSettings().AI.Enabled || a.GetSettings().AI.Enabled {
		t.Fatal("AI off by default")
	}
	if st := a.AIStatus(); st.State != "disabled" {
		t.Fatalf("status: %+v", st)
	}
	err := a.AIAsk(wails.AskInput{RequestID: "r", Prompt: "ls"})
	if application.CodeOf(err) != application.CodeAIDisabled {
		t.Fatalf("ask gate: %v", err)
	}
	if a.AICancel("none") {
		t.Fatal("cancel unknown must be false")
	}
	s := a.GetSettings()
	s.Locale = "en-US"
	out, err := a.UpdateSettings(s)
	if err != nil || out.Locale != "en-US" || a.GetSettings().Locale != "en-US" {
		t.Fatalf("update: %+v %v", out, err)
	}
	if _, err := a.AIListModels("http://127.0.0.1:1"); err == nil {
		t.Fatal("unreachable server must error")
	}
	if st := a.AITest("http://127.0.0.1:1"); st.State != "offline" {
		t.Fatalf("test: %+v", st)
	}
}

func TestFacadeWorkspaceHistoryTelemetry(t *testing.T) {
	a := newApp(t)
	dir := t.TempDir()
	insp, err := a.InspectDir(dir, true)
	if err != nil || insp.Cwd == "" {
		t.Fatalf("inspect: %+v %v", insp, err)
	}
	if len(a.SearchHistory("x", 5)) != 0 || len(a.AutocompleteCommand("x", 5)) != 0 {
		t.Fatal("empty history")
	}
	a.ClearHistory()
	if len(a.ListSessions()) != 0 || a.GetTelemetry().ActiveSessions != 0 {
		t.Fatal("no sessions")
	}
	if err := a.Write("ghost", "x"); application.CodeOf(err) != application.CodeSessionNotFound {
		t.Fatalf("write unknown: %v", err)
	}
	_ = domain.Session{}
}

func TestFacadeSessionLifecycle(t *testing.T) {
	a := newApp(t)
	shells := a.DetectShells()
	if len(shells) == 0 {
		t.Skip("no shells")
	}
	s, err := a.OpenSession("", t.TempDir(), 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.ListSessions()) != 1 {
		t.Fatal("list")
	}
	if err := a.Resize(s.ID, 90, 30); err != nil {
		t.Fatal(err)
	}
	if cwd, err := a.SessionCwd(s.ID); err != nil || cwd == "" {
		t.Fatalf("SessionCwd: %q %v", cwd, err)
	}
	if _, err := a.SessionCwd("nao-existe"); err == nil {
		t.Fatal("sessao desconhecida deve falhar")
	}
	if err := a.CloseSession(s.ID); err != nil || len(a.ListSessions()) != 0 {
		t.Fatalf("close: %v", err)
	}
	_ = filepath.Join
}

func TestFacadeVerifyForensicsUsesRealFile(t *testing.T) {
	a := newApp(t)
	s, err := a.OpenSession("cmd.exe", t.TempDir(), 80, 24)
	if err != nil {
		t.Skip("no shell")
	}
	a.Write(s.ID, "echo forense\r")
	time.Sleep(800 * time.Millisecond)
	rep := a.VerifyForensics()
	if !rep.DiskAvailable || !rep.MemoryValid || !rep.DiskValid || !rep.DiskMatchesMemory || rep.MemoryLength < 2 {
		t.Fatalf("real file must verify and match memory: %+v", rep)
	}
	if tel := a.GetTelemetry(); tel.ForensicState == "" || tel.ForensicPersisted != rep.DiskLength {
		t.Fatalf("telemetry must expose the persisted count: %+v", tel)
	}
}

func TestFacadeOpenFile(t *testing.T) {
	a := newApp(t)
	f := filepath.Join(t.TempDir(), "x.go")
	if err := os.WriteFile(f, []byte("package x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := a.OpenFile(f)
	if err != nil || c.Kind != "text" || c.Text != "package x\n" {
		t.Fatalf("%+v %v", c, err)
	}
	if _, err := a.OpenFile(filepath.Join(t.TempDir(), "nada")); err == nil {
		t.Fatal("arquivo inexistente deve falhar")
	}
}

func TestFacadeSaveFile(t *testing.T) {
	a := newApp(t)
	f := filepath.Join(t.TempDir(), "x.go")
	if err := os.WriteFile(f, []byte("package x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := a.OpenFile(f)
	if err != nil || !c.Writable {
		t.Fatalf("%+v %v", c, err)
	}
	s, err := a.SaveFile(application.SaveRequest{Path: f, Text: "package y\n", Encoding: c.Encoding, Eol: c.Eol, ExpectedModMs: c.ModMs})
	if err != nil || s.Size != 10 {
		t.Fatalf("%+v %v", s, err)
	}
	if b, _ := os.ReadFile(f); string(b) != "package y\n" {
		t.Fatalf("%q", b)
	}
}
