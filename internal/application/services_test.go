package application_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"loccalterm/internal/adapters/osexec"
	"loccalterm/internal/application"
	"loccalterm/internal/domain"
)

// ---------- sessoes ----------

type sessEnv struct {
	svc  *application.SessionService
	pty  *fakePTY
	sink *fakeSink
	hist *application.HistoryService
	clk  *fakeClock
	cfg  domain.Settings
}

func newSessEnv(t *testing.T) *sessEnv {
	t.Helper()
	e := &sessEnv{pty: newFakePTY(), sink: &fakeSink{}, clk: &fakeClock{now: 1000}, cfg: domain.DefaultSettings()}
	e.hist = newHistory(t, &memHistory{}, application.HistoryConfig{})
	e.svc = application.NewSessionService(e.pty, e.hist, e.sink, e.clk, func() domain.Settings { return e.cfg })
	return e
}

func TestSessionOpenAppliesSettingsDefaults(t *testing.T) {
	e := newSessEnv(t)
	e.cfg.Terminal.DefaultShell = "pwsh.exe"
	e.cfg.Terminal.StartupPath = "D:\\proj"
	s, err := e.svc.Open(domain.StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	st := e.pty.started[0]
	if st.Shell != "pwsh.exe" || st.Cwd != "D:\\proj" || st.Cols != 100 || st.Rows != 30 {
		t.Fatalf("defaults not applied: %+v", st)
	}
	if s.Status != domain.SessionRunning || s.StartedMs != 1000 || e.svc.Count() != 1 {
		t.Fatalf("session state: %+v", s)
	}
	s2, _ := e.svc.Open(domain.StartOptions{Shell: "cmd.exe", Cwd: "C:\\", Cols: 80, Rows: 24})
	if got := e.pty.started[1]; got.Shell != "cmd.exe" || got.Cwd != "C:\\" || got.Cols != 80 {
		t.Fatalf("explicit options must win: %+v", got)
	}
	if len(e.svc.List()) != 2 {
		t.Fatal("list must show both")
	}
	if got, ok := e.svc.Get(s2.ID); !ok || got.Shell != "cmd.exe" {
		t.Fatal("get")
	}
	if _, ok := e.svc.Get("nope"); ok {
		t.Fatal("unknown id")
	}
	if len(e.svc.DetectShells()) != 2 {
		t.Fatal("detect shells passthrough")
	}
}

func TestSessionOpenErrorIsTyped(t *testing.T) {
	e := newSessEnv(t)
	e.pty.failNext = errBoom
	if _, err := e.svc.Open(domain.StartOptions{}); application.CodeOf(err) != application.CodeInvalidRequest {
		t.Fatalf("expected invalid_request, got %v", err)
	}
	if e.svc.Count() != 0 {
		t.Fatal("failed open must not register a session")
	}
}

func TestSessionWriteFeedsHistoryAndPTY(t *testing.T) {
	e := newSessEnv(t)
	s, _ := e.svc.Open(domain.StartOptions{})
	if err := e.svc.Write(s.ID, "ls -la\r"); err != nil {
		t.Fatal(err)
	}
	if got := e.pty.written[s.ID]; len(got) != 1 || got[0] != "ls -la\r" {
		t.Fatalf("pty write: %v", got)
	}
	if h := e.hist.Search("ls", 5); len(h) != 1 {
		t.Fatalf("history must see the command: %+v", h)
	}
	if err := e.svc.Write("ghost", "x"); application.CodeOf(err) != application.CodeSessionNotFound {
		t.Fatalf("unknown session must be typed: %v", err)
	}
}

func TestSessionOutputExitResizeClose(t *testing.T) {
	e := newSessEnv(t)
	s, _ := e.svc.Open(domain.StartOptions{})
	e.pty.onData(s.ID, "hello\r\n")
	if ev := e.sink.named(application.EventPTYData); len(ev) != 1 {
		t.Fatalf("data event: %+v", ev)
	}
	if !waitFor(time.Second, func() bool { return len(e.hist.Scrollback(s.ID, 0)) == 1 }) {
		t.Fatal("output must reach scrollback")
	}

	if err := e.svc.Resize(s.ID, 120, 40); err != nil || e.pty.resized[s.ID] != [2]int{120, 40} {
		t.Fatal("resize")
	}
	if e.svc.Resize("ghost", 1, 1) != nil {
		t.Fatal("resize of unknown session is a no-op")
	}

	e.pty.onExit(s.ID, 3, "")
	got, _ := e.svc.Get(s.ID)
	if got.Status != domain.SessionExited || got.ExitCode != 3 {
		t.Fatalf("exit state: %+v", got)
	}
	if ev := e.sink.named(application.EventPTYExit); len(ev) != 1 {
		t.Fatal("exit event")
	}

	if err := e.svc.Close(s.ID); err != nil || e.svc.Count() != 0 {
		t.Fatal("close")
	}
	if e.svc.Close(s.ID) != nil {
		t.Fatal("closing twice is a no-op")
	}
	if len(e.pty.closed) != 1 {
		t.Fatalf("pty closed once: %v", e.pty.closed)
	}
}

func TestSessionCloseAll(t *testing.T) {
	e := newSessEnv(t)
	e.svc.Open(domain.StartOptions{})
	e.svc.Open(domain.StartOptions{})
	e.svc.CloseAll()
	if e.svc.Count() != 0 || e.pty.closed[len(e.pty.closed)-1] != "ALL" {
		t.Fatal("close all")
	}
}

// ---------- configuracoes ----------

func TestSettingsLoadUpdateObserve(t *testing.T) {
	store := &memSettings{stored: domain.Settings{Locale: "en-US", Terminal: domain.TerminalSettings{FontSize: 99}}}
	sink := &fakeSink{}
	svc := application.NewSettingsService(store, sink)
	if got := svc.Get(); got.Terminal.FontSize != 28 || got.Locale != "en-US" || got.AI.Enabled {
		t.Fatalf("loaded settings must be normalized and AI off: %+v", got)
	}
	var seen []domain.Settings
	svc.OnChange(func(s domain.Settings) { seen = append(seen, s) })

	next := svc.Get()
	next.AI.Enabled = true
	next.AI.EnabledModels = []string{"m1", "m1", "m2"}
	next.AI.DefaultModel = "m2"
	out, err := svc.Update(next)
	if err != nil || !out.AI.Enabled || len(out.AI.EnabledModels) != 2 {
		t.Fatalf("update: %+v %v", out, err)
	}
	if len(seen) != 1 || store.saveCall != 1 || len(sink.named(application.EventSettings)) != 1 {
		t.Fatal("observers, store and event must all fire once")
	}
	out.AI.EnabledModels[0] = "mutated"
	if svc.Get().AI.EnabledModels[0] == "mutated" {
		t.Fatal("Get must return a defensive copy")
	}
}

func TestSettingsSaveFailureKeepsMemory(t *testing.T) {
	store := &memSettings{saveErr: errBoom}
	svc := application.NewSettingsService(store, nil)
	next := svc.Get()
	next.Locale = "es-ES"
	if _, err := svc.Update(next); application.CodeOf(err) != application.CodeInternal {
		t.Fatalf("expected internal error, got %v", err)
	}
	if svc.Get().Locale == "es-ES" {
		t.Fatal("failed save must not change in-memory settings")
	}
}

func TestSettingsLoadFailureFallsBackToDefaults(t *testing.T) {
	svc := application.NewSettingsService(&memSettings{loadErr: errBoom}, nil)
	if svc.LoadError() == nil || svc.Get().Locale != "pt-BR" || svc.Get().AI.Enabled {
		t.Fatal("load failure must fall back to safe defaults")
	}
	if _, err := svc.Update(svc.Get()); err != nil || svc.LoadError() != nil {
		t.Fatal("successful save clears the load error")
	}
	if application.NewSettingsService(nil, nil).Get().Locale != "pt-BR" {
		t.Fatal("nil store must work")
	}
}

// ---------- workspace ----------

type fakeFS struct {
	entries map[string][]application.FileEntry
	files   map[string]application.FileData
	home    string
	err     error
}

func (f *fakeFS) ReadDir(d string) ([]application.FileEntry, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.entries[d], nil
}
func (f *fakeFS) Home() string { return f.home }
func (f *fakeFS) ReadFile(p string, limit int64) (application.FileData, error) {
	if f.err != nil {
		return application.FileData{}, f.err
	}
	d, ok := f.files[p]
	if !ok {
		return application.FileData{}, os.ErrNotExist
	}
	d.Size = int64(len(d.Data))
	if int64(len(d.Data)) > limit {
		d.Data = d.Data[:limit]
	}
	return d, nil
}

func (f *fakeFS) WriteFile(p string, data []byte, expected int64) (application.FileData, error) {
	d, ok := f.files[p]
	if !ok {
		return application.FileData{}, os.ErrNotExist
	}
	if d.ReadOnly {
		return application.FileData{}, os.ErrPermission
	}
	if d.ModMs != expected {
		return application.FileData{}, application.ErrFileChanged
	}
	d.Data, d.Size, d.ModMs = data, int64(len(data)), d.ModMs+1
	f.files[p] = d
	return application.FileData{Size: d.Size, ModMs: d.ModMs}, nil
}

func newWorkspace(run *osexec.MockCommandRunner) (*application.WorkspaceService, *fakeFS, *fakeClock) {
	fs := &fakeFS{home: "C:\\Users\\ana", entries: map[string][]application.FileEntry{
		"C:\\proj": {
			{Name: "zeta.txt", SizeBytes: 10}, {Name: "src", IsDir: true}, {Name: ".git", IsDir: true},
			{Name: "node_modules", IsDir: true}, {Name: "Alpha", IsDir: true}, {Name: "main.go", SizeBytes: 2048}, {Name: "new.md"},
		},
		"C:\\Users\\ana": {{Name: "docs", IsDir: true}},
	}}
	clk := &fakeClock{now: 1000}
	return application.NewWorkspaceService(fs, run, clk), fs, clk
}

func gitRunner() *osexec.MockCommandRunner {
	return &osexec.MockCommandRunner{Responses: map[string]string{
		"git rev-parse --abbrev-ref HEAD": "feature/x\n",
		"git status --short":              " M main.go\n?? new.md\nA  src/app.go\nR  old.txt -> zeta.txt\n",
	}}
}

func TestWorkspaceInspectWithGit(t *testing.T) {
	skipUnlessWindowsPaths(t)
	run := gitRunner()
	w, _, _ := newWorkspace(run)
	insp, err := w.Inspect(context.Background(), "C:\\proj", false)
	if err != nil {
		t.Fatal(err)
	}
	if !insp.IsGitRepo || insp.GitBranch != "feature/x" || insp.ChangeCount != 4 || insp.Parent != "C:\\" {
		t.Fatalf("git info: %+v", insp)
	}
	var names []string
	status := map[string]domain.GitStatus{}
	for _, e := range insp.Entries {
		names = append(names, e.Name)
		status[e.Name] = e.GitStatus
	}
	if strings.Join(names, ",") != "Alpha,src,main.go,new.md,zeta.txt" {
		t.Fatalf("hidden filtered, dirs first, case-insensitive order: %v", names)
	}
	if status["main.go"] != domain.GitModified || status["new.md"] != domain.GitUntracked || status["src"] != domain.GitAdded || status["zeta.txt"] != domain.GitRenamed {
		t.Fatalf("status resolution: %+v", status)
	}
}

func TestWorkspaceCacheForceAndTTL(t *testing.T) {
	run := gitRunner()
	w, _, clk := newWorkspace(run)
	ctx := context.Background()
	w.Inspect(ctx, "C:\\proj", false)
	n := len(run.Calls)
	w.Inspect(ctx, "C:\\proj", false)
	if len(run.Calls) != n {
		t.Fatal("second call within TTL must hit the cache (no git)")
	}
	w.Inspect(ctx, "C:\\proj", true)
	if len(run.Calls) == n {
		t.Fatal("force must bypass the cache")
	}
	n = len(run.Calls)
	clk.Advance(10_000)
	w.Inspect(ctx, "C:\\proj", false)
	if len(run.Calls) == n {
		t.Fatal("expired TTL must refetch")
	}
	n = len(run.Calls)
	w.Invalidate("C:\\proj")
	w.Inspect(ctx, "C:\\proj", false)
	if len(run.Calls) == n {
		t.Fatal("invalidate must drop the entry")
	}
}

func TestWorkspaceNotARepoHomeAndErrors(t *testing.T) {
	w, fs, _ := newWorkspace(&osexec.MockCommandRunner{})
	insp, err := w.Inspect(context.Background(), "", false)
	if err != nil || insp.Cwd != "C:\\Users\\ana" || insp.IsGitRepo || len(insp.GitChanges) != 0 {
		t.Fatalf("empty dir means home, no git: %+v %v", insp, err)
	}
	if insp.GitChanges == nil {
		t.Fatal("GitChanges must be [] not null for the UI")
	}
	fs.err = errors.New("denied")
	if _, err := w.Inspect(context.Background(), "C:\\x", false); application.CodeOf(err) != application.CodeInvalidRequest {
		t.Fatalf("unreadable dir must be a typed error: %v", err)
	}
}

func TestWorkspaceLimitsReportedChanges(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 250; i++ {
		sb.WriteString("?? f" + string(rune('a'+i%26)) + "/" + strings.Repeat("x", i%7+1) + ".txt\n")
	}
	run := &osexec.MockCommandRunner{Responses: map[string]string{"git rev-parse --abbrev-ref HEAD": "main", "git status --short": sb.String()}}
	w, _, _ := newWorkspace(run)
	insp, _ := w.Inspect(context.Background(), "C:\\proj", false)
	if insp.ChangeCount != 250 || len(insp.GitChanges) != 200 {
		t.Fatalf("count must be true total while list is capped: %d/%d", insp.ChangeCount, len(insp.GitChanges))
	}
}

func TestSettingsGetNeverReturnsNilModelList(t *testing.T) {
	svc := application.NewSettingsService(&memSettings{stored: domain.DefaultSettings()}, nil)
	if svc.Get().AI.EnabledModels == nil {
		t.Fatal("a lista vazia deve ser [] para virar array no JSON, nao null")
	}
}
