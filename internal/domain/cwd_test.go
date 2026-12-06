package domain

import "testing"

func TestCwdTracker(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"osc7 bel", "x\x1b]7;file://host/home/u/proj\x07$ ", "/home/u/proj"},
		{"osc7 windows drive", "\x1b]7;file://h/C:/Users/me/a%20b\x1b\\", "C:/Users/me/a b"},
		{"osc 9;9", "\x1b]9;9;\"D:\\apps\\loccalui\"\x07", `D:\apps\loccalui`},
		{"powershell prompt", "\r\nPS C:\\Windows> ", `C:\Windows`},
		{"powershell com cores", "\x1b[32mPS D:\\apps\\x> \x1b[0m", `D:\apps\x`},
		{"unc", "PS \\\\srv\\share\\d> ", `\\srv\share\d`},
		{"sem fonte", "user@host ~ $ ls\r\nfoo bar\r\n", ""},
		{"texto que parece prompt no meio", "PS C:\\x> dir\r\nfile\r\n", ""},
	}
	for _, c := range cases {
		var tr CwdTracker
		got, _ := tr.Feed(c.in)
		if got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestCwdTrackerSplitSequenceAndChange(t *testing.T) {
	var tr CwdTracker
	if _, ch := tr.Feed("\x1b]7;file://h/a"); ch {
		t.Fatal("sequencia incompleta nao deve mudar")
	}
	if p, ch := tr.Feed("/b\x07"); !ch || p != "/a/b" {
		t.Fatalf("%q %v", p, ch)
	}
	if _, ch := tr.Feed("\x1b]7;file://h/a/b\x07"); ch {
		t.Fatal("mesmo diretorio nao e mudanca")
	}
	if p, ch := tr.Feed("\x1b]7;file://h/c\x07"); !ch || p != "/c" || tr.Cwd() != "/c" {
		t.Fatalf("%q", p)
	}
	if _, ch := tr.Feed("\x1b]7;http://h/z\x07\x1b]7;%zz\x07"); ch {
		t.Fatal("esquema invalido ignorado")
	}
}
