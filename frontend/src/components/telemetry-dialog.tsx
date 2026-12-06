import * as React from "react"
import { AlertTriangleIcon } from "@loccal/ui/icons"
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@loccal/ui/dialog"
import { MetricGrid, type Metric } from "@loccal/ui/metric-grid"
import { HashChain, type HashChainStatus } from "@loccal/ui/hash-chain"
import { api, type ForensicReport, type Telemetry } from "@/lib/api"
import { localizeError } from "@/lib/errors"
import { useT } from "@loccal/ui/lib/i18n"
import { dict } from "@/i18n-app"

type Props = { open: boolean; onOpenChange: (o: boolean) => void }

const REFRESH_MS = 2000

/** Telemetria real do runtime e verificacao da cadeia SHA-256: nada aqui e estimado ou inventado. */
export function TelemetryDialog({ open, onOpenChange }: Props) {
  const t = useT(dict)
  const [tel, setTel] = React.useState<Telemetry | null>(null)
  const [report, setReport] = React.useState<ForensicReport | null>(null)
  const [verifying, setVerifying] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  React.useEffect(() => {
    if (!open) return
    let live = true
    const tick = () =>
      api
        .telemetry()
        .then((r) => live && (setTel(r), setError(null)))
        .catch((e) => live && setError(localizeError(t, e)))
    tick()
    const id = window.setInterval(tick, REFRESH_MS)
    return () => {
      live = false
      window.clearInterval(id)
    }
  }, [open, t])

  const verify = async () => {
    setVerifying(true)
    try {
      setReport(await api.verifyForensics())
      setError(null)
    } catch (e) {
      setError(localizeError(t, e))
    } finally {
      setVerifying(false)
    }
  }

  const status: HashChainStatus = verifying ? "verifying" : report ? (report.memoryValid && (!report.diskAvailable || report.diskMatchesMemory) ? "valid" : "invalid") : "unknown"
  const circuitTone = tel?.aiCircuit === "open" ? "destructive" : tel?.aiCircuit === "half-open" ? "warning" : "success"
  const metrics: Metric[] = tel
    ? [
        { id: "sessions", label: t("tel.sessions"), value: tel.activeSessions },
        { id: "buffers", label: t("tel.buffers"), value: tel.scrollbackBuffers },
        { id: "indexed", label: t("tel.indexed"), value: tel.indexedCommands, hint: t("tel.indexedHint") },
        { id: "pending", label: t("tel.pending"), value: tel.pendingWrites, tone: tel.pendingWrites > 0 ? "warning" : "success" },
        { id: "ai", label: t("tel.ai"), value: tel.aiEnabled ? t("tel.on") : t("tel.off") },
        { id: "circuit", label: t("tel.circuit"), value: tel.aiCircuit, tone: tel.aiEnabled ? circuitTone : "default" },
        { id: "inflight", label: t("tel.inflight"), value: tel.aiInFlight },
        { id: "chain", label: t("tel.chain"), value: tel.forensicLength, hint: t("tel.chainHint", { n: tel.forensicPersisted }), tone: tel.forensicValid ? "success" : "destructive" },
      ]
    : []

  const yes = t("tel.yes")
  const no = t("tel.no")
  const when = report ? new Date(report.verifiedMs).toLocaleTimeString() : ""

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent closeLabel={t("dialog.close")} className="max-h-[85vh] max-w-3xl overflow-y-auto sm:max-w-3xl">
        <DialogTitle>{t("tel.title")}</DialogTitle>
        <DialogDescription>{t("tel.description")}</DialogDescription>
        {error ? <p role="alert" className="text-sm text-destructive">{error}</p> : null}
        <MetricGrid metrics={metrics} />
        {tel?.forensicState === "broken-on-start" ? (
          <p role="alert" className="flex items-start gap-2 rounded-lg border border-warning/40 bg-warning/10 p-3 text-xs">
            <AlertTriangleIcon className="mt-0.5 size-4 shrink-0 text-warning" />
            {t("tel.brokenOnStart", { n: tel.forensicBrokenAt + 1 })}
          </p>
        ) : null}
        <HashChain
          total={tel?.forensicLength}
          head={tel?.forensicHead}
          status={status}
          invalidSequence={report && report.firstInvalid >= 0 ? report.firstInvalid + 1 : undefined}
          onVerify={() => void verify()}
          entries={[...(tel?.recentForensic ?? [])].reverse().map((r) => ({ sequence: r.sequence, event: r.eventName, source: r.resource, payload: r.canonicalPayload, hash: r.currentHash, prevHash: r.prevHash, timestampMs: Math.floor(r.timestampUs / 1000) }))}
          labels={{ title: t("tel.chainTitle"), length: t("tel.chainLength"), head: t("tel.head"), verify: t("tel.verify"), verifying: t("tel.verifying"), unknown: t("tel.unknown"), valid: t("tel.valid"), invalid: t("tel.invalid"), empty: t("tel.empty"), copyHash: t("tel.copyHash") }}
        >
          {report ? (
            <ul className="flex flex-col gap-0.5 rounded-lg border bg-muted/30 px-3 py-2 text-xs" aria-label={t("tel.report")}>
              <li>{t("tel.memory")}: <b>{report.memoryValid ? t("tel.valid") : t("tel.invalid")}</b> ({report.memoryLength})</li>
              {report.diskAvailable ? (
                <>
                  <li>{t("tel.disk")}: <b>{report.diskValid ? t("tel.valid") : t("tel.invalid")}</b> ({report.diskLength})</li>
                  <li>{t("tel.match")}: <b>{report.diskMatchesMemory ? yes : no}</b></li>
                  {report.firstInvalid >= 0 ? <li className="text-destructive">{t("tel.firstInvalid", { n: report.firstInvalid + 1 })}</li> : null}
                </>
              ) : (
                <li className="text-muted-foreground">{t("tel.noDisk")}</li>
              )}
              {report.error ? <li className="text-destructive">{report.error}</li> : null}
              <li className="text-muted-foreground">{t("tel.verifiedAt", { time: when })}</li>
            </ul>
          ) : null}
        </HashChain>
        <p className="text-xs text-muted-foreground">{t("tel.limit")}</p>
      </DialogContent>
    </Dialog>
  )
}
