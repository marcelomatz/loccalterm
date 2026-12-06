# loccalTERM — Proposta e Plano de Reescrita do myTERM

Data: 2026-12-05 · Origem auditada: `D:\Writtt\myterm` v0.6.0 · Design system alvo: `D:\apps\loccalui` · Fundação Go: `D:\Writtt\matz-core`

---

## 1. Resumo

loccalTERM é a reescrita do myTERM preservando 100% das funcionalidades e da engenharia (PTY ConPTY, Actor CSP, scrollback Zero-GC, busca de histórico BM25/Radix/Fuzzy, CircuitBreaker, ForensicChain, explorer/git, split, OmniCommand), com três mudanças estruturais:

1. Frontend reescrito em React sobre o design system `loccalui`, com todo componente novo criado primeiro no `loccalui`.
2. Backend reorganizado em Arquitetura Hexagonal de 4 camadas (hoje o `app.go` mistura HTTP, exec de git e regras).
3. Ollama passa a ser opt-in: área de Configurações para ativar, informar o host, testar a conexão e escolher quais modelos ficam disponíveis.

Além disso, a auditoria encontrou defeitos reais no myTERM que não devem ser portados (seção 3).

---

## 2. Inventário do que o myTERM realmente faz hoje

Fonte: `main.go`, `internal/adapters/wails/app.go` (332 linhas), `internal/domain/session_actor.go` (341), `frontend/src/main.ts` (523), `matz-core/terminal` (PTY) e `@loccal/ui` `TerminalModule` (abas/xterm).

| Área | Comportamento atual | Onde vive |
| :--- | :--- | :--- |
| PTY | ConPTY/PTY via `go-pty`, 64 KiB por write, clamp de cols/rows, `TERM=xterm-256color`, allowlist de shells | `matz-core/terminal` |
| Shells | Detecta Git Bash, MSYS2, Cygwin, pwsh, Windows PowerShell, cmd, WSL (só se houver distro), nu, zsh, fish | `matz-core/terminal/shells.go` |
| Abas | Criar/fechar/trocar, seletor de shell, tema dark/light, fit automático | `@loccal/ui` `TerminalModule` |
| Split | Segundo `TerminalModule` ao lado (não é árvore de painéis) | `main.ts` |
| Explorer | Lista diretório, navega, `cd` no PTY ativo, branch e até 20 arquivos modificados (git CLI) | `InspectWorkspaceDir` |
| Command Tracker | Lista local no frontend + atalhos (git status, go version, npm build) | `main.ts` |
| Histórico no backend | Indexa comandos enviados, BM25 + FuzzyRank, RadixTree para autocomplete, contagem de execuções | `session_actor.go` |
| Scrollback | `RingBuffer` de 500 linhas por sessão, dono único via Actor | `session_actor.go` |
| Auditoria | `ForensicChain` SHA-256 de open/close/command; `GetRuntimeTelemetry` | `session_actor.go` |
| IA | Painel lateral: modelo digitado à mão, `/api/generate` em stream, botão Executar | `GenerateOllamaResponse` |
| Resiliência | `CircuitBreaker` (3 falhas, 6 s de cooldown) protege só `GetOllamaModels` | `session_actor.go` |
| Janela | Frameless 1320x760, TitleBar com OmniCommand, min/max/close, launcher de apps da suíte, check de update | `main.go` |
| Atalhos | Ctrl+K, Ctrl+Shift+T, Ctrl+B, Ctrl+E, Ctrl+I; sashes arrastáveis (270 px / 330 px) | `main.ts` |

Funcionalidades citadas no README mas ausentes do código atual (versão Svelte anterior, a recuperar via `git log` na Fase 0 e decidir caso a caso): tema customizável com preview, copy-on-select, zoom de fonte (Ctrl+= / Ctrl+-), Ctrl+V, WebGL com fallback Canvas, confirmação ao fechar com 2+ sessões, painéis com árvore arbitrária.

Bindings do backend que o frontend atual não usa: `GetSessionScrollback`, `SearchCommandHistory`, `AutocompleteCommand`, `GetRuntimeTelemetry`, `SessionCount`. Existe lógica boa sem interface; o loccalTERM passa a expô-la.

---

## 3. Defeitos encontrados (não portar)

