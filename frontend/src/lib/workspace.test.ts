import test from "node:test"
import assert from "node:assert/strict"
import * as W from "./workspace.ts"
import { leaves } from "@loccal/ui/lib/pane-tree"

const base = () => W.addTab(W.addTab(W.emptyWorkspace, "s1", "pwsh"), "s2", "cmd")

test("addTab ativa a nova aba", () => {
  const ws = base()
  assert.equal(ws.tabs.length, 2)
  assert.equal(ws.activeTab, "tab-s2")
})

test("split e remocao de painel mantem foco coerente", () => {
  let ws = W.splitActive(base(), "s3", "row")
  assert.deepEqual(leaves(W.activeTab(ws)!.root), ["s2", "s3"])
  assert.equal(W.activeTab(ws)!.activeLeaf, "s3")
  ws = W.removePane(ws, "s3")
  assert.deepEqual(leaves(W.activeTab(ws)!.root), ["s2"])
  assert.equal(W.activeTab(ws)!.activeLeaf, "s2")
})

test("remover o ultimo painel fecha a aba e ativa a vizinha", () => {
  const ws = W.removePane(base(), "s2")
  assert.equal(ws.tabs.length, 1)
  assert.equal(ws.activeTab, "tab-s1")
  assert.equal(W.removePane(ws, "s1").tabs.length, 0)
})

test("setActiveLeaf troca de aba junto", () => {
  const ws = W.setActiveLeaf(base(), "s1")
  assert.equal(ws.activeTab, "tab-s1")
  assert.equal(W.setActiveLeaf(ws, "nope"), ws)
})

test("ciclo de abas e paineis", () => {
  let ws = base()
  assert.equal(W.cycleTab(ws, 1).activeTab, "tab-s1")
  assert.equal(W.cycleTab(ws, -1).activeTab, "tab-s1")
  ws = W.splitActive(ws, "s3", "column")
  assert.equal(W.activeTab(W.cyclePane(ws, 1))!.activeLeaf, "s2")
})

test("renomear ignora vazio; reordenar; sessoes da aba", () => {
  let ws = base()
  assert.equal(W.renameTab(ws, "tab-s1", "  ").tabs[0].title, "pwsh")
  assert.equal(W.renameTab(ws, "tab-s1", " x ").tabs[0].title, "x")
  assert.equal(W.reorderTabs(ws, "tab-s2", "tab-s1").tabs[0].id, "tab-s2")
  ws = W.splitActive(ws, "s3", "row")
  assert.deepEqual(W.sessionsOfTab(ws, "tab-s2"), ["s2", "s3"])
  assert.equal(W.removeTab(ws, "tab-s2").activeTab, "tab-s1")
})


test("visualizador abre ao lado do terminal, sem roubar o foco, e W.terminalLeaf ignora visualizadores", () => {
  let ws = W.addTab(W.emptyWorkspace, "s1", "bash")
  const v = W.newViewerId()
  assert.ok(W.isViewer(v) && !W.isViewer("s1"))
  ws = W.addViewer(ws, ws.activeTab, v)
  const tab = W.activeTab(ws)!
  assert.equal(tab.activeLeaf, "s1")
  assert.equal(W.viewerOfTab(tab), v)
  assert.deepEqual(W.sessionsOfTab(ws, tab.id).sort(), ["s1", v].sort())
  ws = W.setActiveLeaf(ws, v)
  assert.equal(W.terminalLeaf(W.activeTab(ws)), "s1")
})

test("pruneViewerOnly remove abas que so tem visualizador", () => {
  let ws = W.addTab(W.emptyWorkspace, "s1", "bash")
  const v = W.newViewerId()
  ws = W.addViewer(ws, ws.activeTab, v)
  ws = W.removePane(ws, "s1")
  assert.equal(ws.tabs.length, 1)
  const r = W.pruneViewerOnly(ws)
  assert.deepEqual(r.removed, [v])
  assert.equal(r.ws.tabs.length, 0)
  assert.equal(W.pruneViewerOnly(W.addTab(W.emptyWorkspace, "s2", "x")).removed.length, 0)
})
