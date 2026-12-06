package application

import (
	"context"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/marcelomatz/matz-core/ds"

	"loccalterm/internal/domain"
)

const (
	gitTimeout       = 2 * time.Second
	inspectCacheSize = 32
	inspectCacheTTL  = 3000 // ms
	maxGitChanges    = 200
)

// WorkspaceEntry e uma entrada do explorer com o status do git ja resolvido.
type WorkspaceEntry struct {
	Name      string           `json:"name"`
	Path      string           `json:"path"`
	IsDir     bool             `json:"isDir"`
	SizeBytes int64            `json:"sizeBytes"`
	GitStatus domain.GitStatus `json:"gitStatus,omitempty"`
}

// Inspection descreve um diretorio: conteudo e estado do git (nada e inventado: vem do disco e do git).
type Inspection struct {
	Cwd         string             `json:"cwd"`
	Parent      string             `json:"parent"`
	IsGitRepo   bool               `json:"isGitRepo"`
	GitBranch   string             `json:"gitBranch"`
	GitChanges  []domain.GitChange `json:"gitChanges"`
	ChangeCount int                `json:"changeCount"`
	Entries     []WorkspaceEntry   `json:"entries"`
}

// WorkspaceService alimenta o explorer com cache LRU curto, timeout no git e filtros de ruido.
type WorkspaceService struct {
	fs    FileSystem
	run   CommandRunner
	clock Clock
	cache *ds.LRUCache[string, Inspection]
}

// NewWorkspaceService cria o servico.
func NewWorkspaceService(fs FileSystem, run CommandRunner, clock Clock) *WorkspaceService {
	return &WorkspaceService{fs: fs, run: run, clock: clock, cache: ds.NewLRUCache[string, Inspection](inspectCacheSize)}
}

// Inspect le o diretorio. `force` ignora o cache.
func (w *WorkspaceService) Inspect(ctx context.Context, dir string, force bool) (Inspection, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" || dir == "~" {
		dir = w.fs.Home()
	} else if strings.HasPrefix(dir, "~/") || strings.HasPrefix(dir, `~\`) {
		dir = filepath.Join(w.fs.Home(), dir[2:])
	}
	dir = filepath.Clean(dir)
	now := w.clock.NowMs()
	if !force {
		if cached, ok := w.cache.Get(dir, now); ok {
			return cached, nil
		}
	}

	raw, err := w.fs.ReadDir(dir)
	if err != nil {
		return Inspection{}, NewError(CodeInvalidRequest, "nao foi possivel ler %s: %v", dir, err)
	}

	insp := Inspection{Cwd: dir, Parent: filepath.Dir(dir), GitChanges: []domain.GitChange{}}
	if insp.Parent == dir {
		insp.Parent = ""
	}

	gctx, cancel := context.WithTimeout(ctx, gitTimeout)
	defer cancel()
	if out, err := w.run.Run(gctx, dir, "git", "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		if branch := strings.TrimSpace(string(out)); branch != "" {
			insp.IsGitRepo = true
			insp.GitBranch = branch
		}
	}
	if insp.IsGitRepo {
		if out, err := w.run.Run(gctx, dir, "git", "status", "--short"); err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				if ch, ok := domain.ParseGitStatusLine(line); ok {
					insp.ChangeCount++
					if len(insp.GitChanges) < maxGitChanges {
						insp.GitChanges = append(insp.GitChanges, ch)
					}
				}
			}
		}
	}

	insp.Entries = make([]WorkspaceEntry, 0, len(raw))
	for _, e := range raw {
		if strings.HasPrefix(e.Name, ".") || e.Name == "node_modules" {
			continue
		}
		entry := WorkspaceEntry{Name: e.Name, Path: filepath.Join(dir, e.Name), IsDir: e.IsDir, SizeBytes: e.SizeBytes}
		if st, ok := domain.TopLevelStatus(e.Name, insp.GitChanges); ok {
			entry.GitStatus = st
		}
		insp.Entries = append(insp.Entries, entry)
	}
	sort.SliceStable(insp.Entries, func(a, b int) bool {
		x, y := insp.Entries[a], insp.Entries[b]
		if x.IsDir != y.IsDir {
			return x.IsDir
		}
		return strings.ToLower(x.Name) < strings.ToLower(y.Name)
	})

	w.cache.Put(dir, insp, inspectCacheTTL, now)
	return insp, nil
}

// Invalidate descarta o cache de um diretorio (ex.: depois de um comando que altera o repositorio).
func (w *WorkspaceService) Invalidate(dir string) { w.cache.Invalidate(filepath.Clean(dir)) }
