// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Presets de cor do terminal. Mesma forma de ITheme do xterm, sem importar o xterm.

export type TerminalTheme = {
  background: string
  foreground: string
  cursor: string
  cursorAccent: string
  selectionBackground: string
  black: string; red: string; green: string; yellow: string
  blue: string; magenta: string; cyan: string; white: string
  brightBlack: string; brightRed: string; brightGreen: string; brightYellow: string
  brightBlue: string; brightMagenta: string; brightCyan: string; brightWhite: string
}

export type TerminalPreset = { id: string; name: string; theme: TerminalTheme }

export const terminalPresets: TerminalPreset[] = [
  {
    id: "cyber-noir",
    name: "Cyber Noir",
    theme: {
      background: "#09090b", foreground: "#a1a1aa", cursor: "#22d3ee", cursorAccent: "#09090b",
      selectionBackground: "rgba(34, 211, 238, 0.25)",
      black: "#18181b", red: "#ef4444", green: "#10b981", yellow: "#eab308",
      blue: "#3b82f6", magenta: "#d946ef", cyan: "#06b6d4", white: "#e4e4e7",
      brightBlack: "#3f3f46", brightRed: "#f87171", brightGreen: "#34d399", brightYellow: "#facc15",
      brightBlue: "#60a5fa", brightMagenta: "#e879f9", brightCyan: "#22d3ee", brightWhite: "#ffffff",
    },
  },
  {
    id: "pampulha-night",
    name: "Pampulha Night",
    theme: {
      background: "#0f172a", foreground: "#cbd5e1", cursor: "#fbbf24", cursorAccent: "#0f172a",
      selectionBackground: "rgba(251, 191, 36, 0.22)",
      black: "#1e293b", red: "#e11d48", green: "#059669", yellow: "#d97706",
      blue: "#2563eb", magenta: "#7c3aed", cyan: "#0891b2", white: "#f1f5f9",
      brightBlack: "#475569", brightRed: "#f43f5e", brightGreen: "#10b981", brightYellow: "#fbbf24",
      brightBlue: "#3b82f6", brightMagenta: "#8b5cf6", brightCyan: "#06b6d4", brightWhite: "#ffffff",
    },
  },
  {
    id: "espresso-code",
    name: "Espresso Code",
    theme: {
      background: "#1c1917", foreground: "#d6d3d1", cursor: "#d97706", cursorAccent: "#1c1917",
      selectionBackground: "rgba(217, 119, 6, 0.25)",
      black: "#292524", red: "#dc2626", green: "#65a30d", yellow: "#d97706",
      blue: "#0284c7", magenta: "#9333ea", cyan: "#0d9488", white: "#e7e5e4",
      brightBlack: "#57534e", brightRed: "#ef4444", brightGreen: "#84cc16", brightYellow: "#f59e0b",
      brightBlue: "#0ea5e9", brightMagenta: "#a855f7", brightCyan: "#14b8a6", brightWhite: "#f5f5f4",
    },
  },
  {
    id: "gophers-forge",
    name: "Gopher's Forge",
    theme: {
      background: "#121212", foreground: "#e0e0e0", cursor: "#00add8", cursorAccent: "#121212",
      selectionBackground: "rgba(0, 173, 216, 0.28)",
      black: "#242424", red: "#ff5c5c", green: "#5cff9d", yellow: "#ffdc5c",
      blue: "#5c9dff", magenta: "#d85cff", cyan: "#00add8", white: "#f5f5f5",
      brightBlack: "#484848", brightRed: "#ff8a8a", brightGreen: "#8affba", brightYellow: "#ffe78a",
      brightBlue: "#8abaff", brightMagenta: "#e78aff", brightCyan: "#5ce6ff", brightWhite: "#ffffff",
    },
  },
  {
    id: "phosphor",
    name: "Phosphor",
    theme: {
      background: "#020b05", foreground: "#4ade80", cursor: "#86efac", cursorAccent: "#020b05",
      selectionBackground: "rgba(74, 222, 128, 0.22)",
      black: "#052e16", red: "#f87171", green: "#22c55e", yellow: "#a3e635",
      blue: "#38bdf8", magenta: "#c084fc", cyan: "#2dd4bf", white: "#bbf7d0",
      brightBlack: "#166534", brightRed: "#fca5a5", brightGreen: "#4ade80", brightYellow: "#bef264",
      brightBlue: "#7dd3fc", brightMagenta: "#d8b4fe", brightCyan: "#5eead4", brightWhite: "#f0fdf4",
    },
  },
  {
    id: "loccal-dark",
    name: "Loccal Dark",
    theme: {
      background: "#09090b", foreground: "#f4f4f6", cursor: "#10b981", cursorAccent: "#09090b",
      selectionBackground: "rgba(16, 185, 129, 0.28)",
      black: "#18181b", red: "#f87171", green: "#34d399", yellow: "#fbbf24",
      blue: "#60a5fa", magenta: "#c084fc", cyan: "#22d3ee", white: "#e4e4e7",
      brightBlack: "#71717a", brightRed: "#fca5a5", brightGreen: "#6ee7b7", brightYellow: "#fde68a",
      brightBlue: "#93c5fd", brightMagenta: "#d8b4fe", brightCyan: "#67e8f9", brightWhite: "#ffffff",
    },
  },
  {
    id: "loccal-light",
    name: "Loccal Light",
    theme: {
      background: "#ced5e2", foreground: "#111622", cursor: "#4338ca", cursorAccent: "#ced5e2",
      selectionBackground: "rgba(67, 56, 202, 0.22)",
      black: "#111622", red: "#b91c1c", green: "#047857", yellow: "#b45309",
      blue: "#1d4ed8", magenta: "#6d28d9", cyan: "#0e7490", white: "#334155",
      brightBlack: "#475569", brightRed: "#dc2626", brightGreen: "#059669", brightYellow: "#d97706",
      brightBlue: "#2563eb", brightMagenta: "#7c3aed", brightCyan: "#0891b2", brightWhite: "#090d16",
    },
  },
]

export function getTerminalPreset(id: string): TerminalPreset {
  return terminalPresets.find((p) => p.id === id) ?? terminalPresets[0]
}
