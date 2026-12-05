#!/usr/bin/env bash
# Roda DENTRO do contêiner (ver run.sh): sobe Xvfb + D-Bus de sessão + openbox + dunst + xfce4-panel e
# exercita o Ping de verdade: aviso no dunst, detecção de apresentação e bandeja StatusNotifier.
# Capturas de tela e logs vão para $OUT.
set -u
OUT="${OUT:-/out}"
mkdir -p "$OUT"
find "$OUT" -maxdepth 1 -type f \( -name '*.png' -o -name '*.txt' -o -name '*.jsonl' -o -name '*.log' \) -delete

export DISPLAY=:99
export XDG_CURRENT_DESKTOP=XFCE
export HOME=/root
FAILS=0
pass() { echo "ok    $1"; }
fail() { echo "FALHA $1"; FAILS=$((FAILS + 1)); }
check() { if eval "$2"; then pass "$1"; else fail "$1"; fi; }
shot() { import -window root "$OUT/$1.png" 2>/dev/null; }
step() { echo; echo "== $*"; }

# ---- binário ----
step "build"
mkdir -p /tmp/ping
(cd /src && go build -o /tmp/ping/claude-ping ./cmd/claude-ping) || { echo "FALHA go build"; exit 1; }
export PATH="/tmp/ping:$PATH"
export CLAUDE_PLUGIN_ROOT=/src/plugins/claude-ping
export CLAUDE_PING_DIR=/tmp/pingdata
export CLAUDE_PING_LANG=en
rm -rf /tmp/pingdata
LOG="$CLAUDE_PING_DIR/log.jsonl"

# ---- sessão gráfica ----
step "sessão gráfica"
Xvfb :99 -screen 0 1024x600x24 >/tmp/xvfb.log 2>&1 &
for i in $(seq 50); do xdpyinfo >/dev/null 2>&1 && break; sleep 0.1; done
eval "$(dbus-launch --sh-syntax)"
export DBUS_SESSION_BUS_ADDRESS
openbox >/tmp/openbox.log 2>&1 &
dunst >/tmp/dunst.log 2>&1 &
# registro de todos os avisos enviados ao servidor de avisos (independe da versão do dunstctl)
dbus-monitor "interface='org.freedesktop.Notifications',member='Notify'" >>/tmp/notify.log 2>&1 &
python3 /src/scripts/linux-gui/fake-inhibit.py /tmp/inhibit.flag >/tmp/inhibit.log 2>&1 &
sleep 1.5
xfce4-panel --disable-wm-check >/tmp/panel.log 2>&1 &
for i in $(seq 100); do
  dbus-send --session --print-reply --dest=org.freedesktop.DBus /org/freedesktop/DBus org.freedesktop.DBus.NameHasOwner string:org.kde.StatusNotifierWatcher 2>/dev/null | grep -q "boolean true" && break
  sleep 0.2
done
check "dunst no barramento" "dunstctl count waiting >/dev/null 2>&1"
check "StatusNotifierWatcher (painel) no barramento" "dbus-send --session --print-reply --dest=org.freedesktop.DBus /org/freedesktop/DBus org.freedesktop.DBus.NameHasOwner string:org.kde.StatusNotifierWatcher | grep -q 'boolean true'"
sleep 1
shot 00-sessao-vazia

hook() { printf '%s' "$1" | claude-ping hook; }
ev() { printf '{"session_id":"%s","cwd":"%s",%s}' "$1" "/tmp/proj-$2" "$3"; }
mkdir -p /tmp/proj-alfa /tmp/proj-beta
logs() { cat "$LOG" 2>/dev/null; }
active() { xdotool getactivewindow 2>/dev/null; }
notified() { grep -aq -- "$1" /tmp/notify.log; }

claude-ping short off >/dev/null
claude-ping delay permission 0 >/dev/null

# janelas: A = "terminal" da sessão alfa; B = outra janela que fica na frente
xterm -T terminal-alfa -geometry 60x8+20+330 &
sleep 0.7
WIN_A=$(xdotool search --name terminal-alfa | head -1)
# B imita um player de vídeo (classe "mpv", não é um terminal); xeyes não aceita foco, por isso um xterm renomeado
xterm -name mpv -class mpv -T video-b -geometry 40x8+560+330 &
sleep 0.7
WIN_B=$(xdotool search --name video-b | head -1)
xdotool windowactivate "$WIN_B"; sleep 0.3
echo "janela A (terminal)=$WIN_A  B (outra)=$WIN_B  ativa=$(active)"

