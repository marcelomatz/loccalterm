package application_test

import (
	"testing"

	"loccalterm/internal/application"
	"loccalterm/internal/domain"
)

type cwdPTY struct {
	*fakePTY
	proc map[string]string
}

func (c *cwdPTY) ProcessCwd(id string) (string, error) {
	if p, ok := c.proc[id]; ok {
		return p, nil
	}
	return "", errBoom
}

func newCwdService(t *testing.T, p application.PTYGateway) *application.SessionService {
	t.Helper()
	hist := application.NewHistoryService(application.HistoryConfig{ScrollbackLines: 100}, &memHistory{})
	return application.NewSessionService(p, hist, &fakeSink{}, &fakeClock{now: 1}, domain.DefaultSettings)
}

func TestSessionCwdUsesProcessThenFallsBack(t *testing.T) {
	f := newFakePTY()
	p := &cwdPTY{fakePTY: f, proc: map[string]string{}}
	svc := newCwdService(t, p)
	sess, err := svc.Open(domain.StartOptions{Shell: "bash", Cwd: "/start"})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.Cwd(sess.ID); got != "/start" {
		t.Fatalf("sem leitura do processo deve cair no cwd de abertura, veio %q", got)
	}
	p.proc[sess.ID] = "/projetos/x"
	if got, _ := svc.Cwd(sess.ID); got != "/projetos/x" {
		t.Fatalf("processo: %q", got)
	}
	if s, _ := svc.Get(sess.ID); s.Cwd != "/projetos/x" {
		t.Fatalf("a sessao deve guardar o ultimo cwd, veio %q", s.Cwd)
	}
}

func TestSessionCwdPrefersShellReportedPath(t *testing.T) {
	f := newFakePTY()
	p := &cwdPTY{fakePTY: f, proc: map[string]string{}}
	svc := newCwdService(t, p)
	sess, _ := svc.Open(domain.StartOptions{Shell: "powershell.exe", Cwd: "/start"})
	p.proc[sess.ID] = "/processo-nao-muda-no-powershell"
	f.onData(sess.ID, "PS C:\\Users\\me\\proj> ")
	if got, _ := svc.Cwd(sess.ID); got != `C:\Users\me\proj` {
		t.Fatalf("prompt do PowerShell deve vencer o cwd do processo, veio %q", got)
	}
}

func TestSessionCwdWithoutProviderAndUnknownSession(t *testing.T) {
	svc := newCwdService(t, newFakePTY())
	sess, _ := svc.Open(domain.StartOptions{Shell: "bash", Cwd: "/start"})
	if got, _ := svc.Cwd(sess.ID); got != "/start" {
		t.Fatal(got)
	}
	if _, err := svc.Cwd("nao-existe"); err == nil {
		t.Fatal("sessao desconhecida deve falhar")
	}
	svc.Close(sess.ID)
	if _, err := svc.Cwd(sess.ID); err == nil {
		t.Fatal("sessao fechada deve falhar")
	}
}
