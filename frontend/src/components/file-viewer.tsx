import * as React from "react"
import { CodeView } from "@loccal/ui/code-view"
import { FileTypeIcon } from "@loccal/ui/file-type-icon"
import { Button } from "@loccal/ui/button"
import { XIcon } from "@loccal/ui/icons"
import { Toggle } from "@loccal/ui/toggle"
import { formatBytes } from "@loccal/ui/lib/format"
import { languageForFile } from "@loccal/ui/lib/syntax"
import { CodeEditor } from "@loccal/ui/code-editor"
import { api, type EditorContext, type FileContent } from "@/lib/api"
import { parseAppError } from "@/lib/ipc"
import { base64ToBytes, hexRows } from "@/lib/hexdump"

type Props = {
  path: string
  /** Linha a mostrar (vem de `loccal arquivo:42`). */
  line?: number
  /** Abre ja em modo de edicao (`loccal --edit`), se o arquivo for editavel. */
  edit?: boolean
  /** Muda a cada pedido de abertura (mesmo arquivo reaberto): reaplica `edit`. */
  openSeq?: number
  /** Fonte do codigo: a mesma do terminal. */
  fontFamily?: string
  fontSize?: number
  onClose: () => void
  /** Chamado ao receber o foco por clique ou teclado (o painel vira o ativo). */
  onFocus?: () => void
  /** Informa se ha alteracoes nao salvas (o app confirma antes de fechar ou trocar de arquivo). */
  onDirtyChange?: (dirty: boolean) => void
  /** Contexto de trabalho para o assistente: arquivo, texto atual, selecao e linha do cursor (null = nada a informar). */
  onContextChange?: (ctx: EditorContext | null) => void
  t: (key: string, vars?: Record<string, string | number>) => string
  errorText: (e: unknown) => string
}

type State = { status: "loading" } | { status: "error"; message: string } | { status: "ok"; file: FileContent }

const SAVE_HINT = "Ctrl+S"
const DEFAULT_FONT = 'ui-monospace, "Cascadia Code", "JetBrains Mono", Consolas, monospace'