# ================= (a) aviso no dunst =================
step "(a) aviso no dunst: claude-ping test permission"
claude-ping test permission
sleep 1
shot 01-aviso-dunst
check "dunst está mostrando 1 aviso" "[ \"\$(dunstctl count displayed)\" -ge 1 ]"
check "o servidor recebeu o aviso de permissão (D-Bus Notify)" "notified 'Needs your permission'"
check "remetente do aviso: Claude Code" "notified 'Claude Code'"
dunstctl close-all

# ================= (c) bandeja =================
step "(c) bandeja StatusNotifier"
claude-ping tray on
pkill -f 'claude-ping host' 2>/dev/null; sleep 0.3
export WINDOWID="$WIN_A"
hook "$(ev alfa1 alfa '"hook_event_name":"Notification","notification_type":"permission_prompt","message":"Claude needs your permission to use Bash"')" >/dev/null
unset WINDOWID
dunstctl close-all
for i in $(seq 40); do pgrep -f 'claude-ping host' >/dev/null && break; sleep 0.2; done
check "o hook iniciou o host" "pgrep -f 'claude-ping host' >/dev/null"
sleep 3.5
ITEM=$(dbus-send --session --print-reply --dest=org.freedesktop.DBus /org/freedesktop/DBus org.freedesktop.DBus.ListNames | grep -o 'org.kde.StatusNotifierItem-[0-9]*-1' | head -1)
echo "item SNI: $ITEM"
check "item registrado no barramento (org.kde.StatusNotifierItem-*)" "[ -n '$ITEM' ]"
sni_get() { dbus-send --session --print-reply --dest="$ITEM" /StatusNotifierItem org.freedesktop.DBus.Properties.Get string:org.kde.StatusNotifierItem string:"$1" 2>&1; }
sni_get Status > "$OUT/sni-status-1.txt"
sni_get ToolTip >> "$OUT/sni-status-1.txt"
check "Status = NeedsAttention com 1 esperando" "grep -q NeedsAttention '$OUT/sni-status-1.txt'"
check "ToolTip = Ping: 1 waiting" "grep -q 'Ping: 1 waiting' '$OUT/sni-status-1.txt'"
sleep 1
shot 02-bandeja-1-esperando

# segunda sessão: selo 2
hook "$(ev beta1 beta '"hook_event_name":"Notification","notification_type":"permission_prompt","message":"Claude needs your permission to use Edit"')" >/dev/null
dunstctl close-all
sleep 3.5
check "ToolTip = Ping: 2 waiting" "sni_get ToolTip | grep -q 'Ping: 2 waiting'"
shot 03-bandeja-2-esperando
convert "$OUT/03-bandeja-2-esperando.png" -crop 1024x40+0+0 +repage -scale 200% "$OUT/03-bandeja-2-esperando-zoom.png" 2>/dev/null

# menu (dbusmenu): lista as sessões esperando
dbus-send --session --print-reply --dest="$ITEM" /MenuBar com.canonical.dbusmenu.GetLayout int32:0 int32:-1 array:string: > "$OUT/menu-layout.txt" 2>&1
check "menu lista a sessão proj-alfa" "grep -q 'proj-alfa' '$OUT/menu-layout.txt'"
check "menu lista a sessão proj-beta" "grep -q 'proj-beta' '$OUT/menu-layout.txt'"
check "menu tem silenciar e sair" "grep -q 'Mute for 1 hour' '$OUT/menu-layout.txt' && grep -q 'Quit Ping' '$OUT/menu-layout.txt'"

# clique esquerdo (Activate) = foca a sessão que espera há mais tempo (alfa -> janela A)
xdotool windowactivate "$WIN_B"; sleep 0.4
check "antes do clique a janela B está ativa" "[ \"\$(active)\" = \"$WIN_B\" ]"
dbus-send --session --print-reply --dest="$ITEM" /StatusNotifierItem org.kde.StatusNotifierItem.Activate int32:0 int32:0 >/dev/null
sleep 1.2
check "Activate focou a janela da sessão que espera há mais tempo" "[ \"\$(active)\" = \"$WIN_A\" ]"
xdotool windowactivate "$WIN_B"; sleep 0.3

# item 'silenciar 1 hora' do menu liga o silêncio
dbus-send --session --print-reply --dest="$ITEM" /MenuBar com.canonical.dbusmenu.Event int32:2 string:clicked variant:string: uint32:0 >/dev/null
sleep 0.6
cp "$CLAUDE_PING_DIR/config.json" "$OUT/config-depois-do-mute.txt" 2>/dev/null
check "item 'silenciar 1 hora' gravou muteUntil na config" "grep -q 'muteUntil\": *\"[0-9]' '$OUT/config-depois-do-mute.txt'"
claude-ping unmute >/dev/null 2>&1

