package app

// Textos do /ping help. Todo comando que o CLI aceita aparece aqui
// (help_test.go confere que nenhum comando do switch ficou de fora).

const helpEN = `START
/ping                       status (in Claude Code it also opens the panel)
/ping help                  this list
/ping test [type]           one notice of each type (or just one)
/ping doctor                what is missing and why a notice did not show
/ping <any sentence>        Claude turns it into a rule, mode or quiet hours

ON, OFF AND MUTE
/ping on | off              all notices on / off
/ping mute 30m | unmute     mute for a while (notices still show, no sound)
/ping once                  notify only the next "done" of this session, even when muted
/ping only here | only <type> | all     only this project / only one type / back to all
/ping mute project <name> [time] | off project <name> | on project <name> | mute this
/ping <type> on | silent | off          per type: with sound, no sound, off
/ping <type> sound <name|file|default|none> | sounds   sound per type / play every sound

TYPES
  done         Claude finished answering                  (on)
  permission   Claude asks permission to use a tool       (on)
  waiting      Claude is waiting for your answer          (on)
  error        the turn failed (API error, limit...)      (on)
  subagent     a subagent finished                        (off)
  task         a task was completed                       (off)
  denied       a tool call was denied                     (off)
  connector    an MCP connector asks you something        (off)
  compact      the conversation is being compacted        (off)

FILTERS
/ping short <secs|off>      ignore answers shorter than that (default 30)
/ping focus on|off          skip when the Claude window is already in front
/ping dnd on|off            no sound while the system Do Not Disturb is on
/ping presentation on|off   hold notices while presenting / in full screen
/ping burst on|off          a burst of notices becomes one
/ping delay permission <secs> | delay waiting <secs>   wait before notifying (cancelled if you answer)
/ping quiet add --days daily|weekdays|weekend|mon,tue --from 12:00 --to 13:00 [--only error,permission] [--off]
/ping quiet list | quiet rm <n>

REMINDERS
/ping snooze 15m            time of the "Remind me" button
/ping escalation on|off | escalation steps 0,5,15   insist if you do not answer (notice now, again at 5, phone at 15 min)
/ping away <secs>           idle or locked this long counts as away (phone/webhook get it)
/ping remind 30m <text> | reminders | reminders clear

RULES AND MODES
/ping rule add [--type T] [--project P] [--contains WORD] [--branch B] [--min 5m] [--phone] [--webhook] [--voice] [--sound S] [--urgent] [--mute] [--silent] [--force] --text "..."
/ping rules | rule rm <id or phrase>
/ping mode add <name> --types error,permission[:silent] [--sound S] [--phone] | mode <name> | mode off | mode list | mode rm <name>

PHONE AND WEBHOOK
/ping phone                 set up the phone (secret channel, QR code, test push; install the ntfy app first)
/ping phone test | off | show | reset | private on|off | details on|off | server <url>
/ping webhook <url> | webhook test | webhook off | webhook details on|off   (Slack, Teams, Discord)

LOOK AND SOUND
/ping voice on|off          short voice ("project done"), off by default
/ping voice list|test|auto|<name>  list local voices, hear a sample, automatic choice, pick one
/ping privacy on|off        hide the answer snippet everywhere
/ping snippet on|off        show the start of the answer in the notice
/ping tray on|off | tray hotkey Ctrl+Alt+P   tray duck and hotkey (Windows)
/ping lang pt-br|en|es      language
/ping reset                 back to defaults (phone and rules too)`

const helpPT = `COMEÇO
/ping                       estado (no Claude Code também abre o painel)
/ping help                  esta lista
/ping test [tipo]           um aviso de cada tipo (ou só de um)
/ping doctor                o que falta e por que um aviso não apareceu
/ping <qualquer frase>      o Claude transforma em regra, modo ou horário silencioso

LIGAR, DESLIGAR E SILENCIAR
/ping on | off              liga / desliga todos os avisos
/ping mute 30m | unmute     silencia por um tempo (os avisos aparecem, sem som)
/ping once                  avisa só o próximo "terminou" desta sessão, mesmo em silêncio
/ping only here | only <tipo> | all     só este projeto / só um tipo / volta a todos
/ping mute project <nome> [tempo] | off project <nome> | on project <nome> | mute this
/ping <tipo> on | silent | off          por tipo: com som, sem som, desligado
/ping <tipo> sound <nome|arquivo|padrao|nenhum> | sounds   som por tipo / toca todos os sons

TIPOS
  terminou     o Claude terminou de responder             (ligado)
  permissao    o Claude pede permissão para uma ferramenta (ligado)
  esperando    o Claude está esperando sua resposta       (ligado)
  erro         o turno falhou (erro da API, limite...)    (ligado)
  subagente    um subagente terminou                      (desligado)
  tarefa       uma tarefa foi concluída                   (desligado)
  negada       uma ferramenta foi negada                  (desligado)
  conector     um conector MCP pergunta algo a você       (desligado)
  compactando  a conversa está sendo compactada           (desligado)

FILTROS
/ping short <seg|off>       ignora respostas mais curtas que isso (padrão 30)
/ping focus on|off          não avisa com a janela do Claude já na frente
/ping dnd on|off            sem som com o "Não perturbe" do sistema ligado
/ping presentation on|off   segura os avisos ao apresentar / em tela cheia
/ping burst on|off          uma rajada de avisos vira um só
/ping delay permissao <seg> | delay esperando <seg>   espera antes de avisar (cancela se você responder)
/ping quiet add --days daily|weekdays|weekend|mon,tue --from 12:00 --to 13:00 [--only error,permission] [--off]
/ping quiet list | quiet rm <n>

LEMBRETES
/ping snooze 15m            tempo do botão "Lembrar"
/ping escalation on|off | escalation steps 0,5,15   insiste se você não responde (aviso agora, de novo em 5, celular em 15 min)
/ping away <seg>            parado ou bloqueado esse tempo conta como ausente (celular/webhook recebem)
/ping remind 30m <texto> | reminders | reminders clear

REGRAS E MODOS
/ping rule add [--type T] [--project P] [--contains PALAVRA] [--branch B] [--min 5m] [--phone] [--webhook] [--voice] [--sound S] [--urgent] [--mute] [--silent] [--force] --text "..."
/ping rules | rule rm <id ou frase>
/ping mode add <nome> --types error,permission[:silent] [--sound S] [--phone] | mode <nome> | mode off | mode list | mode rm <nome>

CELULAR E WEBHOOK
/ping phone                 configura o celular (canal secreto, QR code, push de teste; instale o app ntfy antes)
/ping phone test | off | show | reset | private on|off | details on|off | server <url>
/ping webhook <url> | webhook test | webhook off | webhook details on|off   (Slack, Teams, Discord)

VISUAL E SOM
/ping voice on|off          voz curta ("projeto terminou"), desligada por padrão
/ping voice list|test|auto|<nome>  lista as vozes locais, ouve uma amostra, escolha automática, escolhe uma
/ping privacy on|off        esconde o trecho da resposta em todo lugar
/ping snippet on|off        mostra o começo da resposta no aviso
/ping tray on|off | tray hotkey Ctrl+Alt+P   pato na bandeja e atalho (Windows)
/ping lang pt-br|en|es      idioma
/ping reset                 volta ao padrão (celular e regras também)`

