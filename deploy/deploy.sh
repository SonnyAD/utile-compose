#!/bin/sh
# Runs on the server as the forced command of the GitHub Actions deploy key.
# The key can run nothing else; the requested service comes in
# SSH_ORIGINAL_COMMAND and must be front, api or all.
set -eu

cd /opt/utile-space

# Own, empty Docker config: the images are public, and root's ghcr.io login
# (used by other stacks on this server) is denied for them.
export DOCKER_CONFIG=/opt/utile-space/.docker

case "${SSH_ORIGINAL_COMMAND:-all}" in
  front) services="front" ;;
  api) services="api" ;;
  all) services="front api" ;;
  *) echo "deploy: unknown service '${SSH_ORIGINAL_COMMAND}'" >&2; exit 2 ;;
esac

echo "deploy: $services"
# shellcheck disable=SC2086
docker compose pull $services
# shellcheck disable=SC2086
docker compose up -d --remove-orphans $services
docker image prune -f > /dev/null
docker compose ps
