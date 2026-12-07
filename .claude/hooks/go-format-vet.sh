#!/usr/bin/env bash
# PostToolUse: after a .go file is written, format it and vet its package.
# Exit 2 sends the vet output back to Claude so it fixes the problem.
set -euo pipefail

file=$(jq -r '.tool_input.file_path // empty')
[[ "$file" == *.go && -f "$file" ]] || exit 0
# Only files of this repository: a sibling repository has its own module and checks.
[[ "$file" == "$CLAUDE_PROJECT_DIR"/* ]] || exit 0

gofmt -w "$file"

cd "$CLAUDE_PROJECT_DIR"
dir=$(dirname "$file")
pkg="./${dir#"$CLAUDE_PROJECT_DIR"}"
pkg="${pkg/#.\/\//./}"

if ! out=$(go vet "$pkg" 2>&1); then
  echo "go vet $pkg failed:" >&2
  echo "$out" >&2
  exit 2
fi
