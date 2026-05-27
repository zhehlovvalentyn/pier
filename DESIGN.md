# Claude Code Multi-Repo Web Sandbox — Design Doc

> **Status: historical.** This is the original design sketch that motivated
> the project. The shipped implementation diverged in a few places — notably
> the orchestrator is Go (not Node.js), state is a JSON file (not SQLite),
> docker is driven via the CLI (not dockerode), and the frontend is plain
> JS + xterm.js (no React/Vite/Tailwind). The working title was
> `claude-web-sandbox`; the project shipped as `pier`. Kept in-tree for
> context — see [README.md](README.md) for current behavior.

---

## 1. Problem

Current sandbox (this dir) gives one repo, one terminal, one container. Operator wants:

- Run sandboxed Claude Code against **many repos** in parallel.
- Open a **browser** and see all active sessions, switch between them, attach/detach.
- Sessions survive browser reload — containers keep running.
- No IDE in the browser. Just terminals (or chat-like wrappers around them).

## 2. Goals

- Register a repo once: `claude-web register` in its dir.
- One container per (repo, session). Multiple sessions per repo allowed.
- Web UI:
  - Sidebar: registered repos, active sessions.
  - Main: tabbed terminals (xterm.js), one per session.
  - Start/stop/reattach controls.
- Single operator on localhost. No multi-tenant auth in v1.

## 3. Non-Goals

- Not an IDE. No file tree, no editor, no LSP UI.
- Not a chat-UI rewrite of Claude Code. We embed the real TTY. Anything fancier requires parsing CC internals — out of scope.
- Not cloud-hosted. Runs on operator's laptop.
- Not multi-user.

## 4. Architecture

```
 ┌─────────────────────────────────────────┐
 │ Browser                                 │
 │  ┌──────────┐ ┌──────────┐ ┌──────────┐│
 │  │ Terminal │ │ Terminal │ │ Terminal ││  ← xterm.js per tab
 │  └────┬─────┘ └────┬─────┘ └────┬─────┘│
 └───────┼────────────┼────────────┼──────┘
         │  WebSocket (one per session)
 ┌───────┴────────────┴────────────┴──────┐
 │ Orchestrator (Node.js daemon on host)  │
 │  - HTTP API: repos, sessions           │
 │  - WS bridge: browser ↔ container PTY  │
 │  - SQLite: registry + session metadata │
 └───────────────┬────────────────────────┘
                 │ Docker socket
 ┌───────────────┴────────────────────────┐
 │ Docker daemon                          │
 │ ┌──────────┐ ┌──────────┐ ┌──────────┐ │
 │ │ CC repo1 │ │ CC repo2 │ │ CC repo1 │ │  ← container per session
 │ │ session A│ │ session A│ │ session B│ │
 │ └──────────┘ └──────────┘ └──────────┘ │
 └────────────────────────────────────────┘
```

## 5. Components

### 5.1 Container image

Reuse current `claude-sandbox` image. No changes needed; image already runs `claude --dangerously-skip-permissions` as entrypoint.

### 5.2 Orchestrator (Node.js)

Single daemon. Runs on host (not in Docker — needs Docker socket access).

**Endpoints:**

| Method | Path | Purpose |
|---|---|---|
| `GET`    | `/api/repos`              | list registered repos |
| `POST`   | `/api/repos`              | register `{ path, name?, env_file? }` |
| `DELETE` | `/api/repos/:id`          | unregister |
| `GET`    | `/api/sessions`           | list sessions (status: running/stopped) |
| `POST`   | `/api/sessions`           | start `{ repo_id }` → spawns container |
| `DELETE` | `/api/sessions/:id`       | stop + remove container |
| `WS`     | `/api/sessions/:id/pty`   | bidirectional bytes ↔ container stdin/stdout, plus `resize` control msgs |

**Storage:** SQLite single file `~/.claude-web/state.db`. Tables: `repos`, `sessions`.

**Container lifecycle:**

- Start: `docker run -d --name cwsb-<session-id> -v <repo>:/workspace -v claude-sandbox-data-<repo-id>:/home/claude/.claude -v ~/.claude:/host-claude:ro --env-file <env> claude-sandbox`. Detached, no `--rm`.
- Attach: dockerode `container.attach({ stream:true, stdin:true, stdout:true, stderr:true })`. Pipe bytes ↔ WS.
- Detach: WS close → leave container running.
- Stop: `docker stop` then `docker rm`.
- Persistent state per repo: named volume `claude-sandbox-data-<repo-id>` — auth + transcripts survive across sessions for same repo.

### 5.3 Frontend

