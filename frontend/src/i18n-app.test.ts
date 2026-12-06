import test from "node:test"
import assert from "node:assert/strict"
import { dict } from "./i18n-app.ts"

const locales = Object.keys(dict) as (keyof typeof dict)[]

test("os tres idiomas tem exatamente as mesmas chaves", () => {
  const base = new Set(Object.keys(dict["pt-BR"]))
  for (const loc of locales) {
    const keys = new Set(Object.keys(dict[loc]))
    assert.deepEqual([...base].filter((k) => !keys.has(k)), [], `${loc} sem chaves`)
    assert.deepEqual([...keys].filter((k) => !base.has(k)), [], `${loc} com chaves a mais`)
  }
})

test("nenhum valor vazio e os marcadores {x} batem entre idiomas", () => {
  const marks = (s: string) => (s.match(/\{\w+\}/g) ?? []).sort().join(",")
  for (const [k, v] of Object.entries(dict["pt-BR"])) {
    assert.ok(v.trim(), `pt-BR.${k} vazio`)
    for (const loc of locales) {
      assert.ok(dict[loc][k].trim(), `${loc}.${k} vazio`)
      assert.equal(marks(dict[loc][k]), marks(v), `marcadores de ${k} em ${loc}`)
    }
  }
})

test("toda chave usada em t(\"...\") existe no dicionario", async () => {
  const { readdirSync, readFileSync } = await import("node:fs")
  const files = ["src/App.tsx", ...readdirSync("src/components").filter((f) => f.endsWith(".tsx")).map((f) => `src/components/${f}`)]
  const missing: string[] = []
  for (const f of files) {
    for (const m of readFileSync(f, "utf8").matchAll(/\bt\("([\w.]+)"/g)) {
      if (!(m[1] in dict["pt-BR"])) missing.push(`${f}: ${m[1]}`)
    }
  }
  assert.deepEqual(missing, [])
})
