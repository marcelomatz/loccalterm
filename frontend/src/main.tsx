import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import "@loccal/ui/styles.css"
import { LocaleProvider } from "@loccal/ui/lib/i18n"
import { App } from "./App"

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <LocaleProvider>
      <App />
    </LocaleProvider>
  </StrictMode>
)
