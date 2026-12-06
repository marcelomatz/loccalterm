package application_test

import (
	"strings"
	"testing"
	"time"

	"loccalterm/internal/application"
	"loccalterm/internal/domain"
)

func newHistory(t *testing.T, store *memHistory, cfg application.HistoryConfig) *application.HistoryService {
	t.Helper()
	if cfg.FlushDelay == 0 {
		cfg.FlushDelay = 10 * time.Millisecond
	}
	h := application.NewHistoryService(cfg, store)
	t.Cleanup(h.Close)
	return h
}

func typeLine(h *application.HistoryService, sid, line string, now int64) {
	h.OnInput(sid, line+"\r", now)
}

func TestHistoryRecordsCommandsAndCounts(t *testing.T) {
	h := newHistory(t, &memHistory{}, application.HistoryConfig{})
	h.OnOpen("a", 1)
	typeLine(h, "a", "git status", 10)
	typeLine(h, "a", "go test ./...", 20)
	typeLine(h, "a", "git status", 30)

	got := h.Search("", 10)
	if len(got) != 2 {
		t.Fatalf("expected 2 unique commands, got %+v", got)
	}
	if got[0].Command != "git status" || got[0].ExecCount != 2 || got[0].ExecutedMs != 30 {
		t.Fatalf("most recent must be first with count 2: %+v", got[0])
	}
}

func TestHistoryIgnoresUnreliableAndSecretLines(t *testing.T) {
	h := newHistory(t, &memHistory{}, application.HistoryConfig{})
	h.OnOpen("a", 1)
	h.OnInput("a", "ls\x1b[A\r", 5) // seta: linha nao confiavel
	h.OnOutput("a", "[sudo] password for ana: ", 6)
	h.OnInput("a", "hunter2\r", 7)
	typeLine(h, "a", "pwd", 8)

	got := h.Search("", 10)
	if len(got) != 1 || got[0].Command != "pwd" {
		t.Fatalf("only the reliable non-secret command may be stored, got %+v", got)
	}
	for _, r := range got {
		if strings.Contains(r.Command, "hunter2") {
			t.Fatal("password leaked into history")
		}
	}
	st := h.Stats()
	if !st.ForensicValid {
		t.Fatal("forensic chain must verify")
	}
	for _, rec := range st.RecentForensic {
		if strings.Contains(rec.CanonicalPayload, "hunter2") {
			t.Fatal("password leaked into forensic chain")
		}
	}
}

func TestHistoryRedactsSecretsInStoredCommand(t *testing.T) {
	h := newHistory(t, &memHistory{}, application.HistoryConfig{})
	h.OnOpen("a", 1)
	typeLine(h, "a", "mysql -u root --password hunter2 db", 5)
	got := h.Search("mysql", 5)
	if len(got) != 1 || strings.Contains(got[0].Command, "hunter2") || !strings.Contains(got[0].Command, domain.Redacted) {
		t.Fatalf("secret must be redacted in history: %+v", got)
	}
}

func TestHistorySearchAndAutocomplete(t *testing.T) {
	h := newHistory(t, &memHistory{}, application.HistoryConfig{})
	h.OnOpen("a", 1)
	for i, c := range []string{"git status", "git commit -m fix", "go test ./...", "docker compose up -d", "npm run build"} {
		typeLine(h, "a", c, int64(10+i))
	}
	if got := h.Search("compose", 5); len(got) == 0 || got[0].Command != "docker compose up -d" {
		t.Fatalf("bm25 search failed: %+v", got)
	}
	if got := h.Search("gtst", 5); len(got) == 0 {
		t.Fatal("fuzzy fallback must find 'git status' or 'go test' for gtst")
	}
	ac := h.Autocomplete("git ", 10)
	if len(ac) != 2 {
		t.Fatalf("autocomplete by prefix: %v", ac)
	}
	if h.Autocomplete("zzz", 5) != nil && len(h.Autocomplete("zzz", 5)) != 0 {
		t.Fatal("unknown prefix must be empty")
	}
	if len(h.Search("", 2)) != 2 {
		t.Fatal("limit must apply to recent list")
	}
}

func TestHistoryScrollbackStripsANSIAndKeepsLast(t *testing.T) {
	h := newHistory(t, &memHistory{}, application.HistoryConfig{ScrollbackLines: 3})
	h.OnOpen("a", 1)
	h.OnOutput("a", "\x1b[32mone\x1b[0m\r\ntwo\r\nthr", 2)
	h.OnOutput("a", "ee\r\nfour\r\nprogress 10%\rprogress 100%\r\n", 3)
	got := h.Scrollback("a", 0)
	want := []string{"three", "four", "progress 100%"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("scrollback ring buffer: got %q want %q", got, want)
	}
	if last := h.Scrollback("a", 1); len(last) != 1 || last[0] != "progress 100%" {
		t.Fatalf("last-n: %q", last)
	}
	if h.Scrollback("missing", 5) != nil {
		t.Fatal("unknown session has no scrollback")
	}
	h.OnClose("a", 9)
	if h.Scrollback("a", 0) != nil {
		t.Fatal("close must free the scrollback")
	}
}

