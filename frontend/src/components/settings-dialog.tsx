import * as React from "react"
import { AlertTriangleIcon, BotIcon, GlobeIcon, TerminalSquareIcon } from "@loccal/ui/icons"
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@loccal/ui/dialog"
import { SettingsLayout, SettingsSection } from "@loccal/ui/settings-layout"
import { Field, FieldContent, FieldDescription, FieldGroup, FieldLabel } from "@loccal/ui/field"
import { Switch } from "@loccal/ui/switch"
import { Input } from "@loccal/ui/input"
import { Button } from "@loccal/ui/button"
import { ShellPicker } from "@loccal/ui/shell-picker"
import { LocaleSwitch } from "@loccal/ui/locale-switch"
import { ModelList } from "@loccal/ui/model-list"
import { ConnectionStatus } from "@loccal/ui/connection-status"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@loccal/ui/select"
import { api, type AIStatus, type AIConfig, type ModelInfo, type Settings, type TerminalSettings } from "@/lib/api"
import { localizeError } from "@/lib/errors"
import { getTerminalPreset, terminalPresets } from "@loccal/ui/lib/terminal-themes"
import { useT } from "@loccal/ui/lib/i18n"
import { dict } from "@/i18n-app"

type Props = { open: boolean; onOpenChange: (o: boolean) => void; settings: Settings; shells: string[]; onSaved: (s: Settings) => void }

/** Amostra do preset: fundo, texto e as 16 cores ANSI, para escolher sem abrir um terminal. */
function ThemePreview({ presetId, label }: { presetId: string; label: string }) {
  const th = getTerminalPreset(presetId).theme
  const colors = [th.black, th.red, th.green, th.yellow, th.blue, th.magenta, th.cyan, th.white, th.brightBlack, th.brightRed, th.brightGreen, th.brightYellow, th.brightBlue, th.brightMagenta, th.brightCyan, th.brightWhite]
  return (
    <div role="img" aria-label={label} className="flex flex-col gap-2 rounded-lg border p-3 font-mono text-xs" style={{ background: th.background, color: th.foreground }}>
      <span>
        <span style={{ color: th.green }}>user@host</span> <span style={{ color: th.blue }}>~/proj</span> <span style={{ color: th.yellow }}>$</span> git status
      </span>
      <div className="flex gap-1">
        {colors.map((c, i) => <span key={i} className="h-3 flex-1 rounded-sm" style={{ background: c }} />)}
      </div>
    </div>
  )
}

function NumberField({ label, value, min, max, step = 1, onChange }: { label: string; value: number; min: number; max: number; step?: number; onChange: (v: number) => void }) {
  return (
    <Field orientation="horizontal">
      <FieldLabel>{label}</FieldLabel>
      <Input type="number" className="w-28 tabular" min={min} max={max} step={step} value={value} onChange={(e) => onChange(Number(e.target.value))} />
    </Field>
  )
}

function SwitchField({ label, hint, checked, onChange, disabled }: { label: string; hint?: string; checked: boolean; onChange: (v: boolean) => void; disabled?: boolean }) {
  return (
    <Field orientation="horizontal">
      <FieldContent>
        <FieldLabel>{label}</FieldLabel>
        {hint ? <FieldDescription>{hint}</FieldDescription> : null}
      </FieldContent>
      <Switch checked={checked} disabled={disabled} onCheckedChange={onChange} aria-label={label} />
    </Field>
  )
}

