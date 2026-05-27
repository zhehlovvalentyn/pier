FROM node:22-trixie

RUN apt-get update && apt-get install -y --no-install-recommends \
      curl ca-certificates gnupg git jq vim less rsync unzip \
 && rm -rf /var/lib/apt/lists/*

# GitLab CLI (glab)
RUN ARCH=$(dpkg --print-architecture) \
 && VERSION=$(curl -fsSL "https://gitlab.com/api/v4/projects/gitlab-org%2Fcli/releases" | jq -r '.[0].tag_name' | sed 's/^v//') \
 && curl -fsSL "https://gitlab.com/api/v4/projects/gitlab-org%2Fcli/packages/generic/glab/${VERSION}/glab_${VERSION}_linux_${ARCH}.deb" -o /tmp/glab.deb \
 && dpkg -i /tmp/glab.deb \
 && rm /tmp/glab.deb

# GitHub CLI (gh)
RUN ARCH=$(dpkg --print-architecture) \
 && curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg -o /usr/share/keyrings/githubcli-archive-keyring.gpg \
 && chmod go+r /usr/share/keyrings/githubcli-archive-keyring.gpg \
 && echo "deb [arch=${ARCH} signed-by=/usr/share/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main" > /etc/apt/sources.list.d/github-cli.list \
 && apt-get update && apt-get install -y --no-install-recommends gh \
 && rm -rf /var/lib/apt/lists/*

# AWS CLI v2
RUN ARCH=$(dpkg --print-architecture) \
 && case "$ARCH" in amd64) AWS_ARCH=x86_64 ;; arm64) AWS_ARCH=aarch64 ;; esac \
 && curl -fsSL "https://awscli.amazonaws.com/awscli-exe-linux-${AWS_ARCH}.zip" -o /tmp/awscli.zip \
 && unzip -q /tmp/awscli.zip -d /tmp \
 && /tmp/aws/install \
 && rm -rf /tmp/awscli.zip /tmp/aws

# Google Cloud CLI
RUN curl -fsSL https://packages.cloud.google.com/apt/doc/apt-key.gpg | gpg --dearmor -o /usr/share/keyrings/cloud.google.gpg \
 && echo "deb [signed-by=/usr/share/keyrings/cloud.google.gpg] https://packages.cloud.google.com/apt cloud-sdk main" > /etc/apt/sources.list.d/google-cloud-sdk.list \
 && apt-get update && apt-get install -y --no-install-recommends google-cloud-cli \
 && rm -rf /var/lib/apt/lists/*

# Claude Code (baseline; entrypoint refreshes to latest on every start)
RUN npm install -g @anthropic-ai/claude-code

# Playwright + Chromium (system deps via --with-deps) and Momentic CLI.
# PLAYWRIGHT_BROWSERS_PATH puts browsers in a system path so they survive
# the per-repo /home/claude volume mount and don't redownload per repo.
ENV PLAYWRIGHT_BROWSERS_PATH=/opt/ms-playwright
RUN npm install -g playwright momentic \
 && npx --yes playwright install --with-deps chromium \
 && chmod -R a+rx /opt/ms-playwright

# rtk (Rust Token Killer) — CLI output compression. Prebuilt binary, no cargo.
# Env var must be set on the sh side of the pipe, not on curl, otherwise
# the installer falls back to $HOME/.local/bin which isn't on PATH.
RUN curl -fsSL https://raw.githubusercontent.com/rtk-ai/rtk/master/install.sh \
      | RTK_INSTALL_DIR=/usr/local/bin sh \
 && rtk --version

RUN useradd -m -s /bin/bash claude \
 && mkdir -p /home/claude/.claude /home/claude/.ssh /home/claude/.config /home/claude/.aws /workspace \
 && chmod 700 /home/claude/.ssh \
 && chown -R claude:claude /home/claude /workspace

COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh

USER claude
WORKDIR /workspace

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
CMD ["claude", "--dangerously-skip-permissions"]
