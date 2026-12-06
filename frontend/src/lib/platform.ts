// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
export type Platform = "mac" | "windows" | "linux"

/** Detecta a plataforma pelo navegador/webview (Wails usa WebView2, WKWebView e WebKitGTK). Em SSR retorna `fallback`. */
export function detectPlatform(fallback: Platform = "windows"): Platform {
  if (typeof navigator === "undefined") return fallback
  const nav = navigator as Navigator & { userAgentData?: { platform?: string } }
  const raw = (nav.userAgentData?.platform ?? nav.platform ?? nav.userAgent ?? "").toLowerCase()
  if (raw.includes("mac") || raw.includes("iphone") || raw.includes("ipad")) return "mac"
  if (raw.includes("win")) return "windows"
  if (raw.includes("linux") || raw.includes("x11") || raw.includes("cros")) return "linux"
  return fallback
}

/** Rotulo da tecla modificadora principal: Command no macOS, Ctrl no Windows e Linux. */
export function modKeyLabel(platform: Platform): string {
  return platform === "mac" ? "⌘" : "Ctrl"
}

/** Monta um atalho legivel: formatShortcut("linux", "K") => "Ctrl+K"; no macOS => "⌘K". */
export function formatShortcut(platform: Platform, key: string, opts: { shift?: boolean; alt?: boolean } = {}): string {
  if (platform === "mac") return `${opts.alt ? "⌥" : ""}${opts.shift ? "⇧" : ""}⌘${key}`
  return [modKeyLabel(platform), opts.alt ? "Alt" : "", opts.shift ? "Shift" : "", key].filter(Boolean).join("+")
}
