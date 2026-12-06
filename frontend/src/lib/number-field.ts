// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Logica pura do NumberField.

export type NumberBounds = { min?: number; max?: number; step?: number }

function decimals(n: number): number {
  const s = String(n)
  if (s.includes("e-")) return Number(s.split("e-")[1])
  return s.includes(".") ? s.split(".")[1]!.length : 0
}

export function clamp(value: number, { min = -Infinity, max = Infinity }: NumberBounds): number {
  return Math.min(max, Math.max(min, value))
}

/** Soma passos evitando erro de ponto flutuante (0.1 + 0.2) e respeitando limites. */
export function stepValue(value: number, direction: 1 | -1, { min, max, step = 1 }: NumberBounds, multiplier = 1): number {
  const d = Math.max(decimals(step), decimals(value))
  const next = Number((value + direction * step * multiplier).toFixed(d))
  return clamp(next, { min, max })
}

/** Interpreta texto digitado aceitando virgula decimal (pt-BR). Vazio ou invalido -> null. */
export function parseNumber(text: string): number | null {
  const t = text.trim().replace(/\s/g, "").replace(",", ".")
  if (t === "" || t === "-" || t === "." || t === "-.") return null
  const n = Number(t)
  return Number.isFinite(n) ? n : null
}

export function formatNumber(value: number | null, fractionDigits?: number): string {
  if (value === null) return ""
  const s = fractionDigits === undefined ? String(value) : value.toFixed(fractionDigits)
  return s.replace(".", ",")
}
