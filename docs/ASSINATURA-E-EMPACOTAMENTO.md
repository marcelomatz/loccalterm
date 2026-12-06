# Empacotamento e assinatura do loccalTERM

Estado em 2026-12-06. Precos, prazos e requisitos de terceiros mudam: confira nas fontes antes de agir.
Nada aqui foi publicado nem enviado; os workflows nunca foram executados (o repositorio ainda nao tem commits nem remoto).

## 1. Viabilidade por sistema

| SO | Situacao | Lacunas reais do codigo |
|---|---|---|
| Windows 10/11 x64 | Pronto: zip + `install.ps1` + SHA-256, MSIX, manifests Winget/Scoop | Nada assinado ainda (depende do cadastro abaixo) |
| Linux | `GOOS=linux go build` compila sem cgo (`-tags purego`) e `go vet ./internal/...` passa em Linux e macOS. Nunca foi executado nem testado em Linux | Wails v3.1.0 usa GTK4 + WebKitGTK 6.0 via cgo por padrao (GTK3 com `-tags gtk3`); build exige runner Linux. PTY: `creack/pty` ja e dependencia do matz-core, mas o terminal nunca rodou fora do Windows. `shells.go` detecta shells em Linux (nao auditado). Frameless/arrastar a barra: `NonClientRegionSupport` e so Windows; precisa validar a barra de titulo propria no GTK. E2E (`e2e/run.mjs`) usa WebView2/CDP: so Windows |
| macOS | Build exige macOS (cgo + WebKit, Xcode CLT); nao compila de Windows | Mesmas lacunas do Linux, mais: `processCwd` sem `/proc` cai no diretorio de abertura (limite documentado); janela frameless e atalhos Ctrl/Cmd nao revisados; `loccal` PATH nos terminais nao testado |

Pre-requisito que trava o CI: `go.mod` tem `replace github.com/marcelomatz/matz-core => ../../Writtt/matz-core`. Os workflows recriam o layout (`apps/loccalTERM` e `Writtt/matz-core` lado a lado) clonando `marcelomatz/matz-core`; se ele for privado, defina o segredo `MATZ_CORE_TOKEN`. Para release publica o ideal e publicar uma tag do matz-core e trocar o `replace` por `require` versionado (mudanca para o dono decidir).

Falta tambem um arquivo `LICENSE` (MIT) na raiz: SignPath e Winget exigem licenca explicita. Nao o criei porque o titular do copyright e seu.

Recomendacao: Linux/macOS saem pelos workflows como **experimentais** (marque a release como pre-release) ate que alguem rode o app nesses SOs. Qualquer porte de codigo (barra de titulo, atalhos, cwd no macOS, E2E multiplataforma) precisa da sua confirmacao antes.

## 2. Windows

Ordem de prioridade: 1) SignPath Foundation, 2) MSIX na Store, 3) Winget/Scoop, 4) alternativas.

