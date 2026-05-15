#!/bin/bash
set -e

CLAUDE_HOME=/home/claude
CONTAINER_CLAUDE_DIR="${CLAUDE_HOME}/.claude"
CONTAINER_CLAUDE_JSON="${CLAUDE_HOME}/.claude.json"

if [ ! -f "$CONTAINER_CLAUDE_JSON" ] && [ -f /host-claude.json ]; then
  cp /host-claude.json "$CONTAINER_CLAUDE_JSON"
fi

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

if [ -n "${HOST_HOME:-}" ]; then
  for f in \
    "$CONTAINER_CLAUDE_DIR/plugins/installed_plugins.json" \
    "$CONTAINER_CLAUDE_DIR/plugins/known_marketplaces.json"; do
    [ -f "$f" ] && sed -i "s|${HOST_HOME}/.claude|${CONTAINER_CLAUDE_DIR}|g" "$f"
  done
fi

if [ -d /host-ssh ]; then
  cp -L /host-ssh/* "${CLAUDE_HOME}/.ssh/" 2>/dev/null || true
  chmod 700 "${CLAUDE_HOME}/.ssh"
  find "${CLAUDE_HOME}/.ssh" -type f -exec chmod 600 {} \;
  find "${CLAUDE_HOME}/.ssh" -type f \( -name '*.pub' -o -name 'known_hosts*' -o -name 'config' \) -exec chmod 644 {} \;
fi

[ -f /host-gitconfig ] && cp /host-gitconfig "${CLAUDE_HOME}/.gitconfig"

# Service credentials passed via env. Each block is idempotent — re-running
# a session with the same token rewrites the config; passing no env leaves
# whatever's in the persisted home volume alone.
if [ -n "${PIER_GH_TOKEN:-}" ]; then
  echo "$PIER_GH_TOKEN" | gh auth login --with-token --hostname github.com >/dev/null 2>&1 \
    && gh auth setup-git >/dev/null 2>&1 || true
fi

if [ -n "${PIER_GLAB_TOKEN:-}" ]; then
  glab auth login --hostname gitlab.com --stdin <<< "$PIER_GLAB_TOKEN" >/dev/null 2>&1 || true
fi

if [ -n "${PIER_AWS_ACCESS_KEY:-}" ] && [ -n "${PIER_AWS_SECRET_KEY:-}" ]; then
  mkdir -p "${CLAUDE_HOME}/.aws"
  cat > "${CLAUDE_HOME}/.aws/credentials" <<EOF
[default]
aws_access_key_id = ${PIER_AWS_ACCESS_KEY}
aws_secret_access_key = ${PIER_AWS_SECRET_KEY}
EOF
  if [ -n "${PIER_AWS_REGION:-}" ]; then
    cat > "${CLAUDE_HOME}/.aws/config" <<EOF
[default]
region = ${PIER_AWS_REGION}
EOF
  fi
  chmod 600 "${CLAUDE_HOME}/.aws/credentials"
fi

if [ -n "${PIER_GCP_SA_JSON_B64:-}" ]; then
  TMP_SA=$(mktemp)
  echo "$PIER_GCP_SA_JSON_B64" | base64 -d > "$TMP_SA"
  gcloud auth activate-service-account --key-file="$TMP_SA" --quiet >/dev/null 2>&1 || true
  rm -f "$TMP_SA"
fi

if [ -n "${PIER_REPO_URL:-}" ] && [ -z "$(ls -A /workspace 2>/dev/null)" ]; then
  echo "pier: cloning ${PIER_REPO_URL} into /workspace..."
  if git clone --progress "${PIER_REPO_URL}" /workspace; then
    echo "pier: clone done"
  else
    echo "pier: clone failed — dropping into shell"
  fi
fi

exec "$@"
