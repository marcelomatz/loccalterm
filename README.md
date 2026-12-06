# loccalTERM

Terminal local para Windows com explorador de arquivos e git, visualizador e editor de arquivos e um assistente de IA (Ollama) que enxerga o contexto da aba ativa.

A local terminal for Windows with a file explorer and git status, a file viewer and editor, and an AI assistant (Ollama) that sees the context of the active tab.

- Abas e painéis, vários shells (Git Bash, PowerShell, cmd, WSL e outros).
- `loccal arquivo:linha` abre no visualizador; `loccal --edit` abre no editor, com salvamento atômico.
- Assistente de IA local, desligado por padrão, com segredos mascarados antes de chegar ao modelo.
- Interface em pt-BR, en e es, construída com [Loccal UI](https://github.com/marcelomatz/loccalui).

## Status

Versão 0.1.0, somente Windows 10/11 x64. Linux e macOS são experimentais (ainda não validados). Veja [docs/ASSINATURA-E-EMPACOTAMENTO.md](docs/ASSINATURA-E-EMPACOTAMENTO.md).

## Compilar

Requisitos: Go, Node 22 e o repositório [matz-core](https://github.com/marcelomatz/matz-core) clonado ao lado (o `go.mod` usa `replace` para `../../Writtt/matz-core`).

```powershell
cd frontend; npm ci; npm run build; cd ..
go build -o loccalterm.exe .
go build -o loccal.exe ./cmd/loccal
```

Testes: `go test ./...` e, em `frontend`, `npm test`. O E2E (`e2e/run.mjs`) só roda no Windows.

## Arquitetura

Hexagonal em quatro camadas; veja [ARCHITECTURE.md](ARCHITECTURE.md).

## Privacidade

Nada sai da sua máquina por padrão. A IA só fala com o host do Ollama que você configurar. Os dados ficam em `~/.matz/loccalterm` (`LOCCALTERM_DATA_DIR` muda o local).

## Licença

[MIT](LICENSE)
