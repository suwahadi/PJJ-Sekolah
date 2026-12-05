#!/usr/bin/env bash
set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
DEPLOY_DIR="$REPO_DIR/deploy"
ENV_FILE="$DEPLOY_DIR/.env"
KEEP_IMAGES=3
START_TIMEOUT_SECONDS=180

compose() {
  docker compose --project-directory "$DEPLOY_DIR" -f "$DEPLOY_DIR/compose.yaml" "$@"
}

env_value() {
  grep -E "^$1=" "$ENV_FILE" | head -1 | cut -d= -f2-
}

set_image_tag() {
  sed -i "s/^APP_IMAGE_TAG=.*/APP_IMAGE_TAG=$1/" "$ENV_FILE"
}

active_attempts() {
  compose exec -T postgres psql -U pjj -d pjj -tA -c \
    "SELECT CASE WHEN to_regclass('quiz_attempts') IS NULL THEN 0 ELSE (SELECT count(*) FROM quiz_attempts WHERE status IN ('in_progress', 'locked')) END"
}

active_backups() {
  compose exec -T postgres psql -U pjj -d pjj -tA -c \
    "SELECT CASE WHEN to_regclass('backups') IS NULL THEN 0 ELSE (SELECT count(*) FROM backups WHERE status = 'running' OR restore_status = 'running') END"
}

start_stack() {
  compose up -d --wait --wait-timeout "$START_TIMEOUT_SECONDS"
}

wait_ready() {
  for _ in $(seq 1 30); do
    if compose exec -T api curl -fsS http://localhost:8080/api/v1/readyz >/dev/null 2>&1; then
      return 0
    fi
    sleep 3
  done
  return 1
}

prune_images() {
  for repo in pjj-backend pjj-web; do
    docker image ls "$repo" --format '{{.CreatedAt}}\t{{.Repository}}:{{.Tag}}' \
      | sort -r | tail -n +$((KEEP_IMAGES + 1)) | cut -f2 | xargs -r docker image rm || true
  done
  docker builder prune -f --filter until=168h --keep-storage 5GB >/dev/null || true
}

main() {
  local attempts backups previous next
  attempts="$(active_attempts | tr -d '[:space:]')"
  if [[ "${attempts:-0}" != "0" ]]; then
    echo "Refusing to update: $attempts quiz attempt(s) are in progress." >&2
    exit 1
  fi
  backups="$(active_backups | tr -d '[:space:]')"
  if [[ "${backups:-0}" != "0" ]]; then
    echo "Refusing to update: a backup or restore is running." >&2
    exit 1
  fi
  previous="$(env_value APP_IMAGE_TAG)"
  git -C "$REPO_DIR" pull --ff-only
  next="$(git -C "$REPO_DIR" rev-parse --short HEAD)"
  APP_IMAGE_TAG="$next" compose build
  APP_IMAGE_TAG="$next" compose run --rm api migrate up
  set_image_tag "$next"
  if ! start_stack || ! wait_ready; then
    echo "Health check failed; rolling back to $previous." >&2
    set_image_tag "$previous"
    start_stack
    exit 1
  fi
  prune_images
  echo "Updated to $next."
}

main "$@"
