package application

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"loccalterm/internal/domain"
)

const (
	// maxTextBytes limita o texto enviado ao visualizador; arquivos maiores aparecem truncados.
	maxTextBytes = 2 << 20
	// maxImageBytes limita as imagens embutidas (data URL).
	maxImageBytes = 16 << 20
	// hexHeadBytes e o trecho de um arquivo binario mostrado como hexdump.
	hexHeadBytes = 4096
)

// FileContent descreve um arquivo para o visualizador: texto, imagem ou binario (trecho inicial).
type FileContent struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	ModMs     int64  `json:"modMs"`
	Kind      string `json:"kind"`
	Mime      string `json:"mime,omitempty"`
	Encoding  string `json:"encoding,omitempty"`
	Text      string `json:"text,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
	// Writable: arquivo de texto completo (nao truncado) e sem atributo somente leitura; Eol e Bom permitem regravar como veio.
	Writable bool   `json:"writable,omitempty"`
	Eol      string `json:"eol,omitempty"`
	Bom      bool   `json:"bom,omitempty"`
	DataURL  string `json:"dataUrl,omitempty"`
	// Head e o inicio do arquivo binario (base64 no JSON), para o hexdump.
	Head []byte `json:"head,omitempty"`
}

// FileService le arquivos para o visualizador e classifica o conteudo (texto, imagem, binario).
type FileService struct{ fs FileSystem }

// NewFileService cria o servico.
func NewFileService(fs FileSystem) *FileService { return &FileService{fs: fs} }

// Open le o arquivo. `~` expande para a pasta do usuario; pastas sao recusadas.
func (s *FileService) Open(path string) (FileContent, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return FileContent{}, NewError(CodeInvalidRequest, "caminho vazio")
	}
	if path == "~" || strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		path = filepath.Join(s.fs.Home(), strings.TrimLeft(path[1:], `/\`))
	}
	name := filepath.Base(path)
	mime := domain.ImageMime(name)
	limit := int64(maxTextBytes)
	if mime != "" {
		limit = maxImageBytes
	}
	d, err := s.fs.ReadFile(path, limit)
	if err != nil {
		if os.IsNotExist(err) {
			return FileContent{}, NewError(CodeFileNotFound, "%s", path)
		}
		return FileContent{}, NewError(CodeInvalidRequest, "%v", err)
	}
	if d.IsDir {
		return FileContent{}, NewError(CodeIsDirectory, "%s", path)
	}
	out := FileContent{Path: path, Name: name, Size: d.Size, ModMs: d.ModMs}
	if d.Size == 0 {
		out.Kind = domain.FileKindEmpty
		return out, nil
	}
	if mime != "" && int64(len(d.Data)) == d.Size {
		out.Kind, out.Mime = domain.FileKindImage, mime
		out.DataURL = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(d.Data)
		// SVG tambem e texto: o visualizador oferece o codigo-fonte.
		if mime == "image/svg+xml" && len(d.Data) <= maxTextBytes {
			out.Text = domain.DecodeText(d.Data, "utf-8", 0)
		}
		return out, nil
	}
	head := d.Data[:min(len(d.Data), 8192)]
	enc, bom, ok := domain.TextEncoding(head)
	if !ok || mime != "" {
		out.Kind = domain.FileKindBinary
		out.Head = d.Data[:min(len(d.Data), hexHeadBytes)]
		return out, nil
	}
	data := d.Data
	if int64(len(data)) > maxTextBytes {
		data = data[:maxTextBytes]
	}
	out.Kind, out.Encoding = domain.FileKindText, enc
	text := domain.DecodeText(data, enc, bom)
	out.Eol, out.Bom = domain.DetectEOL(text), bom > 0
	out.Text = domain.NormalizeEOL(text)
	out.Truncated = d.Size > int64(len(data))
	out.Writable = !out.Truncated && !d.ReadOnly && !strings.Contains(out.Text, "�")
	return out, nil
}

// SaveRequest e o pedido de gravacao do editor. ExpectedModMs e a data do arquivo quando foi aberto.
type SaveRequest struct {
	Path          string `json:"path"`
	Text          string `json:"text"`
	Encoding      string `json:"encoding"`
	Bom           bool   `json:"bom"`
	Eol           string `json:"eol"`
	ExpectedModMs int64  `json:"expectedModMs"`
}

// Save grava o texto editado preservando codificacao, BOM e fim de linha, de forma atomica. Se o arquivo mudou no
// disco desde a abertura devolve file_changed e nao grava nada.
func (s *FileService) Save(r SaveRequest) (FileContent, error) {
	p := strings.TrimSpace(r.Path)
	if p == "" {
		return FileContent{}, NewError(CodeInvalidRequest, "caminho vazio")
	}
	if int64(len(r.Text)) > 4*maxTextBytes {
		return FileContent{}, NewError(CodeInvalidRequest, "texto grande demais")
	}
	d, err := s.fs.WriteFile(p, domain.EncodeText(r.Text, r.Encoding, r.Bom, r.Eol), r.ExpectedModMs)
	switch {
	case err == nil:
	case errors.Is(err, ErrFileChanged):
		return FileContent{}, NewError(CodeFileChanged, "%s", p)
	case os.IsNotExist(err):
		return FileContent{}, NewError(CodeFileNotFound, "%s", p)
	case os.IsPermission(err):
		return FileContent{}, NewError(CodeReadOnly, "%s", p)
	default:
		return FileContent{}, NewError(CodeInvalidRequest, "%v", err)
	}
	return FileContent{Path: p, Name: filepath.Base(p), Size: d.Size, ModMs: d.ModMs, Kind: domain.FileKindText, Encoding: r.Encoding, Writable: true, Eol: r.Eol, Bom: r.Bom}, nil
}
