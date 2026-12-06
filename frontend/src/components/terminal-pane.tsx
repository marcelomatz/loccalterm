import * as React from "react"
import { TerminalView, type TerminalTransport, type TerminalViewHandle } from "@loccal/ui/terminal-view"
import { api, type TerminalSettings } from "@/lib/api"
import { subscribeSession } from "@/lib/ptybus"

type Props = { sessionId: string; active: boolean; settings: TerminalSettings; handleRef?: (h: TerminalViewHandle | null) => void }

/** Uma folha de painel: liga o TerminalView do loccalui a uma sessao PTY do backend. */
export const TerminalPane = React.memo(function TerminalPane({ sessionId, active, settings, handleRef }: Props) {
  const local = React.useRef<TerminalViewHandle | null>(null)
  const activeRef = React.useRef(active)
  activeRef.current = active
  const transport = React.useMemo<TerminalTransport>(
    () => {
      // O Wails despacha cada chamada em uma goroutine: sem fila, teclas seguidas podem chegar fora de ordem.
      let queue: Promise<unknown> = Promise.resolve()
      return {
      write: (d) => {
        queue = queue.then(() => api.write(sessionId, d)).catch(() => {})
        return queue as Promise<void>
      },
      resize: (c, r) => api.resize(sessionId, c, r).catch(() => {}),
      subscribe: (onData) => subscribeSession(sessionId, onData),
      }
    },
    [sessionId]
  )
  return (
    <TerminalView
      ref={(h) => {
        local.current = h
        handleRef?.(h)
      }}
      onReady={() => {
        if (activeRef.current) local.current?.focus()
      }}
      transport={transport}
      theme={settings.presetId || "loccal-dark"}
      fontFamily={settings.fontFamily || undefined}
      fontSize={settings.fontSize}
      lineHeight={settings.lineHeight}
      scrollback={settings.scrollback}
      copyOnSelect={settings.copyOnSelect}
      cursorBlink={settings.cursorBlink}
      active={active}
    />
  )
})