const helpES = `INICIO
/ping                       estado (en Claude Code también abre el panel)
/ping help                  esta lista
/ping test [tipo]           un aviso de cada tipo (o solo de uno)
/ping doctor                qué falta y por qué un aviso no apareció
/ping <cualquier frase>     Claude la convierte en regla, modo u horario de silencio

ACTIVAR, DESACTIVAR Y SILENCIAR
/ping on | off              activa / desactiva todos los avisos
/ping mute 30m | unmute     silencia por un tiempo (los avisos aparecen, sin sonido)
/ping once                  avisa solo el próximo "terminó" de esta sesión, aunque esté en silencio
/ping only here | only <tipo> | all     solo este proyecto / solo un tipo / vuelve a todos
/ping mute project <nombre> [tiempo] | off project <nombre> | on project <nombre> | mute this
/ping <tipo> on | silent | off          por tipo: con sonido, sin sonido, apagado
/ping <tipo> sound <nombre|archivo|default|none> | sounds   sonido por tipo / reproduce todos los sonidos

TIPOS
  terminó      Claude terminó de responder                (activado)
  permiso      Claude pide permiso para una herramienta   (activado)
  esperando    Claude está esperando tu respuesta         (activado)
  error        el turno falló (error de la API, límite...) (activado)
  subagente    un subagente terminó                       (apagado)
  tarea        una tarea se completó                      (apagado)
  denegado     se denegó una herramienta                  (apagado)
  conector     un conector MCP te pregunta algo           (apagado)
  compactando  la conversación se está compactando        (apagado)

FILTROS
/ping short <seg|off>       ignora respuestas más cortas que eso (por defecto 30)
/ping focus on|off          no avisa con la ventana de Claude ya al frente
/ping dnd on|off            sin sonido con el "No molestar" del sistema activado
/ping presentation on|off   retiene los avisos al presentar / en pantalla completa
/ping burst on|off          una ráfaga de avisos se vuelve uno
/ping delay permiso <seg> | delay esperando <seg>   espera antes de avisar (se cancela si respondes)
/ping quiet add --days daily|weekdays|weekend|mon,tue --from 12:00 --to 13:00 [--only error,permission] [--off]
/ping quiet list | quiet rm <n>

RECORDATORIOS
/ping snooze 15m            tiempo del botón "Recordar"
/ping escalation on|off | escalation steps 0,5,15   insiste si no respondes (aviso ahora, otra vez a los 5, celular a los 15 min)
/ping away <seg>            inactivo o bloqueado ese tiempo cuenta como ausente (celular/webhook lo reciben)
/ping remind 30m <texto> | reminders | reminders clear

REGLAS Y MODOS
/ping rule add [--type T] [--project P] [--contains PALABRA] [--branch B] [--min 5m] [--phone] [--webhook] [--voice] [--sound S] [--urgent] [--mute] [--silent] [--force] --text "..."
/ping rules | rule rm <id o frase>
/ping mode add <nombre> --types error,permission[:silent] [--sound S] [--phone] | mode <nombre> | mode off | mode list | mode rm <nombre>

CELULAR Y WEBHOOK
/ping phone                 configura el celular (canal secreto, código QR, push de prueba; instala antes la app ntfy)
/ping phone test | off | show | reset | private on|off | details on|off | server <url>
/ping webhook <url> | webhook test | webhook off | webhook details on|off   (Slack, Teams, Discord)

ASPECTO Y SONIDO
/ping voice on|off          voz corta ("proyecto terminó"), apagada por defecto
/ping voice list|test|auto|<nombre>  lista las voces locales, oye una muestra, elección automática, elige una
/ping privacy on|off        oculta el fragmento de la respuesta en todos lados
/ping snippet on|off        muestra el inicio de la respuesta en el aviso
/ping tray on|off | tray hotkey Ctrl+Alt+P   patito en la bandeja y atajo (Windows)
/ping lang pt-br|en|es      idioma
/ping reset                 vuelve a los valores por defecto (celular y reglas también)`