| # | Problema | Impacto | Correção no loccalTERM |
| :-- | :--- | :--- | :--- |
| 1 | Histórico indexa o que é digitado sem interpretar teclas: backspace, setas, Tab, colagem e senhas digitadas viram "comando" | Histórico incorreto; segredos em texto claro em memória, disco e ForensicChain | Reconstruir a linha com um parser mínimo de teclas; ignorar entrada quando o PTY está em modo sem eco; redigir por `ShannonEntropy` antes de indexar/auditar |
| 2 | `WriteBehindCoalescer` grava só o lote sujo via `WriteYAMLAtomic` e o histórico nunca é recarregado na partida | Possível perda do histórico entre execuções (verificar semântica do coalescer na Fase 1) | Carregar na inicialização; persistir estado completo em snapshot + log incremental |
| 3 | Dois eventos por chunk (`terminal-output:<id>` e `terminal:data`) | IPC dobrado em saída pesada | Um único evento tipado, com batching por frame (~8 ms) |
| 4 | `string(buf[:n])` pode cortar UTF-8 multibyte entre leituras | Caracteres quebrados | Decoder com resíduo de bytes por sessão (upstream em `matz-core/terminal`) |
| 5 | `CloseSession` só fecha o PTY | Árvore de processos pode ficar órfã (Regra 9) | `taskkill /F /T /PID` + limpeza de porta TCP, atrás de uma porta `ProcessKiller` |
| 6 | Scrollback guarda chunks quebrados por `\n` contendo sequências ANSI | Busca e "enviar contexto à IA" sujos | Normalizar (strip ANSI) ao indexar, manter bruto só no xterm |
| 7 | `GenerateOllamaResponse` não passa pelo CircuitBreaker, não é cancelável, host fixo, modelo digitado à mão | IA trava a UI offline; sem controle do usuário | Cliente Ollama único com breaker, contexto cancelável e request ID |
| 8 | Dados fictícios: caminho `D:\MATZ` fixo, "git status" e "go version" pré-carregados como histórico (viola Regra 10) | Telemetria falsa | Estado inicial vazio ou real |
| 9 | `exec.Command("git")` sem timeout e executado a cada navegação | Congela em repositórios grandes | `CommandRunner` com timeout, cache LRU por diretório e invalidação por mudança |
| 10 | Frontend é um único `main.ts` com `innerHTML` e strings de template | Sem testes, sem i18n (viola Regra 13) | React + componentes do design system |
| 11 | Textos fixos em português | Sem `pt-BR`/`en-US`/`es-ES` | Camada i18n (decisão D1) |

---

## 4. Decisões que precisam de confirmação

**D1 — Qual design system.** Existem dois:

- `D:\Writtt\matz-ui` (pacote vanilla antigo da suite, fora do loccal ui): TypeScript vanilla, 110+ componentes, 185 ícones, i18n, algoritmos TS, Diff, `TerminalModule`. É o que o `AGENTS.md`/`GEMINI.md` chamam de "matz ui".
- `D:\apps\loccalui`: kit React 19 + Base UI + Tailwind 4 no formato shadcn (registry), com `window-frame`, `status-bar`, `tree-view`, `command`, `resizable`, `tabs`, `sheet`, `switch`, `field`. Foi criado ao lado do loccalTERM hoje e é o que entendi como "em anexo".

Este plano assume o **`loccalui` (React)**. Consequências: não há `loccalIcon` (usa `lucide-react`, sem emoji, compatível com a Regra 1 no espírito), não há i18n nem algoritmos TS; ambos entram como upstream (seção 6). Se a intenção era o `@loccal/ui` vanilla, as Fases 2, 3 e 5 mudam de forma, mas a arquitetura Go e o resto permanecem.

**D2 — Ollama desligado por padrão.** Nenhuma chamada de rede ao Ollama acontece até o usuário ativar. Padrão proposto: desligado.

**D3 — IA nunca executa sozinha.** O comando sugerido é inserido no prompt do PTY (sem Enter) ou executado só por clique explícito, com aviso para padrões destrutivos (`rm -rf`, `Remove-Item -Recurse`, `format`, `dd`, `git push --force`).

---

## 5. Arquitetura proposta

