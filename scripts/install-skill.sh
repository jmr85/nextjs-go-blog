#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
source_skill="$repo_root/.opencode/skills/nextjs-go-route-migration"
target_root="${1:-$HOME/.agents/skills}"

if [ ! -f "$source_skill/SKILL.md" ]; then
  echo "Skill not found at $source_skill" >&2
  exit 1
fi

mkdir -p "$target_root"
ln -sfn "$source_skill" "$target_root/nextjs-go-route-migration"

echo "Installed nextjs-go-route-migration at:"
echo "  $target_root/nextjs-go-route-migration"
echo "Restart OpenCode or start a new session to pick it up."