### 2.1 SignPath Foundation (gratuito para open source)
Requisitos informados em fontes secundarias (confirme em <https://signpath.org/terms> e <https://about.signpath.io/product/open-source>): licenca OSI, repositorio publico, historico de releases, MFA para todos os membros, politica de assinatura publicada no repositorio, build pelo GitHub Actions, aprovacao manual por pedido de assinatura. O certificado e emitido para a "SignPath Foundation": o publisher exibido sera a fundacao, nao voce. Exige a linha de atribuicao: "Free code signing provided by SignPath.io, certificate by SignPath Foundation."

Passo a passo:
1. Publique o repositorio no GitHub (publico) com `LICENSE` MIT e ao menos uma release (pode ser o zip nao assinado atual).
2. Adicione ao README a politica de assinatura e a atribuicao acima.
3. Peca a inscricao em <https://signpath.org> (formulario de aplicacao OSS) e aguarde aprovacao.
4. Instale o app SignPath do GitHub, crie o projeto e cole `packaging/signpath/artifact-configuration.xml`; crie a politica de assinatura (release-signing) e o "trusted build system" do GitHub.
5. Crie um token de API (usuario CI) e registre no repositorio:
   - Secret `SIGNPATH_API_TOKEN`
   - Variables `SIGNPATH_ORGANIZATION_ID`, `SIGNPATH_PROJECT_SLUG`, `SIGNPATH_SIGNING_POLICY_SLUG`
6. Com a variavel `SIGNPATH_ORGANIZATION_ID` definida, o job `windows` de `release.yml` envia `loccalterm.exe` e `loccal.exe` e monta o zip com os binarios assinados. Sem ela, gera sem assinatura. Confirme os nomes das entradas da action em <https://docs.signpath.io/trusted-build-systems/github>.

Alternativas: OSSign e Certum Open Source (certificado em nome do autor, comprado/validado por eles; verifique preco e elegibilidade). Azure Artifact Signing (ex-Trusted Signing) e pago por assinatura mensal (Basic: 5.000 assinaturas/mes) e exige verificacao de identidade; so vale se SignPath for recusado. Certificado autoassinado nao ajuda usuarios finais (SmartScreen continua avisando).
SmartScreen: mesmo assinado, a reputacao se constroi com o tempo; com SignPath o certificado e compartilhado e ajuda.

### 2.2 MSIX / Microsoft Store
A Microsoft passou a nao cobrar registro de desenvolvedor individual (anuncio de set/2025) e de empresa (mai/2026), mas depende do fluxo e mercado; confira em <https://developer.microsoft.com/store/register>. A Store assina o pacote enviado, entao o MSIX sobe sem assinatura.

Voce precisa fornecer, depois de reservar o nome "loccalTERM" no Partner Center: `Identity Name`, `Publisher` (ex.: `CN=...`) e `Publisher display name`. Nao os invente: o pacote com valores errados e rejeitado.
```powershell
winget install Microsoft.WindowsSDK.10.0.26100
scripts\package-msix.ps1 -Version 0.1.0 -IdentityName "<Package/Identity/Name>" -Publisher "<Package/Identity/Publisher>" -PublisherDisplayName "<nome>"
```
Gera `dist\loccalterm-0.1.0-windows-x64.msix`. `-SelfSign` cria um certificado de DESENVOLVIMENTO para testar por sideload local (nao publique esse arquivo). Os icones sao placeholders (`scripts/new-msix-assets.ps1`); passe `-AssetsDir` com a arte final (StoreLogo, Square44x44Logo, Square150x150Logo). A Store exige politica de privacidade e descricao; o app e "full trust" (`runFullTrust`) por ser um terminal, o que a Store aceita com justificativa na submissao. `makeappx` nao estava instalado nesta maquina, entao a geracao do MSIX nao foi executada. No workflow: variaveis `MSIX_IDENTITY_NAME`, `MSIX_PUBLISHER`, `MSIX_PUBLISHER_DISPLAY_NAME`. O envio ao Partner Center e manual.

### 2.3 Winget e Scoop
`scripts\gen-manifests.ps1 -Version 0.1.0 -Zip <zip> -BaseUrl <https://github.com/<dono>/<repo>/releases/download/v0.1.0> -PackageId <Publisher.loccalTERM> -Publisher <nome> -RepoUrl <url>` gera os 3 YAML do Winget (zip com executaveis portateis, SHA-256 real) e `loccalterm.json` do Scoop. Valide com `winget validate` e envie por PR a `microsoft/winget-pkgs`; o Scoop vai em um bucket proprio. Precisa da URL publica do release (ainda nao informada).

## 3. Linux e macOS

- Linux: `scripts/release-linux.sh` gera tar.gz, `.deb` e `.rpm` (nfpm). Nomes de pacote de dependencia (`libwebkitgtk-6.0-4`, `webkitgtk6.0`) nao foram verificados nas distros. AppImage nao incluido: o Wails v3 tem template proprio (`wails3 package`) que exige a pasta `build/` do projeto, que o loccalTERM nao tem; fica como passo seguinte.
- macOS: `scripts/release-macos.sh` gera `.app` universal (arm64+x86_64 via `lipo`) e `.dmg`. Sem conta Apple, a assinatura e ad-hoc: o Gatekeeper bloqueia o primeiro uso (usuario deve clicar com o botao direito > Abrir, ou Ajustes > Privacidade e Seguranca > Abrir mesmo assim). Assinar com Developer ID e notarizar exige Apple Developer Program (pago, US$ 99/ano na ultima informacao; confirme). Alternativa sem notarizacao: cask Homebrew em um tap proprio apontando para o `.dmg` e seu SHA-256 (o cask nao remove o aviso do Gatekeeper por si so).
  Segredos opcionais do workflow: `MACOS_CERT_P12` (base64), `MACOS_CERT_PASSWORD`, `MACOS_SIGN_IDENTITY`, `APPLE_ID`, `APPLE_TEAM_ID`, `APPLE_APP_PASSWORD`; variavel `MACOS_BUNDLE_ID` (obrigatoria, ex.: id reverso de um dominio seu).
- Integridade (todos os SOs): o job `publish` gera `SHA256SUMS.txt` e assina cada arquivo com `cosign sign-blob` keyless (Sigstore, identidade OIDC do GitHub), produzindo `*.sigstore.json`. Verificacao:
```
cosign verify-blob --bundle <arquivo>.sigstore.json --certificate-identity-regexp "https://github.com/<dono>/<repo>/" --certificate-oidc-issuer https://token.actions.githubusercontent.com <arquivo>
```

## 4. Workflows
- `.github/workflows/ci.yml`: matriz Windows/Ubuntu/macOS com `npm test`, `go vet`, `go test -cover`; E2E so no Windows.
- `.github/workflows/release.yml`: em tag `vX.Y.Z` constroi os tres SOs, assina o que tiver credencial, gera SHA256SUMS + cosign e cria a release como **rascunho** (voce publica manualmente).
- Observacao: o frontend usa `node --test`, nao vitest, e o job usa esse comando.

## 5. O que voce precisa fornecer
- URL do repositorio publico no GitHub (e se o matz-core e publico) e `LICENSE` com titular do copyright
- Aprovacao no SignPath + 1 segredo e 3 variaveis (secao 2.1)
- Partner Center: Identity Name, Publisher, Publisher display name, politica de privacidade
- `MAINTAINER` (Linux) e `MACOS_BUNDLE_ID`
- Conta Apple Developer (opcional) e arte final dos icones
- Decisao sobre portar/validar o app em Linux e macOS antes de divulgar esses pacotes
