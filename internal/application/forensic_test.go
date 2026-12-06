package application_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/marcelomatz/matz-core/integrity"

	"loccalterm/internal/application"
)

// memForensic e um HistoryStore que tambem persiste a trilha forense (somente-acrescimo).
type memForensic struct {
	memHistory
	fmu         sync.Mutex
	recs        []integrity.ForensicRecord
	loadErr     error
	quarantined int
	appendErr   error
}

func (m *memForensic) LoadForensic() ([]integrity.ForensicRecord, error) {
	m.fmu.Lock()
	defer m.fmu.Unlock()
	return append([]integrity.ForensicRecord(nil), m.recs...), m.loadErr
}
func (m *memForensic) AppendForensic(r []integrity.ForensicRecord) error {
	m.fmu.Lock()
	defer m.fmu.Unlock()
	if m.appendErr != nil {
		return m.appendErr
	}
	m.recs = append(m.recs, r...)
	return nil
}
func (m *memForensic) QuarantineForensic() error {
	m.fmu.Lock()
	defer m.fmu.Unlock()
	m.quarantined++
	m.recs, m.loadErr = nil, nil
	return nil
}
func (m *memForensic) tamper(i int) {
	m.fmu.Lock()
	m.recs[i].CanonicalPayload = "tampered"
	m.fmu.Unlock()
}

func runSession(t *testing.T, h *application.HistoryService, sid string, cmds ...string) {
	t.Helper()
	h.OnOpen(sid, 1000)
	for _, c := range cmds {
		h.OnInput(sid, c+"\r", 2000)
	}
	h.Flush()
}

func TestForensicChainSurvivesRestart(t *testing.T) {
	st := &memForensic{}
	h := application.NewHistoryService(application.HistoryConfig{FlushDelay: 10 * time.Millisecond}, st)
	runSession(t, h, "s1", "ls", "pwd")
	if !waitFor(time.Second, func() bool { st.fmu.Lock(); defer st.fmu.Unlock(); return len(st.recs) == 3 }) {
		t.Fatalf("session.open + 2 commands must reach disk, got %d", len(st.recs))
	}
	h.Close()

	h2 := application.NewHistoryService(application.HistoryConfig{FlushDelay: 10 * time.Millisecond}, st)
	defer h2.Close()
	s := h2.Stats()
	if s.ForensicState != "ok" || s.ForensicRestored != 3 || s.ForensicLength != 3 || !s.ForensicValid || s.ForensicBrokenAt != -1 {
		t.Fatalf("restored stats: %+v", s)
	}
	runSession(t, h2, "s2", "git status")
	rep := h2.VerifyForensics(5000)
	if !rep.MemoryValid || !rep.DiskValid || !rep.DiskMatchesMemory || rep.MemoryLength != 5 || rep.DiskLength != 5 || rep.FirstInvalid != -1 {
		t.Fatalf("report after restart+append: %+v", rep)
	}
}

func TestForensicTamperedOnStartIsQuarantinedAndRecorded(t *testing.T) {
	st := &memForensic{}
	h := application.NewHistoryService(application.HistoryConfig{FlushDelay: 10 * time.Millisecond}, st)
	runSession(t, h, "s1", "a", "b", "c")
	waitFor(time.Second, func() bool { st.fmu.Lock(); defer st.fmu.Unlock(); return len(st.recs) == 4 })
	h.Close()
	st.tamper(2)

	h2 := application.NewHistoryService(application.HistoryConfig{FlushDelay: 10 * time.Millisecond}, st)
	defer h2.Close()
	s := h2.Stats()
	if s.ForensicState != "broken-on-start" || s.ForensicBrokenAt != 2 || st.quarantined != 1 {
		t.Fatalf("tamper must be reported at the exact link and the file quarantined: %+v q=%d", s, st.quarantined)
	}
	if s.ForensicLength != 1 || s.RecentForensic[0].EventName != "chain.reset" || !s.ForensicValid {
		t.Fatalf("a fresh valid chain must start with the reset marker: %+v", s)
	}
}

func TestForensicUnreadableFileCountsAsBroken(t *testing.T) {
	st := &memForensic{loadErr: errors.New("elo 3 ilegivel")}
	h := application.NewHistoryService(application.HistoryConfig{FlushDelay: 10 * time.Millisecond}, st)
	defer h.Close()
	if s := h.Stats(); s.ForensicState != "broken-on-start" || st.quarantined != 1 {
		t.Fatalf("%+v", s)
	}
}

func TestVerifyForensicsDetectsDiskTamperingAtRuntime(t *testing.T) {
	st := &memForensic{}
	h := application.NewHistoryService(application.HistoryConfig{FlushDelay: 10 * time.Millisecond}, st)
	defer h.Close()
	runSession(t, h, "s1", "x", "y")
	if rep := h.VerifyForensics(1); !rep.DiskMatchesMemory {
		t.Fatalf("clean state must match: %+v", rep)
	}
	st.tamper(1)
	rep := h.VerifyForensics(2)
	if !rep.MemoryValid || rep.DiskValid || rep.DiskMatchesMemory || rep.FirstInvalid != 1 {
		t.Fatalf("memory stays valid but disk tampering must be located: %+v", rep)
	}
}

func TestVerifyForensicsReportsDiskReadError(t *testing.T) {
	st := &memForensic{}
	h := application.NewHistoryService(application.HistoryConfig{FlushDelay: 10 * time.Millisecond}, st)
	defer h.Close()
	runSession(t, h, "s1", "x")
	st.fmu.Lock()
	st.loadErr = errors.New("disco ilegivel")
	st.fmu.Unlock()
	if rep := h.VerifyForensics(1); rep.Error == "" || rep.DiskValid || !rep.DiskAvailable {
		t.Fatalf("%+v", rep)
	}
}

func TestVerifyForensicsWithoutDurableStore(t *testing.T) {
	h := newHistory(t, &memHistory{}, application.HistoryConfig{})
	h.OnOpen("s", 1)
	rep := h.VerifyForensics(1)
	if rep.DiskAvailable || !rep.MemoryValid || rep.MemoryLength != 1 {
		t.Fatalf("memory-only chain: %+v", rep)
	}
	if empty := newHistory(t, &memHistory{}, application.HistoryConfig{}).VerifyForensics(1); !empty.MemoryValid || empty.MemoryLength != 0 {
		t.Fatalf("empty chain must be valid: %+v", empty)
	}
}

func TestForensicAppendFailureRetriesNextFlush(t *testing.T) {
	st := &memForensic{appendErr: errors.New("disco cheio")}
	h := application.NewHistoryService(application.HistoryConfig{FlushDelay: 10 * time.Millisecond}, st)
	defer h.Close()
	runSession(t, h, "s1", "x")
	if h.Stats().ForensicPersisted != 0 {
		t.Fatal("failed append must not advance the persisted counter")
	}
	st.fmu.Lock()
	st.appendErr = nil
	st.fmu.Unlock()
	if rep := h.VerifyForensics(1); !rep.DiskMatchesMemory {
		t.Fatalf("pending links must be written on the next flush: %+v", rep)
	}
}