Vite + React + xterm.js + Tailwind. Static bundle served by orchestrator.

**Layout:**

```
┌──────────────┬────────────────────────────────┐
│ Repos        │ ┌─ Tabs ──────────────────┐    │
│  > next-ads  │ │ next-ads/A  repo2/A  ✕  │    │
│    repo2     │ ├─────────────────────────┤    │
│    repo3     │ │                         │    │
│              │ │   xterm.js viewport     │    │
│  + Add repo  │ │   (Claude Code TTY)     │    │
│              │ │                         │    │
└──────────────┴────────────────────────────────┘
```

xterm.js handles ANSI/colors/cursor natively — Claude renders identically to terminal.

### 5.4 CLI helper

Thin shell script in `bin/`:

```bash
claude-web register          # POST /api/repos with $PWD
claude-web open              # opens browser at http://localhost:9876
claude-web start             # start a session for $PWD's repo, open browser to that tab
claude-web stop              # stop sessions for $PWD's repo
```

## 6. Implementation stack

- Backend: Node.js, Express, `ws`, `dockerode`, `better-sqlite3`.
- Frontend: Vite + React + `xterm.js` + `@xterm/addon-fit` + Tailwind.
- Container image: existing.
- Daemon launch: `launchd` on macOS / `systemd --user` on Linux. Manual `npm start` for v1.

## 7. Security

- Orchestrator binds `127.0.0.1` only. Not reachable from network.
- Optional bearer token in `~/.claude-web/token` checked on HTTP + WS upgrade.
- Per-container `--memory`, `--cpus`, `--pids-limit` defaults.
- No path traversal: registered repo paths are absolute, resolved, canonicalized at register time.
- Docker socket access = root-equivalent. Document this. Don't expose orchestrator port outside loopback.

## 8. Key technical risks

| Risk | Mitigation |
|---|---|
| Claude OAuth first-login needs interactive browser flow inside container | First session for a repo prompts user to run `claude` in attached terminal; OAuth URL printed to xterm.js; same paste-back flow as CLI |
| Container restart loses CC in-progress conversation if not saved | Use named volume per repo (already in design) — `~/.claude/projects/` persists |
| WS ↔ PTY backpressure on long output streams | xterm.js + flow control via ws `paused` events; chunked writes |
| Resize storms when user resizes browser | Debounce 100ms, send single `resize` msg over WS control channel |
| Plugin path rewriting (already a problem in current sandbox) | Same entrypoint sed rewrite, parameterized per session |
| Docker on Linux: rootless vs rootful, UID mapping | Document both. Default to rootful. Add `--user` flag if rootless. |

## 9. Phases

**Phase 1 — MVP (1–2 days)**
- One hardcoded repo, one session, ttyd-style single terminal at `localhost:9876`.
- Goal: prove xterm.js ↔ dockerode attach works end-to-end.

**Phase 2 — Multi-repo, multi-session (3–5 days)**
- Registry, REST API, sidebar UI, tabs.
- Container lifecycle: start/stop/reattach.

**Phase 3 — Polish (2–3 days)**
- Bearer token auth.
- Session list shows status + uptime.
- Reconnect on WS drop.
- Resource limits in `docker run`.
- CLI helper `claude-web`.

**Phase 4 — Convenience (optional)**
- launchd/systemd unit.
- System tray indicator (Electron or menubar tool) showing active session count.
- Per-repo `.claude-web.yml` for overrides (env file path, image variant, mounts).

## 10. Open questions

- Single shared `claude-sandbox` image, or allow per-repo overrides (different toolchains: Go, Python, etc.)?
- Should the orchestrator auto-rebuild the image when Dockerfile changes? Or surface a "rebuild" button?
- Mount strategy for `~/.claude`: read-only with overlay (current) or per-repo volume seeded once?
- File operations: do we ever want a minimal file browser, or strictly terminal-only? (Strictly terminal in v1.)
- Multi-host: nice-to-have to run orchestrator on a beefy remote box and connect from laptop browser. Tunnels via Tailscale/SSH. Out of scope v1, but design shouldn't preclude it.

## 11. Out of scope (explicitly)

- IDE features (editor, file tree, LSP UI).
- Parsing Claude Code output into structured chat bubbles.
- Multi-operator / team mode.
- Cloud hosting.
- Mobile UI.
- Authentication beyond local bearer token.

## 12. Naming

- Project: `claude-web-sandbox` (working title).
- Daemon binary: `claude-web` or `cwsb`.
- Container prefix: `cwsb-<session-id>`.
- Volume prefix: `cwsb-data-<repo-id>`.
