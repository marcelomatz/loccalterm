package store_test

import (
	"github.com/marcelomatz/matz-core/integrity"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"loccalterm/internal/adapters/store"
	"loccalterm/internal/domain"
)

func newFiles(t *testing.T) *store.Files {
	t.Helper()
	f, err := store.NewFiles(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func bakCount(dir string) int {
	list, _ := os.ReadDir(dir)
	n := 0
	for _, e := range list {
		if strings.HasSuffix(e.Name(), ".bak") {
			n++
		}
	}
	return n
}

func TestSettingsMissingGivesDefaultsAndRoundTrip(t *testing.T) {
	f := newFiles(t)
	s := f.Settings()
	got, err := s.Load()
	if err != nil || got.AI.Enabled || got.Locale != "pt-BR" {
		t.Fatalf("defaults: %+v %v", got, err)
	}
	got.Locale = "es-ES"
	got.AI.Enabled = true
	got.AI.EnabledModels = []string{"a", "b"}
	if err := s.Save(got); err != nil {
		t.Fatal(err)
	}
	again, err := s.Load()
	if err != nil || again.Locale != "es-ES" || !again.AI.Enabled || len(again.AI.EnabledModels) != 2 {
		t.Fatalf("round trip: %+v %v", again, err)
	}
}

func TestSettingsOldFileKeepsNewFieldDefaults(t *testing.T) {
	f := newFiles(t)
	os.WriteFile(f.Settings().Path(), []byte(`{"locale":"en-US"}`), 0o600)
	got, err := f.Settings().Load()
	if err != nil || got.Locale != "en-US" || got.Terminal.FontSize == 0 || got.AI.Host == "" {
		t.Fatalf("missing fields must keep factory values: %+v %v", got, err)
	}
	_ = domain.DefaultSettings
}

func TestCorruptFilesAreQuarantined(t *testing.T) {
	f := newFiles(t)
	os.WriteFile(f.Settings().Path(), []byte("{broken"), 0o600)
	os.WriteFile(f.History().Path(), []byte("[broken"), 0o600)
	if s, err := f.Settings().Load(); err == nil || s.Locale != "pt-BR" {
		t.Fatalf("corrupt settings must report error and fall back: %v", err)
	}
	if recs, err := f.History().Load(); err == nil || recs != nil {
		t.Fatalf("corrupt history must report error: %v", err)
	}
	if bakCount(f.Dir) != 2 {
		t.Fatalf("both files must be preserved as .bak, got %d", bakCount(f.Dir))
	}
	if _, err := os.Stat(f.History().Path()); !os.IsNotExist(err) {
		t.Fatal("corrupt original must be moved away so the next save is clean")
	}
}

func TestHistoryRoundTripAndPrivatePerms(t *testing.T) {
	f := newFiles(t)
	h := f.History()
	if recs, err := h.Load(); err != nil || len(recs) != 0 {
		t.Fatalf("missing: %v %v", recs, err)
	}
	if err := h.Save(nil); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(h.Path()); strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("nil must serialize as []: %s", raw)
	}
	in := []domain.CommandRecord{{ID: "1", Command: "ls", ExecCount: 2}, {ID: "2", Command: "pwd"}}
	if err := h.Save(in); err != nil {
		t.Fatal(err)
	}
	out, err := h.Load()
	if err != nil || len(out) != 2 || out[0].Command != "ls" || out[0].ExecCount != 2 {
		t.Fatalf("round trip: %+v %v", out, err)
	}
}

func TestNewFilesFailsOnFilePath(t *testing.T) {
	p := filepath.Join(t.TempDir(), "afile")
	os.WriteFile(p, []byte("x"), 0o600)
	if _, err := store.NewFiles(filepath.Join(p, "sub")); err == nil {
		t.Fatal("must fail when the parent is a file")
	}
}

func sampleChain(n int) []integrity.ForensicRecord {
	fc := integrity.NewForensicChain("seed")
	for i := 0; i < n; i++ {
		fc.Append(int64(i), "res", "actor", "evt", "payload")
	}
	return fc.Records()
}

func TestForensicFileAppendLoadAndTruncation(t *testing.T) {
	h := newFiles(t).History()
	if recs, err := h.LoadForensic(); err != nil || recs != nil {
		t.Fatalf("missing file: %v %v", recs, err)
	}
	all := sampleChain(5)
	if err := h.AppendForensic(all[:3]); err != nil {
		t.Fatal(err)
	}
	if err := h.AppendForensic(nil); err != nil {
		t.Fatal(err)
	}
	if err := h.AppendForensic(all[3:]); err != nil {
		t.Fatal(err)
	}
	got, err := h.LoadForensic()
	if err != nil || len(got) != 5 || got[4].CurrentHash != all[4].CurrentHash {
		t.Fatalf("append must accumulate in order: %d %v", len(got), err)
	}
	if h.ForensicPath() == "" {
		t.Fatal("path")
	}

	f, _ := os.OpenFile(h.ForensicPath(), os.O_APPEND|os.O_WRONLY, 0o600)
	f.WriteString("{\"sequence\": 6, \"tru")
	f.Close()
	got, err = h.LoadForensic()
	if err == nil || len(got) != 5 {
		t.Fatalf("a half-written line must error and keep the valid prefix: %d %v", len(got), err)
	}
}

func TestForensicQuarantine(t *testing.T) {
	f := newFiles(t)
	h := f.History()
	if err := h.QuarantineForensic(); err != nil {
		t.Fatalf("no file is not an error: %v", err)
	}
	h.AppendForensic(sampleChain(2))
	if err := h.QuarantineForensic(); err != nil {
		t.Fatal(err)
	}
	if recs, _ := h.LoadForensic(); len(recs) != 0 {
		t.Fatal("quarantine must leave an empty trail")
	}
	if bakCount(f.Dir) != 1 {
		t.Fatalf("original must be preserved as .bak: %d", bakCount(f.Dir))
	}
}
