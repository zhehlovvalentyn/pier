# pier

Sandboxed Claude Code in your browser. One container per repo session, many
tabs, no IDE bloat.

```
 ┌───────────┐ WebSocket ┌──────────────┐ docker ┌─────────────┐
 │  browser  │ ────────► │ orchestrator │ ─────► │ CC container│
 │ xterm.js  │ ◄──────── │   (Go)       │ ◄───── │  per session│
 └───────────┘           └──────────────┘        └─────────────┘
```

You register a git URL; the first session for that repo clones it into a
per-session workspace volume mounted at `/workspace`. Each session container
runs Claude Code with:

- per-repo volume `pier-workspace-<repo_id>` for the clone — shared across
  every session of the same repo so you only clone once
- per-repo volume `pier-home-<repo_id>` mounted at `/home/claude` — Claude
  state, plus any service CLI configs (`~/.aws`, `~/.config/gh`, …) survive
  across sessions for the same repo
- read-only mounts of host `~/.claude` and `~/.gitconfig` synced at start
  (skills, plugins, settings, git identity). **No SSH mount** — use HTTPS
  clone URLs with a `gh`/`glab` token so the container never sees your
  host SSH keys.
- baked-in CLIs: `claude`, `git`, `gh`, `glab`, `aws`, `gcloud`, `momentic`,
  `playwright` (with Chromium), `rtk`, plus `jq`, `vim`, `less`, `rsync`.
  `claude-code` is npm-refreshed on every start so you always run the latest.
- `--dangerously-skip-permissions` — sandbox bounds the blast radius
- `--init` (tini as PID 1) reaps orphaned browser children — without it
  Chromium zombies accumulate across Momentic runs until `--pids-limit`
  blocks new threads with `pthread_create: Resource temporarily unavailable`
- resource caps, tunable via env on the `pier` process (defaults shown):
  - `PIER_MEMORY=4g`
  - `PIER_CPUS=2`
  - `PIER_PIDS_LIMIT=512`
  - `PIER_SHM_SIZE=1g` (shm bump is for Chromium)

  For local 8-wide Momentic on a beefy host, try
  `PIER_MEMORY=8g PIER_CPUS=8 PIER_PIDS_LIMIT=2048 PIER_SHM_SIZE=2g ./pier`.

Containers run detached (`docker run -dit`) and survive browser disconnects.
Closing a tab leaves the container running; deleting the session removes
just the container — the clone and Claude state stay in their volumes
ready for the next session. Deleting the repo removes both volumes.

## Service tokens

When starting a session, the UI lets you pass tokens for `gh`, `glab`,
`aws`, `gcloud`, and Momentic. **Pier never persists them** — they're
passed to the container once via env, and the container's entrypoint
materializes them into the per-repo home volume:

| Service  | Inputs                                | Resulting config |
|----------|---------------------------------------|------------------|
| gh       | personal access token                 | `gh auth login --with-token` + `gh auth setup-git` |
| glab     | personal access token                 | `glab auth login --stdin` |
| aws      | access key, secret key, region (opt.) | `~/.aws/credentials`, `~/.aws/config` |
| gcloud   | service account JSON                  | `gcloud auth activate-service-account` |
| momentic | API key                               | `~/.config/momentic/api_key` + `MOMENTIC_API_KEY` env |

Subsequent sessions for the same repo reuse the materialized config from
the home volume, so you only need to enter tokens once per repo. Leave
fields blank to keep whatever's already in the volume.

## Status

Phase 3 polish. Multi-repo registry, multi-tab UI, bearer token auth, WS
auto-reconnect, resource limits.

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
- **+ add repo** — paste a git URL (SSH `git@host:org/repo.git` or HTTPS).
- **+ session** under a repo — first session clones, opens a tab when ready.
- click a tab to switch, **×** to stop the session (container + workspace
  volume removed).
- closing the browser leaves containers running; reopen to reattach.

Cloning uses an HTTPS URL plus whatever token you supplied in the session
form (`gh` / `glab`). The container never sees your host SSH keys. If the
clone fails, the entrypoint drops you into a shell so you can debug.

From a shell with the [CLI helper](bin/pier):

```bash
export PATH="$PWD/bin:$PATH"

pier register             # register origin of $PWD
pier register <git-url>   # register an explicit URL
pier start                # start a session for $PWD's origin
pier list                 # repos + sessions
pier stop                 # stop all sessions for the repo
pier open                 # open dashboard in browser (with token)
pier token                # print dashboard URL with token (no browser)
```

The CLI reads the token from `~/.pier/token` and talks to the daemon at
`PIER_HOST` (default `127.0.0.1:9876`).

## State

- `~/.pier/state.json` — repos + sessions (JSON, atomic writes)
- `~/.pier/token` — random 24-byte hex; delete to regenerate on next start
- `pier-home-<repo_id>` Docker volume — per-repo `/home/claude` (Claude
  state, service CLI configs)
- `pier-workspace-<repo_id>` Docker volume — per-repo clone
- `pier-<sess_id>` Docker container

Removing the daemon does not stop containers. Use the UI's **×** or
`pier stop` (or `docker rm -f pier-<id>`) to clean them up.

## Project layout

```
pier/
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
  container. The clone lives in a per-repo volume, host `~/.claude` is
  mounted read-only and rsync'd into the per-repo home on start, and
  `~/.gitconfig` is seeded once (subsequent starts preserve in-volume
  credential helpers). **No `~/.ssh` mount** — supply gh/glab tokens via
  the session form instead; pier passes them once via env and never
  writes them back to host disk.
- Don't expose the orchestrator port externally.

## License

MIT — see [LICENSE](LICENSE).
