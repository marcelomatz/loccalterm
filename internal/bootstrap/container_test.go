package bootstrap_test

import (
	"path/filepath"
	"testing"

	"loccalterm/internal/bootstrap"
)

func TestBuildWiresAndShutsDown(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "lt")
	c, err := bootstrap.Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c.Settings.Get().AI.Enabled {
		t.Fatal("AI must start disabled")
	}
	var got []string
	c.Sink.Emit("before", nil) // sem emissor: nao deve falhar
	c.Sink.Set(func(n string, _ any) { got = append(got, n) })
	c.Sink.Emit("x", nil)
	if len(got) != 1 || got[0] != "x" {
		t.Fatalf("sink: %v", got)
	}
	if c.Telemetry.Snapshot().ActiveSessions != 0 {
		t.Fatal("no sessions yet")
	}
	c.Shutdown()
}

func TestBuildFailsWhenDirIsAFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "f")
	if err := writeFile(f); err != nil {
		t.Fatal(err)
	}
	if _, err := bootstrap.Build(filepath.Join(f, "sub")); err == nil {
		t.Fatal("must fail")
	}
}

func TestDataDirIsInsideSuiteDir(t *testing.T) {
	if filepath.Base(bootstrap.DataDir()) != "loccalterm" {
		t.Fatal(bootstrap.DataDir())
	}
}

func TestDataDirEnvOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCCALTERM_DATA_DIR", dir)
	if bootstrap.DataDir() != dir {
		t.Fatal(bootstrap.DataDir())
	}
}
