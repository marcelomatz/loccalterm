# Arquitetura do loccalTERM

Terminal PTY desktop (Go + Wails v3) em arquitetura hexagonal de 4 camadas.

```
presentation/wails  ->  application  ->  domain
                            ^
adapters (pty, ollama, store, osexec) implementam as portas de application
bootstrap = raiz de composicao (unico lugar que conhece adaptadores concretos)
```

| Camada | Responsabilidade | Regra |
|---|---|---|
| `internal/domain` | Entidades e regras puras: Session, LineReconstructor, RedactSecrets, AIConfig, Settings, git status | Sem I/O, sem relogio |
| `internal/application` | Portas (PTYGateway, LLMClient, CommandRunner, stores, Clock, EventSink) e servicos: sessao, historico, workspace, IA, configuracoes, telemetria | Depende so do domain e do matz-core |
| `internal/adapters` | `pty` (matz-core ConPTY), `ollama` (HTTP/NDJSON), `store` (JSON atomico), `osexec` (processos, disco, MockCommandRunner) | Implementam portas |
| `internal/presentation/wails` | Fachada `App` exposta ao frontend | Sem regra de negocio |

## Algoritmos (matz-core)
- Historico: `flow.Actor` (estado sem locks), `ds.RingBuffer` (scrollback), `text.BM25Index` + `RadixTree` + `FuzzyRank` (busca/autocomplete), `flow.WriteBehindCoalescer` (persistencia do snapshot completo), `integrity.ForensicChain` SHA-256.
- IA: `flow.CircuitBreaker` (3 falhas 5xx/rede abrem por 6 s), `flow.GCRALimiter` (rate limit).
- Workspace: `ds.LRUCache` (32 entradas, TTL 3 s) sobre git via `CommandRunner` (timeout 2 s).
- Telemetria: `ShannonEntropy` para deteccao de segredos; metricas reais, sem placeholders.

## Diretório atual da sessão
- O explorador, a barra de status e novos painéis seguem o diretório do terminal ativo (consulta a cada 1 s do frontend a `SessionCwd`).
- Fontes, da mais confiável à menos: o que o shell informa na saída (OSC 7, OSC 9;9, prompt padrão do PowerShell, via `domain.CwdTracker`), o diretório do processo do shell (PEB no Windows, `/proc/<pid>/cwd` no Linux) e o diretório de abertura.
- O Git for Windows usa um launcher (`binash.exe`) que cria o bash real como filho: a leitura atravessa filhos com o mesmo executável.
- Limite: o PowerShell não altera o diretório do processo, então depende do prompt padrão (`PS C:pasta>`); um prompt personalizado sem OSC 9;9 deixa o diretório no último valor conhecido. Sem /proc (macOS) cai no diretório de abertura.

## Trilha forense durável
- A cadeia SHA-256 é gravada em `forensic.jsonl` (append-only, uma linha por elo, com `Sync`) ao lado de `history.json`, pela porta opcional `ForensicStore`.
- Na abertura a trilha é restaurada e verificada (`integrity.RestoreForensicChain`). Se estiver adulterada ou ilegível, o arquivo vira `.bak`, começa uma cadeia nova cujo primeiro elo é `chain.reset` e a telemetria mostra `broken-on-start`.
- `VerifyForensics` recalcula a cadeia da memória, relê o disco, compara os dois e localiza o primeiro elo inválido por busca binária.
- Limite: detecta alteração e remoção de elos, mas não prova autoria; reescrever o arquivo inteiro de forma consistente não é detectado.
- A tela de Telemetria (Ctrl+Shift+M) mostra só números reais lidos do runtime.

## Privacidade e seguranca
- IA desligada por padrao; so consulta a rede quando `AI.Enabled`; so usa modelos habilitados pelo usuario.
- Linhas nao confiaveis (setas/Tab) nao entram no historico; prompts de senha desligam o registro; segredos sao redigidos antes de ir ao historico ou ao modelo.
- A IA nunca executa comandos; apenas sugere.
- Host nao-loopback gera aviso na configuracao.

## Frontend
`frontend/` (Vite + React 19 + Tailwind 4). A interface vem do pacote `@loccal/ui` (dependência npm; enquanto a 0.3.0 nao esta no registry, vem de `vendor/loccal-ui-0.3.0.tgz`). `src/lib/ipc.ts` e o unico ponto que conhece nomes de metodos Go.

