import * as React from "react"
import { AiPanel, type AiMessage, type AiPanelStatus } from "@loccal/ui/ai-panel"
import { api, type AIStatus, type EditorContext, type Settings } from "@/lib/api"
import { FileTypeIcon } from "@loccal/ui/file-type-icon"
import { EVENTS, on } from "@/lib/ipc"

type Props = {
  settings: Settings
  sessionId: string
  /** Arquivo aberto na aba ativa, lido na hora do envio (texto completo, selecao e linha). */
  getEditor: () => EditorContext | null
  /** Resumo do arquivo em foco, para mostrar ao usuario o que a IA enxerga. */
  chip: EditorContext | null
  onInsert: (command: string) => void
  onRun: (command: string) => void
  onOpenSettings: () => void
  labels: Record<string, string>
  errorText: (e: unknown) => string
}

type Chunk = { requestId: string; text: string }
type Failure = { requestId: string; code: string; message: string }

/** Painel do assistente local: so conversa quando a IA esta ligada; nunca executa nada sozinho. */
export function AiSidebar({ settings, sessionId, getEditor, chip, onInsert, onRun, onOpenSettings, labels, errorText }: Props) {
  const ai = settings.ai
  const [messages, setMessages] = React.useState<AiMessage[]>([])
  const [streaming, setStreaming] = React.useState(false)
  const [model, setModel] = React.useState(ai.defaultModel)
  const [status, setStatus] = React.useState<AIStatus | null>(null)
  const current = React.useRef("")
  const messagesRef = React.useRef(messages)
  messagesRef.current = messages

  React.useEffect(() => setModel((m) => (ai.enabledModels.includes(m) ? m : ai.defaultModel)), [ai.defaultModel, ai.enabledModels])

  const refresh = React.useCallback(() => {
    api.aiStatus().then(setStatus).catch(() => setStatus(null))
  }, [])
  React.useEffect(refresh, [refresh, ai.enabled, ai.host])

  React.useEffect(() => {
    const offs = [
      on<Chunk>(EVENTS.aiChunk, ({ requestId, text }) =>
        setMessages((ms) => ms.map((m) => (m.id === requestId ? { ...m, content: m.content + text } : m)))
      ),
      on<{ requestId: string }>(EVENTS.aiDone, ({ requestId }) => {
        if (requestId === current.current) setStreaming(false)
      }),
      on<Failure>(EVENTS.aiError, ({ requestId, code, message }) => {
        setMessages((ms) => ms.map((m) => (m.id === requestId ? { ...m, error: code === "canceled" ? undefined : errorText({ code, message }) } : m)))
        if (requestId === current.current) setStreaming(false)
        refresh()
      }),
    ]
    return () => offs.forEach((off) => off())
  }, [refresh, errorText])

  const send = (prompt: string) => {
    const id = crypto.randomUUID()
    const history = messagesRef.current.filter((m) => !m.error && m.content).map((m) => ({ role: m.role, content: m.content }))
    current.current = id
    setStreaming(true)
    setMessages((ms) => [...ms, { id: id + "-u", role: "user", content: prompt }, { id, role: "assistant", content: "" }])
    api
      .aiAsk({ requestId: id, sessionId, prompt, model, history, editor: ai.context.openFile ? getEditor() : null })
      .catch((e) => {
        setMessages((ms) => ms.map((m) => (m.id === id ? { ...m, error: errorText(e) } : m)))
        setStreaming(false)
      })
  }

  const panelStatus: AiPanelStatus = !ai.enabled
    ? "disabled"
    : ai.enabledModels.length === 0
      ? "no-model"
      : status?.state === "offline"
        ? "offline"
        : "ready"

  const chipName = chip ? (chip.path.split(/[\\/]/).pop() ?? chip.path) : ""
  return (
    <aside data-slot="ai-sidebar" className="flex h-full w-96 shrink-0 flex-col border-l bg-sidebar">
      {panelStatus === "ready" && ai.context.openFile ? (
        <div data-slot="ai-context" aria-label={labels.ctxTitle} className="flex h-7 shrink-0 items-center gap-1.5 border-b px-3 text-[11px] text-muted-foreground">
          {chip ? (
            <>
              <FileTypeIcon name={chipName} className="size-3.5 shrink-0" />
              <span className="min-w-0 truncate font-medium text-foreground" title={chip.path}>{chipName}</span>
              {chip.line ? <span className="shrink-0 tabular">{labels.ctxLine.replace("{n}", String(chip.line))}</span> : null}
              {chip.selection ? <span className="shrink-0 tabular">{labels.ctxSel.replace("{n}", String(chip.selection.length))}</span> : null}
              {chip.dirty ? <span className="shrink-0">{labels.ctxDirty}</span> : null}
            </>
          ) : (
            <span className="truncate">{labels.ctxNone}</span>
          )}
        </div>
      ) : null}
      <div className="min-h-0 flex-1">
      <AiPanel
        status={panelStatus}
        messages={messages}
        streaming={streaming}
        models={ai.enabledModels}
        model={model}
        onModelChange={setModel}
        onSend={send}
        onAbort={() => void api.aiCancel(current.current)}
        onClear={() => setMessages([])}
        onInsertCommand={onInsert}
        onRunCommand={onRun}
        onOpenSettings={onOpenSettings}
        onRetry={refresh}
        labels={labels}
      />
      </div>
    </aside>
  )
}
