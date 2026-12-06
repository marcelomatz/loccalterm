// Distribui pty:data e pty:exit por sessao. Guarda a saida que chega antes de o terminal montar.
import { EVENTS, on } from "./ipc"

type DataPayload = { sessionId: string; data: string }
export type ExitPayload = { sessionId: string; exitCode: number; error?: string }

const MAX_PENDING = 1 << 20
const listeners = new Map<string, (chunk: string) => void>()
const pending = new Map<string, string>()
const exitHandlers = new Set<(p: ExitPayload) => void>()
let started = false

export function startPtyBus(): void {
  if (started) return
  started = true
  on<DataPayload>(EVENTS.ptyData, ({ sessionId, data }) => {
    const l = listeners.get(sessionId)
    if (l) return l(data)
    const prev = pending.get(sessionId) ?? ""
    pending.set(sessionId, (prev + data).slice(-MAX_PENDING))
  })
  on<ExitPayload>(EVENTS.ptyExit, (p) => exitHandlers.forEach((h) => h(p)))
}

export function subscribeSession(id: string, onData: (chunk: string) => void): () => void {
  listeners.set(id, onData)
  const buffered = pending.get(id)
  if (buffered) {
    pending.delete(id)
    onData(buffered)
  }
  return () => {
    if (listeners.get(id) === onData) listeners.delete(id)
  }
}

export function onSessionExit(h: (p: ExitPayload) => void): () => void {
  exitHandlers.add(h)
  return () => exitHandlers.delete(h)
}

export function forgetSession(id: string): void {
  listeners.delete(id)
  pending.delete(id)
}
