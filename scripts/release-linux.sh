#!/usr/bin/env bash
# Gera tar.gz, .deb e .rpm do loccalTERM para Linux (executar em Linux; Wails v3 usa GTK4 + WebKitGTK 6.0 via cgo).
# Pre-requisitos: go, node, libgtk-4-dev libwebkitgtk-6.0-dev pkg-config, nfpm (https://nfpm.goreleaser.com).
# Uso: VERSION=0.1.0 MAINTAINER="Nome <email>" scripts/release-linux.sh   (MAINTAINER e obrigatorio: nao ha valor padrao)
set -euo pipefail
cd "$(dirname "$0")/.."
: "${VERSION:?defina VERSION}"; : "${MAINTAINER:?defina MAINTAINER}"
GOARCH="${GOARCH:-$(go env GOARCH)}"
case "$GOARCH" in amd64) DEB=amd64; RPM=x86_64 ;; arm64) DEB=arm64; RPM=aarch64 ;; *) echo "arch nao suportada: $GOARCH" >&2; exit 1 ;; esac
(cd frontend && npm ci && npm run build)
stage=dist/linux-stage; rm -rf "$stage"; mkdir -p "$stage"
CGO_ENABLED=1 GOOS=linux GOARCH="$GOARCH" go build -ldflags "-s -w -X loccalterm/internal/presentation/wails.Version=$VERSION" -o "$stage/loccalterm" .
CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" go build -ldflags "-s -w" -o "$stage/loccal" ./cmd/loccal
tar -C "$stage" -czf "dist/loccalterm-$VERSION-linux-$GOARCH.tar.gz" loccalterm loccal
export VERSION MAINTAINER
ARCH=$DEB nfpm package -p deb -f packaging/linux/nfpm.yaml -t "dist/loccalterm_${VERSION}_${DEB}.deb"
ARCH=$RPM nfpm package -p rpm -f packaging/linux/nfpm.yaml -t "dist/loccalterm-${VERSION}.${RPM}.rpm"
rm -rf "$stage"
(cd dist && sha256sum loccalterm*"$VERSION"* > "SHA256SUMS-linux-$GOARCH.txt")
ls -la dist
