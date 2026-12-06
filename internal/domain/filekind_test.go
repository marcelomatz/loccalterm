package domain

import "testing"

func TestImageMime(t *testing.T) {
	for name, want := range map[string]string{"a.PNG": "image/png", "b.svg": "image/svg+xml", "c.txt": "", "d": ""} {
		if got := ImageMime(name); got != want {
			t.Errorf("%s: %q != %q", name, got, want)
		}
	}
}

func TestTextEncoding(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		enc  string
		bom  int
		ok   bool
	}{
		{"utf8", []byte("ol\xc3\xa1 mundo\n"), "utf-8", 0, true},
		{"utf8 bom", append([]byte{0xEF, 0xBB, 0xBF}, "x"...), "utf-8", 3, true},
		{"utf16le bom", []byte{0xFF, 0xFE, 'a', 0}, "utf-16le", 2, true},
		{"utf16be bom", []byte{0xFE, 0xFF, 0, 'a'}, "utf-16be", 2, true},
		{"com NUL e binario", []byte("MZ\x00\x00abc"), "", 0, false},
		{"muitos controles", []byte("\x01\x02\x03\x04\x05\x06\x07\x08abc"), "", 0, false},
		{"utf8 cortado no fim", []byte("abc\xc3"), "utf-8", 0, true},
		{"latin1 ruidoso", []byte("\xfd\xfc\xfb\xfa\xf9\xf8\xf7\xf6\xf5\xf4"), "", 0, false},
		{"vazio", nil, "utf-8", 0, true},
		{"ansi", []byte("\x1b[31mred\x1b[0m\n"), "utf-8", 0, true},
	}
	for _, c := range cases {
		enc, bom, ok := TextEncoding(c.in)
		if enc != c.enc || bom != c.bom || ok != c.ok {
			t.Errorf("%s: (%q,%d,%v) esperado (%q,%d,%v)", c.name, enc, bom, ok, c.enc, c.bom, c.ok)
		}
	}
}

func TestDecodeText(t *testing.T) {
	if got := DecodeText([]byte{0xEF, 0xBB, 0xBF, 'o', 'k'}, "utf-8", 3); got != "ok" {
		t.Fatal(got)
	}
	if got := DecodeText([]byte{0xFF, 0xFE, 'h', 0, 0xE9, 0}, "utf-16le", 2); got != "hé" {
		t.Fatal(got)
	}
	if got := DecodeText([]byte{0xFE, 0xFF, 0, 'h', 0, 'i'}, "utf-16be", 2); got != "hi" {
		t.Fatal(got)
	}
	if got := DecodeText([]byte("a\xffb"), "utf-8", 0); got != "a�b" {
		t.Fatal(got)
	}
}

func TestEncodeTextRoundTrip(t *testing.T) {
	for _, enc := range []string{"utf-8", "utf-16le", "utf-16be"} {
		for _, eol := range []string{"lf", "crlf"} {
			raw := EncodeText("a\nç€\n", enc, true, eol)
			e, bom, ok := TextEncoding(raw)
			if !ok || e != enc {
				t.Fatalf("%s: %s %v", enc, e, ok)
			}
			txt := DecodeText(raw, e, bom)
			if NormalizeEOL(txt) != "a\nç€\n" || DetectEOL(txt) != eol {
				t.Fatalf("%s/%s: %q", enc, eol, txt)
			}
		}
	}
	if got := EncodeText("x", "desconhecida", false, "lf"); string(got) != "x" {
		t.Fatalf("%q", got)
	}
	if DetectEOL("a\nb") != "lf" || NormalizeEOL("a\rb\r\nc") != "a\nb\nc" {
		t.Fatal("eol")
	}
}
