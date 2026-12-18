#!/bin/bash
set -euo pipefail

# ==============================================================================
# Magazyn Admin Cockpit
# Single entry point for deployment, diagnostics, disaster recovery, and backups
# ==============================================================================

# Self-isolation mechanism: copy executing script and helpers to /tmp
# to prevent corruption or disappearance when switching git tags/branches.
if [ "${ADMIN_ISOLATED:-false}" != "true" ] && [ -n "${TMPDIR:-/tmp}" ]; then
  TMP_DIR=$(mktemp -d /tmp/magazyn-admin-XXXXXX)
  cp "$0" "${TMP_DIR}/admin.sh"
  mkdir -p "${TMP_DIR}/infra"
  if [ -d "$(dirname "$0")/infra" ]; then
    cp -r "$(dirname "$0")/infra"/* "${TMP_DIR}/infra/" 2>/dev/null || true
  fi
  chmod +x "${TMP_DIR}/admin.sh"
  export ADMIN_ISOLATED=true
  export ADMIN_TMP_DIR="${TMP_DIR}"
  ORIGINAL_SCRIPT_DIR="$(dirname "$(realpath "$0")")"
  export ORIGINAL_SCRIPT_DIR
  export MAGAZYN_ROOT_DIR="${ORIGINAL_SCRIPT_DIR}"
  exec "${TMP_DIR}/admin.sh" "$@"
fi

ROOT_DIR="${MAGAZYN_ROOT_DIR:-$(dirname "$(realpath "$0")")}"
cd "${ROOT_DIR}"
HELPER_DIR="${ADMIN_TMP_DIR:-${ROOT_DIR}}"

# ANSI Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
BOLD='\033[1m'
NC='\033[0m'

ok()   { echo -e "  [${GREEN}OK${NC}] $1"; }
warn() { echo -e "  [${YELLOW}WARN${NC}] $1"; }
fail() { echo -e "  [${RED}FAIL${NC}] $1"; }
info() { echo -e "${BLUE}==>${NC} $1"; }

restore_self() {
  if [ -n "${ADMIN_TMP_DIR:-}" ]; then
    [ -f "${ADMIN_TMP_DIR}/admin.sh" ] && cp -f "${ADMIN_TMP_DIR}/admin.sh" "${ROOT_DIR}/admin.sh" && chmod +x "${ROOT_DIR}/admin.sh"
    [ -d "${ROOT_DIR}/infra" ] && cp -r "${ROOT_DIR}/infra"/* "${ADMIN_TMP_DIR}/infra/" 2>/dev/null || true
  fi
}

pick_tag() {
  git fetch origin --tags -f >/dev/null 2>&1 || true
  echo "Available release tags:" >&2
  PS3="Select tag [number, or enter custom tag]: "
  local tags=()
  while IFS= read -r tag; do
    [ -n "$tag" ] && tags+=("$tag")
  done < <(git tag -l --sort=-v:refname 2>/dev/null | head -n 5)

  tags+=("Enter custom tag")
  select opt in "${tags[@]}"; do
    if [[ "$REPLY" =~ ^[0-9]+$ ]] && [ "$REPLY" -ge 1 ] && [ "$REPLY" -le $((${#tags[@]} - 1)) ]; then
      echo "${tags[$((REPLY-1))]}"
      return
    elif [ "$REPLY" = "${#tags[@]}" ] || [ "$opt" = "Enter custom tag" ]; then
      if [ -t 0 ]; then
        read -r -p "Enter custom release tag: " custom_tag
      else
        read -r custom_tag || true
      fi
      echo "${custom_tag}"
      return
    elif [ -n "$REPLY" ]; then
      echo "${REPLY}"
      return
    fi
  done
}

pick_commit() {
  git fetch origin main --tags -f >/dev/null 2>&1 || true
  echo "Available recent commits (origin/main):" >&2
  PS3="Select commit [number, or enter commit ID]: "
  local ref="origin/main"
  if ! git rev-parse -q --verify "${ref}^{commit}" >/dev/null 2>&1; then
    ref="HEAD"
  fi

  local commits=()
  local hashes=()
  while IFS= read -r line; do
    [ -n "$line" ] || continue
    local hash="${line%% *}"
    hashes+=("$hash")
    commits+=("${line#* }")
  done < <(git log "${ref}" -n 5 --format="%h %h - %s (%cr)" 2>/dev/null)

  commits+=("Enter custom commit ID")
  select opt in "${commits[@]}"; do
    if [[ "$REPLY" =~ ^[0-9]+$ ]] && [ "$REPLY" -ge 1 ] && [ "$REPLY" -le "${#hashes[@]}" ]; then
      echo "${hashes[$((REPLY-1))]}"
      return
    elif [ "$REPLY" = "$(( ${#hashes[@]} + 1 ))" ] || [ "$opt" = "Enter custom commit ID" ]; then
      if [ -t 0 ]; then
        read -r -p "Enter custom commit ID: " custom_commit
      else
        read -r custom_commit || true
      fi
      echo "${custom_commit}"
      return
    elif [ -n "$REPLY" ]; then
      echo "${REPLY}"
      return
    fi
  done
}

pick_snapshot() {
  echo "Available backup snapshots:" >&2
  PS3="Select snapshot to restore: "
  select snap in "${ROOT_DIR}/infra/backups/daily"/public-rollback-*.sql.gz; do
    echo "${snap:-$REPLY}"
    return
  done
}

load_env() {
  if [ -f "${ROOT_DIR}/.env" ]; then
    set -a
    # shellcheck source=/dev/null
    source <(sed 's/\r$//' "${ROOT_DIR}/.env")
    set +a
  else
    fail ".env file not found at ${ROOT_DIR}/.env"
    exit 1
  fi
}

cmd_doctor() { bash "${HELPER_DIR}/infra/doctor.sh" "$@"; }
cmd_sanity() { bash "${HELPER_DIR}/infra/sanity_check.sh" "$@"; }
cmd_backup() { bash "${HELPER_DIR}/infra/backups/backup_db.sh" "$@"; }

cmd_restore() {
  local snapshot="${1:-}"
  if [ -n "$snapshot" ]; then shift; else snapshot=$(pick_snapshot); fi
  bash "${HELPER_DIR}/infra/backups/restore_db.sh" "$@" "${snapshot}"
}

cmd_status() {
  info "Repository Status:"
  git log -1 --format="  Commit:       %h (%s)%n  Branch/Tag:   %D" 2>/dev/null || echo "  Git repository not found."
  echo ""

  info "Docker Containers:"
  cd "${ROOT_DIR}/infra"
  docker compose ps || true
  echo ""

  info "Recent Backups:"
  local backups=("${ROOT_DIR}/infra/backups/daily"/public-rollback-*.sql.gz)
  if [ -e "${backups[0]}" ]; then
    local count=${#backups[@]}
    local start=$(( count > 5 ? count - 5 : 0 ))
    ls -lh -- "${backups[@]:start}"
  else
    echo "No backups found."
  fi
}

cmd_prune() {
  local f_args=("--filter" "until=48h") b_args=()
  [[ "$*" =~ --all|--deep ]] && { f_args=(); b_args=("-a"); }

  info "Pruning Docker images, build cache, stopped containers, and networks..."
  docker image prune -a -f "${f_args[@]}" 2>/dev/null || docker image prune -f || true
  docker builder prune "${b_args[@]}" -f "${f_args[@]}" 2>/dev/null || docker builder prune -f || true
  docker container prune -f || true
  docker network prune -f || true

  # Clean stale admin isolation directories older than 24h
  find /tmp -maxdepth 1 -name "magazyn-admin-*" -mtime +1 -not -path "${ADMIN_TMP_DIR:-}" -exec rm -rf {} + 2>/dev/null || true

  ok "Prune complete."
}

cmd_deploy() {
  local force=false
  [[ "$*" =~ --force ]] && force=true
  local target_ref="${1:-}"
  [ "$target_ref" = "--force" ] && target_ref="${2:-}"

  # Auto-discovery if commit/tag not provided
  if [ -z "$target_ref" ]; then
    echo "Select deployment method:" >&2
    PS3="Select method [1-2]: "
    select method in "Deploy release tag" "Deploy commit ID"; do
      case "$method" in
        "Deploy release tag") target_ref=$(pick_tag); break ;;
        "Deploy commit ID") target_ref=$(pick_commit); break ;;
        *) echo "Invalid option" ;;
      esac
    done
  fi

  [ -n "$target_ref" ] || { fail "Target commit/tag cannot be empty"; exit 1; }

  info "Starting deployment to: ${BOLD}${target_ref}${NC}"

  # Step 1: Pre-flight checks
  info "Step 1/6: Running pre-flight diagnostics..."
  git fetch origin --tags -f || { fail "git fetch failed"; exit 1; }

  if ! git rev-parse -q --verify "${target_ref}^{commit}" >/dev/null 2>&1; then
    fail "Target commit/tag '${target_ref}' does not exist in git."
    exit 1
  fi

  RESOLVED_COMMIT=$(git rev-parse --short "${target_ref}^{commit}")
  CURRENT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "")
  CURRENT_TAG=$(git describe --tags --exact-match 2>/dev/null || git describe --tags --abbrev=0 2>/dev/null || echo "")

  if { [ "${target_ref}" = "${CURRENT_TAG}" ] || [ "${RESOLVED_COMMIT}" = "${CURRENT_COMMIT}" ]; } && [ "$force" = false ]; then
    echo ""
    warn "Repository is already at ${RESOLVED_COMMIT}${CURRENT_TAG:+ (tag: $CURRENT_TAG)}."
    read -p "Do you want to force redeploy? [y/N] " -n 1 -r
    echo ""
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
      echo "Deployment cancelled."
      exit 0
    fi
  fi

  load_env

  # Step 2: Database snapshot
  info "Step 2/6: Creating pre-deployment database backup..."
  bash "${HELPER_DIR}/infra/backups/backup_db.sh" "${target_ref}" || {
    fail "Pre-deploy database backup failed"
    exit 1
  }

  # Step 3: Switch repository commit/tag
  info "Step 3/6: Checking out ${target_ref} (${RESOLVED_COMMIT})..."
  git checkout -f "${target_ref}" || { fail "git checkout ${target_ref} failed"; exit 1; }

  restore_self

  # Step 4: Build container images BEFORE migrating database
  info "Step 4/6: Building Docker container images (build-first safety)..."
  cd "${ROOT_DIR}/infra"
  export MAGAZYN_VERSION="${target_ref//\//-}"
  if ! docker compose build --pull; then
    fail "Docker build failed! Database was NOT modified."
    git checkout -f "${CURRENT_COMMIT}" 2>/dev/null || true
    exit 1
  fi

  # Step 5: Database migrations via containerized CLI
  info "Step 5/6: Applying database migrations..."
  cd "${ROOT_DIR}"
  if ! docker run --rm --network host \
    -v magazyn_npm_cache:/root/.npm \
    -v "${ROOT_DIR}:/app" \
    -w /app \
    node:26.15.0-alpine \
    npx --yes supabase@3.7.0 db push --yes --remote="${DB_CONNECTION_STRING}"; then
    fail "Database migration failed!"
    echo "Your previous containers are still running. If DB requires restoration, run:"
    echo "  ./admin.sh rollback ${CURRENT_COMMIT}"
    exit 1
  fi

  # Step 6: Bring up containers with healthcheck verification
  info "Step 6/6: Restarting containers and verifying health..."
  cd "${ROOT_DIR}/infra"
  export MAGAZYN_VERSION="${target_ref//\//-}"
  docker compose up -d --wait || {
    fail "Containers failed to report healthy within timeout."
    exit 1
  }

  # Post-deploy disk cleanup
  docker image prune -f --filter "dangling=true" >/dev/null 2>&1 || true

  # Sanity Check
  info "Running post-deploy sanity check..."
  if ! bash "${HELPER_DIR}/infra/sanity_check.sh"; then
    echo ""
    warn "Post-deployment sanity check reported warnings or failed."
    warn "The new containers are currently online. If you need to revert, run:"
    echo -e "  ${BOLD}./admin.sh rollback ${CURRENT_COMMIT}${NC}"
  else
    echo ""
    echo -e "${GREEN}${BOLD}====================================================================${NC}"
    echo -e "${GREEN}${BOLD}  Deployment to ${target_ref} (${RESOLVED_COMMIT}) successfully completed and verified!  ${NC}"
    echo -e "${GREEN}${BOLD}====================================================================${NC}"
  fi
}

cmd_rollback() {
  local auto_yes=false
  [[ "$*" =~ -y|--yes ]] && auto_yes=true
  local target_tag="${1:-}"
  [ "$target_tag" = "-y" ] || [ "$target_tag" = "--yes" ] && target_tag=""
  local snapshot_file="${2:-}"
  [ "$snapshot_file" = "-y" ] || [ "$snapshot_file" = "--yes" ] && snapshot_file=""

  info "Initiating system rollback..."
  [ -z "$target_tag" ] && target_tag=$(pick_tag)
  [ -z "$snapshot_file" ] && snapshot_file=$(pick_snapshot)

  echo ""
  echo "Rollback Summary:"
  echo "  Target Git Tag: ${target_tag}"
  echo "  DB Snapshot:    $(basename "${snapshot_file}")"
  echo ""

  if [ "$auto_yes" = false ]; then
    read -p "Are you sure you want to rollback to this state? [y/N] " -n 1 -r
    echo ""
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
      echo "Rollback cancelled."
      exit 0
    fi
  fi

  # Step 1: Restore DB
  info "Step 1/3: Restoring database snapshot..."
  bash "${HELPER_DIR}/infra/backups/restore_db.sh" --yes --no-restart "${snapshot_file}"

  # Step 2: Checkout Git Tag
  info "Step 2/3: Checking out git tag: ${target_tag}..."
  git checkout -f "${target_tag}"

  restore_self

  # Step 3: Rebuild and Restart Containers
  info "Step 3/3: Rebuilding and restarting containers..."
  cd "${ROOT_DIR}/infra"
  export MAGAZYN_VERSION="${target_tag//\//-}"
  docker compose up -d --build --wait

  # Verify with sanity
  if ! bash "${HELPER_DIR}/infra/sanity_check.sh"; then
    echo ""
    warn "Post-rollback sanity check failed. The rollback completed but the system may not be fully healthy."
    warn "Run './admin.sh doctor' to investigate, or check container logs for details."
  fi

  echo ""
  echo -e "${GREEN}${BOLD}Rollback to ${target_tag} complete!${NC}"
}

show_menu() {
  echo -e "${CYAN}${BOLD}=== Magazyn Admin Cockpit ===${NC}"
  PS3="Select an option [1-10]: "
  select opt in "Deploy release tag" \
                "Deploy commit ID" \
                "Rollback release" \
                "Run system diagnostics (doctor)" \
                "Run sanity check" \
                "Create database backup snapshot" \
                "Restore database from snapshot" \
                "View system status" \
                "Prune unused Docker images" \
                "Exit"; do
    case "$opt" in
      "Deploy release tag")
        local tag
        tag=$(pick_tag)
        [ -n "$tag" ] && cmd_deploy "$tag"
        break
        ;;
      "Deploy commit ID")
        local commit
        commit=$(pick_commit)
        [ -n "$commit" ] && cmd_deploy "$commit"
        break
        ;;
      "Rollback release") cmd_rollback; break ;;
      "Run system diagnostics (doctor)") cmd_doctor; break ;;
      "Run sanity check") cmd_sanity; break ;;
      "Create database backup snapshot") cmd_backup; break ;;
      "Restore database from snapshot") cmd_restore; break ;;
      "View system status") cmd_status; break ;;
      "Prune unused Docker images") cmd_prune; break ;;
      "Exit") exit 0 ;;
      *)
        if [[ "$REPLY" =~ ^[qQ]$ ]]; then
          exit 0
        fi
        echo "Invalid option"
        ;;
    esac
  done
}

show_help() {
  cat << 'EOF'
Magazyn Admin Cockpit (admin.sh)

Usage:
  ./admin.sh [COMMAND] [OPTIONS]

Commands:
  deploy [COMMIT_OR_TAG] [--force]    Deploy any release tag or commit ID (builds first, migrates DB, restarts)
  rollback [TAG] [SNAP]               Roll back to a previous tag and database snapshot
  doctor                              Run system environment, disk space, and connectivity diagnostics
  sanity                              Run automated health checks and authenticated read test
  backup [TAG]                        Create a database snapshot
  restore [SNAP] [-y]                 Restore database from a snapshot file
  status                              View repository version, container states, and recent backups
  prune [--all]                       Prune unused Docker images, builder cache, containers, and stale temp files

Interactive Mode:
  ./admin.sh                          Run without arguments to launch the interactive menu
EOF
}

# Main routing
ACTION="${1:-}"
case "${ACTION}" in
  help|-h|--help) show_help ;;
  menu) show_menu ;;
  "") if [ -t 0 ]; then show_menu; else show_help; fi ;;
  deploy)   shift; cmd_deploy "$@" ;;
  rollback) shift; cmd_rollback "$@" ;;
  doctor)   shift; cmd_doctor "$@" ;;
  sanity)   shift; cmd_sanity "$@" ;;
  backup)   shift; cmd_backup "$@" ;;
  restore)  shift; cmd_restore "$@" ;;
  status)   cmd_status ;;
  prune)    shift; cmd_prune "$@" ;;
  *)
    fail "Unknown command: ${ACTION}"
    show_help
    exit 1
    ;;
esac
