// GERADO por scripts/sync-loccalui.mjs a partir do loccalui. Nao edite aqui.
"use client"

import * as React from "react"

import {
  DEFAULT_LOCALE,
  LOCALE_EVENT,
  LOCALE_STORAGE_KEY,
  detectLocale,
  isLocale,
  translate,
  type Dictionaries,
  type Locale,
} from "./i18n-core"

export * from "./i18n-core"

type LocaleContextValue = {
  locale: Locale
  setLocale: (locale: Locale) => void
}

const LocaleContext = React.createContext<LocaleContextValue>({
  locale: DEFAULT_LOCALE,
  setLocale: () => {},
})

function readStored(): string | null {
  try {
    return window.localStorage.getItem(LOCALE_STORAGE_KEY)
  } catch {
    return null
  }
}

function LocaleProvider({
  children,
  defaultLocale,
}: {
  children: React.ReactNode
  defaultLocale?: Locale
}) {
  const [locale, setLocaleState] = React.useState<Locale>(defaultLocale ?? DEFAULT_LOCALE)

  // Le o idioma salvo apos a hidratacao para nao divergir do HTML do servidor.
  React.useEffect(() => {
    if (defaultLocale) return
    setLocaleState(detectLocale(readStored(), navigator.language))
  }, [defaultLocale])

  React.useEffect(() => {
    document.documentElement.lang = locale
  }, [locale])

  // Sincroniza com outras instancias (outra janela via `storage`, mesma janela via evento).
  React.useEffect(() => {
    const onCustom = (e: Event) => {
      const next = (e as CustomEvent<Locale>).detail
      if (isLocale(next)) setLocaleState(next)
    }
    const onStorage = (e: StorageEvent) => {
      if (e.key === LOCALE_STORAGE_KEY && isLocale(e.newValue)) setLocaleState(e.newValue)
    }
    window.addEventListener(LOCALE_EVENT, onCustom)
    window.addEventListener("storage", onStorage)
    return () => {
      window.removeEventListener(LOCALE_EVENT, onCustom)
      window.removeEventListener("storage", onStorage)
    }
  }, [])

  const setLocale = React.useCallback((next: Locale) => {
    setLocaleState(next)
    try {
      window.localStorage.setItem(LOCALE_STORAGE_KEY, next)
    } catch {
      // armazenamento indisponivel: mantem so em memoria
    }
    window.dispatchEvent(new CustomEvent<Locale>(LOCALE_EVENT, { detail: next }))
  }, [])

  const value = React.useMemo(() => ({ locale, setLocale }), [locale, setLocale])
  return <LocaleContext.Provider value={value}>{children}</LocaleContext.Provider>
}

function useLocale() {
  return React.useContext(LocaleContext)
}

/** Hook de traducao para um conjunto de dicionarios do componente/aplicacao. */
function useT(dicts: Dictionaries) {
  const { locale } = useLocale()
  return React.useCallback(
    (key: string, params?: Record<string, string | number>) => translate(dicts, locale, key, params),
    [dicts, locale]
  )
}

export { LocaleProvider, useLocale, useT }
