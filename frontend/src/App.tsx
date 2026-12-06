import * as React from "react"
import { ActivityIcon, BotIcon, FolderTreeIcon, HistoryIcon, SettingsIcon, SplitHorizontalIcon, SplitVerticalIcon, TerminalSquareIcon, XIcon } from "@loccal/ui/icons"
import { TitleBar, WindowBody, WindowFrame } from "@loccal/ui/window-frame"
import { StatusBar, StatusBarItem, StatusBarSpacer, StatusDot } from "@loccal/ui/status-bar"
import { LocaleSwitch } from "@loccal/ui/locale-switch"
import { TerminalTabs, type TerminalTab } from "@loccal/ui/terminal-tabs"
import { PaneTree } from "@loccal/ui/pane-tree"
import { NewTabMenu } from "@/components/new-tab-menu"
import { FileViewer } from "@/components/file-viewer"
import { HistoryPalette, type HistoryItem } from "@loccal/ui/history-palette"
import { Button } from "@loccal/ui/button"
import { Tooltip, TooltipContent, TooltipTrigger } from "@loccal/ui/tooltip"
import type { TerminalViewHandle } from "@loccal/ui/terminal-view"
import { TerminalPane } from "@/components/terminal-pane"
import { Explorer } from "@/components/explorer"
import { AiSidebar } from "@/components/ai-sidebar"
import { TelemetryDialog } from "@/components/telemetry-dialog"
import { SettingsDialog } from "@/components/settings-dialog"
import { api, fixSettings, type EditorContext, type Session, type Settings, type Telemetry } from "@/lib/api"
import { parseAppError, windowControls } from "@/lib/ipc"
import { localizeError } from "@/lib/errors"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@loccal/ui/dialog"
import { EVENTS, on } from "@/lib/ipc"
import { forgetSession, onSessionExit, startPtyBus } from "@/lib/ptybus"
import { shellTabName } from "@loccal/ui/lib/shell-meta"
import { useLocale, useT } from "@loccal/ui/lib/i18n"
import { quoteForShell } from "@loccal/ui/lib/shell-meta"
import { leaves } from "@loccal/ui/lib/pane-tree"
import * as W from "@/lib/workspace"
import { dict } from "./i18n-app"

startPtyBus()

