package application

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/marcelomatz/matz-core/ds"
	"github.com/marcelomatz/matz-core/flow"
	"github.com/marcelomatz/matz-core/integrity"
	"github.com/marcelomatz/matz-core/text"

	"loccalterm/internal/domain"
)

const (
	maxScrollbackLineLen = 2000
	outputTailLen        = 160
	// Semente da cadeia forense: mantida com o nome antigo para que cadeias existentes continuem verificaveis.
	forensicGenesis = "LOCALTERM_FORENSIC_GENESIS_2026"
)

// HistoryConfig ajusta o servico de historico.
type HistoryConfig struct {
	ScrollbackLines int           // linhas por sessao (RingBuffer)
	MaxCommands     int           // maximo de comandos unicos guardados
	FlushDelay      time.Duration // debounce da persistencia
	MailboxSize     int
}

func (c *HistoryConfig) defaults() {
	if c.ScrollbackLines <= 0 {
		c.ScrollbackLines = 1000
	}
	if c.MaxCommands <= 0 {
		c.MaxCommands = 5000
	}
	if c.FlushDelay <= 0 {
		c.FlushDelay = 1500 * time.Millisecond
	}
	if c.MailboxSize <= 0 {
		c.MailboxSize = 512
	}
}

type histKind uint8

const (
	hOpen histKind = iota
	hOutput
	hInput
	hClose
	hExit
)

type histMsg struct {
	kind  histKind
	sid   string
	data  string
	code  int
	nowMs int64
}

type sessionBuf struct {
	scroll  *ds.RingBuffer[string]
	partial string
	tail    string
	recon   domain.LineReconstructor
}

type histState struct {
	sessions map[string]*sessionBuf
	records  []domain.CommandRecord
	byCmd    map[string]int // comando -> indice em records
	bm25     *text.BM25Index
	radix    *text.RadixTree[string]
	forensic *integrity.ForensicChain
	seq      uint64

	// trilha forense duravel
	persisted     int    // registros ja gravados no disco
	forensicState string // new | ok | broken-on-start
	brokenAt      int    // indice (base 0) do primeiro registro invalido na partida; -1 se nenhum
	restored      int    // registros recuperados do disco
}

// HistoryService mantem scrollback por sessao e o historico de comandos pesquisavel.
// Todo o estado pertence a um unico Actor (CSP): sem mutex compartilhado sobre os dados.
type HistoryService struct {
	cfg       HistoryConfig
	store     HistoryStore
	actor     *flow.Actor[histState, histMsg]
	coalescer *flow.WriteBehindCoalescer
	fstore    ForensicStore
	persistMu sync.Mutex

	timerMu sync.Mutex
	timer   *time.Timer
	closed  bool
}

// NewHistoryService cria o servico e carrega o historico salvo (falha de leitura nao impede a partida).
func NewHistoryService(cfg HistoryConfig, store HistoryStore) *HistoryService {
	cfg.defaults()
	h := &HistoryService{cfg: cfg, store: store}
	h.coalescer = flow.NewWriteBehindCoalescer(func([]flow.CoalescedItem) { h.persist() })

	state := histState{
		sessions: make(map[string]*sessionBuf),
		byCmd:    make(map[string]int),
		bm25:     text.NewBM25Index(1.2, 0.75),
		radix:    text.NewRadixTree[string](),
		forensic: integrity.NewForensicChain(forensicGenesis),
		brokenAt: -1, forensicState: "new",
	}
	if fs, ok := store.(ForensicStore); ok {
		h.fstore = fs
		h.restoreForensic(&state, fs)
	}
	if store != nil {
		if recs, err := store.Load(); err == nil {
			state.load(recs)
		}
	}
	h.actor = flow.NewActor(state, cfg.MailboxSize, h.reduce)
	return h
}

