#!/usr/bin/env bash
set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
DEPLOY_DIR="$REPO_DIR/deploy"
ENV_FILE="$DEPLOY_DIR/.env"
APP_UID=10001

require_root() {
  if [[ $EUID -ne 0 ]]; then
    echo "Run this script as root." >&2
    exit 1
  fi
}

require_debian_13() {
  . /etc/os-release
  if [[ "${ID:-}" != "debian" || "${VERSION_ID:-}" != "13" ]]; then
    echo "This installer supports Debian 13 (trixie) only." >&2
    exit 1
  fi
}

install_base_packages() {
  apt-get update
  DEBIAN_FRONTEND=noninteractive apt-get install -y ca-certificates curl git gnupg openssl ufw unattended-upgrades
  dpkg-reconfigure -f noninteractive unattended-upgrades
}

install_docker() {
  if command -v docker >/dev/null 2>&1; then
    return
  fi
  install -m 0755 -d /etc/apt/keyrings
  curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc
  chmod a+r /etc/apt/keyrings/docker.asc
  echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/debian trixie stable" \
    > /etc/apt/sources.list.d/docker.list
  apt-get update
  DEBIAN_FRONTEND=noninteractive apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
  cat > /etc/docker/daemon.json <<'JSON'
{
  "log-driver": "json-file",
  "log-opts": { "max-size": "10m", "max-file": "5" }
}
JSON
  systemctl enable --now docker
  systemctl restart docker
}

configure_firewall() {
  ufw default deny incoming
  ufw default allow outgoing
  ufw allow 22/tcp
  ufw allow 80/tcp
  ufw allow 443/tcp
  ufw allow 443/udp
  ufw --force enable
}

harden_ssh() {
  if ! find /root/.ssh /home/*/.ssh -name authorized_keys -size +0 2>/dev/null | grep -q .; then
    echo "No SSH authorized_keys found; password login is left enabled to avoid a lockout." >&2
    return
  fi
  cat > /etc/ssh/sshd_config.d/10-pjj.conf <<'CONF'
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin prohibit-password
CONF
  systemctl reload ssh || systemctl reload sshd
}

configure_swap() {
  if swapon --show | grep -q .; then
    return
  fi
  fallocate -l 2G /swapfile
  chmod 600 /swapfile
  mkswap /swapfile
  swapon /swapfile
  echo "/swapfile none swap sw 0 0" >> /etc/fstab
}

random_hex() {
  openssl rand -hex "$1"
}

write_env() {
  if [[ -f "$ENV_FILE" ]]; then
    echo "Keeping existing $ENV_FILE"
    return
  fi
  local default_host host
  default_host="$(hostname -I | awk '{print $1}')"
  read -r -p "Public IP or domain of this server [$default_host]: " host
  host="${host:-$default_host}"
  umask 077
  cat > "$ENV_FILE" <<ENV
APP_PUBLIC_HOST=$host
APP_TLS_MODE=public
APP_IMAGE_TAG=$(git -C "$REPO_DIR" rev-parse --short HEAD)
APP_MASTER_KEY=$(openssl rand -base64 32)
POSTGRES_PASSWORD=$(random_hex 24)
REDIS_PASSWORD=$(random_hex 24)
S3_ACCESS_KEY=GK$(random_hex 12)
S3_SECRET_KEY=$(random_hex 32)
S3_BUCKET=pjj-files
GARAGE_RPC_SECRET=$(random_hex 32)
GARAGE_ADMIN_TOKEN=$(random_hex 32)
BACKUP_HOST_DIR=/var/backups/pjj
ENV
}

compose() {
  docker compose --project-directory "$DEPLOY_DIR" -f "$DEPLOY_DIR/compose.yaml" "$@"
}

env_value() {
  grep -E "^$1=" "$ENV_FILE" | head -1 | cut -d= -f2-
}

init_garage() {
  local node bucket key secret
  bucket="$(env_value S3_BUCKET)"
  key="$(env_value S3_ACCESS_KEY)"
  secret="$(env_value S3_SECRET_KEY)"
  compose up -d garage
  for _ in $(seq 1 30); do
    if compose exec -T garage /garage status >/dev/null 2>&1; then break; fi
    sleep 2
  done
  node="$(compose exec -T garage /garage node id -q | cut -d@ -f1)"
  if ! compose exec -T garage /garage layout show | grep -q "$node"; then
    compose exec -T garage /garage layout assign -z dc1 -c 50G "$node"
    compose exec -T garage /garage layout apply --version 1
  fi
  if ! compose exec -T garage /garage key info pjj-app >/dev/null 2>&1; then
    compose exec -T garage /garage key import --yes -n pjj-app "$key" "$secret"
  fi
  if ! compose exec -T garage /garage bucket info "$bucket" >/dev/null 2>&1; then
    compose exec -T garage /garage bucket create "$bucket"
  fi
  compose exec -T garage /garage bucket allow --read --write --owner "$bucket" --key pjj-app
}

start_stack() {
  local backup_dir
  backup_dir="$(env_value BACKUP_HOST_DIR)"
  install -d -m 0750 -o "$APP_UID" -g "$APP_UID" "$backup_dir"
  compose build
  compose up -d postgres redis
  init_garage
  compose run --rm api migrate up
  compose up -d
}

create_admin() {
  echo
  echo "Creating the first admin account..."
  compose run --rm api admin create --username admin --name "Administrator" || echo "Admin account already exists; skipped."
}

show_master_key() {
  echo
  echo "================ IMPORTANT ================"
  echo "APP_MASTER_KEY: $(env_value APP_MASTER_KEY)"
  echo "Without this key, backups and stored secrets cannot be decrypted."
  echo "Store it outside this server (password manager or printed copy)."
  echo "==========================================="
  local answer=""
  while [[ "$answer" != "yes" ]]; do
    read -r -p "Type 'yes' once the key is stored outside this server: " answer
  done
}

main() {
  require_root
  require_debian_13
  install_base_packages
  install_docker
  configure_firewall
  harden_ssh
  configure_swap
  write_env
  start_stack
  create_admin
  show_master_key
  echo "Done. Open https://$(env_value APP_PUBLIC_HOST) and sign in as 'admin'."
}

main "$@"