export function SettingsDialog({ open, onOpenChange, settings, shells, onSaved }: Props) {
  const t = useT(dict)
  const [draft, setDraft] = React.useState<Settings>(settings)
  const [section, setSection] = React.useState("terminal")
  const [models, setModels] = React.useState<ModelInfo[]>([])
  const [modelsError, setModelsError] = React.useState<string | null>(null)
  const [probe, setProbe] = React.useState<AIStatus | null>(null)
  const [testing, setTesting] = React.useState(false)
  const [saveError, setSaveError] = React.useState<string | null>(null)

  React.useEffect(() => {
    if (open) {
      setDraft(settings)
      setSaveError(null)
      setProbe(null)
    }
  }, [open, settings])

  const dirty = JSON.stringify(draft) !== JSON.stringify(settings)
  const term = (patch: Partial<TerminalSettings>) => setDraft((d) => ({ ...d, terminal: { ...d.terminal, ...patch } }))
  const ai = (patch: Partial<AIConfig>) => setDraft((d) => ({ ...d, ai: { ...d.ai, ...patch } }))

  const test = async () => {
    setTesting(true)
    try {
      const st = await api.aiTest(draft.ai.host)
      setProbe(st)
      if (st.state === "online") await loadModels()
    } finally {
      setTesting(false)
    }
  }
  const loadModels = async () => {
    try {
      setModels((await api.aiListModels(draft.ai.host)) ?? [])
      setModelsError(null)
    } catch (e) {
      setModels([])
      setModelsError(localizeError(t, e))
    }
  }

  const save = async () => {
    try {
      onSaved(await api.updateSettings(draft))
      setSaveError(null)
    } catch (e) {
      setSaveError(localizeError(t, e))
    }
  }

  const connState = !draft.ai.enabled ? "disabled" : probe ? (probe.state === "online" ? "online" : "offline") : testing ? "connecting" : "disabled"
  const remote = probe ? !probe.loopback : !/^(https?:\/\/)?(localhost|127\.|\[::1\])/i.test(draft.ai.host)

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent closeLabel={t("dialog.close")} className="h-[80vh] max-w-4xl gap-0 overflow-hidden p-0 sm:max-w-4xl">
        <DialogTitle className="sr-only">{t("settings.title")}</DialogTitle>
        <DialogDescription className="sr-only">{t("settings.title")}</DialogDescription>
        <SettingsLayout
          sections={[
            { id: "terminal", label: t("settings.terminal"), icon: <TerminalSquareIcon /> },
            { id: "ai", label: t("settings.ai"), icon: <BotIcon /> },
            { id: "general", label: t("settings.general"), icon: <GlobeIcon /> },
          ]}
          activeId={section}
          onActiveChange={setSection}
          dirty={dirty}
          onSave={() => void save()}
          onReset={() => setDraft(settings)}
          labels={{ save: t("settings.save"), reset: t("settings.discard"), unsaved: saveError ?? t("settings.unsaved"), nav: t("settings.title") }}
        >
          {section === "terminal" ? (
            <SettingsSection title={t("settings.terminal")}>
              <FieldGroup>
                <Field orientation="horizontal">
                  <FieldLabel>{t("settings.defaultShell")}</FieldLabel>
                  <ShellPicker shells={shells} value={draft.terminal.defaultShell} onValueChange={(v) => term({ defaultShell: v })} autoLabel={t("app.auto")} className="w-52" />
                </Field>
                <Field>
                  <FieldLabel>{t("settings.startupPath")}</FieldLabel>
                  <Input value={draft.terminal.startupPath} onChange={(e) => term({ startupPath: e.target.value })} />
                </Field>
                <Field orientation="horizontal">
                  <FieldLabel>{t("settings.preset")}</FieldLabel>
                  <Select items={terminalPresets.map((p) => ({ value: p.id, label: p.name }))} value={draft.terminal.presetId} onValueChange={(v) => typeof v === "string" && term({ presetId: v })}>
                    <SelectTrigger className="w-52"><SelectValue /></SelectTrigger>
                    <SelectContent>
                      {terminalPresets.map((p) => <SelectItem key={p.id} value={p.id}>{p.name}</SelectItem>)}
                    </SelectContent>
                  </Select>
                </Field>
                <ThemePreview presetId={draft.terminal.presetId} label={t("settings.themePreview")} />
                <Field>
                  <FieldLabel>{t("settings.fontFamily")}</FieldLabel>
                  <Input value={draft.terminal.fontFamily} onChange={(e) => term({ fontFamily: e.target.value })} />
                </Field>
                <NumberField label={t("settings.fontSize")} value={draft.terminal.fontSize} min={8} max={28} onChange={(v) => term({ fontSize: v })} />
                <p className="-mt-3 text-xs text-muted-foreground">{t("settings.zoomHint")}</p>
                <NumberField label={t("settings.lineHeight")} value={draft.terminal.lineHeight} min={1} max={2} step={0.05} onChange={(v) => term({ lineHeight: v })} />
                <NumberField label={t("settings.scrollback")} value={draft.terminal.scrollback} min={500} max={10000} step={100} onChange={(v) => term({ scrollback: v })} />
                <SwitchField label={t("settings.copyOnSelect")} checked={draft.terminal.copyOnSelect} onChange={(v) => term({ copyOnSelect: v })} />
                <SwitchField label={t("settings.cursorBlink")} checked={draft.terminal.cursorBlink} onChange={(v) => term({ cursorBlink: v })} />
              </FieldGroup>
            </SettingsSection>
          ) : null}

          {section === "ai" ? (
            <>
              <SettingsSection title={t("settings.ai")} description={t("settings.aiHint")}>
                <FieldGroup>
                  <SwitchField label={t("settings.aiEnable")} hint={t("settings.aiEnableHint")} checked={draft.ai.enabled} onChange={(v) => ai({ enabled: v })} />
                  <Field>
                    <FieldLabel>{t("settings.host")}</FieldLabel>
                    <Input value={draft.ai.host} disabled={!draft.ai.enabled} onChange={(e) => { ai({ host: e.target.value }); setProbe(null) }} />
                    {draft.ai.enabled && remote ? (
                      <p role="alert" className="flex items-center gap-1.5 text-xs text-warning">
                        <AlertTriangleIcon className="size-3.5" />
                        {t("settings.remoteWarning")}
                      </p>
                    ) : null}
                  </Field>
                  <ConnectionStatus
                    state={connState}
                    latencyMs={probe?.state === "online" ? probe.latencyMs : undefined}
                    version={probe?.version || undefined}
                    detail={probe?.error}
                    onTest={draft.ai.enabled ? () => void test() : undefined}
                    labels={{ disabled: draft.ai.enabled ? t("settings.connUntested") : t("settings.connDisabled"), online: t("settings.connOnline"), offline: t("settings.connOffline"), connecting: t("settings.connTesting"), test: t("settings.test") }}
                  />
                </FieldGroup>
              </SettingsSection>
              {draft.ai.enabled ? (
                <>
                  <SettingsSection title={t("settings.models")} description={t("settings.modelsHint")}>
                    <div className="flex items-center gap-2">
                      <Button size="sm" variant="outline" onClick={() => void loadModels()}>{t("settings.loadModels")}</Button>
                      {modelsError ? <span role="alert" className="text-xs text-destructive">{modelsError}</span> : null}
                    </div>
                    <ModelList
                      models={models}
                      enabled={draft.ai.enabledModels}
                      defaultModel={draft.ai.defaultModel}
                      onEnabledChange={(names) => ai({ enabledModels: names })}
                      onDefaultChange={(name) => ai({ defaultModel: name })}
                      labels={{ search: t("settings.filterModels"), enabled: t("settings.enableModel"), defaultModel: t("settings.defaultModel"), empty: t("settings.noModels"), unavailable: t("settings.notInstalled"), enableAll: t("settings.enableAll"), disableAll: t("settings.disableAll"), noMatch: t("settings.noMatch"), summary: t("settings.modelsSummary") }}
                    />
                  </SettingsSection>
                  <SettingsSection title={t("settings.aiAdvanced")}>
                    <FieldGroup>
                      <NumberField label={t("settings.temperature")} value={draft.ai.temperature} min={0} max={2} step={0.1} onChange={(v) => ai({ temperature: v })} />
                      <NumberField label={t("settings.numCtx")} value={draft.ai.numCtx} min={512} max={131072} step={512} onChange={(v) => ai({ numCtx: v })} />
                      <NumberField label={t("settings.timeout")} value={draft.ai.timeoutSec} min={5} max={900} onChange={(v) => ai({ timeoutSec: v })} />
                      <Field orientation="horizontal">
                        <FieldLabel>{t("settings.keepAlive")}</FieldLabel>
                        <Input className="w-28" value={draft.ai.keepAlive} onChange={(e) => ai({ keepAlive: e.target.value })} />
                      </Field>
                    </FieldGroup>
                  </SettingsSection>
                  <SettingsSection title={t("settings.privacy")} description={t("settings.privacyHint")}>
                    <FieldGroup>
                      <SwitchField label={t("settings.shareEnv")} checked={draft.ai.context.environment} onChange={(v) => ai({ context: { ...draft.ai.context, environment: v } })} />
                      <SwitchField label={t("settings.shareWorkspace")} checked={draft.ai.context.workspace} onChange={(v) => ai({ context: { ...draft.ai.context, workspace: v } })} />
                      <SwitchField label={t("settings.shareFile")} checked={draft.ai.context.openFile} onChange={(v) => ai({ context: { ...draft.ai.context, openFile: v } })} />
                      <NumberField label={t("settings.shareScrollback")} value={draft.ai.context.scrollbackLines} min={0} max={200} onChange={(v) => ai({ context: { ...draft.ai.context, scrollbackLines: v } })} />
                    </FieldGroup>
                  </SettingsSection>
                </>
              ) : null}
            </>
          ) : null}

          {section === "general" ? (
            <SettingsSection title={t("settings.general")}>
              <FieldGroup>
                <Field orientation="horizontal">
                  <FieldLabel>{t("settings.language")}</FieldLabel>
                  <LocaleSwitch />
                </Field>
                <Field orientation="horizontal">
                  <FieldContent>
                    <FieldLabel>{t("settings.clearHistory")}</FieldLabel>
                    <FieldDescription>{t("settings.clearHistoryHint")}</FieldDescription>
                  </FieldContent>
                  <Button size="sm" variant="destructive" onClick={() => void api.clearHistory()}>{t("settings.clear")}</Button>
                </Field>
              </FieldGroup>
            </SettingsSection>
          ) : null}
        </SettingsLayout>
      </DialogContent>
    </Dialog>
  )
}
