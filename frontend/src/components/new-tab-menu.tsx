import { CheckIcon, PlusIcon } from "@loccal/ui/icons"
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuGroup, DropdownMenuTrigger } from "@loccal/ui/dropdown-menu"
import { shellLabel } from "@loccal/ui/lib/shell-meta"

type Props = {
  /** Executaveis detectados pelo backend. */
  shells: string[]
  /** Shell padrao das configuracoes (vazio = automatico); recebe a marca de selecionado. */
  defaultShell: string
  /** Chamado com "" para o automatico ou com o caminho do shell escolhido. */
  onPick: (shell: string) => void
  label: string
  autoLabel: string
  heading: string
}

/** Botao "+" da barra de abas: abre a lista de shells (Automatico e os instalados) e cria a aba com a escolha. */
export function NewTabMenu({ shells, defaultShell, onPick, label, autoLabel, heading }: Props) {
  const items = [{ value: "", name: autoLabel, path: "" }, ...shells.map((p) => ({ value: p, name: shellLabel(p), path: p }))]
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        aria-label={label}
        title={label}
        className="flex size-7 shrink-0 items-center justify-center rounded-md text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/60 data-[popup-open]:bg-accent data-[popup-open]:text-foreground"
      >
        <PlusIcon className="size-4" />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="min-w-56">
        <DropdownMenuGroup>
          <DropdownMenuLabel>{heading}</DropdownMenuLabel>
          {items.map((it) => (
            <DropdownMenuItem key={it.value || "auto"} onClick={() => onPick(it.value)}>
              <span className="flex size-4 shrink-0 items-center justify-center">{it.value === defaultShell ? <CheckIcon className="size-3.5" /> : null}</span>
              <span>{it.name}</span>
              {it.path ? <span className="ml-auto max-w-48 truncate pl-3 font-mono text-[11px] text-muted-foreground">{it.path}</span> : null}
            </DropdownMenuItem>
          ))}
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
