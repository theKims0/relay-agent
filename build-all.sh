#!/bin/bash
# build-all.sh — Cross-compile relay-agent untuk semua platform
# Jalankan: chmod +x build-all.sh && ./build-all.sh

set -e

APP="relay-agent"
VERSION=$(grep 'version = ' main.go | sed 's/.*"\(.*\)".*/\1/')
OUTPUT_DIR="dist"

echo "🔨 Building relay-agent v$VERSION..."
mkdir -p $OUTPUT_DIR

build() {
  GOOS=$1 GOARCH=$2 go build -ldflags="-s -w" -o "$OUTPUT_DIR/${APP}-${1}-${2}${3}" .
  echo "  ✅ $OUTPUT_DIR/${APP}-${1}-${2}${3}"
}

# macOS
build darwin  arm64 ""          # Apple Silicon (M1/M2/M3)
build darwin  amd64 ""          # Intel Mac

# Linux
build linux   amd64 ""          # Linux x86_64
build linux   arm64 ""          # Linux ARM64 (server ARM)

# Windows
build windows amd64 ".exe"      # Windows x64

echo ""
echo "✅ Semua binary berhasil dibuat di folder: $OUTPUT_DIR/"
echo ""
ls -lh $OUTPUT_DIR/
