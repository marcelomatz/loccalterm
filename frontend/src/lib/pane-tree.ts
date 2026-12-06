// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Arvore de paineis imutavel (splits recursivos). Sem dependencias de React:
// toda operacao devolve uma nova raiz e preserva por referencia os nos inalterados.

export type SplitDirection = "row" | "column"

export type PaneLeaf = { type: "leaf"; id: string }

export type PaneSplit = {
  type: "split"
  id: string
  /** "row" coloca os filhos lado a lado; "column" empilha. */
  direction: SplitDirection
  /** Fracao do espaco ocupada por `first`, entre MIN_RATIO e MAX_RATIO. */
  ratio: number
  first: PaneNode
  second: PaneNode
}

export type PaneNode = PaneLeaf | PaneSplit

export const MIN_RATIO = 0.1
export const MAX_RATIO = 0.9

export function clampRatio(ratio: number): number {
  if (!Number.isFinite(ratio)) return 0.5
  return Math.min(MAX_RATIO, Math.max(MIN_RATIO, ratio))
}

export function leaf(id: string): PaneLeaf {
  return { type: "leaf", id }
}

/** Ids das folhas na ordem visual (primeiro -> segundo). */
export function leaves(node: PaneNode): string[] {
  if (node.type === "leaf") return [node.id]
  return [...leaves(node.first), ...leaves(node.second)]
}

export function hasLeaf(node: PaneNode, id: string): boolean {
  if (node.type === "leaf") return node.id === id
  return hasLeaf(node.first, id) || hasLeaf(node.second, id)
}

/**
 * Divide a folha `leafId`: ela vira `first` e a nova folha `newLeafId` vira `second`.
 * `splitId` identifica o novo no de divisao. Se `leafId` nao existir, devolve a mesma raiz.
 */
export function splitLeaf(
  root: PaneNode,
  leafId: string,
  direction: SplitDirection,
  newLeafId: string,
  splitId: string = `split-${newLeafId}`
): PaneNode {
  if (root.type === "leaf") {
    if (root.id !== leafId) return root
    return { type: "split", id: splitId, direction, ratio: 0.5, first: root, second: leaf(newLeafId) }
  }
  const first = splitLeaf(root.first, leafId, direction, newLeafId, splitId)
  if (first !== root.first) return { ...root, first }
  const second = splitLeaf(root.second, leafId, direction, newLeafId, splitId)
  if (second !== root.second) return { ...root, second }
  return root
}

/**
 * Remove a folha `leafId`; o irmao assume o lugar da divisao pai.
 * Devolve `null` quando a ultima folha e removida.
 */
export function removeLeaf(root: PaneNode, leafId: string): PaneNode | null {
  if (root.type === "leaf") return root.id === leafId ? null : root
  if (root.first.type === "leaf" && root.first.id === leafId) return root.second
  if (root.second.type === "leaf" && root.second.id === leafId) return root.first
  const first = removeLeaf(root.first, leafId)
  if (first !== root.first) return first === null ? root.second : { ...root, first }
  const second = removeLeaf(root.second, leafId)
  if (second !== root.second) return second === null ? root.first : { ...root, second }
  return root
}

/** Ajusta a proporcao de uma divisao (com clamp). */
export function setRatio(root: PaneNode, splitId: string, ratio: number): PaneNode {
  if (root.type === "leaf") return root
  if (root.id === splitId) {
    const next = clampRatio(ratio)
    return next === root.ratio ? root : { ...root, ratio: next }
  }
  const first = setRatio(root.first, splitId, ratio)
  if (first !== root.first) return { ...root, first }
  const second = setRatio(root.second, splitId, ratio)
  if (second !== root.second) return { ...root, second }
  return root
}

/** Proxima folha (delta = 1) ou anterior (delta = -1), circular. */
export function cycleLeaf(root: PaneNode, currentId: string, delta: 1 | -1): string {
  const ids = leaves(root)
  const idx = ids.indexOf(currentId)
  if (idx === -1) return ids[0]
  return ids[(idx + delta + ids.length) % ids.length]
}

/** Folha a ser focada depois de remover `removedId` (a vizinha na ordem visual). */
export function focusAfterRemoval(before: PaneNode, removedId: string): string | null {
  const ids = leaves(before)
  const idx = ids.indexOf(removedId)
  if (idx === -1 || ids.length <= 1) return null
  return ids[idx === 0 ? 1 : idx - 1]
}
