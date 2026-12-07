# CLAUDE.md

@AGENTS.md

## Claude Code

The shared configuration is in `.claude/` and tracked in git. Personal settings go in `.claude/settings.local.json`, which git ignores.

- **After each edit of a `.go` file** a hook runs `gofmt -w` on it and `go vet` on its package. A vet failure comes back to you: fix it.
- **When a turn ends with Go changes** a hook runs the gate (`gofmt -l .`, `go vet ./...`, `go test ./...`) and keeps you working until it passes.
- **Agent `core-reviewer`** reviews a change against the axioms, the package order and the interface rules. Run it before proposing a commit.
