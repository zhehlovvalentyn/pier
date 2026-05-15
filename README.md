# pier

Sandboxed Claude Code in your browser. One container per repo session, many
tabs, no IDE bloat.

```
 ┌───────────┐ WebSocket ┌──────────────┐ docker ┌─────────────┐
 │  browser  │ ────────► │ orchestrator │ ─────► │ CC container│
 │ xterm.js  │ ◄──────── │   (Go)       │ ◄───── │  per session│
 └───────────┘           └──────────────┘        └─────────────┘
```

Each session container runs Claude Code with:

- read-only mount of host `~/.claude` (skills, plugins, settings)
- per-repo named volume `pier-data-<repo_id>` for auth + transcripts
- host repo mounted at `/workspace`
- `--dangerously-skip-permissions` — sandbox bounds the blast radius
- `--memory 4g --cpus 2 --pids-limit 512` resource caps

Containers run detached (`docker run -dit`) and survive browser disconnects.
Closing a tab leaves the container running; deleting the session stops it.

## Status

Phase 3 polish. Multi-repo registry, multi-tab UI, bearer token auth, WS
auto-reconnect, resource limits. See [DESIGN.md](DESIGN.md) for the full plan.

## Quick start

```bash
# 1. build the sandbox image (one-time, also rebuild on Dockerfile changes)
docker build -t pier-sandbox infra

# 2. build + launch the orchestrator
go build -o pier .
./pier
```

On first run pier creates `~/.pier/token` and prints a URL like
`http://127.0.0.1:9876/?token=<hex>`. Open it in a browser — the frontend
captures the token, persists it in localStorage, and strips it from the URL.
Bookmark `http://127.0.0.1:9876/`; the saved token survives reloads.

## Using it

In the browser:
- **+ add repo** — paste an absolute repo path
- **+ session** under a repo — spawns a container, opens a tab
- click a tab to switch, **×** to stop the session (container removed)
- closing the browser leaves containers running; reopen to reattach

From a shell with the [CLI helper](bin/pier):

```bash
export PATH="$PWD/bin:$PATH"

pier register             # register $PWD as a repo
pier start                # start a session for the repo at $PWD
pier list                 # repos + sessions
pier stop                 # stop all sessions for the repo at $PWD
pier open                 # open dashboard in browser (with token)
```

The CLI reads the token from `~/.pier/token` and talks to the daemon at
`PIER_HOST` (default `127.0.0.1:9876`).

## State

- `~/.pier/state.json` — repos + sessions (JSON, atomic writes)
- `~/.pier/token` — random 24-byte hex; delete to regenerate on next start
- `pier-data-<repo_id>` Docker volume — per-repo CC state (auth, transcripts)
- `pier-<sess_id>` Docker container — per session

Removing the daemon does not stop containers. Use the UI's **×** or
`pier stop` (or `docker rm -f pier-<id>`) to clean them up.

## Project layout

```
pier/
├── DESIGN.md             full design doc
├── main.go               entrypoint, routing
├── state.go              JSON-file state (repos, sessions)
├── auth.go               bearer-token middleware
├── docker.go             docker CLI wrappers
├── repos.go              /api/repos handlers
├── sessions.go           /api/sessions handlers
├── ws.go                 /api/sessions/{id}/pty bridge
├── public/               embedded static frontend (xterm.js, no build step)
├── infra/Dockerfile      sandbox container image
└── bin/pier              shell CLI helper
```

## Security

- Orchestrator binds `127.0.0.1` only.
- Bearer token required for `/api/*` and the PTY WebSocket. Token is in
  `~/.pier/token` (mode 0600). Anyone with the token gets full control of
  every running session — keep the URL private.
- Sandboxed Claude runs with `--dangerously-skip-permissions` inside the
  container. The container has the mounted repo, your host `~/.claude`
  read-only, and your `~/.claude.json` seeded once into the per-repo volume.
  Don't expose the orchestrator port externally.

## License

MIT (TBD).
