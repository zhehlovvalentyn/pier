#!/bin/bash
set -e

CONTAINER_CLAUDE_DIR="/home/claude/.claude"
CONTAINER_CLAUDE_JSON="/home/claude/.claude.json"

# Seed ~/.claude.json from host on first run. Stays writable in container
# so per-session project state diverges from host without leaking back.
if [ ! -f "$CONTAINER_CLAUDE_JSON" ] && [ -f /host-claude.json ]; then
  cp /host-claude.json "$CONTAINER_CLAUDE_JSON"
fi

# Sync host Claude config into writable volume, excluding auth + machine state.
# Runs every container start so host edits (new skills, plugin updates,
# settings tweaks) propagate. Excluded paths persist across runs.
if [ -d /host-claude ]; then
  mkdir -p "$CONTAINER_CLAUDE_DIR"
  rsync -a \
    --exclude='.credentials.json' \
    --exclude='projects/' \
    --exclude='statsig/' \
    --exclude='shell-snapshots/' \
    --exclude='todos/' \
    --exclude='ide/' \
    --exclude='backups/' \
    --exclude='sessions/' \
    /host-claude/ "$CONTAINER_CLAUDE_DIR/"
fi

# Rewrite host paths in plugin manifests so loader finds files in container.
if [ -n "${HOST_HOME:-}" ]; then
  for f in \
    "$CONTAINER_CLAUDE_DIR/plugins/installed_plugins.json" \
    "$CONTAINER_CLAUDE_DIR/plugins/known_marketplaces.json"; do
    [ -f "$f" ] && sed -i "s|${HOST_HOME}/.claude|${CONTAINER_CLAUDE_DIR}|g" "$f"
  done
fi

exec "$@"
