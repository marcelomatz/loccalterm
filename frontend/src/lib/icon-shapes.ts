// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Gramatica compacta das formas dos icones loccal (grade 24x24, traco, currentColor).
// Cada forma e uma string:
//   "M..."              caminho SVG (atributo d)
//   "c cx cy r"         circulo
//   "r x y w h [rx]"    retangulo
//   "l x1 y1 x2 y2"     linha
// Mantido sem dependencias para ser testavel com node --test e copiado pelo sync do loccalTERM.

export type ShapeAttrs = { tag: "path" | "circle" | "rect" | "line"; attrs: Record<string, string | number> }

export const ICON_GRID = 24
export const ICON_STROKE = 1.75

export function parseShape(shape: string): ShapeAttrs {
  const s = shape.trim()
  if (s.startsWith("M")) return { tag: "path", attrs: { d: s } }
  const [kind, ...rest] = s.split(/\s+/)
  const n = rest.map(Number)
  if (n.some((v) => Number.isNaN(v))) throw new Error(`forma invalida: "${shape}"`)
  switch (kind) {
    case "c":
      if (n.length !== 3) throw new Error(`circulo precisa de 3 numeros: "${shape}"`)
      return { tag: "circle", attrs: { cx: n[0], cy: n[1], r: n[2] } }
    case "r":
      if (n.length !== 4 && n.length !== 5) throw new Error(`retangulo precisa de 4 ou 5 numeros: "${shape}"`)
      return { tag: "rect", attrs: n.length === 5 ? { x: n[0], y: n[1], width: n[2], height: n[3], rx: n[4] } : { x: n[0], y: n[1], width: n[2], height: n[3] } }
    case "l":
      if (n.length !== 4) throw new Error(`linha precisa de 4 numeros: "${shape}"`)
      return { tag: "line", attrs: { x1: n[0], y1: n[1], x2: n[2], y2: n[3] } }
    default:
      throw new Error(`tipo de forma desconhecido: "${shape}"`)
  }
}

export function shapeToSvg(shape: string): string {
  const { tag, attrs } = parseShape(shape)
  return `<${tag} ${Object.entries(attrs).map(([k, v]) => `${k}="${v}"`).join(" ")}/>`
}

export function iconToSvg(shapes: readonly string[], opts: { size?: number; strokeWidth?: number } = {}): string {
  const size = opts.size ?? ICON_GRID
  const sw = opts.strokeWidth ?? ICON_STROKE
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${size}" height="${size}" viewBox="0 0 ${ICON_GRID} ${ICON_GRID}" fill="none" stroke="currentColor" stroke-width="${sw}" stroke-linecap="round" stroke-linejoin="round">${shapes.map(shapeToSvg).join("")}</svg>`
}

/** "git-branch" -> "GitBranchIcon" */
export function iconComponentName(name: string): string {
  return name.split("-").map((p) => p.charAt(0).toUpperCase() + p.slice(1)).join("") + "Icon"
}
