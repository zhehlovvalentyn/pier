# pier TODO

## Momentic e2e in sandbox — verify

Image + wiring landed. Remaining:

- [ ] Confirm `MOMENTIC_API_KEY` is the right env var (entrypoint exports it
      from `~/.config/momentic/api_key`, but Momentic CLI may want a different
      name). Run `momentic --help` in a session and check.
- [ ] Decide on Chromium sandbox flags: leave default, add `--no-sandbox` only
      if first crash inside the container.
- [ ] README: document `npx momentic run --browser chromium --headless` flow.

## rtk in sandbox — verify

Install landed (`/usr/local/bin/rtk` baked into image). Remaining:

- [ ] Confirm the host `~/.claude/settings.json` rtk hook survives the rsync
      into the container and finds `rtk` on PATH.
- [ ] If host doesn't ship the hook, document `rtk init --claude-code` as a
      one-time per-repo command (writes into volume `.claude/settings.json`).

## Verify in production

- [ ] glab probe path fix: confirm `already configured: …, glab, …` shows up
      on a session whose volume has `glab auth login` history.
- [ ] gitconfig clobber fix: start session w/ glab token → stop → start same
      repo session w/o token → `git clone` against gitlab.com still works.
      Same path for gh.
- [ ] Cred-probe 500 path: trigger a docker run failure and verify UI shows
      "could not probe tokens" instead of "no tokens configured yet".

## Nice-to-have

- [ ] Opt-in `PIER_RESEED_GITCONFIG=1` to force host gitconfig copy after
      first start (currently host changes don't propagate).
- [ ] Tests — at minimum a `go test ./...` smoke for `state.go` atomic
      writes and creds round-trip.
