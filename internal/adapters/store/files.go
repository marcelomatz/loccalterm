// Package store persiste configuracoes e historico em JSON com escrita atomica.
package store

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/marcelomatz/matz-core/filestore"
	"github.com/marcelomatz/matz-core/integrity"

	"loccalterm/internal/domain"
)

// Files agrupa os caminhos dos arquivos de dados do app.
type Files struct {
	Dir string
}

// NewFiles garante o diretorio de dados (privado ao usuario).
func NewFiles(dir string) (*Files, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Files{Dir: dir}, nil
}

// Settings devolve o repositorio de configuracoes.
func (f *Files) Settings() *SettingsFile {
	return &SettingsFile{path: filepath.Join(f.Dir, "settings.json")}
}

// History devolve o repositorio de historico.
func (f *Files) History() *HistoryFile {
	return &HistoryFile{path: filepath.Join(f.Dir, "history.json")}
}

// SettingsFile implementa application.SettingsStore.
type SettingsFile struct{ path string }

// Path do arquivo.
func (s *SettingsFile) Path() string { return s.path }

// Load le o arquivo; ausente devolve os padroes. Arquivo corrompido e preservado como .bak.
func (s *SettingsFile) Load() (domain.Settings, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.DefaultSettings(), nil
	}
	if err != nil {
		return domain.DefaultSettings(), err
	}
	// Parte dos padroes para que campos novos ausentes no arquivo antigo mantenham o valor de fabrica.
	out := domain.DefaultSettings()
	out.AI.EnabledModels = nil
	if err := json.Unmarshal(raw, &out); err != nil {
		quarantine(s.path)
		return domain.DefaultSettings(), err
	}
	return out, nil
}

// Save grava de forma atomica.
func (s *SettingsFile) Save(v domain.Settings) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return filestore.WriteFileAtomic(s.path, raw, 0o600)
}

// HistoryFile implementa application.HistoryStore.
type HistoryFile struct{ path string }

// Path do arquivo.
func (h *HistoryFile) Path() string { return h.path }

// Load le o historico; ausente devolve lista vazia.
func (h *HistoryFile) Load() ([]domain.CommandRecord, error) {
	raw, err := os.ReadFile(h.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var recs []domain.CommandRecord
	if err := json.Unmarshal(raw, &recs); err != nil {
		quarantine(h.path)
		return nil, err
	}
	return recs, nil
}

// Save grava o historico completo de forma atomica.
func (h *HistoryFile) Save(recs []domain.CommandRecord) error {
	if recs == nil {
		recs = []domain.CommandRecord{}
	}
	raw, err := json.Marshal(recs)
	if err != nil {
		return err
	}
	return filestore.WriteFileAtomic(h.path, raw, 0o600)
}

func quarantine(path string) {
	_ = os.Rename(path, path+"."+time.Now().Format("20060102-150405")+".bak")
}

// --- Trilha forense (somente-acrescimo) ---------------------------------------------------------------

func (h *HistoryFile) forensicPath() string {
	return filepath.Join(filepath.Dir(h.path), "forensic.jsonl")
}

// ForensicPath do arquivo da trilha.
func (h *HistoryFile) ForensicPath() string { return h.forensicPath() }

// LoadForensic le os elos gravados. Linha ilegivel interrompe a leitura e devolve erro junto com o que foi lido antes.
func (h *HistoryFile) LoadForensic() ([]integrity.ForensicRecord, error) {
	f, err := os.Open(h.forensicPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []integrity.ForensicRecord
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var r integrity.ForensicRecord
		if err := json.Unmarshal(line, &r); err != nil {
			return out, fmt.Errorf("elo %d ilegivel: %w", len(out)+1, err)
		}
		out = append(out, r)
	}
	return out, sc.Err()
}

// AppendForensic acrescenta elos ao fim do arquivo (um JSON por linha) e sincroniza com o disco.
func (h *HistoryFile) AppendForensic(recs []integrity.ForensicRecord) error {
	if len(recs) == 0 {
		return nil
	}
	var buf bytes.Buffer
	for _, r := range recs {
		b, err := json.Marshal(r)
		if err != nil {
			return err
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	f, err := os.OpenFile(h.forensicPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(buf.Bytes()); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// QuarantineForensic preserva o arquivo atual como .bak e recomeca vazio.
func (h *HistoryFile) QuarantineForensic() error {
	if _, err := os.Stat(h.forensicPath()); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return os.Rename(h.forensicPath(), h.forensicPath()+"."+time.Now().Format("20060102-150405")+".bak")
}
