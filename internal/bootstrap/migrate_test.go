package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacyDir(t *testing.T) {
	base := t.TempDir()
	old, dir := filepath.Join(base, "localterm"), filepath.Join(base, "loccalterm")
	if err := os.MkdirAll(old, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "settings.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	migrateLegacyDir(old, dir)
	if _, err := os.Stat(filepath.Join(dir, "settings.json")); err != nil {
		t.Fatalf("dados nao migrados: %v", err)
	}
	if _, err := os.Stat(old); err == nil {
		t.Fatal("pasta antiga deveria ter sido movida")
	}
	// Nao sobrescreve uma pasta nova existente.
	_ = os.MkdirAll(old, 0o755)
	migrateLegacyDir(old, dir)
	if _, err := os.Stat(old); err != nil {
		t.Fatal("pasta antiga nao deveria ser tocada quando a nova existe")
	}
}
