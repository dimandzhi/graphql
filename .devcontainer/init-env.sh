#!/usr/bin/env bash
# .devcontainer/init-env.sh  (runs on the host)
set -euo pipefail
f="$(dirname "$0")/.env"
touch "$f"

setvar() {  # update or append KEY=VALUE without clobbering other lines
  grep -v "^$1=" "$f" > "$f.tmp" || true
  echo "$1=$2" >> "$f.tmp"
  mv "$f.tmp" "$f"
}

setvar USER_ID         "$(id -u)"
setvar GROUP_ID        "$(id -g)"
setvar DOCKER_GROUP_ID "$(stat -c %g /var/run/docker.sock)"
setvar DOCKER_VERSION  "$(docker version --format '{{.Server.Version}}')"
