import test from "node:test"
import assert from "node:assert/strict"
import { readdirSync, readFileSync } from "node:fs"
import { join } from "node:path"

// Rede de seguranca da regra "nenhum texto fixo fora do dicionario": procura texto visivel em JSX do app
// (fora de components/ui, que vem do loccalui e recebe labels por props).
const files = ["App.tsx", ...readdirSync("src/components").filter((f) => f.endsWith(".tsx")).map((f) => join("components", f))]

test("nenhum texto literal visivel em JSX do app", () => {
  const offenders: string[] = []
  for (const f of files) {
    const src = readFileSync(join("src", f), "utf8")
    for (const m of src.matchAll(/>([^<>{}\n]*[A-Za-zÀ-ú]{3,}[^<>{}\n]*)</g)) {
      const text = m[1].trim()
      if (text && !/^(loccalTERM|PT|EN|ES|v|user@host|~\/proj)$/.test(text)) offenders.push(`${f}: "${text}"`)
    }
    for (const m of src.matchAll(/\b(?:placeholder|title|aria-label)="([^"{}]*[A-Za-zÀ-ú]{3,}[^"{}]*)"/g)) {
      if (m[1] !== "loccalTERM") offenders.push(`${f}: atributo "${m[1]}"`)
    }
  }
  assert.deepEqual(offenders, [])
})
