#!/usr/bin/env bash
set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
DEPLOY_DIR="$REPO_DIR/deploy"

compose() {
  docker compose --project-directory "$DEPLOY_DIR" -f "$DEPLOY_DIR/compose.yaml" "$@"
}

if [[ $# -ne 1 ]]; then
  echo "Usage: $0 <backup file name inside the backup directory>" >&2
  exit 1
fi

backup_name="$(basename "$1")"
read -r -p "This replaces ALL current data with $backup_name. Type 'restore' to continue: " answer
if [[ "$answer" != "restore" ]]; then
  echo "Cancelled."
  exit 1
fi

restart_stack() {
  compose up -d
}

compose stop api worker caddy
trap restart_stack EXIT
compose run --rm worker backup restore "/var/backups/pjj/$backup_name"
echo "Restore finished."
