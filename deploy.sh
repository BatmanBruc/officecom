#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MODE="${1:-all}"
BACKEND_DIR="$ROOT/backend"
FRONTEND_DIR="$ROOT/frontend"
BASE_DIR="$(dirname "$ROOT")"
BACKUP_DIR="$BASE_DIR/officecom-backup/predeploy"

usage() {
  cat <<'USAGE'
Использование:
  bash deploy.sh              — собрать и выкатить backend и frontend
  bash deploy.sh all          — то же самое
  bash deploy.sh frontend     — собрать и выкатить только frontend
  bash deploy.sh backend      — собрать и выкатить только backend

Backend: тесты, сборка api/migrate/create-admin, резервная копия БД,
установка бинарников, перезапуск officecom-api.
Frontend: npm run build:web и обновление /var/www/officecom.

Требуется sudo для установки и перезапуска сервиса.
USAGE
}

case "$MODE" in
  all|frontend|backend) ;;
  -h|--help|help)
    usage
    exit 0
    ;;
  *)
    echo "Неизвестный режим: $MODE"
    usage
    exit 1
    ;;
esac

if [ ! -d "$BACKEND_DIR" ] || [ ! -d "$FRONTEND_DIR" ]; then
  echo "Скрипт должен лежать в корне проекта OfficeCom."
  exit 1
fi

if [ "$(id -u)" -eq 0 ]; then
  SUDO=()
  PG_CMD=(runuser -u postgres --)
else
  SUDO=(sudo)
  PG_CMD=(sudo -u postgres)
fi

backup_database() {
  echo "[db] создаю резервную копию перед выкладкой"
  mkdir -p "$BACKUP_DIR"
  local file
  file="$BACKUP_DIR/predeploy-$(date +%Y%m%d-%H%M%S).dump"
  "${PG_CMD[@]}" pg_dump -Fc -Z 6 officecom > "$file"
  pg_restore --list "$file" >/dev/null
  chmod 600 "$file"
  find "$BACKUP_DIR" -maxdepth 1 -type f -name 'predeploy-*.dump' -mtime +30 -delete
  echo "[db] $file"
}

build_backend() {
  echo "[backend] запускаю тесты"
  (
    cd "$BACKEND_DIR"
    go test ./...
  )

  echo "[backend] собираю бинарники"
  mkdir -p "$BACKEND_DIR/bin"
  (
    cd "$BACKEND_DIR"
    CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o bin/api ./cmd/api
    CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o bin/migrate ./cmd/migrate
    CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o bin/create-admin ./cmd/create-admin
  )
}

build_frontend() {
  echo "[frontend] собираю"
  if [ ! -f "$FRONTEND_DIR/.env.web" ] || ! grep -q '^VITE_BASE=/' "$FRONTEND_DIR/.env.web"; then
    echo "В frontend/.env.web должно быть VITE_BASE=/ — иначе сборка получит неверные пути."
    exit 1
  fi
  (
    cd "$FRONTEND_DIR"
    npm run build:web
  )
  if ! grep -q 'src="/assets/' "$FRONTEND_DIR/dist/index.html"; then
    echo "Проверка сборки не пройдена: в dist/index.html не абсолютные /assets."
    exit 1
  fi
}

deploy_frontend() {
  echo "[frontend] обновляю /var/www/officecom"
  "${SUDO[@]}" rsync -a --delete --chown=root:www-data \
    "$FRONTEND_DIR/dist/" /var/www/officecom/
}

deploy_backend() {
  echo "[backend] устанавливаю бинарники"
  for name in api migrate create-admin; do
    "${SUDO[@]}" install -o root -g root -m 0755 \
      "$BACKEND_DIR/bin/$name" "/opt/officecom/bin/$name.new"
    "${SUDO[@]}" mv "/opt/officecom/bin/$name.new" "/opt/officecom/bin/$name"
  done
  "${SUDO[@]}" install -d -o officecom -g officecom -m 0750 /opt/officecom/data/attachments

  echo "[backend] перезапускаю officecom-api"
  "${SUDO[@]}" systemctl restart officecom-api

  for _ in $(seq 1 20); do
    if curl -fsS http://127.0.0.1:8080/healthz >/dev/null 2>&1; then
      echo "[backend] API отвечает"
      return 0
    fi
    sleep 1
  done

  echo "[backend] API не поднялся"
  "${SUDO[@]}" systemctl status officecom-api --no-pager || true
  "${SUDO[@]}" journalctl -u officecom-api -n 50 --no-pager || true
  exit 1
}

if [ "$MODE" = "all" ] || [ "$MODE" = "frontend" ]; then
  build_frontend
fi

if [ "$MODE" = "all" ] || [ "$MODE" = "backend" ]; then
  build_backend
  backup_database
  deploy_backend
fi

if [ "$MODE" = "all" ] || [ "$MODE" = "frontend" ]; then
  deploy_frontend
fi

echo "Готово (режим: $MODE)."
