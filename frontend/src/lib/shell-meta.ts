// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Rotulos amigaveis para os executaveis de shell detectados pelo backend.

export type ShellKind = "powershell" | "pwsh" | "cmd" | "bash" | "wsl" | "zsh" | "fish" | "nu" | "other"

function baseName(shellPath: string): string {
  return (shellPath.split(/[\\/]/).pop() || shellPath).toLowerCase()
}

export function shellKind(shellPath: string): ShellKind {
  const base = baseName(shellPath)
  if (base === "pwsh.exe" || base === "pwsh") return "pwsh"
  if (base === "powershell.exe" || base === "powershell") return "powershell"
  if (base === "cmd.exe" || base === "cmd") return "cmd"
  if (base === "wsl.exe" || base === "wsl") return "wsl"
  if (base === "nu.exe" || base === "nu") return "nu"
  if (base === "zsh") return "zsh"
  if (base === "fish") return "fish"
  if (base === "bash" || base === "bash.exe") return "bash"
  return "other"
}

export function shellLabel(shellPath: string): string {
  const lower = shellPath.toLowerCase()
  const kind = shellKind(shellPath)
  if (kind === "bash") {
    if (lower.includes("git")) return "Git Bash"
    if (lower.includes("msys")) return "MSYS2 Bash"
    if (lower.includes("cygwin")) return "Cygwin Bash"
    return "Bash"
  }
  switch (kind) {
    case "pwsh": return "PowerShell 7"
    case "powershell": return "Windows PowerShell"
    case "cmd": return "Command Prompt"
    case "wsl": return "WSL"
    case "nu": return "Nushell"
    case "zsh": return "Zsh"
    case "fish": return "Fish"
    default: return shellPath.split(/[\\/]/).pop() || shellPath
  }
}

/** Nome curto para titulo de aba. */
export function shellTabName(shellPath: string): string {
  const lower = shellPath.toLowerCase()
  const base = (shellPath.split(/[\\/]/).pop() || "shell").replace(/\.exe$/i, "").toLowerCase()
  if (base === "bash") {
    if (lower.includes("git")) return "git-bash"
    if (lower.includes("msys")) return "msys-bash"
    if (lower.includes("cygwin")) return "cygwin-bash"
  }
  return base
}

/** Escapa um caminho para uso em `cd` no shell indicado. */
export function quoteForShell(shellPath: string, target: string): string {
  const kind = shellKind(shellPath)
  if (kind === "cmd") return `"${target.replace(/"/g, "")}"`
  if (kind === "pwsh" || kind === "powershell" || kind === "nu") return `'${target.replace(/'/g, "''")}'`
  return `'${target.replace(/'/g, `'\\''`)}'`
}