```
D:\apps\loccalTERM
  main.go                      Wails v3, janela frameless, injeta dependências
  wails.json  go.mod           replace matz-core => ..\..\Writtt\matz-core
  internal/
    domain/                    puro, sem SO/Wails/HTTP
      session.go               Session, ShellProfile, PaneID
      command.go               CommandRecord, LineReconstructor (parser de teclas), SecretRedactor
      ai.go                    AIConfig, ModelRef, SuggestionRisk
      settings.go              Settings (versionado)
    application/               casos de uso, depende só de domain + portas
      ports.go                 PTYGateway, ProcessKiller, CommandRunner, SettingsStore,
                               HistoryStore, LLMClient, Clock, EventSink
      session_service.go       abrir/fechar/redimensionar/escrever, ciclo de vida, auditoria
      history_service.go       Actor CSP, BM25+Radix+Fuzzy, scrollback RingBuffer
      workspace_service.go     explorer + git com cache LRU
      ai_service.go            gate de habilitação, contexto, stream, cancelamento, risco
      settings_service.go      leitura/escrita atômica, migração de versão
      telemetry_service.go     ForensicChain, métricas reais
    adapters/
      pty/                     matz-core/terminal (go-pty) + Windows job-object kill
      ollama/                  cliente HTTP, breaker, stream NDJSON, /api/tags, /api/version, /api/show
      store/                   JSON/YAML atômico em ~/.matz/loccalterm/
      exec/                    OSCommandRunner + MockCommandRunner
    presentation/wails/        app.go enxuto: valida, delega, emite eventos tipados
  frontend/                    Vite + React 19 + Tailwind 4 + componentes do loccalui
    src/{app,features/{terminal,workspace,history,ai,settings},lib/{ipc,i18n}}
```

Algoritmos COE reaproveitados (Regra 2): `flow.Actor`, `ds.RingBuffer`, `text.BM25Index`/`RadixTree`/`FuzzyRank`, `flow.WriteBehindCoalescer`, `flow.CircuitBreaker` + `ExponentialBackoff`, `flow.GCRALimiter` (limite de requisições de IA e de IPC de escrita), `ds.LRUCache` (git por diretório), `integrity.ForensicChain`, `telemetry.ShannonEntropy` (redação de segredos), `graph.TopologicalSort` não necessário.

Fluxo de dados do PTY: `Shell -> go-pty -> decoder UTF-8 -> batcher 8 ms -> evento único "pty:data" -> xterm`. A cópia para o Actor de histórico é assíncrona e com `TrySend` (nunca bloqueia a saída).

IPC: bindings Wails v3 + fallback HTTP local verificando se o método existe (Regra 9), isolado em `lib/ipc`.

---

## 6. Componentes novos a criar primeiro no `loccalui`

Regra do usuário: nenhum componente de interface nasce dentro do loccalTERM. Cada item entra no `components/ui` + `components/demos` + `lib/registry.ts` do `loccalui`, é publicado no registry e depois adicionado ao loccalTERM.

| Componente | Função | Reaproveita |
| :--- | :--- | :--- |
| `terminal-view` | Wrapper xterm (fit, WebGL com fallback, search, web-links, copy-on-select, tema por tokens `--terminal-*`) sobre interface `TerminalTransport` sem acoplamento a Wails | `@xterm/*` |
| `terminal-tabs` | Abas com ponto de estado, renomear, reordenar, fechar, menu de novo shell | `tabs`, `dropdown-menu` |
| `pane-tree` | Árvore recursiva de splits (horizontal/vertical), foco, atalhos, imutável | `resizable` |
| `shell-picker` | Seleção de shell com rótulos amigáveis (pwsh, Git Bash, WSL...) | `select` |
| `command-block` | Comando sugerido com copiar, inserir, executar, selo de risco | `button-group`, `badge` |
| `ai-panel` | Painel de conversa em stream com cancelar, estados desligado/offline/sem modelo | `sheet`, `textarea`, `spinner` |
| `model-list` | Lista de modelos com checkbox, tamanho, família, quantização, padrão (radio), busca | `checkbox`, `radio-group`, `table` |
| `connection-status` | Latência, estado do breaker (fechado/aberto/meio-aberto), botão testar | `status-bar` (`StatusDot`) |
| `settings-layout` | Navegação lateral por seção + corpo com `field`s, indicador de alterações não salvas | `field`, `separator` |
| `history-palette` | Busca de comandos com score, contagem de execuções, Enter insere, Ctrl+Enter executa | `command`, `kbd` |
| `i18n` (provider + `useT`/`pick` + `locale-switch`) | `pt-BR`, `en-US`, `es-ES`, persistência em `localStorage`, evento de troca | portar de `@loccal/ui/i18n` |
| `file-tree` com badges git | Explorer com status por arquivo | `tree-view` |

