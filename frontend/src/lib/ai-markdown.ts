// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Divide a resposta de um modelo em trechos de texto e blocos de codigo cercados por ```.
// Tolerante a streaming: um bloco ainda sem fechamento e devolvido como `open: true`.

export type AiSegment =
  | { kind: "text"; text: string }
  | { kind: "code"; lang: string; code: string; open: boolean }

const FENCE = /```([^\n`]*)\n?/g

export function parseAiMarkdown(source: string): AiSegment[] {
  const segments: AiSegment[] = []
  let cursor = 0
  let inCode = false
  let lang = ""
  FENCE.lastIndex = 0
  for (let m = FENCE.exec(source); m; m = FENCE.exec(source)) {
    const chunk = source.slice(cursor, m.index)
    if (inCode) {
      segments.push({ kind: "code", lang, code: chunk.replace(/\n$/, ""), open: false })
      inCode = false
    } else {
      if (chunk.trim()) segments.push({ kind: "text", text: chunk.replace(/^\n+|\n+$/g, "") })
      inCode = true
      lang = m[1].trim().toLowerCase()
    }
    cursor = m.index + m[0].length
  }
  const rest = source.slice(cursor)
  if (inCode) segments.push({ kind: "code", lang, code: rest.replace(/\n$/, ""), open: true })
  else if (rest.trim()) segments.push({ kind: "text", text: rest.replace(/^\n+|\n+$/g, "") })
  return segments
}

const SHELL_LANGS = new Set(["", "sh", "bash", "zsh", "fish", "shell", "console", "powershell", "pwsh", "ps1", "cmd", "bat", "batch", "terminal"])

export function isShellLang(lang: string): boolean {
  return SHELL_LANGS.has(lang)
}

/** Blocos fechados em linguagem de shell (ou sem linguagem), prontos para virar CommandBlock. */
export function extractShellCommands(segments: AiSegment[]): string[] {
  const out: string[] = []
  for (const s of segments) {
    if (s.kind === "code" && !s.open && isShellLang(s.lang)) {
      const code = s.code.trim()
      if (code) out.push(code)
    }
  }
  return out
}
