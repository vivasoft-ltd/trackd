#!/usr/bin/env bash
set -Eeuo pipefail

# --- Modular Compose Entrypoint ---
# Usage: ./compose.sh <subcommand> [flags] [services...]
# VERSION always passed as build-arg where needed.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
REPO_ROOT="$SCRIPT_DIR"

APP_FILE="$REPO_ROOT/app.yaml"
DB_FILE="$REPO_ROOT/db.yaml"
CACHE_FILE="$REPO_ROOT/cache.yaml"
NETWORKS_FILE="$REPO_ROOT/networks.yaml"

# Default flags
DETACH=false WAIT=false NO_BUILD=false RECREATE=false REMOVE_ORPHANS=false NO_ANSI=false VOLUMES=false PRUNE=false
SELECT_APP=false SELECT_DB=false SELECT_CACHE=false
ENV_FILE="" PROJECT=""

# Default env
COMPOSE_WAIT_TIMEOUT="${COMPOSE_WAIT_TIMEOUT:-120}"
VERSION="${VERSION:-latest}"

# Colors
bold=""
red=""
green=""
yellow=""
blue=""
reset=""
if [[ -t 1 && -z "${NO_COLOR:-}" ]]; then
  command -v tput >/dev/null 2>&1 && [[ -z "$NO_ANSI" ]] && {
    bold="$(tput bold)"
    red="$(tput setaf 1)"
    green="$(tput setaf 2)"
    yellow="$(tput setaf 3)"
    blue="$(tput setaf 4)"
    reset="$(tput sgr0)"
  } || true
fi
log() { echo -e "${blue}[compose]${reset} $*"; }
warn() { echo -e "${yellow}[warn]${reset} $*" >&2; }
err() { echo -e "${red}[error]${reset} $*" >&2; }
usage() {
  cat <<EOF
Usage: $(basename "$0") <subcommand> [options] [--] [services...]
Subcommands:
  up, down, build, pull, restart, start, stop, ps, logs, help
Options:
  --app | --db | --cache   Limit target compose modules
  -p, --project NAME       Compose project name (default: trackd)
  --env-file FILE          Specify env file
  -d, --detach             Detached mode
  --wait                   Wait for health (native or fallback)
  --no-build               Do not build on up
  --recreate               Force recreate containers
  --remove-orphans         Remove orphan containers
  -v, --volumes            Remove volumes with down
  --prune                  Alias for: down -v --remove-orphans
  --no-ansi                No color output
  -h, --help               This menu
Environment:
  VERSION, COMPOSE_WAIT_TIMEOUT
EOF
}

# Compose binary detection (v2 preferred)
have_cmd() { command -v "$1" >/dev/null 2>&1; }
COMPOSE_BIN=()
if have_cmd docker && docker compose version >/dev/null 2>&1; then
  COMPOSE_BIN=(docker compose)
elif have_cmd docker-compose; then
  COMPOSE_BIN=(docker-compose)
else
  err "Docker Compose not found. Needs 'docker compose' (v2) or 'docker-compose'."
  exit 127
fi
compose() { "${COMPOSE_BIN[@]}" "$@"; }

build_compose_args() {
  local -n _out=$1
  _out=()
  if [[ -z "$PROJECT" ]]; then PROJECT="trackd"; fi
  _out+=(-p "$PROJECT")
  if [[ -n "$ENV_FILE" ]]; then _out+=(--env-file "$ENV_FILE"); fi
  if ! $SELECT_APP && ! $SELECT_DB && ! $SELECT_CACHE; then
    SELECT_APP=true
    SELECT_DB=true
    SELECT_CACHE=true
  fi
  if $SELECT_DB; then
    [[ -f "$DB_FILE" ]] || {
      err "$DB_FILE missing"
      exit 1
    }
    _out+=(-f "$DB_FILE")
  fi
  if $SELECT_CACHE; then
    [[ -f "$CACHE_FILE" ]] || {
      err "$CACHE_FILE missing"
      exit 1
    }
    _out+=(-f "$CACHE_FILE")
  fi
  if $SELECT_APP; then
    [[ -f "$APP_FILE" ]] || {
      err "$APP_FILE missing"
      exit 1
    }
    _out+=(-f "$APP_FILE")
  fi
  [[ -f "$NETWORKS_FILE" ]] || {
    err "$NETWORKS_FILE missing"
    exit 1
  }
  _out+=(-f "$NETWORKS_FILE")
}