Cada um com demo, página de docs, acessibilidade por teclado (`Esc`, setas, `Enter`) e densidade desktop (TitleBar 38 px, StatusBar 24 px; hoje o `status-bar` do kit tem 28 px, ajuste aditivo via prop).

Upstream em `matz-core` (aditivo, Regra 6): `terminal.Manager` ganha decoder UTF-8, evento único, `ExitCode`, `KillTree`, e `suite.OllamaConfig`/cliente compartilhado (o `bycode` já tem um `ollama_adapter.go` maduro com `/api/chat`, métricas e transportes; extrair a base comum evita um terceiro cliente, Regra 5).

---

## 7. Área de configuração do Ollama

Seção **Configurações > IA local (Ollama)**:

1. **Ativar IA local** (switch, padrão desligado). Desligado: o painel de IA, o atalho Ctrl+I e a entrada no OmniCommand ficam ocultos e o backend rejeita qualquer chamada.
2. **Host** (padrão `http://127.0.0.1:11434`). Host fora de loopback exibe aviso de que prompts e contexto saem desta máquina.
3. **Testar conexão**: `GET /api/version`, mostra versão e latência; estado do CircuitBreaker visível.
4. **Modelos instalados**: `GET /api/tags`, lista com tamanho/família/quantização (`/api/show` sob demanda). O usuário marca os modelos habilitados e escolhe o padrão; só os habilitados aparecem no seletor do painel. Modelo habilitado que sumiu do Ollama fica marcado como indisponível, sem apagar a escolha.
5. **Parâmetros**: temperatura, `num_ctx`, `keep_alive`, timeout; valores seguros por padrão.
6. **Contexto enviado**: três chaves independentes, todas desligadas ou mínimas por padrão — diretório e shell atuais; últimas N linhas do scrollback (ANSI removido); saída do último comando. Segredos de alta entropia são mascarados antes do envio.
7. **Comportamento**: confirmar antes de executar comandos de risco (ligado e não desativável para padrões destrutivos).
8. Persistência: `~/.matz/loccalterm/settings.json`, escrita atômica, `schemaVersion` com migração idempotente.

Backend: `AIService` usa `/api/chat` em stream NDJSON, `request_id` por chamada, `Cancel(requestID)`, breaker + backoff exponencial + `GCRALimiter`. Eventos: `ai:chunk`, `ai:done`, `ai:error` (com código tipado, não texto livre).

---

## 8. Plano de execução

Estimativas em dias de trabalho de uma pessoa; cada fase termina com testes passando e `ARCHITECTURE.md`/`TEST_COVERAGE.md` atualizados.

| Fase | Entrega | Critério de pronto | Dias |
| :-- | :--- | :--- | :-- |
| 0. Auditoria e decisões | Responder D1–D3; ler o histórico git do myTERM e fechar a lista de features do README; matriz "feature -> teste de regressão" | Matriz aprovada | 1 |
| 1. Upstream `matz-core` | Decoder UTF-8, evento único, `KillTree`, `ExitCode`, cliente Ollama compartilhado; confirmar semântica do coalescer (defeito 2) | `go test -cover` >= 85% no pacote | 2 |
| 2. Upstream `loccalui` | Os 12 componentes da seção 6 com demos, docs e registry; `status-bar` com altura configurável | `next build` verde; demos navegáveis; teclado completo | 5 |
| 3. Esqueleto loccalTERM | Wails v3 + Vite + React, `go.mod` com `replace`, janela frameless, TitleBar arrastável com duplo clique, build `loccalterm.exe` | App abre vazio com TitleBar/StatusBar nas métricas | 1 |
| 4. Backend hexagonal | `domain` + `application` + `adapters` + `presentation`; Actor de histórico com parser de linha e redação; persistência com carga na partida; `MockCommandRunner` | Cobertura >= 85-90%; testes de regressão do PTY com PTY falso | 4 |
| 5. Shell da interface | Abas, `pane-tree`, explorer/git, tracker real, `history-palette`, OmniCommand, atalhos, sashes, confirmação ao fechar com 2+ sessões | Paridade com a matriz da Fase 0 | 4 |
| 6. IA / Ollama | `AIService`, adapter, painel, seção de configurações completa (seção 7) | Funciona ligado, desligado e com Ollama offline; modelos escolhidos persistem | 3 |
| 7. Configurações gerais, i18n, temas | Fonte, tema, shell padrão, cwd inicial, copy-on-select; `pt-BR/en-US/es-ES` em todos os textos | Nenhum texto fixo fora do dicionário | 2 |
| 8. Telemetria e forense | Tela de telemetria real (buffers, comandos indexados, breaker, cadeia SHA-256 com verificação) | Sem nenhum dado inventado | 1 |
| 9. Qualidade e release | `go test -cover`, `vitest`, teste E2E do PTY real no Windows, medição de latência de teclado e throughput de saída, instalador, docs | Metas de cobertura; `loccalterm.exe` gerado | 2 |

