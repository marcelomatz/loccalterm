// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Formatadores puros usados por componentes de dados.

export function formatBytes(bytes: number | undefined): string {
  if (bytes === undefined || !Number.isFinite(bytes) || bytes < 0) return ""
  if (bytes < 1024) return `${Math.round(bytes)} B`
  const units = ["KB", "MB", "GB", "TB"]
  let value = bytes / 1024
  let unit = 0
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024
    unit++
  }
  return `${value >= 100 || Number.isInteger(value) ? Math.round(value) : value.toFixed(1)} ${units[unit]}`
}

export type RelativeTimeLabels = { now: string; minutes: string; hours: string; days: string }

const DEFAULT_RELATIVE: RelativeTimeLabels = { now: "agora", minutes: "{n} min", hours: "{n} h", days: "{n} d" }

/** Tempo decorrido curto ("agora", "5 min", "3 h", "2 d"). `labels` aceita `{n}` como marcador. */
export function relativeTime(
  thenMs: number,
  nowMs: number,
  labels: Partial<RelativeTimeLabels> = {}
): string {
  const l = { ...DEFAULT_RELATIVE, ...labels }
  const diff = Math.max(0, nowMs - thenMs)
  const minutes = Math.floor(diff / 60_000)
  if (minutes < 1) return l.now
  if (minutes < 60) return l.minutes.replace("{n}", String(minutes))
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return l.hours.replace("{n}", String(hours))
  return l.days.replace("{n}", String(Math.floor(hours / 24)))
}
