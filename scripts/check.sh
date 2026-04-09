#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

unformatted="$(gofmt -l .)"
if [[ -n "$unformatted" ]]; then
  printf 'gofmt needs to be run on:\n%s\n' "$unformatted" >&2
  exit 1
fi

go test ./...
go vet ./...
go run golang.org/x/tools/cmd/deadcode@latest ./...