Total estimado: cerca de 25 dias. Caminho crítico: Fase 2 (componentes) bloqueia as Fases 5–7; Fases 1 e 4 podem andar em paralelo com a 2 por não compartilharem arquivos.

---

## 9. Riscos

| Risco | Mitigação |
| :--- | :--- |
| `AGENTS.md` aponta o pacote vanilla antigo da suite como design system único; o `loccalui` React é divergente | Confirmar D1 antes da Fase 2 |
| Kit `loccalui` é Next.js (App Router); Wails precisa de SPA estática | Consumir só `components/ui` via registry/copy em projeto Vite; nada de RSC no loccalTERM |
| `loccalui` não traz i18n nem ícones próprios | Portar i18n (174 linhas no `@loccal/ui`); manter `lucide-react` |
| Desempenho de saída intensa no WebView2 | Batching por frame, WebGL, medição na Fase 9 com meta de 60 fps em `yes`/`cat` de arquivo grande |
| Pasta `D:\apps\loccalTERM` não é repositório git | `git init` na Fase 3 |
| Replace relativo para `matz-core` quebra se as pastas mudarem | Documentado no README; `go.work` opcional |

---

## 10. Fora do escopo desta reescrita

Sincronização em nuvem, plugins de terceiros, provedores de IA que não sejam Ollama (a porta `LLMClient` deixa o encaixe pronto), macOS/Linux como alvo de primeira classe (o código continua portável, mas os testes e o instalador miram Windows).

---

## 11. Andamento

**Fase 0 (concluída):** matriz de paridade em [docs/FEATURE_MATRIX.md](docs/FEATURE_MATRIX.md). Achados que alteram o plano:

- Defeito 2 confirmado: `WriteBehindCoalescer.Flush` esvazia o mapa sujo e o callback do myTERM sobrescreve o arquivo com só o lote.
- A v0.5.3 tinha `CommandTracker` com OSC 133 e exit code, análise de erro por IA e presets de cor que a 0.6 perdeu. Entram na matriz (C2, D3, E1).
- No ConPTY o leitor nunca recebia EOF quando o shell encerrava sozinho, então o evento de saída não disparava. Corrigido na Fase 1.
- Duas decisões novas: D4 (boas-vindas) e D5 (ícones de arquivo).

**Fase 1 (concluída em `matz-core/terminal`, 88% de cobertura):** `UTF8Carry`, `outputBatcher`, `KillTree`, `Options{Unified, BatchWindow}` (padrão preserva o comportamento atual), `exitCode` no `terminal:exit` e `watchExit`. `go build ./...` do `matz-core` e do `myterm` passam. O cliente Ollama compartilhado foi adiado para a Fase 6, porque o adapter do bycode depende de entidades do próprio app e extrair antes de definir a porta `LLMClient` do loccalTERM seria especulativo.

**Fase 2 (concluída em `D:\apps\loccalui`):** 12 componentes novos em `components/ui` com demos, entradas no registry (categorias novas "Terminal" e "IA") e lógica pura em `lib/` coberta por 10 testes (`npm test`): `terminal-view`, `terminal-tabs`, `pane-tree`, `shell-picker`, `history-palette`, `file-tree`, `command-block`, `ai-panel`, `model-list`, `connection-status`, `settings-layout`, `locale-switch` (mais `lib/i18n`). `status-bar` ganhou `density="compact"` (24 px), aditivo. `tsc --noEmit` e `next build` passam; verificado no navegador: terminal com eco e troca de tema, split e redimensionamento do `pane-tree`, `ai-panel` e `model-list`.

