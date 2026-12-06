// Ponte IPC com o backend Go (Wails v3). Unico ponto do frontend que conhece nomes de metodos do Go.
import { Call, Events, Window } from "@wailsio/runtime"

const SERVICE = "loccalterm/internal/presentation/wails.App"

export type AppError = { code: string; message: string }

/** Erros do backend chegam como "codigo: mensagem". */
export function parseAppError(err: unknown): AppError {
  const raw = err instanceof Error ? err.message : String(err)
  const m = /^\s*([a-z_]+):\s*(.*)$/s.exec(raw)
  return m ? { code: m[1], message: m[2] } : { code: "internal", message: raw }
}

export function call<T>(method: string, ...args: unknown[]): Promise<T> {
  return Call.ByName(`${SERVICE}.${method}`, ...args) as unknown as Promise<T>
}

export function on<T>(event: string, handler: (data: T) => void): () => void {
  return Events.On(event, (ev) => handler(ev.data as T))
}

export const windowControls = {
  minimise: () => void Window.Minimise(),
  toggleMaximise: () => void Window.ToggleMaximise(),
  close: () => void Window.Close(),
  isMaximised: () => Window.IsMaximised(),
}

export const EVENTS = {
  ptyData: "pty:data",
  ptyExit: "pty:exit",
  aiChunk: "ai:chunk",
  aiDone: "ai:done",
  aiError: "ai:error",
  settings: "settings:changed",
  viewerOpen: "viewer:open",
} as const

// Gancho de diagnostico: permite chamar o backend pelo console do WebView (somente com a porta de depuracao ligada).
;(window as unknown as { __loccalterm?: { call: typeof call } }).__loccalterm = { call }
