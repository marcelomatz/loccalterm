// Hexdump puro (sem DOM) para o visualizador de arquivos binarios.

export type HexRow = { offset: string; hex: string[]; ascii: string }

/** Decodifica base64 em bytes. */
export function base64ToBytes(b64: string): Uint8Array {
  const bin = atob(b64)
  const out = new Uint8Array(bin.length)
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i)
  return out
}

/** Linhas de `width` bytes: deslocamento em hexadecimal, bytes e coluna ASCII (nao imprimiveis viram ponto). */
export function hexRows(bytes: Uint8Array, width = 16): HexRow[] {
  const rows: HexRow[] = []
  for (let i = 0; i < bytes.length; i += width) {
    const chunk = bytes.subarray(i, i + width)
    rows.push({
      offset: i.toString(16).padStart(8, "0"),
      hex: Array.from(chunk, (b) => b.toString(16).padStart(2, "0")),
      ascii: Array.from(chunk, (b) => (b >= 0x20 && b < 0x7f ? String.fromCharCode(b) : ".")).join(""),
    })
  }
  return rows
}
