// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Classificacao de arquivos por extensao para escolher icone (sem dependencia de React).

export type FileKind =
  | "folder"
  | "code"
  | "config"
  | "doc"
  | "image"
  | "archive"
  | "data"
  | "script"
  | "lock"
  | "binary"
  | "file"

const BY_EXT: Record<string, FileKind> = {
  ts: "code", tsx: "code", js: "code", jsx: "code", mjs: "code", cjs: "code", go: "code", rs: "code", py: "code",
  java: "code", kt: "code", c: "code", h: "code", cpp: "code", cs: "code", rb: "code", php: "code", svelte: "code",
  vue: "code", css: "code", scss: "code", html: "code", sql: "code",
  json: "config", yaml: "config", yml: "config", toml: "config", ini: "config", env: "config", mod: "config", sum: "config",
  md: "doc", mdx: "doc", txt: "doc", pdf: "doc", rst: "doc",
  png: "image", jpg: "image", jpeg: "image", gif: "image", svg: "image", webp: "image", ico: "image",
  zip: "archive", tar: "archive", gz: "archive", "7z": "archive", rar: "archive",
  csv: "data", tsv: "data", parquet: "data", db: "data", sqlite: "data",
  sh: "script", bash: "script", zsh: "script", ps1: "script", bat: "script", cmd: "script",
  lock: "lock",
  exe: "binary", dll: "binary", so: "binary", bin: "binary",
}

const BY_NAME: Record<string, FileKind> = {
  dockerfile: "config",
  makefile: "script",
  "package-lock.json": "lock",
  "pnpm-lock.yaml": "lock",
  "go.sum": "lock",
  ".gitignore": "config",
  ".env": "config",
}

export function fileKind(name: string, isDir = false): FileKind {
  if (isDir) return "folder"
  const lower = name.toLowerCase()
  const byName = BY_NAME[lower]
  if (byName) return byName
  const dot = lower.lastIndexOf(".")
  if (dot <= 0 && !lower.startsWith(".")) return "file"
  return BY_EXT[lower.slice(dot + 1)] ?? "file"
}

export type GitStatus = "modified" | "added" | "deleted" | "untracked" | "renamed" | "conflict"

/** Interpreta um codigo `git status --porcelain` de dois caracteres. */
export function parsePorcelainStatus(code: string): GitStatus | undefined {
  const c = code.padEnd(2, " ")
  if (c === "??") return "untracked"
  if (c.includes("U") || c === "AA" || c === "DD") return "conflict"
  if (c.includes("R")) return "renamed"
  if (c.includes("D")) return "deleted"
  if (c.includes("A")) return "added"
  if (c.includes("M")) return "modified"
  return undefined
}

/** Separa `"XY caminho"` do porcelain v1. */
export function parsePorcelainLine(line: string): { status: GitStatus | undefined; path: string } {
  const code = line.slice(0, 2)
  let path = line.slice(3).trim()
  const arrow = path.indexOf(" -> ")
  if (arrow !== -1) path = path.slice(arrow + 4)
  if (path.startsWith('"') && path.endsWith('"')) path = path.slice(1, -1)
  return { status: parsePorcelainStatus(code), path }
}