/** Painel do visualizador: abre um arquivo conforme suas caracteristicas e, se for texto editavel, permite alterar e salvar. */
export function FileViewer({ path, line, edit, openSeq, fontFamily, fontSize = 13, onClose, onFocus, onDirtyChange, onContextChange, t, errorText }: Props) {
  const [state, setState] = React.useState<State>({ status: "loading" })
  const [wrap, setWrap] = React.useState(false)
  const [showSource, setShowSource] = React.useState(false)
  const [editing, setEditing] = React.useState(false)
  const [draft, setDraft] = React.useState("")
  const [saving, setSaving] = React.useState(false)
  const [saveError, setSaveError] = React.useState<{ message: string; conflict: boolean } | null>(null)
  const [savedAt, setSavedAt] = React.useState(0)
  const wantEdit = React.useRef(!!edit)
  const [caret, setCaret] = React.useState({ line: 0, selection: "" })

  const load = React.useCallback(() => {
    let live = true
    setState({ status: "loading" })
    setSaveError(null)
    api
      .openFile(path)
      .then((file) => {
        if (!live) return
        setState({ status: "ok", file })
        setDraft(file.text ?? "")
        setEditing(wantEdit.current && file.kind === "text" && !!file.writable)
      })
      .catch((e) => live && setState({ status: "error", message: errorText(e) }))
    return () => {
      live = false
    }
  }, [path, errorText])
  React.useEffect(() => load(), [load])

  const name = path.split(/[\\/]/).pop() ?? path
  const file = state.status === "ok" ? state.file : null
  const editable = file?.kind === "text" && !!file.writable
  const dirty = editing && file !== null && draft !== (file.text ?? "")
  const dirtyCb = React.useRef(onDirtyChange)
  dirtyCb.current = onDirtyChange
  React.useEffect(() => dirtyCb.current?.(dirty), [dirty])
  React.useEffect(() => () => dirtyCb.current?.(false), [])
  // Reabrir o mesmo arquivo com --edit liga a edicao sem recarregar.
  const editableRef = React.useRef(false)
  editableRef.current = editable
  React.useEffect(() => {
    wantEdit.current = !!edit
    if (edit && editableRef.current) setEditing(true)
  }, [edit, openSeq])
  const shown = editing ? draft : (file?.text ?? "")
  const lineCount = file?.kind === "text" ? shown.split("\n").length : 0
  const font = fontFamily || DEFAULT_FONT
  const lang = file?.kind === "text" ? languageForFile(name) : ""

  // Contexto para o assistente: o que o usuario esta vendo ou editando agora.
  const ctxCb = React.useRef(onContextChange)
  ctxCb.current = onContextChange
  React.useEffect(() => {
    if (file?.kind !== "text") return ctxCb.current?.(null)
    ctxCb.current?.({ path, language: lang, text: shown, selection: editing ? caret.selection : "", line: (editing ? caret.line : 0) || line || 0, dirty, editor: editing })
  }, [file, path, lang, shown, editing, caret, line, dirty])
  React.useEffect(() => () => ctxCb.current?.(null), [])
  // Selecao e cursor do editor (o textarea fica dentro do painel; os eventos sobem ate aqui).
  const trackCaret = (e: React.SyntheticEvent) => {
    const el = e.target as HTMLTextAreaElement
    if (el.tagName !== "TEXTAREA") return
    const a = el.selectionStart
    const b = el.selectionEnd
    const lineNo = el.value.slice(0, a).split("\n").length
    const selection = b > a ? el.value.slice(a, Math.min(b, a + 4000)) : ""
    setCaret((c) => (c.line === lineNo && c.selection === selection ? c : { line: lineNo, selection }))
  }

  const save = React.useCallback(
    async (overwrite = false) => {
      if (!file || !editing || saving) return
      setSaving(true)
      setSaveError(null)
      try {
        let expected = file.modMs
        if (overwrite) expected = (await api.openFile(path)).modMs
        const r = await api.saveFile({ path, text: draft, encoding: file.encoding ?? "utf-8", bom: !!file.bom, eol: file.eol ?? "lf", expectedModMs: expected })
        setState({ status: "ok", file: { ...file, size: r.size, modMs: r.modMs, text: draft } })
        setSavedAt(Date.now())
      } catch (e) {
        const msg = errorText(e)
        setSaveError({ message: msg, conflict: parseAppError(e).code === "file_changed" })
      } finally {
        setSaving(false)
      }
    },
    [file, editing, saving, path, draft, errorText]
  )

  // Confirmacao "Salvo" some sozinha.
  React.useEffect(() => {
    if (!savedAt) return
    const id = window.setTimeout(() => setSavedAt(0), 2000)
    return () => window.clearTimeout(id)
  }, [savedAt])

  return (
    <section
      data-slot="file-viewer"
      aria-label={name}
      onFocusCapture={onFocus}
      onMouseDownCapture={onFocus}
      onSelect={trackCaret}
      onKeyUp={trackCaret}
      onMouseUp={trackCaret}
      onKeyDown={(e) => {
        if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "s") {
          e.preventDefault()
          e.stopPropagation()
          void save()
        } else if (e.key === "Escape") {
          e.stopPropagation()
          onClose()
        }
      }}
      className="flex size-full min-h-0 min-w-0 flex-col bg-card"
    >
      <header className="flex h-8 shrink-0 items-center gap-2 border-b px-2 text-xs">
        <FileTypeIcon name={name} className="size-4" />
        <span className="min-w-0 truncate font-medium" title={path}>{name}</span>
        {dirty ? <span role="img" aria-label={t("viewer.modified")} title={t("viewer.modified")} className="size-2 shrink-0 rounded-full bg-brand" /> : null}
        {file ? (
          <span className="shrink-0 text-muted-foreground tabular">
            {lang && lang !== "plaintext" ? `${lang} · ` : ""}
            {formatBytes(file.size)}
            {file.kind === "text" ? ` · ${t("viewer.lines", { n: lineCount })}` : ""}
            {file.encoding && file.encoding !== "utf-8" ? ` · ${file.encoding}` : ""}
            {file.eol === "crlf" ? " · CRLF" : ""}
          </span>
        ) : null}
        <span className="flex-1" />
        {savedAt ? <span role="status" className="shrink-0 text-muted-foreground">{t("viewer.saved")}</span> : null}
        {file?.kind === "text" && !file.writable ? <span className="shrink-0 text-muted-foreground">{t(file.truncated ? "viewer.notEditableLarge" : "viewer.readOnly")}</span> : null}
        {file?.kind === "image" && file.text ? (
          <Toggle size="sm" pressed={showSource} onPressedChange={setShowSource} aria-label={showSource ? t("viewer.preview") : t("viewer.source")}>
            {showSource ? t("viewer.preview") : t("viewer.source")}
          </Toggle>
        ) : null}
        {(file?.kind === "text" && !editing) || (file?.kind === "image" && showSource) ? (
          <Toggle size="sm" pressed={wrap} onPressedChange={setWrap} aria-label={t("viewer.wrap")}>
            {t("viewer.wrap")}
          </Toggle>
        ) : null}
        {editable ? (
          <Toggle
            size="sm"
            pressed={editing}
            onPressedChange={(on) => {
              if (!on && dirty) return
              setEditing(on)
              setSaveError(null)
            }}
            aria-label={t("viewer.edit")}
            title={dirty ? t("viewer.saveFirst") : t("viewer.edit")}
          >
            {t("viewer.edit")}
          </Toggle>
        ) : null}
        {editing ? (
          <>
            <Button variant="ghost" size="xs" disabled={!dirty} onClick={() => setDraft(file?.text ?? "")}>
              {t("viewer.revert")}
            </Button>
            <Button size="xs" disabled={!dirty || saving} onClick={() => void save()} title={SAVE_HINT}>
              {t("viewer.save")}
            </Button>
          </>
        ) : null}
        <Button variant="ghost" size="icon-xs" aria-label={t("viewer.close")} onClick={onClose}>
          <XIcon />
        </Button>
      </header>
      {saveError ? (
        <div role="alert" className="flex shrink-0 items-center gap-2 border-b bg-destructive/10 px-3 py-1 text-xs text-destructive">
          <span className="min-w-0 flex-1 truncate">{saveError.message}</span>
          {saveError.conflict ? (
            <>
              <Button variant="outline" size="xs" onClick={() => void save(true)}>{t("viewer.overwrite")}</Button>
              <Button variant="outline" size="xs" onClick={() => load()}>{t("viewer.reload")}</Button>
            </>
          ) : null}
        </div>
      ) : null}
      <div className="min-h-0 flex-1" style={{ "--v-font": font, "--v-size": `${fontSize}px` } as React.CSSProperties}>
        {state.status === "loading" ? <p className="p-3 text-xs text-muted-foreground">{t("viewer.loading")}</p> : null}
        {state.status === "error" ? <p role="alert" className="p-3 text-xs text-destructive">{state.message}</p> : null}
        {file ? (
          editing ? (
            <CodeEditor value={draft} onValueChange={setDraft} onSave={() => void save()} fileName={file.name} style={{ fontFamily: font }} fontSize={fontSize} line={line} />
          ) : (
            <Body file={file} line={line} wrap={wrap} showSource={showSource} fontSize={fontSize} t={t} />
          )
        ) : null}
      </div>
    </section>
  )
}

