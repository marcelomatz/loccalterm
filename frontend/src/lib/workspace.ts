// Estado puro das abas e paineis do loccalTERM. Cada folha de painel e o id de uma sessao PTY.
import { cycleLeaf, focusAfterRemoval, hasLeaf, leaf, leaves, removeLeaf, setRatio, splitLeaf, type PaneNode, type SplitDirection } from "@loccal/ui/lib/pane-tree"
import { activeAfterClose, moveTab } from "@loccal/ui/lib/tab-order"

export type Tab = { id: string; title: string; root: PaneNode; activeLeaf: string }
export type Workspace = { tabs: Tab[]; activeTab: string }

export const emptyWorkspace: Workspace = { tabs: [], activeTab: "" }

export function addTab(ws: Workspace, sessionId: string, title: string): Workspace {
  const tab: Tab = { id: `tab-${sessionId}`, title, root: leaf(sessionId), activeLeaf: sessionId }
  return { tabs: [...ws.tabs, tab], activeTab: tab.id }
}

export function tabOfLeaf(ws: Workspace, leafId: string): Tab | undefined {
  return ws.tabs.find((t) => hasLeaf(t.root, leafId))
}

export function activeTab(ws: Workspace): Tab | undefined {
  return ws.tabs.find((t) => t.id === ws.activeTab)
}

function mapTab(ws: Workspace, tabId: string, fn: (t: Tab) => Tab): Workspace {
  return { ...ws, tabs: ws.tabs.map((t) => (t.id === tabId ? fn(t) : t)) }
}

export function selectTab(ws: Workspace, tabId: string): Workspace {
  return ws.tabs.some((t) => t.id === tabId) ? { ...ws, activeTab: tabId } : ws
}

export function cycleTab(ws: Workspace, delta: 1 | -1): Workspace {
  if (ws.tabs.length < 2) return ws
  const i = ws.tabs.findIndex((t) => t.id === ws.activeTab)
  return { ...ws, activeTab: ws.tabs[(i + delta + ws.tabs.length) % ws.tabs.length].id }
}

export function setActiveLeaf(ws: Workspace, leafId: string): Workspace {
  const tab = tabOfLeaf(ws, leafId)
  if (!tab) return ws
  return { ...mapTab(ws, tab.id, (t) => ({ ...t, activeLeaf: leafId })), activeTab: tab.id }
}

export function cyclePane(ws: Workspace, delta: 1 | -1): Workspace {
  const tab = activeTab(ws)
  if (!tab) return ws
  return mapTab(ws, tab.id, (t) => ({ ...t, activeLeaf: cycleLeaf(t.root, t.activeLeaf, delta) }))
}

/** Divide o painel ativo; a nova sessao ganha o foco. */
export function splitActive(ws: Workspace, newSessionId: string, direction: SplitDirection): Workspace {
  const tab = activeTab(ws)
  if (!tab) return ws
  return mapTab(ws, tab.id, (t) => ({ ...t, root: splitLeaf(t.root, t.activeLeaf, direction, newSessionId), activeLeaf: newSessionId }))
}

export function resizeSplit(ws: Workspace, splitId: string, ratio: number): Workspace {
  return { ...ws, tabs: ws.tabs.map((t) => ({ ...t, root: setRatio(t.root, splitId, ratio) })) }
}

/** Remove um painel. Se era o ultimo da aba, a aba tambem sai. */
export function removePane(ws: Workspace, leafId: string): Workspace {
  const tab = tabOfLeaf(ws, leafId)
  if (!tab) return ws
  const next = removeLeaf(tab.root, leafId)
  if (next === null) return closeTabOnly(ws, tab.id)
  const focus = tab.activeLeaf === leafId ? (focusAfterRemoval(tab.root, leafId) ?? leaves(next)[0]) : tab.activeLeaf
  return mapTab(ws, tab.id, (t) => ({ ...t, root: next, activeLeaf: focus }))
}

function closeTabOnly(ws: Workspace, tabId: string): Workspace {
  const nextActive = activeAfterClose(ws.tabs.map((t) => t.id), tabId, ws.activeTab) ?? ""
  return { tabs: ws.tabs.filter((t) => t.id !== tabId), activeTab: nextActive }
}

/** Sessoes que precisam ser encerradas ao fechar uma aba. */
export function sessionsOfTab(ws: Workspace, tabId: string): string[] {
  const tab = ws.tabs.find((t) => t.id === tabId)
  return tab ? leaves(tab.root) : []
}

export function removeTab(ws: Workspace, tabId: string): Workspace {
  return ws.tabs.some((t) => t.id === tabId) ? closeTabOnly(ws, tabId) : ws
}

export function renameTab(ws: Workspace, tabId: string, title: string): Workspace {
  const clean = title.trim()
  return clean ? mapTab(ws, tabId, (t) => ({ ...t, title: clean })) : ws
}

export function reorderTabs(ws: Workspace, fromId: string, toId: string): Workspace {
  return { ...ws, tabs: moveTab(ws.tabs, fromId, toId) }
}

// ---- Paineis de visualizacao: folhas cujo id comeca com "view:" nao sao sessoes PTY.
export const VIEWER_PREFIX = "view:"
export const isViewer = (leafId: string) => leafId.startsWith(VIEWER_PREFIX)

let viewerSeq = 0
export const newViewerId = () => `${VIEWER_PREFIX}${++viewerSeq}`

/** Primeiro visualizador da aba, se houver. */
export function viewerOfTab(tab: Tab | undefined): string | undefined {
  return tab ? leaves(tab.root).find(isViewer) : undefined
}

/** Folha de terminal da aba: a ativa, ou a primeira sessao quando o foco esta em um visualizador. */
export function terminalLeaf(tab: Tab | undefined): string {
  if (!tab) return ""
  return isViewer(tab.activeLeaf) ? (leaves(tab.root).find((l) => !isViewer(l)) ?? "") : tab.activeLeaf
}

/** Abre um visualizador ao lado do terminal da aba (sem tirar o foco do terminal). */
export function addViewer(ws: Workspace, tabId: string, viewerId: string): Workspace {
  return mapTab(ws, tabId, (t) => {
    const anchor = terminalLeaf(t) || t.activeLeaf
    return { ...t, root: splitLeaf(t.root, anchor, "row", viewerId) }
  })
}

/** Fecha visualizadores de abas que ficaram sem nenhum terminal. Devolve tambem os ids removidos. */
export function pruneViewerOnly(ws: Workspace): { ws: Workspace; removed: string[] } {
  const removed: string[] = []
  let next = ws
  for (const tab of ws.tabs) {
    const ls = leaves(tab.root)
    if (ls.length > 0 && ls.every(isViewer)) {
      removed.push(...ls)
      next = closeTabOnly(next, tab.id)
    }
  }
  return { ws: next, removed }
}
