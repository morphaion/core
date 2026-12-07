# CLAUDE.md

@AGENTS.md

## Claude Code

The shared configuration is in `.claude/` and tracked in git. Personal settings go in `.claude/settings.local.json`, which git ignores.

- **After each edit of a `.go` file** a hook runs `gofmt -w` on it and `go vet` on its package. A vet failure comes back to you: fix it.
- **When a turn ends with Go changes** a hook runs the gate (`gofmt -l .`, `go vet ./...`, `go test ./...`) and keeps you working until it passes.
- **Agent `example-triager`** (Haiku) parses every Morph file of the spec and sorts each failure into parser bug, spec finding, gap or unclear. Run it after a parser or grammar change; check its rows before acting on them.
- **Skill `/morph-construct <construct>`** adds or changes a construct of the Morph language end to end: spec first, then lexer, parser or kinds, golden trees, error and fuzz cases, the spec run, the review.
- **Agent `core-reviewer`** reviews a change against the axioms, the package order and the interface rules. Run it before proposing a commit.

## Workflow commands

The plugin `morphaion` from morphaion/agent-tools is enabled in `.claude/settings.json`; install it once per machine with `/plugin install morphaion --marketplace morphaion/agent-tools`. It follows the **Work tracking** rules of `AGENTS.md`:

- `/morphaion:start-issue <n>`: assign, In Progress, branch from an up-to-date `main`, plan for non-trivial work
- `/morphaion:open-pr`: gate and reviewer, commit and push after consent, pull request with `Closes #n`, In Review
- `/morphaion:spec-finding <what>`: a `spec-finding` issue in morphaion/spec, linked to the current work
- `/morphaion:handoff [topic]`: the session note in `agent-workbench/sessions/`
