# Matriz de Paridade — myTERM -> loccalTERM (Fase 0)

Fontes auditadas: myTERM v0.6.0 (working tree), v0.5.3 (`git show 876ede7`, última versão Svelte), `matz-core/terminal`.
Legenda de destino: Manter = portar igual; Corrigir = portar com correção; Novo = não existia; Decidir = precisa de escolha do usuário.

## A. Terminal e PTY

| # | Funcionalidade | Origem | Destino | Teste de regressão |
| :-- | :--- | :--- | :--- | :--- |
| A1 | Detecção de shells (Git Bash, MSYS2, Cygwin, pwsh, PowerShell, cmd, WSL com distro, nu, zsh, fish) | matz-core | Manter | `TestDetectShellsAndBestShell` + mock de FS |
| A2 | Allowlist de shell, limite 64 KiB por write, clamp de cols/rows | matz-core | Manter | `TestManagerRejectsInvalidInput` |
| A3 | `TERM=xterm-256color`, `COLORTERM=truecolor`, env extra | matz-core | Manter | teste de env no PTYGateway |
| A4 | Resolução de cwd (`~`, vazio = home) | matz-core | Manter | `TestResolveCwd` |
| A5 | UTF-8 intacto entre leituras | ausente | Corrigir (feito: `UTF8Carry`) | `TestUTF8CarryEveryCutPosition` |
| A6 | Evento único + batching | ausente | Corrigir (feito: `Options`) | `TestManagerUnifiedEventsAndExitCode` |
| A7 | Encerramento de árvore de processos | ausente | Corrigir (feito: `KillTree`) | `TestKillTreeTerminatesChildTree` |
| A8 | Código de saída e detecção de saída natural (`exit`) | ausente; no ConPTY o evento de saída nunca disparava | Corrigir (feito: `watchExit`) | `TestManagerUnifiedEventsAndExitCode` (exit 7) |
| A9 | Abas: criar, fechar, alternar, seletor de shell | @loccal/ui `TerminalModule` | Manter (`terminal-tabs`) | E2E |
| A10 | Split de painéis | myTERM 0.6: 2 hosts fixos; 0.5.x: atalhos Ctrl+Shift+D/E | Corrigir (`pane-tree` recursivo) | vitest da árvore |
| A11 | Ctrl+Tab / Ctrl+Shift+Tab com debounce | 0.5.3 | Manter | vitest de atalhos |
| A12 | Ctrl+C copia se houver seleção, Ctrl+V cola (sem colar duas vezes) | 0.5.3 | Manter | vitest |
| A13 | Copy-on-select (opcional) | 0.5.3 settings | Manter | vitest |
| A14 | Zoom de fonte (Ctrl+=, Ctrl+-) | README / 0.5.3 | Manter | vitest |
| A15 | Fechar com 2+ sessões pede confirmação | 0.5.3 `ConfirmCloseModal` | Manter | E2E |
| A16 | Resize por `ResizeObserver` | 0.5.3 | Manter | vitest |
| A17 | WebGL com fallback Canvas | README | Manter | smoke |
| A18 | Tela de boas-vindas com escolha de shell e banner ANSI | 0.5.3 `WelcomeScreen` | Pendente (D4): nao ha estado vazio sem abas ainda | - |
| A19 | Modal de erro ao falhar a criação da sessão, fecha em 5 s, reinicia o timer ao passar o mouse | 0.5.3 | Manter | vitest |

## B. Workspace

| # | Funcionalidade | Origem | Destino |
| :-- | :--- | :--- | :--- |
| B1 | Explorer: listar, entrar, subir, ocultar `.*` e `node_modules` | 0.6 + 0.5.3 | Manter (`file-tree`) |
| B2 | Ícones por tipo de arquivo (material-icons, 1000+ SVG em `frontend/public`) | 0.5.3 e 0.6 | Feito: `FileTypeIcon` do Loccal UI (D5) |
| B3 | `cd` no PTY ativo a partir do explorer | 0.6 | Manter, com escape correto de aspas por shell |
| B4 | Branch e arquivos modificados (git CLI) | 0.6 | Corrigir: timeout, cache LRU, sem caminho fixo |
| B5 | Abrir arquivo no editor configurado (`defaultEditorCmd`) | 0.5.3 | Manter |
| B6 | Pasta inicial configurável (`startupPath`) | 0.5.3 | Manter |