main() {
  trap 'err "Failed at $BASH_SOURCE:$LINENO: $BASH_COMMAND"' ERR
  [[ $# -lt 1 ]] && usage && exit 2
  local subcmd="$1"
  shift
  case "$subcmd" in
  up | down | restart | build | pull | ps | logs | start | stop | help) ;;
  -h | --help) subcmd=help ;;
  *)
    err "Unknown subcommand: $subcmd"
    usage
    exit 2
    ;;
  esac

  while [[ $# -gt 0 ]]; do case "$1" in
    --app)
      SELECT_APP=true
      shift
      ;;
    --db)
      SELECT_DB=true
      shift
      ;;
    --cache)
      SELECT_CACHE=true
      shift
      ;;
    -p | --project)
      PROJECT="$2"
      shift 2
      ;;
    --env-file)
      ENV_FILE="$2"
      shift 2
      ;;
    -d | --detach)
      DETACH=true
      shift
      ;;
    --wait)
      WAIT=true
      shift
      ;;
    --no-build)
      NO_BUILD=true
      shift
      ;;
    --recreate)
      RECREATE=true
      shift
      ;;
    --remove-orphans)
      REMOVE_ORPHANS=true
      shift
      ;;
    --no-ansi)
      NO_ANSI=true
      shift
      ;;
    -v | --volumes)
      VOLUMES=true
      shift
      ;;
    --prune)
      PRUNE=true
      shift
      ;;
    --)
      shift
      break
      ;;
    -h | --help)
      usage
      exit 0
      ;;
    *) break ;;
    esac done

  local rest=("$@")
  $PRUNE && subcmd=down && VOLUMES=true && REMOVE_ORPHANS=true
  local -a COMP_ARGS
  build_compose_args COMP_ARGS
  log "Project: $PROJECT"
  log "Compose files: $(for a in "${COMP_ARGS[@]}"; do
    [[ "$a" == -f ]] && continue
    [[ "$a" == -p || "$a" == --env-file ]] && continue
    [[ "$a" =~ ^-- ]] && continue
    echo -n "$a "
  done)"
  local -a cmd=("${COMP_ARGS[@]}")
  $NO_ANSI && cmd+=(--no-ansi)

  case "$subcmd" in
  help)
    usage
    exit 0
    ;;
  up)
    cmd+=(up)
    $DETACH && cmd+=(-d)
    $RECREATE && cmd+=(--force-recreate)
    $REMOVE_ORPHANS && cmd+=(--remove-orphans)
    # compose v2 waits for healthchecks itself; --wait implies detached
    if $WAIT; then
      cmd+=(--wait --wait-timeout "$COMPOSE_WAIT_TIMEOUT")
    fi
    # Pre-build with VERSION build-arg because 'compose up' cannot accept --build-arg
    if ! $NO_BUILD; then
      compose "${COMP_ARGS[@]}" build --build-arg VERSION="$VERSION" "${rest[@]}"
    fi
    cmd+=(--no-build)
    compose "${cmd[@]}" "${rest[@]}"
    ;;
  down)
    cmd+=(down)
    $VOLUMES && cmd+=(-v)
    $REMOVE_ORPHANS && cmd+=(--remove-orphans)
    compose "${cmd[@]}" "${rest[@]}"
    ;;
  build)
    cmd+=(build)
    cmd+=(--build-arg VERSION=$VERSION)
    compose "${cmd[@]}" "${rest[@]}"
    ;;
  pull)
    cmd+=(pull)
    compose "${cmd[@]}" "${rest[@]}"
    ;;
  restart)
    cmd+=(restart)
    compose "${cmd[@]}" "${rest[@]}"
    ;;
  start)
    cmd+=(start)
    compose "${cmd[@]}" "${rest[@]}"
    ;;
  stop)
    cmd+=(stop)
    compose "${cmd[@]}" "${rest[@]}"
    ;;
  ps)
    cmd+=(ps)
    compose "${cmd[@]}" "${rest[@]}"
    ;;
  logs)
    cmd+=(logs)
    compose "${cmd[@]}" "${rest[@]}"
    ;;
  esac
}

main "$@"