// Regressao do defeito 2 do myTERM: cada gravacao deve conter o historico COMPLETO e ele deve voltar na proxima partida.
func TestHistoryPersistsFullSnapshotAndReloads(t *testing.T) {
	store := &memHistory{}
	h := application.NewHistoryService(application.HistoryConfig{FlushDelay: 10 * time.Millisecond}, store)
	h.OnOpen("a", 1)
	typeLine(h, "a", "first cmd", 10)
	if !waitFor(time.Second, func() bool { r, _ := store.snapshot(); return len(r) == 1 }) {
		t.Fatal("first flush did not happen")
	}
	typeLine(h, "a", "second cmd", 20)
	if !waitFor(time.Second, func() bool { r, _ := store.snapshot(); return len(r) == 2 }) {
		t.Fatalf("second save must contain BOTH commands, got %+v", store.recs)
	}
	h.Close()

	h2 := application.NewHistoryService(application.HistoryConfig{}, store)
	defer h2.Close()
	got := h2.Search("", 10)
	if len(got) != 2 {
		t.Fatalf("history must reload on startup, got %+v", got)
	}
	h2.OnOpen("b", 100)
	typeLine(h2, "b", "third cmd", 200)
	if ids := map[string]bool{}; true {
		for _, r := range h2.Search("", 10) {
			if ids[r.ID] {
				t.Fatalf("id collision after reload: %s", r.ID)
			}
			ids[r.ID] = true
		}
	}
}

func TestHistoryCloseFlushesPending(t *testing.T) {
	store := &memHistory{}
	h := application.NewHistoryService(application.HistoryConfig{FlushDelay: time.Hour}, store)
	h.OnOpen("a", 1)
	typeLine(h, "a", "only cmd", 5)
	h.Search("", 1) // garante que o actor processou
	h.Close()
	if r, _ := store.snapshot(); len(r) != 1 {
		t.Fatalf("Close must flush pending writes, got %+v", r)
	}
}

func TestHistoryCompactsOldestWhenOverLimit(t *testing.T) {
	h := newHistory(t, &memHistory{}, application.HistoryConfig{MaxCommands: 10})
	h.OnOpen("a", 1)
	for i := 0; i < 25; i++ {
		typeLine(h, "a", "cmd number "+string(rune('a'+i)), int64(100+i))
	}
	got := h.Search("", 100)
	if len(got) > 10 {
		t.Fatalf("history must be capped, got %d", len(got))
	}
	for _, r := range got {
		if r.ExecutedMs < 100+10 {
			t.Fatalf("oldest entries must be evicted first, kept %+v", r)
		}
	}
	if h.Stats().IndexedCommands != len(got) {
		t.Fatal("index must match records after compaction")
	}
}

func TestHistoryClearAndStats(t *testing.T) {
	store := &memHistory{}
	h := newHistory(t, store, application.HistoryConfig{})
	h.OnOpen("a", 1)
	typeLine(h, "a", "ls", 5)
	if st := h.Stats(); st.IndexedCommands != 1 || st.ScrollbackBuffers != 1 || st.ForensicLength < 2 {
		t.Fatalf("stats: %+v", st)
	}
	h.Clear(50)
	if len(h.Search("", 5)) != 0 || len(h.Autocomplete("l", 5)) != 0 {
		t.Fatal("clear must empty records and indexes")
	}
	if r, _ := store.snapshot(); len(r) != 0 {
		t.Fatal("clear must persist the empty history")
	}
	if !h.Stats().ForensicValid {
		t.Fatal("chain stays valid after clear")
	}
}

func TestHistoryToleratesLoadErrorAndBlankRecords(t *testing.T) {
	store := &memHistory{recs: []domain.CommandRecord{{ID: "cmd-7", Command: "ok", ExecCount: 1}, {ID: "cmd-8", Command: "  "}, {ID: "cmd-9", Command: "ok"}}}
	h := newHistory(t, store, application.HistoryConfig{})
	if got := h.Search("", 10); len(got) != 1 {
		t.Fatalf("blank and duplicate records must be skipped: %+v", got)
	}
	bad := &memHistory{err: errBoom}
	h2 := newHistory(t, bad, application.HistoryConfig{})
	if len(h2.Search("", 5)) != 0 {
		t.Fatal("load failure must start empty")
	}
}
