// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Ordenacao e selecao puras da DataTable (testaveis sem DOM).

export type SortDir = "asc" | "desc"
export type SortState = { key: string; dir: SortDir } | null

/** Ciclo do clique no cabecalho: nenhum -> asc -> desc -> nenhum. Outra coluna reinicia em asc. */
export function nextSort(current: SortState, key: string): SortState {
  if (!current || current.key !== key) return { key, dir: "asc" }
  if (current.dir === "asc") return { key, dir: "desc" }
  return null
}

const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: "base" })

export function compareValues(a: unknown, b: unknown): number {
  const an = a === null || a === undefined
  const bn = b === null || b === undefined
  if (an || bn) return an === bn ? 0 : an ? 1 : -1
  if (typeof a === "number" && typeof b === "number") return a - b
  if (a instanceof Date && b instanceof Date) return a.getTime() - b.getTime()
  if (typeof a === "boolean" && typeof b === "boolean") return Number(a) - Number(b)
  return collator.compare(String(a), String(b))
}

/** Ordena sem mutar; estavel; vazios (null/undefined) sempre por ultimo, em qualquer direcao. */
export function sortRows<T>(rows: readonly T[], sort: SortState, value: (row: T, key: string) => unknown): T[] {
  if (!sort) return [...rows]
  const sign = sort.dir === "asc" ? 1 : -1
  return rows
    .map((row, index) => ({ row, index, v: value(row, sort.key) }))
    .sort((x, y) => {
      const xn = x.v === null || x.v === undefined
      const yn = y.v === null || y.v === undefined
      if (xn || yn) return xn === yn ? x.index - y.index : xn ? 1 : -1
      return compareValues(x.v, y.v) * sign || x.index - y.index
    })
    .map((x) => x.row)
}

/** Alterna um id em um conjunto de selecao sem mutar. */
export function toggleSelected(selected: ReadonlySet<string>, id: string): Set<string> {
  const next = new Set(selected)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  return next
}

/** Seleciona o intervalo entre dois ids na ordem visivel (Shift+clique). */
export function selectRange(order: readonly string[], selected: ReadonlySet<string>, from: string, to: string): Set<string> {
  const a = order.indexOf(from)
  const b = order.indexOf(to)
  if (a < 0 || b < 0) return new Set(selected)
  const [lo, hi] = a <= b ? [a, b] : [b, a]
  const next = new Set(selected)
  for (let i = lo; i <= hi; i++) next.add(order[i]!)
  return next
}

export type AllState = "none" | "some" | "all"
export function allState(order: readonly string[], selected: ReadonlySet<string>): AllState {
  if (order.length === 0) return "none"
  const n = order.filter((id) => selected.has(id)).length
  return n === 0 ? "none" : n === order.length ? "all" : "some"
}
