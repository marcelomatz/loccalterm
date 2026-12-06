package application_test

import (
	"runtime"
	"testing"
)

// skipUnlessWindowsPaths pula testes cujos caminhos fictícios são do Windows (C:\proj): fora dele o filepath
// nao separa a barra invertida. O comportamento em caminhos nativos é coberto pelos demais testes.
func skipUnlessWindowsPaths(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("caminhos fictícios do Windows")
	}
}
