# pier

Sandboxed Claude Code in your browser. One container per repo, many tabs, no IDE bloat.

```
 ┌───────────┐ WebSocket ┌──────────────┐ docker ┌─────────────┐
 │  browser  │ ────────► │ orchestrator │ ─────► │ CC container│
 │ xterm.js  │ ◄──────── │   (Node.js)  │ ◄───── │  per repo   │
 └───────────┘           └──────────────┘        └─────────────┘
```

Each Claude Code instance runs in its own Docker container with:
- read-only host `~/.claude` (skills, plugins, settings)
- writable per-repo volume (auth, transcripts)
- mounted repo dir
- `--dangerously-skip-permissions` (sandbox bounds the blast radius)

## Status

Phase 1 MVP. Single hardcoded repo, one terminal. See [DESIGN.md](DESIGN.md) for the full plan.

## Quick start

```bash
# Build the container image (one-time)
docker build -t pier-sandbox infra

# Build + run orchestrator
go mod tidy
PIER_REPO=/path/to/your/repo go run .

# Open http://127.0.0.1:9876
```

Or build a binary:
```bash
go build -o pier .
PIER_REPO=/path/to/your/repo ./pier
```

## Project layout

```
pier/
├── DESIGN.md         full design doc
├── server/           Node.js orchestrator (Express + ws + dockerode)
├── public/           static frontend (xterm.js, no build step)
├── infra/            Dockerfile + entrypoint for sandboxed CC
└── bin/              CLI helpers
```

## Security

Orchestrator binds `127.0.0.1` only. Anyone reaching the port gets full control of the sandboxed Claude. Don't expose externally.

## License

MIT (TBD).
