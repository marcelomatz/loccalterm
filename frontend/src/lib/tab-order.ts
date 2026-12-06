// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Reordenacao de abas (puro).

/** Move o item `fromId` para a posicao de `toId`. Ids desconhecidos ou iguais nao alteram a lista. */
export function moveTab<T extends { id: string }>(tabs: T[], fromId: string, toId: string): T[] {
  if (fromId === toId) return tabs
  const from = tabs.findIndex((t) => t.id === fromId)
  const to = tabs.findIndex((t) => t.id === toId)
  if (from === -1 || to === -1) return tabs
  const next = tabs.slice()
  const [item] = next.splice(from, 1)
  next.splice(to, 0, item)
  return next
}

/** Aba a ativar depois de fechar `closedId` (vizinha da direita, senao da esquerda). */
export function activeAfterClose(ids: string[], closedId: string, activeId: string): string | null {
  if (activeId !== closedId) return ids.includes(activeId) ? activeId : (ids[0] ?? null)
  const idx = ids.indexOf(closedId)
  const rest = ids.filter((id) => id !== closedId)
  if (rest.length === 0) return null
  return rest[Math.min(idx, rest.length - 1)]
}