Pendências da Fase 2: os arquivos JSON do registry shadcn (`/r/*.json`) não existem no repositório, então a instalação por URL citada nas páginas ainda não funciona para nenhum componente; o loccalTERM vai copiar os arquivos direto. Faltam testes de interação (DOM) dos componentes: só a lógica pura tem teste automatizado.

**Fases 3 e 4 (concluídas):**

- Esqueleto Wails v3 + Vite: `frontend/` com componentes copiados do loccalui por `npm run sync:ui` (fonte única), `src/lib/ipc.ts` (único ponto que conhece métodos Go), `App.tsx` com `WindowFrame`/`TitleBar` Windows, `StatusBar` compacta e `LocaleSwitch`. `npm run build` e `tsc` passam; `loccalterm.exe` (19 MB, `-H windowsgui`) abre a janela "loccalTERM" sem falhar. Repositório git iniciado.
- Backend hexagonal completo (domain / application / adapters / bootstrap / presentation) com cobertura entre 88% e 100% por pacote (ver [TEST_COVERAGE.md](TEST_COVERAGE.md)) e [ARCHITECTURE.md](ARCHITECTURE.md).
- Não verificado ainda: o nome qualificado dos métodos em `Call.ByName` (`loccalterm/internal/presentation/wails.App.*`) e a chegada de eventos no frontend. A tela mostra o erro do IPC se o nome estiver errado; confirmar na Fase 5 com o terminal real. O `TitleBar` do loccalui tem 40 px (a regra da suíte pede 38 px): ajuste a fazer no loccalui.

**Fase 5 (concluída):** terminal real no app. `App.tsx` abre sessões PTY, com abas (`TerminalTabs`), painéis divididos (`PaneTree`), seletor de shell, paleta de histórico (`HistoryPalette`, busca BM25/fuzzy no backend) e atalhos em captura (Ctrl+Shift+T nova aba, D/E dividir, W fechar painel, H histórico, setas para alternar). Estado puro em `lib/workspace.ts` (6 testes). `lib/ptybus.ts` distribui `pty:data`/`pty:exit` e guarda a saída que chega antes do terminal montar. Verificado no app real via a porta de depuração do WebView2 (`LOCCALTERM_DEBUG_PORT`, desligada por padrão): `Call.ByName` e eventos funcionam, digitação chega ao git-bash, split e nova aba funcionam, o histórico encontra o comando.

Defeitos achados e corrigidos nesse teste: (1) o relatório de foco `ESC[I`/`ESC[O` marcava a linha como não confiável e nada era gravado no histórico (domain, com teste); (2) chamadas `Write` concorrentes do Wails podiam chegar fora de ordem, agora enfileiradas por sessão; (3) scrollbar na barra de abas e rótulo "Automático" do `ShellPicker`, corrigidos no loccalui e sincronizados; (4) a primeira aba era aberta duas vezes.

Pendências: TitleBar 40 px (regra: 38 px) no loccalui; o cwd da barra de status mostra `~` em vez do caminho real (virá do `InspectDir` na Fase 6); painel lateral de arquivos/git, tela de configurações (Ollama) e painel de IA ficam para as Fases 6 e 7.

**Fase 6 (concluída):** painel de arquivos com git (`Explorer`: pastas sob demanda, branch, contagem de alterações, `cd` no terminal ativo), tela de configurações (`SettingsDialog` sobre `SettingsLayout` do loccalui: Terminal, IA local e Geral) e painel do assistente (`AiSidebar` sobre `AiPanel`, com streaming, cancelamento e blocos de comando que só entram no terminal por clique). Atalhos: Ctrl+Shift+F explorador, Ctrl+Shift+A assistente, Ctrl+, configurações (Ctrl+B ficou livre para o readline). Todo texto novo existe em pt-BR, en-US e es-ES.

O Ollama é opt-in: com a IA desligada, nada toca a rede. Ao ativar, o usuário testa a conexão (versão e latência reais, aviso quando o endereço não é local), busca os modelos instalados, escolhe quais habilitar e o padrão; só modelos habilitados são aceitos pelo backend. Verificado de ponta a ponta com um Ollama real (v0.40.21): ativar, testar, listar, habilitar `moondream`, salvar em `settings.json`, perguntar e receber a resposta em streaming.

