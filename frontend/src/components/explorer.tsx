import * as React from "react"
import { ArrowUpIcon, ChevronLeftIcon, GitBranchIcon, PanelLeftIcon, RefreshIcon, TerminalIcon } from "@loccal/ui/icons"
import { Button } from "@loccal/ui/button"
import { FileTree, type FileNode } from "@loccal/ui/file-tree"
import { Badge } from "@loccal/ui/badge"
import { api, type Inspection, type WorkspaceEntry } from "@/lib/api"
import { formatBytes } from "@loccal/ui/lib/format"

type Props = {
  /** Pasta inicial (diretorio da sessao ativa). Vazio = pasta do usuario. */
  startDir: string
  /** Escreve `cd` no terminal ativo. */
  onCd: (dir: string) => void
  /** Abre um arquivo no visualizador (clique em um arquivo). */
  onOpenFile?: (path: string) => void
  /** Pedido para mostrar uma pasta (`loccal <pasta>`); `n` muda a cada pedido. */
  jumpTo?: { dir: string; n: number } | null
  labels: { title: string; up: string; refresh: string; cd: string; changes: string; notRepo: string; collapse: string; expand: string; resize: string }
  treeLabels: { loading: string; empty: string; status: Record<"modified" | "added" | "deleted" | "untracked" | "renamed" | "conflict", string> }
  errorText: (e: unknown) => string
}

const MIN_W = 180
const MAX_W = 640
const DEFAULT_W = 256
const KEY_W = "loccalterm.explorer.width"
const KEY_COLLAPSED = "loccalterm.explorer.collapsed"

function readWidth(): number {
  try {
    const n = Number(localStorage.getItem(KEY_W))
    return Number.isFinite(n) && Math.min(MAX_W, Math.max(MIN_W, n)) === n ? n : DEFAULT_W
  } catch {
    return DEFAULT_W
  }
}

function toNode(e: WorkspaceEntry): FileNode {
  return { path: e.path, name: e.name, isDir: e.isDir, sizeLabel: e.isDir ? undefined : formatBytes(e.sizeBytes), gitStatus: e.gitStatus || undefined }
}