export function App() {
  const t = useT(dict)
  const { locale, setLocale } = useLocale()
  const [explorerOpen, setExplorerOpen] = React.useState(false)
  const [aiOpen, setAiOpen] = React.useState(false)
  const [settingsOpen, setSettingsOpen] = React.useState(false)
  const [telemetryOpen, setTelemetryOpen] = React.useState(false)
  const [ws, setWs] = React.useState<W.Workspace>(W.emptyWorkspace)
  const [sessions, setSessions] = React.useState<Record<string, Session>>({})
  const [settings, setSettings] = React.useState<Settings | null>(null)
  const [shells, setShells] = React.useState<string[]>([])
  const [version, setVersion] = React.useState("")
  const [telemetry, setTelemetry] = React.useState<Telemetry | null>(null)
  const [error, setError] = React.useState<string | null>(null)
  const [maximised, setMaximised] = React.useState(false)
  const [historyOpen, setHistoryOpen] = React.useState(false)
  const [query, setQuery] = React.useState("")
  const [items, setItems] = React.useState<HistoryItem[]>([])
  const handles = React.useRef(new Map<string, TerminalViewHandle>())
  // Visualizadores abertos: id da folha (view:N) -> arquivo. Nao sao sessoes PTY.
  const [viewers, setViewers] = React.useState<Record<string, { path: string; line?: number; edit?: boolean; seq: number }>>({})
  const viewersRef = React.useRef(viewers)
  viewersRef.current = viewers
  const dirtyRef = React.useRef<Record<string, boolean>>({})
  const editorCtxRef = React.useRef<Record<string, EditorContext | null>>({})
  const [editorChip, setEditorChip] = React.useState<Record<string, EditorContext | null>>({})
  const [pendingDiscard, setPendingDiscard] = React.useState<(() => void) | null>(null)
  const [explorerJump, setExplorerJump] = React.useState<{ dir: string; n: number } | null>(null)
  const wsRef = React.useRef(ws)
  wsRef.current = ws

  const errText = React.useCallback((e: unknown) => localizeError(t, e), [t])
  const opening = React.useRef(0)
  const defaultShellRef = React.useRef("")
  // shellPath vazio = automatico; indefinido = shell padrao das configuracoes.
  const open = React.useCallback(async (mode: "tab" | "right" | "down", shellPath?: string) => {
    opening.current++
    try {
      const cwd = mode === "tab" ? "" : (wsRef.current && sessionsRef.current[W.terminalLeaf(W.activeTab(wsRef.current))]?.cwd) || ""
      const s = await api.openSession(shellPath ?? defaultShellRef.current, cwd, 0, 0)
      setSessions((m) => ({ ...m, [s.id]: s }))
      setWs((w) => {
        if (mode === "tab") return W.addTab(w, s.id, shellTabName(s.shell))
        const tab = W.activeTab(w)
        const focused = W.setActiveLeaf(w, tab && W.isViewer(tab.activeLeaf) ? W.terminalLeaf(tab) : (tab?.activeLeaf ?? ""))
        return W.splitActive(focused, s.id, mode === "right" ? "row" : "column")
      })
      setError(null)
    } catch (e) {
      setError(`${t("err.open")}: ${localizeError(t, e)}`)
    } finally {
      opening.current--
    }
  }, [t])
  defaultShellRef.current = settings?.terminal.defaultShell ?? ""
  const sessionsRef = React.useRef(sessions)
  sessionsRef.current = sessions

  // Carga inicial: versao, shells, configuracoes e a primeira aba.
  const started = React.useRef(false)
  React.useEffect(() => {
    if (started.current) return
    started.current = true
    Promise.all([api.version(), api.shells(), api.settings()])
      .then(([v, s, cfg]) => {
        setVersion(v)
        setShells(s)
        setSettings(cfg)
        return open("tab", cfg.terminal.defaultShell)
      })
      .catch((e) => setError(errText(e)))
  }, [open])

  React.useEffect(() => on<Settings>(EVENTS.settings, (s) => setSettings(fixSettings(s))), [])
  const localeSynced = React.useRef(false)
  React.useEffect(() => {
    if (!settings) return
    if (!localeSynced.current) {
      localeSynced.current = true
      if (settings.locale !== locale) setLocale(settings.locale as typeof locale)
      return
    }
    if (settings.locale !== locale) void api.updateSettings({ ...settings, locale }).then(setSettings).catch(() => {})
  }, [locale, settings, setLocale])

  React.useEffect(
    () =>
      onSessionExit(({ sessionId, exitCode }) =>
        setSessions((m) => (m[sessionId] ? { ...m, [sessionId]: { ...m[sessionId], status: "exited", exitCode } } : m))
      ),
    []
  )

  React.useEffect(() => {
    const tick = () => api.telemetry().then(setTelemetry).catch(() => {})
    tick()
    const id = window.setInterval(tick, 5000)
    return () => window.clearInterval(id)
  }, [])

  const closePane = React.useCallback((leafId: string, force = false) => {
    if (W.isViewer(leafId)) {
      // Alteracoes nao salvas: pede confirmacao antes de descartar.
      if (!force && dirtyRef.current[leafId]) {
        setPendingDiscard(() => () => closePane(leafId, true))
        return
      }
      delete dirtyRef.current[leafId]
      setViewers((m) => {
        const { [leafId]: _gone, ...rest } = m
        return rest
      })
      setWs((w) => W.removePane(w, leafId))
      return
    }
    void api.closeSession(leafId).catch(() => {})
    forgetSession(leafId)
    setSessions((m) => {
      const { [leafId]: _gone, ...rest } = m
      return rest
    })
    setWs((w) => W.removePane(w, leafId))
  }, [])

  // Uma aba que perdeu o ultimo terminal nao fica so com o visualizador.
  React.useEffect(() => {
    const { removed } = W.pruneViewerOnly(ws)
    if (removed.length) removed.forEach((id) => closePane(id))
  }, [ws, closePane])

  // Abre (ou reaproveita) o visualizador da aba: ao lado do terminal, sem tirar o foco do terminal.
  const openFile = React.useCallback((path: string, line?: number, sessionId?: string, edit?: boolean) => {
    const w = wsRef.current
    const tab = (sessionId && W.tabOfLeaf(w, sessionId)) || W.activeTab(w)
    if (!tab) return
    const existing = W.viewerOfTab(tab)
    const id = existing ?? W.newViewerId()
    const apply = () => {
      setViewers((m) => ({ ...m, [id]: { path, line, edit, seq: (m[id]?.seq ?? 0) + 1 } }))
      if (!existing) setWs((cur) => W.addViewer(cur, tab.id, id))
    }
    // Trocar de arquivo com alteracoes nao salvas pede confirmacao.
    if (existing && dirtyRef.current[existing] && viewersRef.current[existing]?.path !== path) setPendingDiscard(() => apply)
    else apply()
  }, [])

  // `loccal <arquivo>` no terminal: o backend valida o token da sessao e emite este evento.
  React.useEffect(
    () =>
      on<{ sessionId: string; path: string; line: number; edit?: boolean }>(EVENTS.viewerOpen, ({ sessionId, path, line, edit }) => {
        // Pastas vao para o explorador; arquivos, para o visualizador.
        api
          .inspectDir(path)
          .then(() => {
            setExplorerOpen(true)
            setExplorerJump((j) => ({ dir: path, n: (j?.n ?? 0) + 1 }))
          })
          .catch(() => openFile(path, line || undefined, sessionId, edit))
      }),
    [openFile]
  )

  const closeTab = React.useCallback(
    (tabId: string) => {
      W.sessionsOfTab(wsRef.current, tabId).forEach((id) => closePane(id))
    },
    [closePane]
  )

  // Nunca deixa a janela sem terminal depois da carga inicial.
  React.useEffect(() => {
    if (started.current && settings && ws.tabs.length === 0 && opening.current === 0 && !error) void open("tab")
  }, [ws.tabs.length, settings, sessions, error, open])

  // Busca no historico (BM25 + fuzzy no backend).
  React.useEffect(() => {
    if (!historyOpen) return
    let live = true
    api
      .searchHistory(query, 30)
      .then((r) => live && setItems((r ?? []).map((c) => ({ id: c.id, command: c.command, execCount: c.execCount, executedMs: c.executedMs }))))
      .catch(() => live && setItems([]))
    return () => {
      live = false
    }
  }, [query, historyOpen])

  // Folha de terminal da aba ativa (o foco pode estar em um visualizador).
  const activeLeaf = W.terminalLeaf(W.activeTab(ws))
  const sendToActive = (text: string) => {
    if (activeLeaf) void api.write(activeLeaf, text).catch(() => {})
  }

  // Zoom da fonte do terminal: grava nas configuracoes (debounce) para valer na proxima abertura.
  const zoomTimer = React.useRef<number>(0)
  const zoom = React.useCallback((delta: number) => {
    setSettings((cur) => {
      if (!cur) return cur
      const size = delta === 0 ? 14 : Math.min(28, Math.max(8, cur.terminal.fontSize + delta))
      if (size === cur.terminal.fontSize) return cur
      const next = { ...cur, terminal: { ...cur.terminal, fontSize: size } }
      window.clearTimeout(zoomTimer.current)
      zoomTimer.current = window.setTimeout(() => void api.updateSettings(next).catch(() => {}), 600)
      return next
    })
  }, [])

  // Atalhos em captura para que o xterm nao os consuma.
  React.useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.ctrlKey && !e.shiftKey && !e.altKey && e.key === ",") {
        e.preventDefault()
        e.stopPropagation()
        setSettingsOpen(true)
        return
      }
      if (e.ctrlKey && !e.altKey && !e.metaKey && ["=", "+", "-", "_", "0"].includes(e.key)) {
        e.preventDefault()
        e.stopPropagation()
        zoom(e.key === "0" ? 0 : e.key === "-" || e.key === "_" ? -1 : 1)
        return
      }
      if (!e.ctrlKey || !e.shiftKey || e.altKey) return
      const k = e.key.toLowerCase()
      const act: Record<string, () => void> = {
        t: () => void open("tab"),
        d: () => void open("right"),
        e: () => void open("down"),
        w: () => wsRef.current && closePane(W.activeTab(wsRef.current)?.activeLeaf ?? ""),
        h: () => setHistoryOpen(true),
        a: () => setAiOpen((v) => !v),
        f: () => setExplorerOpen((v) => !v),
        m: () => setTelemetryOpen((v) => !v),
        arrowright: () => setWs((w) => W.cycleTab(w, 1)),
        arrowleft: () => setWs((w) => W.cycleTab(w, -1)),
        arrowdown: () => setWs((w) => W.cyclePane(w, 1)),
        arrowup: () => setWs((w) => W.cyclePane(w, -1)),
      }
      const fn = act[k]
      if (!fn) return
      e.preventDefault()
      e.stopPropagation()
      fn()
    }
    window.addEventListener("keydown", onKey, true)
    return () => window.removeEventListener("keydown", onKey, true)
  }, [open, closePane, zoom])

  // O diretorio acompanha o terminal ativo: o backend le o cwd do processo (e o que o shell informa por OSC 7 / prompt).
  React.useEffect(() => {
    if (!activeLeaf) return
    let live = true
    const tick = () =>
      api
        .sessionCwd(activeLeaf)
        .then((cwd) => live && cwd && setSessions((m) => (m[activeLeaf] && m[activeLeaf].cwd !== cwd ? { ...m, [activeLeaf]: { ...m[activeLeaf], cwd } } : m)))
        .catch(() => {})
    tick()
    const id = window.setInterval(tick, 1000)
    return () => {
      live = false
      window.clearInterval(id)
    }
  }, [activeLeaf])

  React.useEffect(() => {
    handles.current.get(activeLeaf)?.focus()
  }, [activeLeaf, ws.activeTab])

  const tabs: TerminalTab[] = ws.tabs.map((tab) => {
    const s = sessions[W.terminalLeaf(tab)]
    return { id: tab.id, title: tab.title, status: s?.status === "exited" ? "exited" : "running", exitCode: s?.exitCode }
  })
  const cfg = settings?.terminal
  const [confirmClose, setConfirmClose] = React.useState(false)
  const sessionCount = Object.keys(sessions).length
  const requestClose = () => (sessionCount >= 2 ? setConfirmClose(true) : windowControls.close())
  const winLabels = React.useMemo(() => ({ minimise: t("win.minimise"), maximise: t("win.maximise"), restore: t("win.restore"), close: t("win.close") }), [t])
  const toggleMaximise = () => {
    windowControls.toggleMaximise()
    setMaximised((m) => !m)
  }
  const IconBtn = ({ label, onClick, children }: { label: string; onClick: () => void; children: React.ReactNode }) => (
    <Tooltip>
      <TooltipTrigger render={<Button variant="ghost" size="icon-sm" aria-label={label} onClick={onClick} />}>{children}</TooltipTrigger>
      <TooltipContent>{label}</TooltipContent>
    </Tooltip>
  )

  return (
    <WindowFrame platform="windows" maximised={maximised} onMinimise={windowControls.minimise} onToggleMaximise={toggleMaximise} onClose={requestClose} labels={winLabels} className="h-screen w-screen">
      <TitleBar title="loccalTERM" icon={<TerminalSquareIcon />}>
        <IconBtn label={t("app.explorer")} onClick={() => setExplorerOpen((v) => !v)}><FolderTreeIcon /></IconBtn>
        <IconBtn label={t("app.assistant")} onClick={() => setAiOpen((v) => !v)}><BotIcon /></IconBtn>
        <IconBtn label={t("app.history")} onClick={() => setHistoryOpen(true)}><HistoryIcon /></IconBtn>
        <IconBtn label={t("app.splitRight")} onClick={() => void open("right")}><SplitVerticalIcon /></IconBtn>
        <IconBtn label={t("app.splitDown")} onClick={() => void open("down")}><SplitHorizontalIcon /></IconBtn>
        <IconBtn label={t("app.telemetry")} onClick={() => setTelemetryOpen(true)}><ActivityIcon /></IconBtn>
        <IconBtn label={t("app.settings")} onClick={() => setSettingsOpen(true)}><SettingsIcon /></IconBtn>
        <LocaleSwitch label={t("locale.label")} />
      </TitleBar>
      <TerminalTabs
        tabs={tabs}
        activeId={ws.activeTab}
        onSelect={(id) => setWs((w) => W.selectTab(w, id))}
        onClose={closeTab}
        onRename={(id, title) => setWs((w) => W.renameTab(w, id, title))}
        onReorder={(next) => setWs((w) => ({ ...w, tabs: next.map((n) => w.tabs.find((x) => x.id === n.id)!) }))}
        trailing={<NewTabMenu shells={shells} defaultShell={settings?.terminal.defaultShell ?? ""} onPick={(sh) => void open("tab", sh)} label={t("app.newTab")} autoLabel={t("app.auto")} heading={t("app.shell")} />}
        labels={{ new: t("app.newTab"), close: t("app.closeTab"), rename: t("app.renameTab") }}
      />
      <WindowBody className="bg-background">
        {explorerOpen ? (
          <Explorer
            startDir={sessions[activeLeaf]?.cwd ?? ""}
            jumpTo={explorerJump}
            onOpenFile={(p) => openFile(p)}
            onCd={(dir) => sendToActive(`cd ${quoteForShell(sessions[activeLeaf]?.shell ?? "", dir)}\r`)}
            labels={{ title: t("app.explorer"), up: t("explorer.up"), refresh: t("explorer.refresh"), cd: t("explorer.cd"), changes: t("explorer.changes"), notRepo: t("explorer.notRepo"), collapse: t("explorer.collapse"), expand: t("explorer.expand"), resize: t("explorer.resize") }}
            treeLabels={{ loading: t("tree.loading"), empty: t("tree.empty"), status: { modified: t("git.modified"), added: t("git.added"), deleted: t("git.deleted"), untracked: t("git.untracked"), renamed: t("git.renamed"), conflict: t("git.conflict") } }}
            errorText={errText}
          />
        ) : null}
        <div className="relative min-h-0 min-w-0 flex-1">
        {error ? <p role="alert" className="absolute inset-x-0 top-2 z-10 mx-auto w-fit rounded-md border bg-card px-3 py-1.5 text-sm text-destructive">{error}</p> : null}
        {cfg
          ? ws.tabs.map((tab) => (
              <div key={tab.id} hidden={tab.id !== ws.activeTab} className="size-full min-h-0 min-w-0">
                <PaneTree
                  resizeLabel={t("pane.resize")}
                  root={tab.root}
                  activeId={tab.activeLeaf}
                  onActiveChange={(id) => setWs((w) => W.setActiveLeaf(w, id))}
                  onRatioChange={(id, r) => setWs((w) => W.resizeSplit(w, id, r))}
                  renderLeaf={(id, { active }) => W.isViewer(id) ? (
                    <FileViewer
                      key={id}
                      path={viewers[id]?.path ?? ""}
                      line={viewers[id]?.line}
                      edit={viewers[id]?.edit}
                      openSeq={viewers[id]?.seq}
                      fontFamily={cfg.fontFamily || undefined}
                      fontSize={cfg.fontSize}
                      onDirtyChange={(d) => {
                        dirtyRef.current[id] = d
                      }}
                      onContextChange={(c) => {
                        editorCtxRef.current[id] = c
                        // O texto completo fica so na ref; o painel da IA recebe um resumo (sem o texto).
                        setEditorChip((m) => {
                          const prev = m[id]
                          const next = c && { ...c, text: "" }
                          return prev && next && prev.path === next.path && prev.line === next.line && prev.selection === next.selection && prev.dirty === next.dirty && prev.editor === next.editor ? m : { ...m, [id]: next }
                        })
                      }}
                      onClose={() => closePane(id)}
                      onFocus={() => setWs((w) => W.setActiveLeaf(w, id))}
                      t={t}
                      errorText={errText}
                    />
                  ) : (
                    <div className="group/pane relative size-full min-h-0 min-w-0">
                      <TerminalPane
                        sessionId={id}
                        active={active && tab.id === ws.activeTab}
                        settings={cfg}
                        handleRef={(h) => (h ? handles.current.set(id, h) : handles.current.delete(id))}
                      />
                      {W.sessionsOfTab(ws, tab.id).length > 1 ? (
                        <button
                          type="button"
                          aria-label={t("app.closePane")}
                          title={t("app.closePane")}
                          onClick={() => closePane(id)}
                          className="absolute top-1 right-3 z-10 flex size-5 items-center justify-center rounded-sm bg-background/70 text-muted-foreground opacity-0 outline-none transition-opacity hover:bg-accent hover:text-foreground focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring/60 group-hover/pane:opacity-100"
                        >
                          <XIcon className="size-3" />
                        </button>
                      ) : null}
                    </div>
                  )}
                />
              </div>
            ))
          : null}
        </div>
        {aiOpen && settings ? (
          <AiSidebar
            settings={settings}
            sessionId={activeLeaf}
            getEditor={() => editorCtxRef.current[W.viewerOfTab(W.activeTab(wsRef.current)) ?? ""] ?? null}
            chip={editorChip[W.viewerOfTab(W.activeTab(ws)) ?? ""] ?? null}
            onInsert={(c) => sendToActive(c)}
            onRun={(c) => sendToActive(c + "\r")}
            onOpenSettings={() => setSettingsOpen(true)}
            errorText={errText}
            labels={{ title: t("ai.title"), placeholder: t("ai.placeholder"), send: t("ai.send"), stop: t("ai.stop"), clear: t("ai.clear"), model: t("ai.model"), disabledTitle: t("ai.disabledTitle"), disabledText: t("ai.disabledText"), offlineTitle: t("ai.offlineTitle"), offlineText: t("ai.offlineText"), noModelTitle: t("ai.noModelTitle"), noModelText: t("ai.noModelText"), openSettings: t("ai.openSettings"), retry: t("ai.retry"), emptyHint: t("ai.emptyHint"), ctxTitle: t("ai.ctxTitle"), ctxLine: t("ai.ctxLine"), ctxSel: t("ai.ctxSel"), ctxDirty: t("ai.ctxDirty"), ctxNone: t("ai.ctxNone") }}
          />
        ) : null}
      </WindowBody>
      <Dialog open={confirmClose} onOpenChange={setConfirmClose}>
        <DialogContent closeLabel={t("dialog.close")}>
          <DialogHeader>
            <DialogTitle>{t("confirm.title")}</DialogTitle>
            <DialogDescription>{t("confirm.text", { n: sessionCount })}</DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setConfirmClose(false)}>{t("confirm.cancel")}</Button>
            <Button variant="destructive" onClick={windowControls.close}>{t("confirm.close")}</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      <Dialog open={pendingDiscard !== null} onOpenChange={(o) => !o && setPendingDiscard(null)}>
        <DialogContent closeLabel={t("dialog.close")}>
          <DialogHeader>
            <DialogTitle>{t("unsaved.title")}</DialogTitle>
            <DialogDescription>{t("unsaved.text")}</DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setPendingDiscard(null)}>{t("unsaved.keep")}</Button>
            <Button
              variant="destructive"
              onClick={() => {
                const run = pendingDiscard
                setPendingDiscard(null)
                run?.()
              }}
            >
              {t("unsaved.discard")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      <TelemetryDialog open={telemetryOpen} onOpenChange={setTelemetryOpen} />
      {settings ? <SettingsDialog open={settingsOpen} onOpenChange={setSettingsOpen} settings={settings} shells={shells} onSaved={setSettings} /> : null}
      <HistoryPalette
        open={historyOpen}
        onOpenChange={setHistoryOpen}
        query={query}
        onQueryChange={setQuery}
        items={items}
        onInsert={(i) => sendToActive(i.command)}
        onRun={(i) => sendToActive(i.command + "\r")}
        labels={{ title: t("history.title"), description: t("history.description"), placeholder: t("history.placeholder"), empty: t("history.empty"), insert: t("history.insert"), run: t("history.run"), relative: { now: t("time.now"), minutes: t("time.minutes"), hours: t("time.hours"), days: t("time.days") } }}
      />
      <StatusBar density="compact">
        <StatusBarItem>
          <StatusDot tone={error ? "destructive" : "success"} />
          {sessions[activeLeaf]?.shell ? shellTabName(sessions[activeLeaf].shell) : "—"}
        </StatusBarItem>
        <StatusBarItem>{sessions[activeLeaf]?.cwd ?? ""}</StatusBarItem>
        <StatusBarSpacer />
        <StatusBarItem>{t("app.sessions", { n: telemetry?.activeSessions ?? leaves(ws.tabs[0]?.root ?? { type: "leaf", id: "" }).length })}</StatusBarItem>
        <StatusBarItem>{version ? `v${version}` : ""}</StatusBarItem>
      </StatusBar>
    </WindowFrame>
  )
}