// restoreForensic recarrega a cadeia do disco. Cadeia adulterada ou truncada nao e aceita: o arquivo vai para
// quarentena, uma cadeia nova comeca e o primeiro elo registra a quebra.
func (h *HistoryService) restoreForensic(s *histState, fs ForensicStore) {
	recs, loadErr := fs.LoadForensic()
	chain, err := integrity.RestoreForensicChain(forensicGenesis, recs)
	if loadErr == nil && err == nil {
		s.forensic = chain
		s.persisted = len(recs)
		s.restored = len(recs)
		if len(recs) > 0 {
			s.forensicState = "ok"
		}
		return
	}
	bad := integrity.FirstInvalidForensicRecord(forensicGenesis, recs)
	if bad < 0 {
		bad = len(recs) // arquivo truncado ou ilegivel depois do ultimo registro valido
	}
	s.forensicState, s.brokenAt = "broken-on-start", bad
	_ = fs.QuarantineForensic()
	s.forensic = integrity.NewForensicChain(forensicGenesis)
	s.forensic.Append(time.Now().UnixMicro(), "forensic", "loccalterm", "chain.reset", fmt.Sprintf("broken_at=%d previous_length=%d", bad, len(recs)))
}

func (s *histState) load(recs []domain.CommandRecord) {
	for _, r := range recs {
		if strings.TrimSpace(r.Command) == "" {
			continue
		}
		if _, dup := s.byCmd[r.Command]; dup {
			continue
		}
		if n, err := strconv.ParseUint(strings.TrimPrefix(r.ID, "cmd-"), 10, 64); err == nil && n > s.seq {
			s.seq = n
		}
		s.index(r)
	}
}

func (s *histState) index(r domain.CommandRecord) {
	s.byCmd[r.Command] = len(s.records)
	s.records = append(s.records, r)
	s.bm25.Upsert(r.ID, r.Command)
	s.radix.Insert(strings.ToLower(r.Command), r.Command)
}

// compact remove os registros menos recentes quando o limite e excedido (10% por vez).
func (s *histState) compact(max int) {
	if len(s.records) <= max {
		return
	}
	order := make([]int, len(s.records))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool { return s.records[order[a]].ExecutedMs < s.records[order[b]].ExecutedMs })
	drop := len(s.records) - max + max/10
	if drop > len(order) {
		drop = len(order)
	}
	gone := make(map[int]bool, drop)
	for _, idx := range order[:drop] {
		gone[idx] = true
		r := s.records[idx]
		s.bm25.Remove(r.ID)
		s.radix.Delete(strings.ToLower(r.Command))
		delete(s.byCmd, r.Command)
	}
	kept := make([]domain.CommandRecord, 0, len(s.records)-drop)
	for i, r := range s.records {
		if !gone[i] {
			s.byCmd[r.Command] = len(kept)
			kept = append(kept, r)
		}
	}
	s.records = kept
}

func (h *HistoryService) reduce(s *histState, m histMsg) {
	before := s.forensic.Sequence()
	h.reduceInner(s, m)
	if s.forensic.Sequence() != before {
		h.markDirty()
	}
}

func (h *HistoryService) markDirty() {
	h.coalescer.MarkDirty("history", map[string]any{"dirty": true})
	h.scheduleFlush()
}

func (h *HistoryService) reduceInner(s *histState, m histMsg) {
	switch m.kind {
	case hOpen:
		if _, ok := s.sessions[m.sid]; !ok {
			s.sessions[m.sid] = &sessionBuf{scroll: ds.NewRingBuffer[string](h.cfg.ScrollbackLines)}
		}
		s.forensic.Append(m.nowMs*1000, "pty.session", "loccalterm", "session.open", m.sid)

	case hOutput:
		b := s.sessions[m.sid]
		if b == nil {
			b = &sessionBuf{scroll: ds.NewRingBuffer[string](h.cfg.ScrollbackLines)}
			s.sessions[m.sid] = b
		}
		clean := domain.StripANSI(m.data)
		b.tail = lastN(b.tail+clean, outputTailLen)
		pushLines(b, clean)

	case hInput:
		b := s.sessions[m.sid]
		if b == nil {
			return
		}
		if !b.recon.Secret() && domain.LooksLikeSecretPrompt(b.tail) {
			b.recon.SetSecret(true)
		}
		for _, sub := range b.recon.Feed(m.data) {
			if sub.Secret {
				b.tail = "" // o pedido de segredo foi consumido; nao pode disparar de novo
				s.forensic.Append(m.nowMs*1000, "pty.command", m.sid, "command.secret", "")
				continue
			}
			h.record(s, m.sid, sub.Command, m.nowMs)
		}

	case hExit:
		s.forensic.Append(m.nowMs*1000, "pty.session", "loccalterm", "session.exit", m.sid+" code="+strconv.Itoa(m.code))

	case hClose:
		delete(s.sessions, m.sid)
		s.forensic.Append(m.nowMs*1000, "pty.session", "loccalterm", "session.close", m.sid)
	}
}

