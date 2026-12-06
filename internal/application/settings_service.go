package application

import (
	"sync"

	"loccalterm/internal/domain"
)

// SettingsService carrega, valida e persiste as configuracoes, avisando quem se interessa por mudancas.
type SettingsService struct {
	store SettingsStore
	sink  EventSink

	mu       sync.RWMutex
	current  domain.Settings
	loadErr  error
	onChange []func(domain.Settings)
}

// NewSettingsService le as configuracoes; se a leitura falhar usa os padroes (e guarda o erro).
func NewSettingsService(store SettingsStore, sink EventSink) *SettingsService {
	s := &SettingsService{store: store, sink: sink, current: domain.DefaultSettings()}
	if store != nil {
		loaded, err := store.Load()
		if err != nil {
			s.loadErr = err
		} else {
			loaded.Normalize()
			s.current = loaded
		}
	}
	return s
}

// LoadError devolve o erro de leitura inicial (nil se tudo certo).
func (s *SettingsService) LoadError() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.loadErr
}

// Get devolve uma copia das configuracoes atuais.
func (s *SettingsService) Get() domain.Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneSettings(s.current)
}

// Update normaliza, grava e notifica. Se a gravacao falhar, nada muda em memoria.
func (s *SettingsService) Update(next domain.Settings) (domain.Settings, error) {
	next.Normalize()
	if s.store != nil {
		if err := s.store.Save(next); err != nil {
			return s.Get(), NewError(CodeInternal, "nao foi possivel salvar as configuracoes: %v", err)
		}
	}
	s.mu.Lock()
	s.current = cloneSettings(next)
	s.loadErr = nil
	observers := append([]func(domain.Settings){}, s.onChange...)
	out := cloneSettings(s.current)
	s.mu.Unlock()
	for _, fn := range observers {
		fn(out)
	}
	if s.sink != nil {
		s.sink.Emit(EventSettings, out)
	}
	return out, nil
}

// OnChange registra um observador chamado depois de cada Update bem sucedido.
func (s *SettingsService) OnChange(fn func(domain.Settings)) {
	s.mu.Lock()
	s.onChange = append(s.onChange, fn)
	s.mu.Unlock()
}

func cloneSettings(in domain.Settings) domain.Settings {
	in.AI.EnabledModels = append(make([]string, 0, len(in.AI.EnabledModels)), in.AI.EnabledModels...)
	return in
}
