package application_test

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"loccalterm/internal/application"
	"loccalterm/internal/domain"
)

func newFiles(files map[string][]byte) *application.FileService {
	m := map[string]application.FileData{}
	for p, b := range files {
		m[p] = application.FileData{Data: b, ModMs: 5}
	}
	m["C:\\pasta"] = application.FileData{IsDir: true}
	return application.NewFileService(&fakeFS{home: "C:\\Users\\ana", files: m})
}

func TestFileServiceKinds(t *testing.T) {
	skipUnlessWindowsPaths(t)
	big := bytes.Repeat([]byte("linha\n"), 2<<20/6+1000)
	s := newFiles(map[string][]byte{
		"C:\\a.go":             []byte("package main\n"),
		"C:\\u16.txt":          {0xFF, 0xFE, 'o', 0, 'k', 0},
		"C:\\e.txt":            {},
		"C:\\i.png":            {0x89, 'P', 'N', 'G'},
		"C:\\v.svg":            []byte("<svg/>"),
		"C:\\b.bin":            append([]byte("MZ"), make([]byte, 5000)...),
		"C:\\grande":           big,
		"C:\\Users\\ana\\n.md": []byte("# oi"),
	})
	c, err := s.Open("C:\\a.go")
	if err != nil || c.Kind != domain.FileKindText || c.Text != "package main\n" || c.Name != "a.go" || c.Truncated {
		t.Fatalf("texto: %+v %v", c, err)
	}
	if c, _ = s.Open("C:\\u16.txt"); c.Kind != domain.FileKindText || c.Text != "ok" || c.Encoding != "utf-16le" {
		t.Fatalf("utf16: %+v", c)
	}
	if c, _ = s.Open("C:\\e.txt"); c.Kind != domain.FileKindEmpty {
		t.Fatalf("vazio: %+v", c)
	}
	if c, _ = s.Open("C:\\i.png"); c.Kind != domain.FileKindImage || !strings.HasPrefix(c.DataURL, "data:image/png;base64,") || c.Text != "" {
		t.Fatalf("imagem: %+v", c)
	}
	if c, _ = s.Open("C:\\v.svg"); c.Kind != domain.FileKindImage || c.Text != "<svg/>" {
		t.Fatalf("svg tem imagem e texto: %+v", c)
	}
	if c, _ = s.Open("C:\\b.bin"); c.Kind != domain.FileKindBinary || len(c.Head) != 4096 || c.Size != 5002 {
		t.Fatalf("binario: kind=%s head=%d size=%d", c.Kind, len(c.Head), c.Size)
	}
	if c, _ = s.Open("C:\\grande"); c.Kind != domain.FileKindText || !c.Truncated || len(c.Text) > 2<<20 || c.Size != int64(len(big)) {
		t.Fatalf("grande: kind=%s trunc=%v len=%d", c.Kind, c.Truncated, len(c.Text))
	}
	if c, err = s.Open("~\\n.md"); err != nil || c.Text != "# oi" {
		t.Fatalf("~ expande para a home: %+v %v", c, err)
	}
}

func TestFileServiceErrors(t *testing.T) {
	s := newFiles(nil)
	for path, code := range map[string]string{"": application.CodeInvalidRequest, "C:\\nada": application.CodeFileNotFound, "C:\\pasta": application.CodeIsDirectory} {
		_, err := s.Open(path)
		var ae *application.AppError
		if !errors.As(err, &ae) || ae.Code != code {
			t.Errorf("%q: %v (esperado %s)", path, err, code)
		}
	}
	bad := application.NewFileService(&fakeFS{err: os.ErrPermission})
	if _, err := bad.Open("C:\\x"); err == nil {
		t.Fatal("erro de leitura deve propagar")
	}
}

func TestFileServiceEditable(t *testing.T) {
	fs := &fakeFS{home: "C:\\h", files: map[string]application.FileData{
		"C:\a.txt":  {Data: []byte("\xef\xbb\xbfum\r\ndois\r\n"), ModMs: 5},
		"C:\ro.txt": {Data: []byte("x"), ModMs: 5, ReadOnly: true},
		"C:\b.bin":  {Data: []byte{0, 1, 2}, ModMs: 5},
	}}
	s := application.NewFileService(fs)
	f, err := s.Open("C:\a.txt")
	if err != nil || !f.Writable || f.Eol != "crlf" || !f.Bom || f.Text != "um\ndois\n" {
		t.Fatalf("open: %+v %v", f, err)
	}
	if ro, _ := s.Open("C:\ro.txt"); ro.Writable {
		t.Fatal("somente leitura nao e editavel")
	}
	saved, err := s.Save(application.SaveRequest{Path: "C:\a.txt", Text: "um\nDOIS\n", Encoding: f.Encoding, Bom: f.Bom, Eol: f.Eol, ExpectedModMs: f.ModMs})
	if err != nil || saved.ModMs != 6 {
		t.Fatalf("save: %+v %v", saved, err)
	}
	if got := string(fs.files["C:\a.txt"].Data); got != "\xef\xbb\xbfum\r\nDOIS\r\n" {
		t.Fatalf("bytes gravados: %q", got)
	}
	// data antiga: conflito, nada gravado
	if _, err = s.Save(application.SaveRequest{Path: "C:\a.txt", Text: "x", Encoding: "utf-8", ExpectedModMs: 5}); application.CodeOf(err) != application.CodeFileChanged {
		t.Fatalf("esperava file_changed: %v", err)
	}
	if _, err = s.Save(application.SaveRequest{Path: "C:\ro.txt", Text: "x", Encoding: "utf-8", ExpectedModMs: 5}); application.CodeOf(err) != application.CodeReadOnly {
		t.Fatalf("esperava read_only: %v", err)
	}
	if _, err = s.Save(application.SaveRequest{Path: "C:\nada", Text: "x", ExpectedModMs: 1}); application.CodeOf(err) != application.CodeFileNotFound {
		t.Fatalf("esperava file_not_found: %v", err)
	}
	if _, err = s.Save(application.SaveRequest{Path: " "}); application.CodeOf(err) != application.CodeInvalidRequest {
		t.Fatal("caminho vazio")
	}
}
