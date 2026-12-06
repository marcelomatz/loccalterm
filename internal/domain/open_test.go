package domain

import (
	"strings"
	"testing"
)

func TestOpenTrackerAcceptsValidTokenOnly(t *testing.T) {
	tr := &OpenTracker{Token: "segredo"}
	got := tr.Feed("antes " + EncodeOpenSequence("segredo", `C:\a b\x.go`, 42) + " depois")
	if len(got) != 1 || got[0].Path != `C:\a b\x.go` || got[0].Line != 42 {
		t.Fatalf("pedido invalido: %+v", got)
	}
	if got := tr.Feed(EncodeOpenSequence("errado", "/etc/passwd", 0)); len(got) != 0 {
		t.Fatalf("token errado nao pode abrir: %+v", got)
	}
	if got := (&OpenTracker{}).Feed(EncodeOpenSequence("", "/x", 0)); len(got) != 0 {
		t.Fatalf("sessao sem token nunca aceita: %+v", got)
	}
}

func TestOpenTrackerSplitAcrossChunksAndNoDuplicates(t *testing.T) {
	tr := &OpenTracker{Token: "t"}
	seq := EncodeOpenSequence("t", "/home/u/a.txt", 0)
	cut := len(seq) / 2
	if got := tr.Feed("x" + seq[:cut]); len(got) != 0 {
		t.Fatalf("sequencia incompleta: %+v", got)
	}
	got := tr.Feed(seq[cut:] + "resto")
	if len(got) != 1 || got[0].Path != "/home/u/a.txt" || got[0].Line != 0 {
		t.Fatalf("%+v", got)
	}
	// O mesmo texto depois nao deve reemitir o pedido ja consumido.
	if got := tr.Feed("mais saida"); len(got) != 0 {
		t.Fatalf("duplicado: %+v", got)
	}
}

func TestOpenTrackerMultipleAndTerminators(t *testing.T) {
	tr := &OpenTracker{Token: "t"}
	st := strings.Replace(EncodeOpenSequence("t", "/b", 7), "\x07", "\x1b\\", 1)
	got := tr.Feed(EncodeOpenSequence("t", "/a", 0) + st)
	if len(got) != 2 || got[0].Path != "/a" || got[1].Path != "/b" || got[1].Line != 7 {
		t.Fatalf("%+v", got)
	}
	if got := tr.Feed("\x1b]7777;open;t;%zz\x07"); len(got) != 0 {
		t.Fatalf("percent invalido deve ser ignorado: %+v", got)
	}
}

func TestOpenTrackerEditFlag(t *testing.T) {
	tr := &OpenTracker{Token: "t"}
	got := tr.Feed(EncodeOpenSequenceEdit("t", "/a", 0, true) + EncodeOpenSequenceEdit("t", "/b", 9, true) + EncodeOpenSequence("t", "/c", 3))
	if len(got) != 3 || !got[0].Edit || got[0].Line != 0 || !got[1].Edit || got[1].Line != 9 || got[2].Edit || got[2].Line != 3 {
		t.Fatalf("%+v", got)
	}
}