# clique no ícone com o mouse (painel) e o menu desenhado pelo painel (coordenadas em TRAY_CLICK="x y")
TRAY_CLICK="${TRAY_CLICK:-898 13}"
if [ -n "$TRAY_CLICK" ]; then
  xdotool mousemove ${TRAY_CLICK% *} ${TRAY_CLICK#* } click 3; sleep 1
  shot 04-bandeja-menu
  xdotool key Escape; sleep 0.3
fi

# ================= (b) apresentação =================
step "(b) apresentação (tela cheia e inibidor de ociosidade)"
# sem apresentação: o Stop aparece
export WINDOWID="$WIN_A"
hook "$(ev alfa2 alfa '"hook_event_name":"Stop","last_assistant_message":"Terminei a tarefa A."')" >/dev/null
unset WINDOWID
sleep 0.8
check "sem apresentação: Stop mostra (log result=show)" "logs | grep -q '\"sid\":\"alfa2\".*\"result\":\"show\"'"
check "sem apresentação: o servidor de avisos recebeu o Stop" "notified 'Terminei a tarefa A'"
dunstctl close-all; 
# janela B (não é o terminal da sessão) em tela cheia -> segura
wmctrl -i -r "$WIN_B" -b add,fullscreen
xdotool windowactivate "$WIN_B"; sleep 0.8
xprop -id "$WIN_B" _NET_WM_STATE > "$OUT/xprop-fullscreen.txt"
check "janela B está em _NET_WM_STATE_FULLSCREEN" "grep -q FULLSCREEN '$OUT/xprop-fullscreen.txt'"
export WINDOWID="$WIN_A"
hook "$(ev alfa3 alfa '"hook_event_name":"Stop","last_assistant_message":"Terminei a tarefa B."')" >/dev/null
unset WINDOWID
sleep 0.8
shot 05-tela-cheia-segurou
check "tela cheia: Stop segurado (log result=hold, modo apresentação)" "logs | grep -q '\"sid\":\"alfa3\".*\"result\":\"hold\".*apresenta'"
check "tela cheia: o servidor de avisos NÃO recebeu o Stop" "! notified 'Terminei a tarefa B'"

# sai da tela cheia: o host libera os avisos segurados (resumo)
wmctrl -i -r "$WIN_B" -b remove,fullscreen
sleep 4
shot 06-tela-cheia-liberou
check "fora da tela cheia: o host mostrou o aviso dos segurados" "notified 'Held notices'"
dunstctl close-all; 
# o terminal do próprio Claude Code em tela cheia NÃO é apresentação (permissão aparece)
wmctrl -i -r "$WIN_A" -b add,fullscreen
xdotool windowactivate "$WIN_A"; sleep 0.8
export WINDOWID="$WIN_A"
hook "$(ev alfa4 alfa '"hook_event_name":"Notification","notification_type":"permission_prompt","message":"Claude needs your permission to use Write"')" >/dev/null
unset WINDOWID
sleep 0.8
check "terminal da sessão em tela cheia: permissão aparece (show)" "logs | grep -q '\"sid\":\"alfa4\".*\"result\":\"show\"'"
wmctrl -i -r "$WIN_A" -b remove,fullscreen
dunstctl close-all; xdotool windowactivate "$WIN_B"; sleep 0.4

# inibidor de ociosidade (D-Bus PowerManagement.Inhibit.HasInhibit) -> segura
touch /tmp/inhibit.flag
export WINDOWID="$WIN_A"
hook "$(ev alfa5 alfa '"hook_event_name":"Stop","last_assistant_message":"Terminei a tarefa C."')" >/dev/null
unset WINDOWID
sleep 0.8
check "inibidor ativo: Stop segurado" "logs | grep -q '\"sid\":\"alfa5\".*\"result\":\"hold\"'"
check "inibidor ativo: o servidor de avisos NÃO recebeu o Stop" "! notified 'Terminei a tarefa C'"
shot 07-inibidor-segurou
rm -f /tmp/inhibit.flag
sleep 4
check "inibidor liberado: o host mostrou o aviso dos segurados (2o)" "[ \"\$(grep -ac 'Held notices' /tmp/notify.log)\" -ge 2 ]"

logs > "$OUT/log.jsonl"
cp /tmp/notify.log "$OUT/notify-dbus.log" 2>/dev/null
cp /tmp/dunst.log "$OUT/dunst.log" 2>/dev/null
cp /tmp/panel.log "$OUT/panel.log" 2>/dev/null
echo
if [ "$FAILS" -gt 0 ]; then echo "$FAILS verificação(ões) falharam"; exit 1; fi
echo "todas as verificações passaram"
