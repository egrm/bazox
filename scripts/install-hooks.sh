#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"

if [[ ! -d "$repo_root/.git" ]]; then
  printf 'git repository not initialized at %s\n' "$repo_root" >&2
  exit 1
fi

install -m 0755 "$repo_root/githooks/pre-commit" "$repo_root/.git/hooks/pre-commit"
printf 'installed pre-commit hook at %s/.git/hooks/pre-commit\n' "$repo_root"
