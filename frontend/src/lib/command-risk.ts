// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Avaliacao heuristica do risco de um comando de shell sugerido (por IA ou digitado).
// E um aviso para o usuario, nao uma garantia de seguranca.

export type CommandRisk = "low" | "medium" | "high"

type Rule = { risk: Exclude<CommandRisk, "low">; test: RegExp; reason: string }

const RULES: Rule[] = [
  { risk: "high", test: /\brm\s+(-[a-z]*r[a-z]*f|-[a-z]*f[a-z]*r|--recursive\b.*--force|--force\b.*--recursive)\b/i, reason: "rm-recursive-force" },
  { risk: "high", test: /\brm\s+-[a-z]*r[a-z]*\s+(\/|~|\*|\$HOME)(\s|$)/i, reason: "rm-root-or-home" },
  { risk: "high", test: /\bRemove-Item\b[^|\n]*-Recurse\b/i, reason: "remove-item-recurse" },
  { risk: "high", test: /\b(rd|rmdir)\s+\/s\b/i, reason: "rmdir-recursive" },
  { risk: "high", test: /\bdel\s+(\/[a-z]\s+)*\/[sf]\b/i, reason: "del-force" },
  { risk: "high", test: /\bformat(\.com)?\s+[a-z]:/i, reason: "format-drive" },
  { risk: "high", test: /\bdd\s+[^|\n]*\bof=\/dev\//i, reason: "dd-device" },
  { risk: "high", test: /\bmkfs(\.\w+)?\b/i, reason: "mkfs" },
  { risk: "high", test: /\bgit\s+push\b[^|\n]*(--force\b|-f\b)(?!-with-lease)/i, reason: "git-force-push" },
  { risk: "high", test: /\bgit\s+reset\s+--hard\b/i, reason: "git-reset-hard" },
  { risk: "high", test: /\bgit\s+clean\s+-[a-z]*f/i, reason: "git-clean-force" },
  { risk: "high", test: /(curl|wget|iwr|Invoke-WebRequest)\b[^|\n]*\|\s*(sh|bash|zsh|iex|Invoke-Expression|powershell|pwsh)\b/i, reason: "pipe-to-shell" },
  { risk: "high", test: /:\(\)\s*\{\s*:\|:&\s*\};:/, reason: "fork-bomb" },
  { risk: "medium", test: /\bsudo\b/i, reason: "sudo" },
  { risk: "medium", test: /\bchmod\s+(-R\s+)?[0-7]*7{2,3}\b/i, reason: "chmod-wide" },
  { risk: "medium", test: /\b(shutdown|reboot|Restart-Computer|Stop-Computer)\b/i, reason: "power" },
  { risk: "medium", test: /\b(taskkill|kill(all)?|Stop-Process)\b/i, reason: "kill-process" },
  { risk: "medium", test: /\b(npm|pnpm|yarn|pip|pip3)\s+(install|i|add)\s+(-g|--global)\b/i, reason: "global-install" },
  { risk: "medium", test: /\bgit\s+(checkout|restore)\s+(--\s+)?\.\s*$/i, reason: "discard-changes" },
  { risk: "medium", test: /\bgit\s+branch\s+-D\b/, reason: "delete-branch" },
  { risk: "medium", test: /\b(Set-ExecutionPolicy|reg\s+(add|delete)|setx)\b/i, reason: "system-config" },
  { risk: "medium", test: />\s*\/dev\/(sd|nvme)/i, reason: "redirect-device" },
]

const ORDER: Record<CommandRisk, number> = { low: 0, medium: 1, high: 2 }

export type RiskAssessment = { risk: CommandRisk; reasons: string[] }

export function assessCommandRisk(command: string): RiskAssessment {
  const text = command.trim()
  let risk: CommandRisk = "low"
  const reasons: string[] = []
  if (!text) return { risk, reasons }
  for (const rule of RULES) {
    if (rule.test.test(text)) {
      reasons.push(rule.reason)
      if (ORDER[rule.risk] > ORDER[risk]) risk = rule.risk
    }
  }
  return { risk, reasons }
}
