// Contrato tipado do backend. Espelha internal/domain e internal/application.
import { call } from "./ipc"

export type Session = { id: string; shell: string; cwd: string; cols: number; rows: number; startedMs: number; status: "running" | "exited"; exitCode: number }
export type CommandRecord = { id: string; sessionId: string; command: string; executedMs: number; execCount: number }
export type TerminalSettings = {
  defaultShell: string
  startupPath: string
  editorCmd: string
  scrollback: number
  presetId: string
  fontFamily: string
  fontSize: number
  lineHeight: number
  treeFontSize: number
  copyOnSelect: boolean
  cursorBlink: boolean
}
export type AIConfig = {
  enabled: boolean
  host: string
  defaultModel: string
  enabledModels: string[]
  temperature: number
  numCtx: number
  keepAlive: string
  timeoutSec: number
  context: { environment: boolean; workspace: boolean; openFile: boolean; scrollbackLines: number }
}
export type Settings = { schemaVersion: number; locale: string; terminal: TerminalSettings; ai: AIConfig }
export type ForensicEntry = { sequence: number; timestampUs: number; resource: string; actorId: string; eventName: string; canonicalPayload: string; prevHash: string; currentHash: string }
export type ForensicReport = {
  verifiedMs: number
  memoryValid: boolean
  memoryLength: number
  memoryHead: string
  diskAvailable: boolean
  diskValid: boolean
  diskLength: number
  diskHead: string
  diskMatchesMemory: boolean
  firstInvalid: number
  error?: string
}
export type Telemetry = {
  activeSessions: number
  scrollbackBuffers: number
  indexedCommands: number
  pendingWrites: number
  aiEnabled: boolean
  aiCircuit: string
  aiInFlight: number
  forensicLength: number
  forensicValid: boolean
  forensicHead: string
  forensicRestored: number
  forensicPersisted: number
  forensicState: "new" | "ok" | "broken-on-start"
  forensicBrokenAt: number
  recentForensic: ForensicEntry[] | null
}
export type AIStatus = {
  enabled: boolean
  host: string
  loopback: boolean
  state: "disabled" | "online" | "offline"
  version: string
  latencyMs: number
  circuit: string
  errorCode?: string
  error?: string
}

export type WorkspaceEntry = { name: string; path: string; isDir: boolean; sizeBytes: number; gitStatus?: "modified" | "added" | "deleted" | "untracked" | "renamed" | "conflict" }
export type FileContent = {
  path: string
  name: string
  size: number
  modMs: number
  kind: "text" | "image" | "binary" | "empty"
  mime?: string
  encoding?: string
  text?: string
  truncated?: boolean
  /** Texto completo e sem atributo somente leitura: pode ser editado. */
  writable?: boolean
  eol?: "lf" | "crlf"
  bom?: boolean
  dataUrl?: string
  /** Inicio do arquivo binario em base64. */
  head?: string
}
export type SaveRequest = { path: string; text: string; encoding: string; bom: boolean; eol: string; expectedModMs: number }
export type Inspection = { cwd: string; parent: string; isGitRepo: boolean; gitBranch: string; gitChanges: { status: string; path: string }[]; changeCount: number; entries: WorkspaceEntry[] }
export type ModelInfo = { name: string; sizeBytes?: number; family?: string; parameterSize?: string; quantization?: string }
export type ChatMessage = { role: "user" | "assistant"; content: string }
/** Arquivo aberto na aba ativa, enviado ao assistente como contexto de trabalho. */
export type EditorContext = { path: string; language: string; text: string; selection: string; line: number; dirty: boolean; editor: boolean }
export type AskInput = { requestId: string; sessionId: string; prompt: string; model: string; history: ChatMessage[]; editor?: EditorContext | null }

/** Go serializa slice vazio como null em alguns caminhos; a UI sempre trabalha com listas. */
export function fixSettings(s: Settings): Settings {
  return { ...s, ai: { ...s.ai, enabledModels: s.ai.enabledModels ?? [] } }
}

export const api = {
  version: () => call<string>("GetVersion"),
  shells: () => call<string[]>("DetectShells"),
  openSession: (shell: string, cwd: string, cols: number, rows: number) => call<Session>("OpenSession", shell, cwd, cols, rows),
  write: (id: string, data: string) => call<void>("Write", id, data),
  resize: (id: string, cols: number, rows: number) => call<void>("Resize", id, cols, rows),
  closeSession: (id: string) => call<void>("CloseSession", id),
  listSessions: () => call<Session[]>("ListSessions"),
  scrollback: (id: string, lines: number) => call<string[]>("GetScrollback", id, lines),
  searchHistory: (q: string, limit: number) => call<CommandRecord[] | null>("SearchHistory", q, limit),
  settings: () => call<Settings>("GetSettings").then(fixSettings),
  telemetry: () => call<Telemetry>("GetTelemetry"),
  verifyForensics: () => call<ForensicReport>("VerifyForensics"),
  aiStatus: () => call<AIStatus>("AIStatus"),
  sessionCwd: (id: string) => call<string>("SessionCwd", id),
  inspectDir: (dir: string, force = false) => call<Inspection>("InspectDir", dir, force),
  openFile: (path: string) => call<FileContent>("OpenFile", path),
  saveFile: (req: SaveRequest) => call<FileContent>("SaveFile", req),
  updateSettings: (s: Settings) => call<Settings>("UpdateSettings", s).then(fixSettings),
  defaultSettings: () => call<Settings>("DefaultSettings").then(fixSettings),
  clearHistory: () => call<void>("ClearHistory"),
  aiTest: (host: string) => call<AIStatus>("AITest", host),
  aiListModels: (host: string) => call<ModelInfo[]>("AIListModels", host),
  aiAsk: (input: AskInput) => call<void>("AIAsk", input),
  aiCancel: (requestId: string) => call<boolean>("AICancel", requestId),
}
