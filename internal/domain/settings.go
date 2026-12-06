package domain

import "strings"

// CurrentSettingsSchema e a versao atual do formato de configuracoes em disco.
const CurrentSettingsSchema = 1

// TerminalSettings agrupa as opcoes de comportamento e aparencia do terminal.
type TerminalSettings struct {
	DefaultShell string  `json:"defaultShell"` // vazio = deteccao automatica
	StartupPath  string  `json:"startupPath"`
	EditorCmd    string  `json:"editorCmd"`
	Scrollback   int     `json:"scrollback"`
	PresetID     string  `json:"presetId"`
	FontFamily   string  `json:"fontFamily"`
	FontSize     int     `json:"fontSize"`
	LineHeight   float64 `json:"lineHeight"`
	TreeFontSize int     `json:"treeFontSize"`
	CopyOnSelect bool    `json:"copyOnSelect"`
	CursorBlink  bool    `json:"cursorBlink"`
}

// Settings e o documento de configuracao persistido do loccalTERM.
type Settings struct {
	SchemaVersion int              `json:"schemaVersion"`
	Locale        string           `json:"locale"`
	Terminal      TerminalSettings `json:"terminal"`
	AI            AIConfig         `json:"ai"`
}

// DefaultSettings devolve os padroes de fabrica (IA desligada).
func DefaultSettings() Settings {
	return Settings{
		SchemaVersion: CurrentSettingsSchema,
		Locale:        "pt-BR",
		Terminal: TerminalSettings{
			StartupPath:  "~",
			EditorCmd:    "code",
			Scrollback:   1000,
			PresetID:     "loccal-dark",
			FontFamily:   `"Cascadia Code", "JetBrains Mono", Consolas, monospace`,
			FontSize:     14,
			LineHeight:   1.2,
			TreeFontSize: 13,
			CursorBlink:  true,
		},
		AI: DefaultAIConfig(),
	}
}

var validLocales = map[string]bool{"pt-BR": true, "en-US": true, "es-ES": true}

// Normalize limita os valores as faixas aceitas e preenche o que estiver vazio.
func (s *Settings) Normalize() {
	def := DefaultSettings()
	s.SchemaVersion = CurrentSettingsSchema
	if !validLocales[s.Locale] {
		s.Locale = def.Locale
	}
	t := &s.Terminal
	t.Scrollback = clampInt(t.Scrollback, 500, 10000, def.Terminal.Scrollback)
	t.FontSize = clampInt(t.FontSize, 8, 28, def.Terminal.FontSize)
	t.TreeFontSize = clampInt(t.TreeFontSize, 10, 24, def.Terminal.TreeFontSize)
	if t.LineHeight < 1.0 || t.LineHeight > 2.0 {
		t.LineHeight = def.Terminal.LineHeight
	}
	if strings.TrimSpace(t.FontFamily) == "" {
		t.FontFamily = def.Terminal.FontFamily
	}
	if strings.TrimSpace(t.PresetID) == "" {
		t.PresetID = def.Terminal.PresetID
	}
	if strings.TrimSpace(t.StartupPath) == "" {
		t.StartupPath = def.Terminal.StartupPath
	}
	if strings.TrimSpace(t.EditorCmd) == "" {
		t.EditorCmd = def.Terminal.EditorCmd
	}
	s.AI.Normalize()
}
