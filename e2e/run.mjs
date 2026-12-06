// E2E do app real: abre o loccalterm.exe com uma pasta de dados isolada, dirige o WebView2 por CDP
// e confere PTY, historico, telemetria, forense, IA desligada por padrao e atalhos.
// Uso: node e2e/run.mjs [caminho-do-exe]
import { spawn, execSync } from "node:child_process"
import { mkdtempSync, rmSync, existsSync, writeFileSync, readFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"
import { createServer } from "node:http"

const exe = resolve(process.argv[2] ?? "loccalterm.exe")
const port = 9400 + Math.floor(Math.random() * 400)
const home = mkdtempSync(join(tmpdir(), "loccalterm-e2e-"))
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))
let failed = 0
const check = (name, ok, extra = "") => { console.log(`${ok ? "OK  " : "FALHA"} ${name}${extra ? " - " + extra : ""}`); if (!ok) failed++ }

const child = spawn(exe, [], { env: { ...process.env, LOCCALTERM_DATA_DIR: home, LOCCALTERM_DEBUG_PORT: String(port) }, stdio: "ignore" })
try {
  let page
  for (let i = 0; i < 60 && !page; i++) {
    await sleep(500)
    try { page = (await (await fetch(`http://127.0.0.1:${port}/json`)).json()).find((t) => t.type === "page") } catch {}
  }
  if (!page) throw new Error("app nao abriu")
  const ws = new WebSocket(page.webSocketDebuggerUrl)
  await new Promise((r) => (ws.onopen = r))
  let id = 0; const pend = new Map()
  ws.onmessage = (m) => { const d = JSON.parse(m.data); pend.get(d.id)?.(d) }
  const send = (method, params) => new Promise((r) => { const i = ++id; pend.set(i, r); ws.send(JSON.stringify({ id: i, method, params })) })
  const ev = async (expr) => (await send("Runtime.evaluate", { expression: expr, awaitPromise: true, returnByValue: true })).result?.result?.value
  const call = (name, ...args) => ev(`window.__loccalterm.call(${JSON.stringify(name)}, ...${JSON.stringify(args)})`)
  const until = async (fn, ms = 10000) => { const end = Date.now() + ms; while (Date.now() < end) { if (await fn()) return true; await sleep(200) } return false }
  const type = async (text) => { await send("Input.insertText", { text }); await send("Input.dispatchKeyEvent", { type: "keyDown", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13, text: "\r" }); await send("Input.dispatchKeyEvent", { type: "keyUp", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13 }) }

  check("janela carregou com a interface", await until(async () => (await ev("document.title")) !== undefined && (await ev("!!document.querySelector('.xterm')"))))
  await sleep(1500)
  const s = await call("GetSettings")
  check("IA desligada por padrao", s?.ai?.enabled === false)
  check("shells detectados", (await call("DetectShells"))?.length > 0)

  await type("echo e2e-marcador-1")
  await sleep(500)
  await type("echo e2e-marcador-2")
  check("comandos digitados entram no historico", await until(async () => ((await call("SearchHistory", "e2e-marcador", 10)) ?? []).length >= 2))
  check("scrollback contem a saida", await until(async () => { const l = await call("ListSessions"); const out = await call("GetScrollback", l[0].id, 50); return out.some((x) => x.includes("e2e-marcador-2")) }))

  const t = await call("GetTelemetry")
  check("telemetria: 1 sessao, comandos indexados", t.activeSessions === 1 && t.indexedCommands >= 2, `sessoes=${t.activeSessions} indexados=${t.indexedCommands}`)
  const r = await call("VerifyForensics")
  check("cadeia forense integra e igual a do disco", r.memoryValid && r.diskValid && r.diskMatchesMemory && r.memoryLength >= 3, `elos=${r.memoryLength}`)

  await call("UpdateSettings", { ...s, ai: { ...s.ai, enabled: false } })
  const ai = await ev(`window.__loccalterm.call("AIAsk", {requestId:"e2e",sessionId:"",prompt:"oi",model:"x",history:[]}).then(()=>"aceito",(e)=>String(e&&e.message||e))`)
  check("IA recusa pedido enquanto desligada", typeof ai === "string" && ai !== "aceito" && ai.includes("ai_disabled"), String(ai).slice(0, 80))

  await send("Input.dispatchKeyEvent", { type: "rawKeyDown", key: "M", code: "KeyM", windowsVirtualKeyCode: 77, modifiers: 10 })
  await send("Input.dispatchKeyEvent", { type: "keyUp", key: "M", code: "KeyM", windowsVirtualKeyCode: 77, modifiers: 10 })
  check("Ctrl+Shift+M abre a telemetria", await until(() => ev("!!document.querySelector('[role=dialog]')"), 3000))
  await send("Input.dispatchKeyEvent", { type: "rawKeyDown", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 })
  await send("Input.dispatchKeyEvent", { type: "keyUp", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 })
  check("ESC fecha o dialogo", await until(async () => !(await ev("!!document.querySelector('[role=dialog]')")), 3000))
  // Botao "+": abre a lista (Automatico + shells instalados) e a escolha cria a aba com aquele shell.
  const click = async (expr) => {
    const r = await ev(`(()=>{const e=${expr};if(!e)return null;const b=e.getBoundingClientRect();return [b.x+b.width/2,b.y+b.height/2]})()`)
    if (!r) return false
    for (const type of ["mouseMoved", "mousePressed", "mouseReleased"]) await send("Input.dispatchMouseEvent", { type, x: r[0], y: r[1], button: "left", buttons: type === "mousePressed" ? 1 : 0, clickCount: 1 })
    return true
  }
  const tabsBefore = await ev("document.querySelectorAll('[role=tab]').length")
  await click("document.querySelector('[data-slot=terminal-tabs-trailing] button')")
  check("botao + abre a lista de shells", await until(async () => (await ev("document.querySelectorAll('[role=menuitem]').length")) >= 2, 3000), String(await ev("[...document.querySelectorAll('[role=menuitem]')].map(e=>e.textContent).join(' | ')")).slice(0, 120))
  await click("document.querySelectorAll('[role=menuitem]')[1]")
  check("escolher um shell cria a aba", await until(async () => (await ev("document.querySelectorAll('[role=tab]').length")) === tabsBefore + 1, 6000))
  // Comando `loccal`: registrado no PATH dos terminais do app; abre o arquivo em um painel ao lado, com codigo colorido.
  const sample = join(home, "pagina.html").replace(/\\/g, "/")
  writeFileSync(sample, '<!doctype html>\n<html lang="pt">\n<body class="x">Ola &amp; mundo</body>\n</html>\n')
  const panesBefore = await ev("document.querySelectorAll('[data-slot=file-viewer]').length")
  await ev("document.querySelector('.xterm')?.focus?.()")
  await type(`loccal "${sample}"`)
  check("loccal abre o arquivo no visualizador (split)", await until(async () => (await ev("document.querySelectorAll('[data-slot=file-viewer]').length")) === panesBefore + 1, 8000))
  check("codigo HTML colorido com tags identificadas", await until(async () => (await ev("document.querySelectorAll('[data-slot=file-viewer] [data-slot=code-view] [data-t=tag]').length")) >= 2, 4000), String(await ev("document.querySelector('[data-slot=file-viewer] header')?.textContent")).slice(0, 60))
  check("escape no visualizador o fecha", await (async () => {
    await ev("document.querySelector('[data-slot=file-viewer] [data-slot=code-view]')?.focus()")
    await send("Input.dispatchKeyEvent", { type: "rawKeyDown", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 })
    await send("Input.dispatchKeyEvent", { type: "keyUp", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 })
    return until(async () => (await ev("document.querySelectorAll('[data-slot=file-viewer]').length")) === panesBefore, 3000)
  })())
  // PowerShell nao muda o diretorio do processo com Set-Location: o caminho relativo ainda precisa resolver.
  await click("document.querySelector('[data-slot=terminal-tabs-trailing] button')")
  await until(async () => (await ev("document.querySelectorAll('[role=menuitem]').length")) >= 2, 3000)
  await click("[...document.querySelectorAll('[role=menuitem]')].find((e) => e.textContent.includes('PowerShell'))")
  // Espera o prompt do PowerShell (`PS C:\...>`): em runners frios a inicializacao passa de 2,5 s e o texto digitado antes se perde.
  await until(async () => { const l = await call("ListSessions"); const out = (await call("GetScrollback", l[l.length - 1].id, 30)) ?? []; return out.some((x) => x.includes("PS ") && x.includes(">")) }, 30000)
  await sleep(500)
  await type(`Set-Location '${home}'`)
  await sleep(400)
  const before = await ev("document.querySelectorAll('[data-slot=file-viewer]').length")
  await type("loccal pagina.html")
  check("PowerShell: caminho relativo abre no visualizador", await until(async () => (await ev("document.querySelectorAll('[data-slot=file-viewer]').length")) === before + 1, 8000))
  // Edicao: `loccal --edit` abre o arquivo no editor; texto digitado e Ctrl+S gravam no disco.
  await type("loccal --edit pagina.html")
  check("loccal --edit abre o editor", await until(async () => (await ev("!!document.querySelector('[data-slot=file-viewer] textarea')")), 8000))
  await ev("document.querySelector('[data-slot=file-viewer] textarea').focus()")
  await send("Input.insertText", { text: "<!-- editado-e2e -->" })
  check("editar marca o arquivo como modificado", await until(async () => await ev("!!document.querySelector('[data-slot=file-viewer] header [role=img]')"), 3000))
  await send("Input.dispatchKeyEvent", { type: "keyDown", modifiers: 2, key: "s", code: "KeyS", windowsVirtualKeyCode: 83 })
  await send("Input.dispatchKeyEvent", { type: "keyUp", modifiers: 2, key: "s", code: "KeyS", windowsVirtualKeyCode: 83 })
  check("Ctrl+S grava o arquivo no disco", await until(async () => readFileSync(sample, "utf8").includes("<!-- editado-e2e -->"), 4000), readFileSync(sample, "utf8").slice(0, 60))
  check("apos salvar nao ha mais alteracao pendente", await until(async () => !(await ev("!!document.querySelector('[data-slot=file-viewer] header [role=img]')")), 3000))
  // Assistente com contexto: um Ollama falso recebe o pedido; ele deve conter a pasta, o git e o arquivo aberto na aba.
  const NL = String.fromCharCode(10)
  let chatBody = ""
  const fake = createServer((rq, rs) => {
    if (rq.url === "/api/version") return rs.end(JSON.stringify({ version: "0.0-e2e" }))
    if (rq.url === "/api/tags") return rs.end(JSON.stringify({ models: [{ name: "mock", size: 1 }] }))
    let b = ""
    rq.on("data", (c) => (b += c))
    rq.on("end", () => { chatBody = b; rs.write(JSON.stringify({ message: { content: "ok" }, done: false }) + NL); rs.end(JSON.stringify({ message: { content: "" }, done: true }) + NL) })
  })
  await new Promise((r) => fake.listen(0, "127.0.0.1", r))
  const cfg = await call("GetSettings")
  cfg.ai = { ...cfg.ai, enabled: true, host: `http://127.0.0.1:${fake.address().port}`, defaultModel: "mock", enabledModels: ["mock"] }
  await call("UpdateSettings", cfg)
  await click("document.querySelector('[aria-label=Assistente], [aria-label=Assistant]')")
  check("painel da IA mostra o arquivo em contexto", await until(async () => String(await ev("document.querySelector('[data-slot=ai-context]')?.textContent")).includes("pagina.html"), 6000), String(await ev("document.querySelector('[data-slot=ai-context]')?.textContent")))
  await ev("document.querySelector('[data-slot=ai-sidebar] textarea').focus()")
  await type("explique este arquivo")
  check("o pedido a IA leva pasta, git e arquivo aberto", await until(async () => chatBody.includes("pagina.html") && chatBody.includes("editado-e2e") && chatBody.includes("Conteudo da pasta atual"), 8000), chatBody.slice(0, 80))
  fake.close()
  if (process.env.E2E_SHOT) writeFileSync(process.env.E2E_SHOT, Buffer.from((await send("Page.captureScreenshot", { format: "png" })).result.data, "base64"))
  ws.close()
} catch (e) {
  check("execucao", false, String(e))
} finally {
  try { execSync(`taskkill /F /T /PID ${child.pid}`, { stdio: "ignore" }) } catch {}
  await sleep(500)
  try { rmSync(home, { recursive: true, force: true }) } catch {}
}
console.log(failed ? `${failed} falha(s)` : "E2E ok")
process.exit(failed ? 1 : 0)
