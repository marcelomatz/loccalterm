package domain_test

import (
	"testing"

	"loccalterm/internal/domain"
)

func TestParseGitStatusCode(t *testing.T) {
	cases := map[string]domain.GitStatus{
		"??": domain.GitUntracked, "UU": domain.GitConflict, "AA": domain.GitConflict, "DD": domain.GitConflict,
		"R ": domain.GitRenamed, " D": domain.GitDeleted, "A ": domain.GitAdded, " M": domain.GitModified, "M": domain.GitModified,
	}
	for code, want := range cases {
		if got, ok := domain.ParseGitStatusCode(code); !ok || got != want {
			t.Errorf("%q: %v %v", code, got, ok)
		}
	}
	if _, ok := domain.ParseGitStatusCode("  "); ok {
		t.Fatal("blank code is not a change")
	}
}

func TestParseGitStatusLine(t *testing.T) {
	c, ok := domain.ParseGitStatusLine("R  old.txt -> new.txt\r\n")
	if !ok || c.Status != domain.GitRenamed || c.Path != "new.txt" {
		t.Fatalf("rename: %+v", c)
	}
	c, _ = domain.ParseGitStatusLine(`?? "with space.txt"`)
	if c.Path != "with space.txt" {
		t.Fatalf("quoted: %+v", c)
	}
	for _, bad := range []string{"", "M a", "   x.txt"} {
		if _, ok := domain.ParseGitStatusLine(bad); ok {
			t.Errorf("%q must be rejected", bad)
		}
	}
}

func TestTopLevelStatusPriority(t *testing.T) {
	ch := []domain.GitChange{
		{Status: domain.GitUntracked, Path: "src/a.go"},
		{Status: domain.GitModified, Path: "src/b.go"},
		{Status: domain.GitAdded, Path: "srcx/c.go"},
		{Status: domain.GitDeleted, Path: `win\d.txt`},
	}
	if s, ok := domain.TopLevelStatus("src", ch); !ok || s != domain.GitModified {
		t.Fatalf("folder takes highest priority: %v %v", s, ok)
	}
	if s, _ := domain.TopLevelStatus("srcx", ch); s != domain.GitAdded {
		t.Fatal("prefix must match whole segment only")
	}
	if s, ok := domain.TopLevelStatus("win", ch); !ok || s != domain.GitDeleted {
		t.Fatal("backslash paths")
	}
	if _, ok := domain.TopLevelStatus("none", ch); ok {
		t.Fatal("no match")
	}
}
