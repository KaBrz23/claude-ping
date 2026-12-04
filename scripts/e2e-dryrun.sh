#!/usr/bin/env bash
# E2E em modo dry-run: compila o binário para o sistema atual, manda eventos de hook pelo stdin e confere
# a saída (JSON da decisão + aviso) e o log.jsonl. Nada aparece na tela nem sai da máquina.
#
# Uso: scripts/e2e-dryrun.sh [caminho-do-binario]   (sem argumento, compila em um diretório temporário)
set -u

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

# caminhos "nativos" (no Windows, Git Bash precisa de C:/... para o executável nativo)
native() { if command -v cygpath >/dev/null 2>&1; then cygpath -m "$1"; else printf '%s' "$1"; fi; }

case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) EXE=".exe"; SYSNAME=windows; SOUND_STOP="Mail" ;;
  Darwin*) EXE=""; SYSNAME=darwin; SOUND_STOP="Glass" ;;
  *) EXE=""; SYSNAME=linux; SOUND_STOP="complete" ;;
esac

BIN="${1:-}"
if [ -z "$BIN" ]; then
  BIN="$TMP/claude-ping$EXE"
  echo "compilando para $SYSNAME..."
  (cd "$ROOT" && go build -o "$(native "$BIN")" ./cmd/claude-ping) || { echo "FALHOU: go build"; exit 1; }
fi

PROJ="$TMP/proj"
mkdir -p "$PROJ"
PROJ_N="$(native "$PROJ")"

export CLAUDE_PING_DIR="$(native "$TMP/data")"
export CLAUDE_PING_DRYRUN=1
export CLAUDE_PING_NOHOST=1
export CLAUDE_PING_LANG=pt
export CLAUDE_PING_FACTS='{"focused":false,"away":false,"presentation":false,"dnd":false}'
LOG="$TMP/data/log.jsonl"

FAILS=0
pass() { echo "ok    $1"; }
fail() { echo "FALHA $1"; FAILS=$((FAILS + 1)); }

# expect <descrição> <texto> <trecho>: o trecho (fixo, sem regex) precisa estar no texto
expect() { if printf '%s' "$2" | grep -qF -- "$3"; then pass "$1"; else fail "$1 (faltou: $3)"; echo "      saída: $2"; fi; }
expect_not() { if printf '%s' "$2" | grep -qF -- "$3"; then fail "$1 (não deveria ter: $3)"; echo "      saída: $2"; else pass "$1"; fi; }

hook() { printf '%s' "$1" | "$BIN" hook; }

event() { # event <json-sem-chaves-externas>
  printf '{"session_id":"e2e1","cwd":"%s",%s}' "$PROJ_N" "$1"
}

# 1. sem erro ao configurar
"$BIN" short off >/dev/null || fail "ping short off"
"$BIN" delay permission 0 >/dev/null || fail "ping delay permission 0"

# 2. UserPromptSubmit só guarda estado: não imprime aviso
OUT="$(hook "$(event '"hook_event_name":"UserPromptSubmit","prompt":"oi"')")"
expect_not "UserPromptSubmit não avisa" "$OUT" '"toast"'

# 3. Stop com a última resposta (resposta curta liberada por `short off`)
OUT="$(hook "$(event '"hook_event_name":"Stop","last_assistant_message":"Pronto, terminei tudo."')")"
expect "Stop: decisão show" "$OUT" '"Result":"show"'
expect "Stop: título" "$OUT" '"Title":"Terminou"'
expect "Stop: trecho da resposta" "$OUT" 'Pronto, terminei tudo.'
expect "Stop: nome do projeto" "$OUT" 'proj'
expect "Stop: som padrão do sistema ($SYSNAME)" "$OUT" "\"Sound\":\"$SOUND_STOP\""
expect "Stop: aviso com tag da sessão" "$OUT" '"Tag":"e2e1-stop"'
expect "Stop: botão com URI claude-ping" "$OUT" 'claude-ping://focus?sid=e2e1'

# 4. Notification de permissão (atraso 0): urgente
OUT="$(hook "$(event '"hook_event_name":"Notification","notification_type":"permission_prompt","message":"Claude needs your permission to use Bash"')")"
expect "Permissão: título" "$OUT" '"Title":"Precisa da sua permissão"'
expect "Permissão: urgente" "$OUT" '"Urgent":true'

# 5. StopFailure
OUT="$(hook "$(event '"hook_event_name":"StopFailure","error":"rate_limit"')")"
expect "Erro: título" "$OUT" '"Title":"Deu erro"'
expect "Erro: urgente" "$OUT" '"Urgent":true'

# 6. SubagentStop: tipo desligado por padrão, não avisa
OUT="$(hook "$(event '"hook_event_name":"SubagentStop","agent_type":"Explore"')")"
expect_not "SubagentStop não avisa" "$OUT" '"toast"'

# 7. log.jsonl
[ -f "$LOG" ] && pass "log.jsonl criado" || fail "log.jsonl não existe"
LOGTXT="$(cat "$LOG" 2>/dev/null || true)"
expect "log: Stop show" "$LOGTXT" '"event":"Stop","type":"stop","result":"show"'
expect "log: permissão show" "$LOGTXT" '"type":"permission","result":"show"'
expect "log: erro show" "$LOGTXT" '"type":"error","result":"show"'
expect "log: subagente skip por tipo desligado" "$LOGTXT" '"event":"SubagentStop","type":"subagent","result":"skip","reason":"tipo desligado"'

# 8. JSON inválido e evento desconhecido nunca quebram
printf 'isto nao e json' | "$BIN" hook >/dev/null 2>&1 && pass "JSON inválido é ignorado em silêncio" || fail "JSON inválido derrubou o hook"
hook "$(event '"hook_event_name":"EventoQueNaoExiste"')" >/dev/null 2>&1 && pass "evento desconhecido é ignorado" || fail "evento desconhecido derrubou o hook"

# 9. doctor percorre a camada do sistema (Origin, estado do usuário, ociosidade) sem quebrar
OUT="$("$BIN" doctor 2>&1)"; RC=$?
[ "$RC" -eq 0 ] && pass "doctor sai com 0" || fail "doctor saiu com $RC"
expect "doctor: versão e sistema" "$OUT" "Ping "
expect "doctor: janela de origem" "$OUT" "origem"

# 10. versão
OUT="$("$BIN" version 2>&1)"
expect "version" "$OUT" "claude-ping"

echo
if [ "$FAILS" -gt 0 ]; then
  echo "$FAILS verificação(ões) falharam ($SYSNAME)"
  exit 1
fi
echo "e2e dry-run OK ($SYSNAME)"
