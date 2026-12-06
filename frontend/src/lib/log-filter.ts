// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Filtro puro do LogPanel.

export const logLevels = ["debug", "info", "warn", "error"] as const
export type LogLevel = (typeof logLevels)[number]

export type LogLine = {
  id: string | number
  /** Epoch em ms ou string ja formatada. */
  time?: number | string
  level: LogLevel
  message: string
  source?: string
}

export type LogFilter = { levels: ReadonlySet<LogLevel>; query: string }

export function filterLogs(lines: readonly LogLine[], filter: LogFilter): LogLine[] {
  const q = filter.query.trim().toLowerCase()
  return lines.filter((l) => {
    if (!filter.levels.has(l.level)) return false
    if (!q) return true
    return l.message.toLowerCase().includes(q) || (l.source?.toLowerCase().includes(q) ?? false)
  })
}

export function countByLevel(lines: readonly LogLine[]): Record<LogLevel, number> {
  const out: Record<LogLevel, number> = { debug: 0, info: 0, warn: 0, error: 0 }
  for (const l of lines) out[l.level]++
  return out
}

/** Mantem apenas as ultimas `max` linhas (buffer circular simples). */
export function capLines<T>(lines: readonly T[], max: number): T[] {
  return lines.length <= max ? (lines as T[]) : lines.slice(lines.length - max)
}

/** Divide o texto em trechos para destacar a busca. Sem busca devolve o texto inteiro. */
export function splitHighlight(text: string, query: string): { text: string; match: boolean }[] {
  const q = query.trim()
  if (!q) return [{ text, match: false }]
  const lower = text.toLowerCase()
  const needle = q.toLowerCase()
  const out: { text: string; match: boolean }[] = []
  let i = 0
  while (i < text.length) {
    const at = lower.indexOf(needle, i)
    if (at < 0) {
      out.push({ text: text.slice(i), match: false })
      break
    }
    if (at > i) out.push({ text: text.slice(i, at), match: false })
    out.push({ text: text.slice(at, at + needle.length), match: true })
    i = at + needle.length
  }
  return out
}