## C. Histórico, rastreio e telemetria

| # | Funcionalidade | Origem | Destino |
| :-- | :--- | :--- | :--- |
| C1 | Indexação de comandos com BM25 + Fuzzy; autocomplete Radix | 0.6 backend (sem UI) | Manter e expor (`history-palette`) |
| C2 | Captura do comando | 0.6: parse cru do input (incorreto); 0.5.3 `CommandTracker`: OSC 133 + exit code + saída | Corrigir: preferir OSC 133 (shell integration) com fallback ao reconstrutor de linha; ignorar modo sem eco |
| C3 | Persistência do histórico | 0.6: grava só o lote (defeito confirmado) e não recarrega | Corrigir: snapshot completo + carga na partida |
| C4 | Scrollback em `RingBuffer` | 0.6 | Manter, sem ANSI |
| C5 | `ForensicChain` de open/close/command | 0.6 | Manter, com redação de segredos |
| C6 | Telemetria do runtime na UI | 0.6 backend (sem UI) | Feito: `telemetry-dialog.tsx` |
| C7 | Atalhos rápidos e lista de rastreio | 0.6 (fictícios) | Corrigir: dados reais |

## D. IA (Ollama)

| # | Funcionalidade | Origem | Destino |
| :-- | :--- | :--- | :--- |
| D1 | Painel de ajuda gerando comando em stream | 0.6 | Manter, agora opt-in |
| D2 | Listagem de modelos protegida por CircuitBreaker | 0.6 | Manter e estender a todas as chamadas |
| D3 | Análise de erro de comando por IA (popup `TerminalError`, com limiar de tamanho para ignorar typos) | 0.5.3 | Manter (usa `CommandTracker` do C2 e exit code != 0); respeita o switch de IA |
| D4 | Host e modelo configuráveis | 0.5.3 settings (0.6 perdeu) | Manter, na nova área de configuração |

## E. Aparência, configurações e suite

| # | Funcionalidade | Origem | Destino |
| :-- | :--- | :--- | :--- |
| E1 | Presets de cor: Cyber Noir, Pampulha Night, Espresso Code, Gopher's Forge, Phosphor, entre outros | 0.5.3 `COLOR_PRESETS` | Manter como tokens `--terminal-*` do `terminal-view` |
| E2 | Fonte, tamanho (8-28), line-height (1.0-2.0), tamanho da fonte da árvore (10-24), scrollback (500-10000) | 0.5.3 | Manter |
| E3 | Shell padrão | 0.5.3 | Manter |
| E4 | Tema claro/escuro da suite | 0.6 | Manter |
| E5 | i18n (0.5.3 tinha dicionários por componente) | 0.5.3 | Manter, `pt-BR/en-US/es-ES` |
| E6 | Check de atualização + toast | 0.5.3 / 0.6 | Manter (`UpdateToast`) |
| E7 | Launcher de outros apps da suite na TitleBar | 0.6 | Manter |
| E8 | Janela frameless, drag e duplo clique, OmniCommand | 0.6 | Manter |
| E9 | Atalhos Ctrl+K, Ctrl+Shift+T, Ctrl+B, Ctrl+E, Ctrl+I; sashes arrastáveis | 0.6 | Manter |
| E10 | Persistência de settings | 0.5.3: `localStorage`; 0.6: sem | Corrigir: arquivo em `~/.matz/loccalterm/settings.json` com `schemaVersion` |
| E11 | Extensões "enterprise" (Monaco, Git tree) isoladas por `extension.registry` | 0.5.x | Fora do escopo (removidas do OSS no commit `5b4dbe9`) |

## F. Decisões novas da auditoria

- **D4 — Tela de boas-vindas.** A 0.6 abre direto num terminal. Recomendo não portar a tela cheia; mantê-la como estado vazio quando não houver abas.
- **D5 — Ícones de arquivo.** O set material-icons tem mais de 1000 SVG (peso e licença próprios). Recomendo um mapa enxuto de extensões sobre `lucide-react`, mantendo o set completo como opcional.
