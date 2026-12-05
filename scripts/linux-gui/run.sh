#!/usr/bin/env bash
# Roda o teste gráfico do Ping no Linux dentro do Docker (Xvfb + dunst + openbox + xfce4-panel).
# Uso: scripts/linux-gui/run.sh [pasta-de-saida]   (padrão: ./linux-gui-out)
# Funciona no Git Bash (Windows), macOS e Linux; precisa só do `docker`.
set -eu
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
OUT="${1:-$ROOT/linux-gui-out}"
mkdir -p "$OUT"
OUT="$(cd "$OUT" && pwd)"

# caminhos que o docker nativo entende (no Windows, C:/...)
native() { if command -v cygpath >/dev/null 2>&1; then cygpath -m "$1"; else printf '%s' "$1"; fi; }
export MSYS_NO_PATHCONV=1

docker build -q -t claude-ping-gui "$(native "$HERE")" >/dev/null
RC=0
docker run --rm \
  -e OUT=/out -e TRAY_CLICK="${TRAY_CLICK:-}" \
  -v "$(native "$ROOT"):/src" \
  -v "$(native "$OUT"):/out" \
  -v claude-ping-gocache:/root/.cache -v claude-ping-gomod:/go/pkg/mod \
  -w /src claude-ping-gui bash /src/scripts/linux-gui/scenarios.sh || RC=$?
echo "capturas e logs em: $OUT"
exit "$RC"
