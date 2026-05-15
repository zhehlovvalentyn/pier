#!/bin/bash
set -e

# Never prompt for HTTPS git credentials — fail fast so the user sees
# they need to pass a token instead of the container hanging on input.
export GIT_TERMINAL_PROMPT=0
export GIT_ASKPASS=/bin/false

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

[ -f /host-gitconfig ] && cp /host-gitconfig "${CLAUDE_HOME}/.gitconfig"

# Service credentials passed via env. Each block is idempotent — re-running
# a session with the same token rewrites the config; passing no env leaves
# whatever's in the persisted home volume alone.
if [ -n "${PIER_GH_TOKEN:-}" ]; then
  echo "$PIER_GH_TOKEN" | gh auth login --with-token --hostname github.com >/dev/null 2>&1 \
    && gh auth setup-git >/dev/null 2>&1 || true
fi

if [ -n "${PIER_GLAB_TOKEN:-}" ]; then
  glab auth login --hostname gitlab.com --git-protocol https --stdin <<< "$PIER_GLAB_TOKEN" >/dev/null 2>&1 || true
  # Write the token directly into git's store helper file so clones work even
  # if the token only has read_repository scope (glab's own helper requires api).
  git config --global --unset-all 'credential.https://gitlab.com.helper' 2>/dev/null || true
  GC="${CLAUDE_HOME}/.git-credentials"
  if [ -f "$GC" ]; then
    grep -v 'gitlab.com$' "$GC" > "$GC.new" 2>/dev/null || true
    mv "$GC.new" "$GC"
  fi
  printf 'https://oauth2:%s@gitlab.com\n' "$PIER_GLAB_TOKEN" >> "$GC"
  chmod 600 "$GC"
  git config --global credential.helper store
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
