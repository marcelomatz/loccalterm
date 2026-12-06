// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
// Nucleo puro do i18n (sem React): tipos, deteccao, escolha e traducao.

export type Locale = "pt-BR" | "en-US" | "es-ES"

export const LOCALES: { id: Locale; short: string; label: string }[] = [
  { id: "pt-BR", short: "PT", label: "Português (Brasil)" },
  { id: "en-US", short: "EN", label: "English (US)" },
  { id: "es-ES", short: "ES", label: "Español" },
]

export const LOCALE_STORAGE_KEY = "loccal-locale"
export const LOCALE_EVENT = "loccal:locale-changed"
export const DEFAULT_LOCALE: Locale = "pt-BR"

export type Dictionary = Record<string, string>
export type Dictionaries = Record<Locale, Dictionary>

export function isLocale(value: unknown): value is Locale {
  return value === "pt-BR" || value === "en-US" || value === "es-ES"
}

/** Escolhe o idioma inicial: valor salvo, depois idioma do navegador, depois o padrao. */
export function detectLocale(stored?: string | null, navigatorLanguage?: string): Locale {
  if (isLocale(stored)) return stored
  const lang = (navigatorLanguage ?? "").toLowerCase()
  if (lang.startsWith("pt")) return "pt-BR"
  if (lang.startsWith("es")) return "es-ES"
  if (lang.startsWith("en")) return "en-US"
  return DEFAULT_LOCALE
}

/** Valor por idioma, com queda para pt-BR. */
export function pick<T>(locale: Locale, values: Partial<Record<Locale, T>> & { "pt-BR": T }): T {
  return values[locale] ?? values["pt-BR"]
}

/** Traducao por chave, com interpolacao `{nome}` e queda para pt-BR e depois para a propria chave. */
export function translate(
  dicts: Dictionaries,
  locale: Locale,
  key: string,
  params?: Record<string, string | number>
): string {
  const raw = dicts[locale]?.[key] ?? dicts["pt-BR"]?.[key] ?? key
  if (!params) return raw
  return raw.replace(/\{(\w+)\}/g, (_, name: string) => (name in params ? String(params[name]) : `{${name}}`))
}