func (h *HistoryService) record(s *histState, sid, cmd string, nowMs int64) {
	safe := domain.RedactSecrets(cmd, ShannonPerChar)
	if pos, ok := s.byCmd[safe]; ok {
		s.records[pos].ExecutedMs = nowMs
		s.records[pos].ExecCount++
		s.records[pos].SessionID = sid
	} else {
		s.seq++
		s.index(domain.CommandRecord{ID: fmt.Sprintf("cmd-%d", s.seq), SessionID: sid, Command: safe, ExecutedMs: nowMs, ExecCount: 1})
		s.compact(h.cfg.MaxCommands)
	}
	s.forensic.Append(nowMs*1000, "pty.command", sid, "command.exec", safe)
	h.coalescer.MarkDirty("history", map[string]any{"dirty": true})
	h.scheduleFlush()
}

func pushLines(b *sessionBuf, clean string) {
	clean = b.partial + strings.ReplaceAll(clean, "\r\n", "\n")
	parts := strings.Split(clean, "\n")
	b.partial = parts[len(parts)-1]
	if len(b.partial) > maxScrollbackLineLen {
		b.partial = b.partial[len(b.partial)-maxScrollbackLineLen:]
	}
	for _, line := range parts[:len(parts)-1] {
		if i := strings.LastIndexByte(line, '\r'); i >= 0 { // barras de progresso reescrevem a linha
			line = line[i+1:]
		}
		line = strings.TrimRight(line, " \t")
		if line == "" {
			continue
		}
		if len(line) > maxScrollbackLineLen {
			line = line[:maxScrollbackLineLen]
		}
		b.scroll.Push(line)
	}
}

