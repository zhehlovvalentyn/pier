#!/bin/bash
set -e

CLAUDE_HOME=/home/claude
CONTAINER_CLAUDE_DIR="${CLAUDE_HOME}/.claude"
CONTAINER_CLAUDE_JSON="${CLAUDE_HOME}/.claude.json"

# Seed ~/.claude.json from host on first run. Stays writable in container
# so per-session project state diverges from host without leaking back.
if [ ! -f "$CONTAINER_CLAUDE_JSON" ] && [ -f /host-claude.json ]; then
  cp /host-claude.json "$CONTAINER_CLAUDE_JSON"
fi

# Sync host Claude config into writable volume, excluding auth + machine state.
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

# Copy host SSH keys + known_hosts. Fix perms (sshd refuses lax perms).
if [ -d /host-ssh ]; then
  cp -L /host-ssh/* "${CLAUDE_HOME}/.ssh/" 2>/dev/null || true
  chmod 700 "${CLAUDE_HOME}/.ssh"
  find "${CLAUDE_HOME}/.ssh" -type f -exec chmod 600 {} \;
  find "${CLAUDE_HOME}/.ssh" -type f \( -name '*.pub' -o -name 'known_hosts*' -o -name 'config' \) -exec chmod 644 {} \;
fi

[ -f /host-gitconfig ] && cp /host-gitconfig "${CLAUDE_HOME}/.gitconfig"
[ -d /host-gh ]        && { mkdir -p "${CLAUDE_HOME}/.config/gh";   cp -r /host-gh/.   "${CLAUDE_HOME}/.config/gh/";   }
[ -d /host-glab ]      && { mkdir -p "${CLAUDE_HOME}/.config/glab"; cp -r /host-glab/. "${CLAUDE_HOME}/.config/glab/"; }

# Clone repo into /workspace on first run (volume is empty).
if [ -n "${PIER_REPO_URL:-}" ] && [ -z "$(ls -A /workspace 2>/dev/null)" ]; then
  echo "pier: cloning ${PIER_REPO_URL} into /workspace..."
  if git clone --progress "${PIER_REPO_URL}" /workspace; then
    echo "pier: clone done"
  else
    echo "pier: clone failed — drop into shell so you can debug"
  fi
fi

exec "$@"