/** Explorador de arquivos com estado do git; pastas carregam sob demanda. Redimensionavel e recolhivel. */
export function Explorer({ startDir, onCd, onOpenFile, jumpTo, labels, treeLabels, errorText }: Props) {
  const [root, setRoot] = React.useState(startDir)
  const [insp, setInsp] = React.useState<Inspection | null>(null)
  const [children, setChildren] = React.useState<Record<string, FileNode[]>>({})
  const [expanded, setExpanded] = React.useState<string[]>([])
  const [error, setError] = React.useState<string | null>(null)
  const [selected, setSelected] = React.useState<string | undefined>()
  const [width, setWidth] = React.useState(readWidth)
  const [collapsed, setCollapsed] = React.useState(() => {
    try {
      return localStorage.getItem(KEY_COLLAPSED) === "1"
    } catch {
      return false
    }
  })
  React.useEffect(() => {
    try {
      localStorage.setItem(KEY_W, String(width))
      localStorage.setItem(KEY_COLLAPSED, collapsed ? "1" : "0")
    } catch {
      /* armazenamento indisponivel: o estado vale so nesta sessao */
    }
  }, [width, collapsed])

  const clamp = (w: number) => Math.min(MAX_W, Math.max(MIN_W, Math.round(w)))
  const startDrag = (e: React.PointerEvent<HTMLDivElement>) => {
    e.preventDefault()
    const el = e.currentTarget
    const left = (el.parentElement as HTMLElement).getBoundingClientRect().left
    el.setPointerCapture(e.pointerId)
    const move = (ev: PointerEvent) => setWidth(clamp(ev.clientX - left))
    const up = () => {
      el.removeEventListener("pointermove", move)
      el.removeEventListener("pointerup", up)
      el.removeEventListener("pointercancel", up)
    }
    el.addEventListener("pointermove", move)
    el.addEventListener("pointerup", up)
    el.addEventListener("pointercancel", up)
  }
  const onResizeKey = (e: React.KeyboardEvent) => {
    const step = e.shiftKey ? 48 : 16
    if (e.key === "ArrowLeft") setWidth((w) => clamp(w - step))
    else if (e.key === "ArrowRight") setWidth((w) => clamp(w + step))
    else if (e.key === "Home") setWidth(MIN_W)
    else if (e.key === "End") setWidth(MAX_W)
    else if (e.key === "Enter") setWidth(DEFAULT_W)
    else return
    e.preventDefault()
  }

  React.useEffect(() => setRoot(startDir), [startDir])
  React.useEffect(() => {
    if (jumpTo) setRoot(jumpTo.dir)
  }, [jumpTo])

  const load = React.useCallback(
    async (dir: string, force = false) => {
      try {
        const r = await api.inspectDir(dir, force)
        setInsp(r)
        setChildren({})
        setExpanded([])
        setError(null)
      } catch (e) {
        setError(errorText(e))
      }
    },
    []
  )
  React.useEffect(() => void load(root), [root, load])

  const loadChildren = React.useCallback(async (node: FileNode) => {
    try {
      const r = await api.inspectDir(node.path)
      setChildren((m) => ({ ...m, [node.path]: (r.entries ?? []).map(toNode) }))
    } catch {
      setChildren((m) => ({ ...m, [node.path]: [] }))
    }
  }, [])

  const withChildren = React.useCallback(
    (n: FileNode): FileNode => (n.isDir && children[n.path] ? { ...n, children: children[n.path].map(withChildren) } : n),
    [children]
  )
  const nodes = (insp?.entries ?? []).map(toNode).map(withChildren)

  if (collapsed) {
    return (
      <aside data-slot="explorer" data-collapsed="true" className="flex h-full w-9 shrink-0 flex-col items-center border-r bg-sidebar py-1">
        <Button variant="ghost" size="icon-sm" aria-label={labels.expand} title={labels.expand} aria-expanded={false} onClick={() => setCollapsed(false)}>
          <PanelLeftIcon />
        </Button>
      </aside>
    )
  }

  return (
    <aside data-slot="explorer" data-collapsed="false" style={{ width }} className="relative flex h-full shrink-0 flex-col border-r bg-sidebar">
      <div
        role="separator"
        aria-orientation="vertical"
        aria-label={labels.resize}
        aria-valuemin={MIN_W}
        aria-valuemax={MAX_W}
        aria-valuenow={width}
        tabIndex={0}
        onPointerDown={startDrag}
        onKeyDown={onResizeKey}
        onDoubleClick={() => setWidth(DEFAULT_W)}
        className="absolute inset-y-0 -right-[3px] z-20 w-[6px] cursor-col-resize touch-none outline-none transition-colors hover:bg-brand/40 focus-visible:bg-brand/60 active:bg-brand/60"
      />
      <header className="flex h-8 shrink-0 items-center gap-1 border-b px-2 text-xs">
        <Button variant="ghost" size="icon-sm" aria-label={labels.up} disabled={!insp?.parent} onClick={() => insp?.parent && setRoot(insp.parent)}>
          <ArrowUpIcon />
        </Button>
        <span className="min-w-0 flex-1 truncate font-medium" title={insp?.cwd}>{insp?.cwd.split(/[\\/]/).filter(Boolean).pop() ?? labels.title}</span>
        <Button variant="ghost" size="icon-sm" aria-label={labels.cd} disabled={!insp} onClick={() => insp && onCd(insp.cwd)}>
          <TerminalIcon />
        </Button>
        <Button variant="ghost" size="icon-sm" aria-label={labels.refresh} onClick={() => void load(root, true)}>
          <RefreshIcon />
        </Button>
        <Button variant="ghost" size="icon-sm" aria-label={labels.collapse} title={labels.collapse} aria-expanded onClick={() => setCollapsed(true)}>
          <ChevronLeftIcon />
        </Button>
      </header>
      <div className="flex h-7 shrink-0 items-center gap-2 border-b px-2 text-[11px] text-muted-foreground">
        {insp?.isGitRepo ? (
          <>
            <GitBranchIcon className="size-3.5" />
            <span className="min-w-0 truncate font-mono">{insp.gitBranch}</span>
            {insp.changeCount > 0 ? <Badge variant="secondary" className="ml-auto tabular">{insp.changeCount} {labels.changes}</Badge> : null}
          </>
        ) : (
          <span>{labels.notRepo}</span>
        )}
      </div>
      <div className="scrollbar-discreet min-h-0 flex-1 overflow-y-auto p-1">
        {error ? <p role="alert" className="p-2 text-xs text-destructive">{error}</p> : null}
        <FileTree
          nodes={nodes}
          expanded={expanded}
          onExpandedChange={setExpanded}
          onExpand={(n) => void loadChildren(n)}
          selectedPath={selected}
          onSelect={(n) => {
            if (n.isDir) return
            setSelected(n.path)
            onOpenFile?.(n.path)
          }}
          renderActions={(n) =>
            n.isDir ? (
              <Button variant="ghost" size="icon-xs" aria-label={labels.cd} onClick={() => onCd(n.path)}>
                <TerminalIcon />
              </Button>
            ) : null
          }
          aria-label={labels.title}
          labels={treeLabels}
        />
      </div>
    </aside>
  )
}
