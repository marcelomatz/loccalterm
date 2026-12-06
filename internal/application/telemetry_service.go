package application

import "loccalterm/internal/domain"

// Telemetry e o retrato real do runtime (Regra 10: nada inventado).
type Telemetry struct {
	ActiveSessions    int             `json:"activeSessions"`
	ScrollbackBuffers int             `json:"scrollbackBuffers"`
	IndexedCommands   int             `json:"indexedCommands"`
	PendingWrites     int             `json:"pendingWrites"`
	AIEnabled         bool            `json:"aiEnabled"`
	AICircuit         string          `json:"aiCircuit"`
	AIInFlight        int             `json:"aiInFlight"`
	ForensicLength    int             `json:"forensicLength"`
	ForensicRestored  int             `json:"forensicRestored"`
	ForensicPersisted int             `json:"forensicPersisted"`
	ForensicState     string          `json:"forensicState"`
	ForensicBrokenAt  int             `json:"forensicBrokenAt"`
	ForensicValid     bool            `json:"forensicValid"`
	ForensicHead      string          `json:"forensicHead"`
	RecentForensic    []ForensicEntry `json:"recentForensic"`
}

// TelemetryService agrega metricas dos servicos.
type TelemetryService struct {
	sessions *SessionService
	hist     *HistoryService
	ai       *AIService
	settings func() domain.Settings
}

// NewTelemetryService cria o agregador.
func NewTelemetryService(sessions *SessionService, hist *HistoryService, ai *AIService, settings func() domain.Settings) *TelemetryService {
	return &TelemetryService{sessions: sessions, hist: hist, ai: ai, settings: settings}
}

// VerifyForensics recalcula a cadeia de auditoria na memoria e no disco.
func (t *TelemetryService) VerifyForensics(nowMs int64) ForensicReport {
	return t.hist.VerifyForensics(nowMs)
}

// Snapshot le o estado atual.
func (t *TelemetryService) Snapshot() Telemetry {
	st := t.hist.Stats()
	return Telemetry{
		ActiveSessions:    t.sessions.Count(),
		ScrollbackBuffers: st.ScrollbackBuffers,
		IndexedCommands:   st.IndexedCommands,
		PendingWrites:     st.PendingWrites,
		AIEnabled:         t.settings().AI.Enabled,
		AICircuit:         t.ai.CircuitState(),
		AIInFlight:        t.ai.InFlight(),
		ForensicLength:    st.ForensicLength,
		ForensicRestored:  st.ForensicRestored,
		ForensicPersisted: st.ForensicPersisted,
		ForensicState:     st.ForensicState,
		ForensicBrokenAt:  st.ForensicBrokenAt,
		ForensicValid:     st.ForensicValid,
		ForensicHead:      st.ForensicHead,
		RecentForensic:    st.RecentForensic,
	}
}