Defeitos achados nesse teste e corrigidos: (1) `Get` das configurações devolvia lista de modelos `null` e a tela de IA quebrava ao ativar (agora `[]`, com teste e defesa no frontend); (2) junctions e links do Windows apareciam como arquivos de 0 B (agora seguem o destino, links quebrados ficam ocultos, com teste); (3) um modelo sem token de parada gerou 2040 tokens e travou o servidor para os pedidos seguintes (agora `num_predict` = 1024); (4) limites dos campos numéricos da tela alinhados com os do backend.

Não coberto: o cwd da barra de status ainda é o da abertura (o shell não informa `cd`); o arquivo de configuração e o histórico usados nos testes foram apagados para não deixar a IA ligada na máquina.

**Fase 7 (concluída):** nenhum texto fixo fora do dicionário. O app inteiro (títulos, tooltips, controles da janela, paleta de histórico, árvore de arquivos, confirmações e os erros do backend por código estável via `lib/errors.ts`) fala pt-BR, en-US e es-ES. Upstream no loccalui, aditivo: `WindowFrame` aceita `labels` e `DialogContent` aceita `closeLabel`. Novos: zoom da fonte (Ctrl+=, Ctrl+-, Ctrl+0, gravado nas configurações com debounce), prévia do tema (fundo, texto e as 16 cores) na tela de configurações e confirmação ao fechar a janela com 2 ou mais sessões (A15).

Rede de segurança de i18n (`npm test`, 9 testes no total): os três dicionários têm as mesmas chaves e marcadores `{x}`; toda chave usada em `t("...")` existe; nenhum texto literal visível em JSX fora de `components/ui`. O terceiro teste nasceu de um defeito real: a primeira tentativa de adicionar as chaves falhou em silêncio e o app mostrou `win.minimise` na tela; só a verificação no app real pegou, e agora o teste pega. Verificado no app real: troca para EN, rótulos traduzidos, confirmação, prévia e zoom persistido.

Fora do escopo desta fase: as mensagens de erro em português que o Go gera continuam como texto de reserva quando não há tradução para o código.

**Fase 8 (concluída):** telemetria e forense com dados reais. Trilha SHA-256 durável em `forensic.jsonl` (restaurada e verificada na abertura, quarentena `.bak` + `chain.reset` se adulterada). Tela de Telemetria (Ctrl+Shift+M) com sessões, buffers, comandos indexados, gravações pendentes, estado da IA e do circuito, e a cadeia com botão Verificar (memória x disco, primeiro elo inválido). Novos no loccalui: `MetricGrid` e `HashChain`; no matz-core: `RestoreForensicChain` e `FirstInvalidForensicRecord`. Verificado no app real: 3 elos íntegros, persistência após reiniciar (3 restaurados) e adulteração detectada (`broken-on-start`, arquivo `.bak`). Limite documentado: integridade, não autenticidade.

**Fase 9 (concluída):** qualidade e release. Suíte Go verde (cobertura acima de 85% em todos os pacotes), `npm test` verde, E2E no app real (10 verificações), medição de latência (p50 ≈ 10 ms) e vazão (≈ 1,6 MiB/s, gargalo não atribuído), pacote `dist\loccalterm-0.1.0-windows-x64.zip` com instalador por usuário testado (instalar, rodar o E2E no exe instalado, desinstalar). Limites: sem assinatura digital; instalador é script PowerShell, não MSI/NSIS (nenhum gerador instalado nesta máquina).

**Ajustes pós-Fase 9:** o explorador agora acompanha o diretório do terminal ativo (troca junto com a aba ou painel), com leitura do cwd real do processo (inclusive atrás do launcher do Git Bash) e do prompt do PowerShell. Upstream no loccalui: o seletor de shell fica centralizado verticalmente com as abas (`terminal-tabs` envolve o `trailing`). Verificado no app real com duas abas: loccalui em uma, C:\Windows na outra, e o explorador trocou ao alternar.

**Ícones:** o loccalTERM usa os ícones próprios do loccalui (`@loccal/ui/icons`, pacote 0.2.0 em `frontend/vendor`) e não depende mais de `lucide-react`. A cópia legada de `src/components/ui` foi removida; o loccalui também saiu do lucide (site, componentes, pacote e peers) e a seção "Migrar do lucide-react" foi retirada da documentação.
