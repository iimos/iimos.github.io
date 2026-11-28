#!/bin/bash
set -euo pipefail

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Go is not installed. Please install Go first."
    exit 1
fi

cd "$(dirname "$0")"

# Set WASM target
export GOOS=js
export GOARCH=wasm

# Build the WASM file
echo "Building WebAssembly file..."
go build -o main.wasm .

# wasm_exec.js must come from the same Go toolchain; a mismatch fails at runtime.
GOROOT_WASM_EXEC="$(go env GOROOT)/lib/wasm/wasm_exec.js"
if [ ! -f "$GOROOT_WASM_EXEC" ]; then
    GOROOT_WASM_EXEC="$(go env GOROOT)/misc/wasm/wasm_exec.js" # Go < 1.24
fi
if ! cmp -s "$GOROOT_WASM_EXEC" wasm_exec.js; then
    echo "wasm_exec.js is out of date, copying from $GOROOT_WASM_EXEC" >&2
    cp "$GOROOT_WASM_EXEC" wasm_exec.js
fi

echo "Build complete! Files created:"
echo "  - main.wasm (WebAssembly binary)"
echo "  - wasm_exec.js (Go WASM runtime)"
echo "  - index.html (Web page)"

# Instructions
echo ""
echo "To run:"
echo "1. Start a local web server:"
echo "   python3 -m http.server 8080"
echo "2. Open http://localhost:8080 in your browser"
