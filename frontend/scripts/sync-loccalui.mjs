// MODO LEGADO: copia fontes do loccalui para src/. O caminho padrao agora e a dependencia versionada "@loccal/ui" (ver docs/loccalui-versionamento.md).
// Se usar este modo, troque os imports "@loccal/ui/..." de volta para "@/..." e remova a dependencia.
// Copia componentes e libs do design system (../../loccalui) para este app, resolvendo dependencias.
// O loccalui e a fonte da verdade: nunca edite os arquivos copiados aqui, altere-os la e rode `npm run sync:ui`.
import { cpSync, existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs"
import { dirname, join, resolve } from "node:path"
import { fileURLToPath } from "node:url"

const here = dirname(fileURLToPath(import.meta.url))
const src = resolve(here, process.env.LOCCALUI_DIR ?? "../../../loccalui")
const dst = resolve(here, "../src")

// Componentes usados diretamente pelo app; as dependencias entre eles sao resolvidas sozinhas.
const wanted = [
  "button", "badge", "kbd", "tooltip", "switch", "input", "textarea", "select", "field", "label", "separator",
  "toggle-group", "command", "dialog", "spinner", "window-frame", "status-bar", "empty",
  "terminal-view", "terminal-tabs", "pane-tree", "shell-picker", "history-palette", "file-tree",
  "icon-base", "icon", "icons", "icons-compat", "split-button", "number-field", "data-table", "log-panel",
  "command-block", "ai-panel", "model-list", "connection-status", "settings-layout", "locale-switch", "metric-grid", "hash-chain",
]

const seen = new Set()
const queue = wanted.map((n) => `components/ui/${n}.tsx`)
queue.push("lib/utils.ts")
const out = []

while (queue.length) {
  const rel = queue.shift()
  if (seen.has(rel)) continue
  seen.add(rel)
  const file = ["", ".ts", ".tsx"].map((e) => join(src, rel + (rel.match(/\.tsx?$/) ? "" : e))).find(existsSync)
  if (!file) throw new Error(`nao encontrado no loccalui: ${rel}`)
  const text = readFileSync(file, "utf8")
  out.push([rel, text])
  for (const m of text.matchAll(/from\s+["']@\/((?:components\/ui|lib)\/[\w.-]+)["']/g)) {
    queue.push(m[1].endsWith(".ts") || m[1].endsWith(".tsx") ? m[1] : m[1])
  }
  // imports relativos de lib/ (ex.: "./i18n-core")
  if (rel.startsWith("lib/")) {
    for (const m of text.matchAll(/from\s+["']\.\/([\w.-]+)(?:\.ts)?["']/g)) queue.push(`lib/${m[1]}`)
  }
}

for (const [rel, text] of out) {
  const real = existsSync(join(src, rel)) ? rel : existsSync(join(src, rel + ".ts")) ? rel + ".ts" : rel + ".tsx"
  const target = join(dst, real)
  mkdirSync(dirname(target), { recursive: true })
  writeFileSync(target, "// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.\n" + text)
}
cpSync(join(src, "app/globals.css"), join(dst, "styles/loccal.css"))
console.log(`sincronizados ${out.length} arquivos + styles/loccal.css`)
