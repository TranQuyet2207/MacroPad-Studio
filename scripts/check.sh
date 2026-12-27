#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOFLAGS=-buildvcs=false
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
g++ -std=c++11 -Wall -Wextra -Werror -I tests tests/test_firmware.cpp -o "$out/fw"
"$out/fw"
g++ -std=c++11 -Wall -Wextra -Werror -I tests tests/trace.cpp -o "$out/trace"
"$out/trace" | cmp - tests/mps2.txt
go test -count=1 -race -v ./...
go vet ./...
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -trimpath -ldflags="-s -w -H windowsgui" -o "$out/MacroPadStudio.exe" .
file "$out/MacroPadStudio.exe"
node --check web/studio.js
node tests/worker.cjs
python3 tests/ui.py
