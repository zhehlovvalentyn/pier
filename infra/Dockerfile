FROM node:20-bookworm

RUN apt-get update && apt-get install -y --no-install-recommends \
      curl ca-certificates gnupg git jq vim less rsync \
 && rm -rf /var/lib/apt/lists/*

RUN ARCH=$(dpkg --print-architecture) \
 && VERSION=$(curl -fsSL "https://gitlab.com/api/v4/projects/gitlab-org%2Fcli/releases" | jq -r '.[0].tag_name' | sed 's/^v//') \
 && curl -fsSL "https://gitlab.com/api/v4/projects/gitlab-org%2Fcli/packages/generic/glab/${VERSION}/glab_${VERSION}_linux_${ARCH}.deb" -o /tmp/glab.deb \
 && dpkg -i /tmp/glab.deb \
 && rm /tmp/glab.deb

RUN npm install -g @anthropic-ai/claude-code

RUN useradd -m -s /bin/bash claude \
 && mkdir -p /home/claude/.claude /home/claude/.ssh /home/claude/.config /workspace \
 && chmod 700 /home/claude/.ssh \
 && chown -R claude:claude /home/claude /workspace

COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh

USER claude
WORKDIR /workspace

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
CMD ["claude", "--dangerously-skip-permissions"]
