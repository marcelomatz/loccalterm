# Cobertura de testes do loccalTERM

Medida com `go test -cover ./...` (sem `-race`: exige cgo).

| Pacote | Cobertura |
|---|---|
| cmd/loccal (comando `loccal`, `--edit`) | 97,9% |
| domain | 98,2% (inclui CwdTracker, OpenTracker, classificacao e codificacao de arquivos) |
| application | 94,7% (inclui trilha forense, cwd da sessão, FileService com gravação e contexto de trabalho da IA) |
| adapters/ollama | 92,4% |
| adapters/osexec | 81,5% (abaixo da meta de 85%: restam so ramos de falha de E/S da escrita atomica, como Sync, Close e Rename, que nao se provocam em disco real sem injetar um sistema de arquivos falso; o teste de pasta sem escrita pula no Windows) |
| adapters/pty (ConPTY real, cmd.exe, Git Bash, cwd do processo, PATH do loccal) | 87,6% |
| adapters/store | 85,2% |
| bootstrap | 97,0% (inclui LOCCALTERM_DATA_DIR e migração da pasta antiga) |
| presentation/wails | 89,7% |
| matz-core/integrity | 85,9% (restauração e busca binária do primeiro elo inválido) |

Frontend: `npm test` em `frontend/` (workspace de abas e paineis com visualizadores, hexdump, paridade i18n e textos fixos). Realce de sintaxe e icones de arquivo têm testes proprios no Loccal UI (`@loccal/core`).
Regressoes cobertas: historico sobrescrito (snapshot completo + reload), linhas nao confiaveis, vazamento de segredos para historico e IA, cancelamento de IA, circuito aberto/semiaberto, rate limit, quarentena de arquivo corrompido.

## E2E no app real
`node e2e/run.mjs [loccalterm.exe]` abre o executável com pasta de dados isolada, dirige o WebView2 por CDP e confere: interface carregada, IA desligada por padrão, shells detectados, comandos digitados no PTY entrando no histórico e no scrollback, telemetria, cadeia forense íntegra e igual à do disco, recusa da IA desligada (`ai_disabled`), Ctrl+Shift+M e ESC, o botão "+" com a lista de shells e o comando `loccal` (Git Bash e PowerShell com caminho relativo) abrindo o visualizador com código colorido e fechando com ESC, e `loccal --edit` com digitação, indicador de alteração e Ctrl+S gravando no disco. 21 verificações, incluindo o assistente: um Ollama falso confere que o pedido leva a pasta e o arquivo aberto na aba, todas passando contra o exe compilado em desenvolvimento (o instalador não foi reexecutado nesta versão).

## Desempenho (ConPTY real + cmd.exe, esta máquina)
`$env:LOCCALTERM_PERF="1"; go test -run TestPerf -v ./internal/adapters/pty`
- Latência de eco de teclado (100 teclas): p50 ≈ 10,0 ms, p95 ≈ 11 ms, máx ≈ 15 ms (a janela de lote da saída é parte disso).
- Vazão de saída: ≈ 1,6 MiB/s imprimindo 16 MiB com `type`. Não foi medido quanto disso é limite do conhost/cmd e quanto é do pipeline do app.
