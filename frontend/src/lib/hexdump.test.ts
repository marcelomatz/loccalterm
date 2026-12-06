import test from "node:test"
import assert from "node:assert/strict"
import { base64ToBytes, hexRows } from "./hexdump.ts"

test("hexRows formata deslocamento, bytes e ASCII", () => {
  const rows = hexRows(Uint8Array.from([0x48, 0x69, 0x00, 0xff, ...Array(14).fill(0x41)]), 16)
  assert.equal(rows.length, 2)
  assert.equal(rows[0].offset, "00000000")
  assert.deepEqual(rows[0].hex.slice(0, 4), ["48", "69", "00", "ff"])
  assert.equal(rows[0].ascii, "Hi..AAAAAAAAAAAA")
  assert.equal(rows[1].offset, "00000010")
  assert.equal(rows[1].hex.length, 2)
  assert.deepEqual(hexRows(new Uint8Array()), [])
})

test("base64ToBytes decodifica", () => {
  assert.deepEqual([...base64ToBytes("SGkA")], [0x48, 0x69, 0x00])
})
