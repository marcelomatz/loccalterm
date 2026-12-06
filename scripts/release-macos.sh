#!/usr/bin/env bash
# Gera loccalTERM.app universal (arm64 + x86_64) e .dmg. Executar em macOS (Wails v3 usa WebKit via cgo/Xcode CLT).
# Sem credenciais Apple o app recebe assinatura ad-hoc (Gatekeeper avisa; ver docs/PACKAGING.md). Com credenciais:
#   MACOS_SIGN_IDENTITY="Developer ID Application: ..." e, para notarizar, NOTARY_PROFILE (xcrun notarytool store-credentials).
# Uso: VERSION=0.1.0 BUNDLE_ID=<id reverso> scripts/release-macos.sh   (BUNDLE_ID e obrigatorio: defina o seu)
set -euo pipefail
cd "$(dirname "$0")/.."
: "${VERSION:?defina VERSION}"; : "${BUNDLE_ID:?defina BUNDLE_ID}"
(cd frontend && npm ci && npm run build)
stage=dist/macos-stage; rm -rf "$stage"; mkdir -p "$stage/a" "$stage/x"
LD="-s -w -X loccalterm/internal/presentation/wails.Version=$VERSION"
CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 go build -ldflags "$LD" -o "$stage/a/loccalterm" .
CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 go build -ldflags "$LD" -o "$stage/x/loccalterm" .
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags "-s -w" -o "$stage/a/loccal" ./cmd/loccal
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags "-s -w" -o "$stage/x/loccal" ./cmd/loccal
app="$stage/loccalTERM.app"; mkdir -p "$app/Contents/MacOS"
lipo -create "$stage/a/loccalterm" "$stage/x/loccalterm" -output "$app/Contents/MacOS/loccalterm"
lipo -create "$stage/a/loccal" "$stage/x/loccal" -output "$app/Contents/MacOS/loccal"
sed -e "s|@BUNDLE_ID@|$BUNDLE_ID|" -e "s|@VERSION@|$VERSION|" packaging/macos/Info.plist.template > "$app/Contents/Info.plist"
ident="${MACOS_SIGN_IDENTITY:--}"
codesign --force --deep --options runtime --timestamp=none --sign "$ident" "$app" 2>/dev/null || codesign --force --deep --sign "$ident" "$app"
dmg="dist/loccalterm-$VERSION-macos-universal.dmg"; mkdir -p dist; rm -f "$dmg"
hdiutil create -volname loccalTERM -srcfolder "$app" -ov -format UDZO "$dmg"
if [ -n "${MACOS_SIGN_IDENTITY:-}" ] && [ -n "${NOTARY_PROFILE:-}" ]; then
  codesign --force --sign "$MACOS_SIGN_IDENTITY" "$dmg"
  xcrun notarytool submit "$dmg" --keychain-profile "$NOTARY_PROFILE" --wait
  xcrun stapler staple "$dmg"
else
  echo "AVISO: sem notarizacao; o Gatekeeper bloqueara o primeiro uso (ver docs/PACKAGING.md)."
fi
shasum -a 256 "$dmg" | tee "$dmg.sha256"
rm -rf "$stage"
