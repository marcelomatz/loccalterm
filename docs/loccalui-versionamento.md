# UI do loccalTERM: dependencia versionada @loccal/ui

O frontend consome o Loccal UI como pacote versionado, nao mais por copia de arquivos.

- Dependencia: `"@loccal/ui": "file:./vendor/loccal-ui-0.1.0.tgz"` em `frontend/package.json`. O tarball (gerado com `pnpm pack` em `loccalui/packages/ui`) fica versionado em `frontend/vendor/` e fixa a versao: o app nao muda quando o loccalui evolui.
- Imports: `@loccal/ui/<componente>` e `@loccal/ui/lib/<modulo>`; estilos em `src/main.tsx` via `@loccal/ui/styles.css`.
- Atualizar: gere o novo tarball no loccalui, substitua o arquivo em `vendor/`, ajuste a versao em `package.json`, rode `npm install`, `npm run build` e `npm test`. Dentro da mesma major nada quebra; veja o CHANGELOG do pacote.
- Apos a publicacao no npm: troque para `"@loccal/ui": "0.1.0"` (versao exata) e remova `vendor/`.
- Modo legado: `npm run sync:ui:legacy` copia fontes do loccalui para `src/` (exige voltar os imports para `@/...`). Mantido apenas como contingencia.

Processo completo e regras de versao: `loccalui/packages/ui/docs/VERSIONING.md`.
