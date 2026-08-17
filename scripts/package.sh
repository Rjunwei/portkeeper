#!/usr/bin/env bash
# Build Ubuntu + Windows release artifacts via Docker (no host GTK/WebKit-dev required).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

IMAGE="${PORTKEEPER_BUILDER_IMAGE:-portkeeper-builder:0.1.0}"
DOCKERFILE="${ROOT}/packaging/docker/Dockerfile"

if ! command -v docker >/dev/null 2>&1; then
  echo "docker is required to package on this host" >&2
  exit 1
fi

echo "==> docker image ${IMAGE}"
docker build -t "$IMAGE" -f "$DOCKERFILE" "$ROOT/packaging/docker"

mkdir -p dist
HOST_UID="$(id -u)"
HOST_GID="$(id -g)"

echo "==> build inside container"
docker run --rm \
  -e HOST_UID="$HOST_UID" \
  -e HOST_GID="$HOST_GID" \
  -e PORTKEEPER_VERSION="${PORTKEEPER_VERSION:-0.1.0}" \
  -v "$ROOT:/src" \
  -v portkeeper-gomod:/go/pkg/mod \
  -v portkeeper-gocache:/go/cache \
  -v portkeeper-npm:/src/frontend/node_modules \
  -w /src \
  "$IMAGE" \
  bash -lc '
    set -euo pipefail
    bash /src/scripts/package-inside.sh
    chown -R "${HOST_UID}:${HOST_GID}" /src/dist /src/build/bin /src/frontend/dist 2>/dev/null || true
  '

echo
echo "artifacts:"
find dist -type f | sort
echo
echo "done → dist/linux  and  dist/windows"
