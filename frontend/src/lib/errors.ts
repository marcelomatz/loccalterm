import { parseAppError, type AppError } from "./ipc"

type T = (key: string, params?: Record<string, string | number>) => string

/** Traduz um erro do backend pelo codigo estavel; sem traducao, mostra a mensagem original. */
export function localizeError(t: T, err: unknown | AppError): string {
  const e = typeof err === "object" && err !== null && "code" in err && "message" in err ? (err as AppError) : parseAppError(err)
  const key = `err.${e.code}`
  const text = t(key)
  return text === key ? e.message : text
}
