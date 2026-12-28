# Use build.sh to stage the CLI and only the files the checker imports.
FROM node:22-bookworm-slim@sha256:bb1bfa8eeb0ecbb463fc52f1b689d147b73f53cc57ab6cf0d22eb27504e27070
RUN apt-get update && apt-get install -y --no-install-recommends git && rm -rf /var/lib/apt/lists/*
COPY tools/ /opt/diagram/
RUN git --version && /opt/diagram/isotopo version && node -e "import('/opt/diagram/integrations/gitlab/check.mjs')"
