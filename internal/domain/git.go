package domain

import "strings"

// GitStatus e o estado de um caminho no `git status --short`.
type GitStatus string

const (
	GitModified  GitStatus = "modified"
	GitAdded     GitStatus = "added"
	GitDeleted   GitStatus = "deleted"
	GitUntracked GitStatus = "untracked"
	GitRenamed   GitStatus = "renamed"
	GitConflict  GitStatus = "conflict"
)

// GitChange e uma linha do status, com o caminho relativo ao diretorio consultado.
type GitChange struct {
	Status GitStatus `json:"status"`
	Path   string    `json:"path"`
}

// ParseGitStatusCode interpreta o codigo XY de duas colunas.
func ParseGitStatusCode(code string) (GitStatus, bool) {
	for len(code) < 2 {
		code += " "
	}
	switch {
	case code == "??":
		return GitUntracked, true
	case strings.Contains(code, "U") || code == "AA" || code == "DD":
		return GitConflict, true
	case strings.Contains(code, "R"):
		return GitRenamed, true
	case strings.Contains(code, "D"):
		return GitDeleted, true
	case strings.Contains(code, "A"):
		return GitAdded, true
	case strings.Contains(code, "M"):
		return GitModified, true
	}
	return "", false
}

// ParseGitStatusLine interpreta uma linha de `git status --short`.
func ParseGitStatusLine(line string) (GitChange, bool) {
	line = strings.TrimRight(line, "\r\n")
	if len(line) < 4 {
		return GitChange{}, false
	}
	status, ok := ParseGitStatusCode(line[:2])
	if !ok {
		return GitChange{}, false
	}
	path := strings.TrimSpace(line[3:])
	if i := strings.Index(path, " -> "); i >= 0 {
		path = path[i+4:]
	}
	if len(path) >= 2 && path[0] == '"' && path[len(path)-1] == '"' {
		path = path[1 : len(path)-1]
	}
	return GitChange{Status: status, Path: path}, true
}

// TopLevelStatus resolve o status de uma entrada direta do diretorio: o do proprio caminho ou, para pastas,
// o de maior prioridade entre os arquivos dentro dela.
func TopLevelStatus(name string, changes []GitChange) (GitStatus, bool) {
	rank := map[GitStatus]int{GitConflict: 6, GitDeleted: 5, GitModified: 4, GitRenamed: 3, GitAdded: 2, GitUntracked: 1}
	var best GitStatus
	for _, c := range changes {
		p := strings.TrimSuffix(strings.ReplaceAll(c.Path, "\\", "/"), "/")
		if p == name || strings.HasPrefix(p, name+"/") {
			if best == "" || rank[c.Status] > rank[best] {
				best = c.Status
			}
		}
	}
	return best, best != ""
}