## Visualizador de arquivos e o comando `loccal`
- O explorador mostra icones por linguagem e formato (`FileTypeIcon`, do Loccal UI). Clicar em um arquivo abre o **visualizador** em um painel ao lado do terminal (split); o mesmo painel e reaproveitado nos proximos arquivos da aba. ESC no visualizador o fecha.
- O visualizador exibe cada arquivo conforme suas caracteristicas (`FileService.Open`): **texto/codigo** com realce de sintaxe proprio e numeracao (`CodeView`; UTF-8, UTF-16 e BOM; limite de 2 MiB, com aviso de truncamento), **imagens** (PNG, JPG, GIF, WebP, BMP, ICO, AVIF e SVG, que tambem oferece o codigo-fonte), **binarios** como hexdump dos primeiros 4 KiB e arquivos vazios.
- `loccal <arquivo|pasta>` (`cmd/loccal`, `loccal.exe` ao lado do app) abre o arquivo no visualizador; `arquivo:42` ou `--line 42` rola ate a linha; uma pasta e mostrada no explorador. O app injeta a pasta do executavel no PATH de cada terminal, entao o nome `loccal` fica registrado em todos eles.
- **Edicao**: arquivos de texto completos (nao truncados) e sem atributo somente leitura mostram o botao Editar (`loccal --edit arquivo[:linha]` ja abre em edicao). O editor (`CodeEditor`) e um textarea transparente sobre a camada colorida do Loccal UI, com a fonte e o tamanho do terminal, indentacao automatica e Tab. Ctrl+S (ou Salvar) chama `FileService.Save`: preserva codificacao, BOM e fim de linha (CRLF/LF) e grava de forma atomica (temporario na mesma pasta + renomeio). Se o arquivo mudou no disco desde a abertura, a gravacao e recusada (`file_changed`) e o usuario escolhe sobrescrever ou recarregar. Alteracoes nao salvas mostram um ponto no cabecalho e pedem confirmacao antes de fechar o painel ou trocar de arquivo. Arquivos com fim de linha misto sao normalizados para o predominante ao salvar.
- Protocolo: o comando escreve na saida do terminal a sequencia privada `ESC ] 7777 ; open ; <token> ; <caminho> [; <linha>] BEL`. O token e secreto por sessao (`LOCCALTERM_TOKEN`), entao texto exibido no terminal (por exemplo um arquivo com `cat`) nao consegue abrir arquivos. O backend (`OpenTracker`) valida o token e emite o evento `viewer:open`.

## Build
```
cd frontend && npm install && npm run build
go build -ldflags "-H windowsgui" -o loccalterm.exe .
```

## Release e instalador
- `powershell -ExecutionPolicy Bypass -File scripts\release.ps1 -Version 0.1.0` roda build do frontend, `go vet`, os testes e gera `dist\loccalterm-<versao>-windows-x64.zip` (+ `.sha256`) com `loccalterm.exe` e `install.ps1`.
- `install.ps1` instala por usuário (sem administrador) em `%LOCALAPPDATA%\Programs\loccalTERM`, cria o atalho no Menu Iniciar e a entrada de desinstalação; `-Uninstall` remove (`-KeepData` preserva `~/.matz/loccalterm`).
- `LOCCALTERM_DATA_DIR` troca a pasta de dados (usado pelo E2E); `LOCCALTERM_DEBUG_PORT` abre a porta de depuração do WebView2.
- O pacote não é assinado digitalmente: o Windows SmartScreen pode avisar na primeira execução.
- Empacotamento multiplataforma e assinatura (SignPath, MSIX, Winget/Scoop, deb/rpm, dmg, cosign): ver `docs/ASSINATURA-E-EMPACOTAMENTO.md`. Scripts em `scripts/` (`package-msix.ps1`, `gen-manifests.ps1`, `release-linux.sh`, `release-macos.sh`), modelos em `packaging/`, workflows em `.github/workflows/`. Os executaveis do Windows levam ícone e informacoes de versao embutidos (go-winres: `winres/`, `.syso` versionados, regenerados por `scripts/gen-winres.ps1 -Version X.Y.Z`, que o `release.ps1`, o `package-msix.ps1` e o `release.yml` chamam). A versao tambem entra por `-X loccalterm/internal/presentation/wails.Version`; mantenha as duas iguais. O CI (`ci.yml`) roda testes em Windows, Linux e macOS e o E2E no Windows; o `release.yml` gera zip, MSIX, deb/rpm e dmg. Linux e macOS compilam mas ainda não foram executados; o PTY (ConPTY) e o E2E (WebView2) são os pontos validados só no Windows.

## Contexto de trabalho do assistente de IA
O assistente acompanha o que esta aberto na aba ativa, como o explorador. A cada pergunta o prompt de sistema recebe, conforme `settings.ai.context` (todos ligados por padrao, exceto as linhas do terminal):
- `environment`: sistema, shell e pasta da sessao do terminal ativo (nunca de um visualizador: o app envia o terminal da aba).
- `workspace`: git da pasta (branch, quantidade e primeiras alteracoes pendentes) e nomes dos arquivos da pasta, pelo `WorkspaceService` (cache e timeout do git).
- `openFile`: o arquivo aberto no visualizador/editor da aba (`EditorContext`, enviado pela interface porque so ela conhece o texto nao salvo): caminho, linguagem, linha do cursor, selecao e o texto. Cabe tudo ate ~7000 caracteres; acima disso vai um trecho em torno do cursor com numeros de linha. A selecao e limitada a 2500 caracteres.
- Todo trecho de arquivo e de selecao passa por `RedactSecrets` antes de sair, como o scrollback. O modelo e local (Ollama).
- Quando ha arquivo, o prompt orienta o modelo a responder mudancas no arquivo com so o trecho alterado em um bloco de codigo (nao como comando).
- O painel da IA mostra uma faixa com o arquivo, a linha, a quantidade de caracteres selecionados e se ha alteracoes nao salvas: e exatamente o que sera enviado. O assistente nunca grava no arquivo nem executa nada sozinho.