const CODE_FONT = "font-[family-name:var(--v-font)] text-[length:var(--v-size)] [font-variant-ligatures:none]"

function Body({ file, line, wrap, showSource, fontSize, t }: { file: FileContent; line?: number; wrap: boolean; showSource: boolean; fontSize: number; t: Props["t"] }) {
  const lineHeight = Math.round(fontSize * 1.55)
  switch (file.kind) {
    case "empty":
      return <p className="p-3 text-xs text-muted-foreground">{t("viewer.empty")}</p>
    case "image":
      if (showSource && file.text !== undefined) return <CodeView code={file.text} fileName={file.name} wrap={wrap} lineHeight={lineHeight} className={CODE_FONT} />
      return (
        <div className="flex size-full items-center justify-center overflow-auto bg-[conic-gradient(var(--muted)_25%,transparent_0_50%,var(--muted)_0_75%,transparent_0)] bg-[length:16px_16px] p-3">
          <img src={file.dataUrl} alt={file.name} className="max-h-full max-w-full object-contain" />
        </div>
      )
    case "binary":
      return <Hex file={file} t={t} />
    default:
      return (
        <div className="flex size-full min-h-0 flex-col">
          {file.truncated ? <p className="shrink-0 border-b bg-muted/40 px-3 py-1 text-xs text-muted-foreground">{t("viewer.truncated", { n: formatBytes((file.text ?? "").length) })}</p> : null}
          <div className="min-h-0 flex-1">
            <CodeView code={file.text ?? ""} fileName={file.name} wrap={wrap} scrollToLine={line} lineHeight={lineHeight} className={CODE_FONT} aria-label={file.name} />
          </div>
        </div>
      )
  }
}

function Hex({ file, t }: { file: FileContent; t: Props["t"] }) {
  const rows = React.useMemo(() => hexRows(base64ToBytes(file.head ?? "")), [file.head])
  return (
    <div className="flex size-full min-h-0 flex-col">
      <p className="shrink-0 border-b bg-muted/40 px-3 py-1 text-xs text-muted-foreground">{t("viewer.binary", { n: file.head ? base64ToBytes(file.head).length : 0 })}</p>
      <div className={`scrollbar-discreet min-h-0 flex-1 overflow-auto p-3 leading-5 tabular ${CODE_FONT}`}>
        {rows.map((r) => (
          <div key={r.offset} className="flex gap-4 whitespace-pre">
            <span className="text-muted-foreground">{r.offset}</span>
            <span>{r.hex.join(" ").padEnd(47, " ")}</span>
            <span className="text-muted-foreground">{r.ascii}</span>
          </div>
        ))}
      </div>
    </div>
  )
}
