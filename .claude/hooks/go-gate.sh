#!/usr/bin/env bash
# Stop: the CLAUDE.md gate (gofmt, vet, test) before a turn ends,
# but only when Go files changed. Exit 2 keeps Claude working on the failure.
# The gate covers what git tracks or would track: files git ignores, such as
# agent-workbench/scratch/, are throwaway and never block it.
set -uo pipefail

input=$(cat)
# Do not loop: if this stop was already blocked once, let it through.
[[ $(jq -r '.stop_hook_active // false' <<<"$input") == "true" ]] && exit 0

cd "$CLAUDE_PROJECT_DIR"
git status --porcelain -- '*.go' 'go.mod' | grep -q . || exit 0

# Go files that are tracked, or untracked and not ignored.
files=$(git ls-files --cached --others --exclude-standard -- '*.go')
# Packages of the module, minus those under ignored scratch.
pkgs=$(go list -e ./... | grep -v '/agent-workbench/scratch/')

if [[ -n "$files" ]] && unformatted=$(gofmt -l $files) && [[ -n "$unformatted" ]]; then
  echo "gofmt: unformatted files:" >&2; echo "$unformatted" >&2; exit 2
fi
if ! out=$(go vet $pkgs 2>&1); then
  echo "go vet failed:" >&2; echo "$out" >&2; exit 2
fi
if ! out=$(go test $pkgs 2>&1); then
  echo "go test failed:" >&2; echo "$out" | tail -60 >&2; exit 2
fi
exit 0
