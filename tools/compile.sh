#!/bin/bash

# Cross-compilation script for Yoimachi monorepo (cli + engine modules)
# Builds the CLI binary which depends on the engine module.

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
BUILD_DIR="$ROOT_DIR/build"

mkdir -p "$BUILD_DIR"

echo "Building Yoimachi CLI..."

for GOOS in darwin linux; do
  for GOARCH in amd64 arm64; do
    export GOOS GOARCH
    echo "  → $GOOS/$GOARCH"
    go build -v -o "$BUILD_DIR/yoimachi-$GOOS-$GOARCH" "$ROOT_DIR/cli/cmd/yoimachi"
  done
done

echo "Build complete. Binaries in $BUILD_DIR/"