func lastN(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

// scheduleFlush agenda a gravacao (debounce): varias mutacoes seguidas geram uma unica escrita.
func (h *HistoryService) scheduleFlush() {
	h.timerMu.Lock()
	defer h.timerMu.Unlock()
	if h.closed || h.timer != nil {
		return
	}
	h.timer = time.AfterFunc(h.cfg.FlushDelay, func() {
		h.timerMu.Lock()
		h.timer = nil
		closed := h.closed
		h.timerMu.Unlock()
		if !closed {
			h.coalescer.Flush()
		}
	})
}

// persist grava o estado COMPLETO do historico (nao apenas o lote sujo, corrigindo a perda do myTERM) e acrescenta
// ao arquivo forense os elos novos desde a ultima gravacao.
func (h *HistoryService) persist() {
	if h.store == nil {
		return
	}
	h.persistMu.Lock()
	defer h.persistMu.Unlock()
	type snap struct {
		recs      []domain.CommandRecord
		forensic  []integrity.ForensicRecord
		persisted int
	}
	sn, err := flow.AskActor(context.Background(), h.actor, func(s *histState) snap {
		all := s.forensic.Records()
		return snap{recs: append([]domain.CommandRecord(nil), s.records...), forensic: all[s.persisted:], persisted: len(all)}
	})
	if err != nil {
		return
	}
	_ = h.store.Save(sn.recs)
	if h.fstore != nil && len(sn.forensic) > 0 {
		if h.fstore.AppendForensic(sn.forensic) == nil {
			_, _ = flow.AskActor(context.Background(), h.actor, func(s *histState) struct{} {
				s.persisted = sn.persisted
				return struct{}{}
			})
		}
	}
}

// Flush grava imediatamente se houver alteracoes pendentes.
func (h *HistoryService) Flush() int { return h.coalescer.Flush() }

// Close grava o que estiver pendente e encerra o actor.
func (h *HistoryService) Close() {
	h.timerMu.Lock()
	if h.timer != nil {
		h.timer.Stop()
		h.timer = nil
	}
	h.closed = true
	h.timerMu.Unlock()
	h.coalescer.Flush()
	h.actor.Close()
}

// OnOpen, OnOutput, OnInput, OnExit e OnClose alimentam o estado. Output nunca bloqueia (TrySend).
func (h *HistoryService) OnOpen(sid string, nowMs int64) {
	_ = h.actor.Send(context.Background(), histMsg{kind: hOpen, sid: sid, nowMs: nowMs})
}

func (h *HistoryService) OnOutput(sid, chunk string, nowMs int64) {
	_ = h.actor.TrySend(histMsg{kind: hOutput, sid: sid, data: chunk, nowMs: nowMs})
}

func (h *HistoryService) OnInput(sid, data string, nowMs int64) {
	_ = h.actor.Send(context.Background(), histMsg{kind: hInput, sid: sid, data: data, nowMs: nowMs})
}

func (h *HistoryService) OnExit(sid string, code int, nowMs int64) {
	_ = h.actor.Send(context.Background(), histMsg{kind: hExit, sid: sid, code: code, nowMs: nowMs})
}

func (h *HistoryService) OnClose(sid string, nowMs int64) {
	_ = h.actor.Send(context.Background(), histMsg{kind: hClose, sid: sid, nowMs: nowMs})
}

// Scrollback devolve as ultimas `lines` linhas (sem ANSI) da sessao; lines <= 0 devolve todas.
func (h *HistoryService) Scrollback(sid string, lines int) []string {
	out, err := flow.AskActor(context.Background(), h.actor, func(s *histState) []string {
		b := s.sessions[sid]
		if b == nil {
			return nil
		}
		all := b.scroll.ToSlice()
		if lines > 0 && len(all) > lines {
			all = all[len(all)-lines:]
		}
		return all
	})
	if err != nil {
		return nil
	}
	return out
}

// Autocomplete sugere comandos anteriores por prefixo em O(|prefixo|) via RadixTree.
func (h *HistoryService) Autocomplete(prefix string, limit int) []string {
	if limit <= 0 {
		limit = 10
	}
	prefix = strings.ToLower(strings.TrimSpace(prefix))
	out, err := flow.AskActor(context.Background(), h.actor, func(s *histState) []string {
		matches := s.radix.PrefixSearch(prefix, limit)
		res := make([]string, 0, len(matches))
		for _, m := range matches {
			res = append(res, m.Value)
		}
		return res
	})
	if err != nil {
		return nil
	}
	return out
}

// Search combina BM25 (multi-termo) com FuzzyRank; consulta vazia devolve os mais recentes.
func (h *HistoryService) Search(query string, limit int) []domain.CommandRecord {
	if limit <= 0 {
		limit = 20
	}
	q := strings.TrimSpace(query)
	out, err := flow.AskActor(context.Background(), h.actor, func(s *histState) []domain.CommandRecord {
		if q == "" {
			recent := append([]domain.CommandRecord(nil), s.records...)
			sort.SliceStable(recent, func(a, b int) bool { return recent[a].ExecutedMs > recent[b].ExecutedMs })
			if len(recent) > limit {
				recent = recent[:limit]
			}
			return recent
		}
		byID := make(map[string]domain.CommandRecord, len(s.records))
		for _, r := range s.records {
			byID[r.ID] = r
		}
		seen := make(map[string]bool)
		var res []domain.CommandRecord
		for _, hit := range s.bm25.Search(q, limit) {
			if r, ok := byID[hit.DocID]; ok && !seen[r.ID] {
				seen[r.ID] = true
				res = append(res, r)
			}
		}
		if len(res) < limit {
			for _, ranked := range text.FuzzyRank(q, s.records, func(r domain.CommandRecord) string { return r.Command }, limit) {
				if !seen[ranked.Item.ID] {
					seen[ranked.Item.ID] = true
					res = append(res, ranked.Item)
					if len(res) >= limit {
						break
					}
				}
			}
		}
		return res
	})
	if err != nil {
		return nil
	}
	return out
}

// Clear apaga todo o historico (acao do usuario) e registra o fato na cadeia forense.
func (h *HistoryService) Clear(nowMs int64) {
	_, _ = flow.AskActor(context.Background(), h.actor, func(s *histState) struct{} {
		for _, r := range s.records {
			s.bm25.Remove(r.ID)
			s.radix.Delete(strings.ToLower(r.Command))
		}
		s.records = nil
		s.byCmd = make(map[string]int)
		s.forensic.Append(nowMs*1000, "pty.command", "user", "history.clear", "")
		return struct{}{}
	})
	h.coalescer.MarkDirty("history", map[string]any{"dirty": true})
	h.Flush()
}

// ForensicEntry e um registro da cadeia de auditoria para a interface.
type ForensicEntry = integrity.ForensicRecord

// HistoryStats e o retrato real do servico (sem dados inventados).
type HistoryStats struct {
	ScrollbackBuffers int
	IndexedCommands   int
	PendingWrites     int
	ForensicLength    int
	ForensicRestored  int    // elos recuperados do disco na partida
	ForensicPersisted int    // elos ja gravados
	ForensicState     string // new | ok | broken-on-start
	ForensicBrokenAt  int    // primeiro elo invalido encontrado na partida (-1 = nenhum)
	ForensicValid     bool
	ForensicHead      string
	RecentForensic    []ForensicEntry
}

// Stats le as metricas dentro do actor.
func (h *HistoryService) Stats() HistoryStats {
	st, err := flow.AskActor(context.Background(), h.actor, func(s *histState) HistoryStats {
		recs := s.forensic.Records()
		start := 0
		if len(recs) > 10 {
			start = len(recs) - 10
		}
		return HistoryStats{
			ScrollbackBuffers: len(s.sessions),
			IndexedCommands:   s.bm25.DocCount(),
			ForensicLength:    int(s.forensic.Sequence()),
			ForensicRestored:  s.restored,
			ForensicPersisted: s.persisted,
			ForensicState:     s.forensicState,
			ForensicBrokenAt:  s.brokenAt,
			ForensicValid:     s.forensic.Verify(),
			ForensicHead:      s.forensic.LastHash(),
			RecentForensic:    recs[start:],
		}
	})
	if err != nil {
		return HistoryStats{}
	}
	st.PendingWrites = h.coalescer.PendingCount()
	return st
}

// ForensicReport e o resultado de uma verificacao sob demanda da cadeia, na memoria e no disco.
type ForensicReport struct {
	VerifiedMs        int64  `json:"verifiedMs"`
	MemoryValid       bool   `json:"memoryValid"`
	MemoryLength      int    `json:"memoryLength"`
	MemoryHead        string `json:"memoryHead"`
	DiskAvailable     bool   `json:"diskAvailable"`
	DiskValid         bool   `json:"diskValid"`
	DiskLength        int    `json:"diskLength"`
	DiskHead          string `json:"diskHead"`
	DiskMatchesMemory bool   `json:"diskMatchesMemory"`
	FirstInvalid      int    `json:"firstInvalid"` // indice (base 0) do primeiro elo invalido no disco; -1 se nenhum
	Error             string `json:"error,omitempty"`
}

// VerifyForensics regrava o que estiver pendente, recalcula a cadeia da memoria e relê o arquivo do disco para
// recalcula-la do zero. So declara "confere" se as duas estiverem validas e terminarem no mesmo hash.
func (h *HistoryService) VerifyForensics(nowMs int64) ForensicReport {
	rep := ForensicReport{VerifiedMs: nowMs, FirstInvalid: -1}
	h.Flush()
	h.persist() // garante o descarregamento mesmo sem alteracao marcada
	mem, err := flow.AskActor(context.Background(), h.actor, func(s *histState) []integrity.ForensicRecord { return s.forensic.Records() })
	if err != nil {
		rep.Error = err.Error()
		return rep
	}
	rep.MemoryLength = len(mem)
	rep.MemoryValid = len(mem) == 0 || integrity.VerifyForensicSnapshot(forensicGenesis, mem, headOf(mem))
	rep.MemoryHead = headOf(mem)
	if h.fstore == nil {
		return rep
	}
	rep.DiskAvailable = true
	disk, derr := h.fstore.LoadForensic()
	rep.DiskLength, rep.DiskHead = len(disk), headOf(disk)
	if derr != nil {
		rep.Error = derr.Error()
		rep.FirstInvalid = len(disk)
		return rep
	}
	rep.FirstInvalid = integrity.FirstInvalidForensicRecord(forensicGenesis, disk)
	rep.DiskValid = rep.FirstInvalid < 0
	rep.DiskMatchesMemory = rep.MemoryValid && rep.DiskValid && rep.DiskHead == rep.MemoryHead && rep.DiskLength == rep.MemoryLength
	return rep
}

func headOf(recs []integrity.ForensicRecord) string {
	if len(recs) == 0 {
		return ""
	}
	return recs[len(recs)-1].CurrentHash
}
