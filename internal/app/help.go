package app

// Textos do /ping help. Todo comando que o CLI aceita aparece aqui
// (help_test.go confere que nenhum comando do switch ficou de fora).

const helpEN = `START HERE
/ping                       status (in Claude Code it also opens the panel)
/ping help                  this list
/ping test [type]           show one notice of each type (or of one type)
/ping doctor                what is missing and why a notice did not show
/ping <any sentence>        Claude turns it into a rule, a mode or quiet hours

ON, OFF AND MUTE
/ping on | off              turn all notices on / off
/ping mute <time> | unmute  no sound for a while (notices still show), e.g. 15m, 1h, 2h30m, until 6pm, until tomorrow (09:00); a bare number is minutes
/ping once                  notify the next "done" of this session, even when muted
/ping only here | only <type> | all     only this project / only one type / back to everything
/ping mute project <name> [time] | mute this   mute one project (default 8 h) / the project you are in
/ping off project <name> | on project <name>   turn one project off / back on
/ping <type> on | silent | off          per type: with sound, no sound, off
/ping <type> sound <name|file|default|none> | sounds   choose the sound of a type / play the sounds

TYPES
  done         Claude finished answering                  (on)
  permission   Claude asks permission to use a tool       (on)
  waiting      Claude is waiting for your answer          (on)
  error        the answer stopped with an error           (on)
  subagent     a subagent finished                        (off)
  task         a task was completed                       (off)
  denied       a tool was blocked                         (off)
  connector    an MCP connector asks you something        (off)
  compact      the conversation is being summarized       (off)

FILTERS (WHEN NOT TO NOTIFY)
/ping short <secs|off>      no "done" for answers shorter than that (default 30)
/ping focus on|off          no notice when the Claude window is already in front
/ping dnd on|off            no sound while the system Do Not Disturb is on
/ping presentation on|off   hold notices while you present or in full screen, show them after
/ping burst on|off          several notices at once become one
/ping delay permission <secs> | delay waiting <secs>   wait a little before notifying (cancelled if you answer)
/ping quiet add --days weekdays --from 12:00 --to 13:00   quiet hours; --days daily|weekdays|weekend|mon,tue
                            --only error,permission keeps those types; --off hides notices instead of muting
/ping quiet list | quiet rm <n> | quiet clear

REMINDERS
/ping snooze <time>         time of the "Remind me" button on the notice (default 10m)
/ping escalation on|off     insist when you do not answer: notice now, again at 5 min, phone at 15 min
/ping escalation steps 0,5,15   change those minutes
/ping away <secs|time>      after this long without using the PC (or locked) you are away: phone/webhook get the notices
/ping remind <time> <text> | reminders | reminders clear   your own reminders

RULES AND MODES (easier: just write a sentence, see START HERE)
/ping rules | rule rm <id or words> | rule off <id> | rule on <id>
/ping rule add --type error --contains deploy --phone --text "..."
                            when: --type --project --contains --branch --min 5m
                            then: --phone --webhook --voice --sound S --urgent --mute --silent --force
/ping mode list | mode <name> | mode off | mode rm <name>
/ping mode add <name> --types error,permission:silent [--sound S] [--phone]   types left out do not notify

PHONE AND WEBHOOK (off until you set them up)
/ping phone                 set up the phone: opens a QR code; point the phone camera at it (ntfy app)
/ping phone test | off | reset   test push / turn off / new secret channel (if the old one leaked)
/ping phone show [--text]   show the QR code again (--text prints it as text)
/ping phone private on|off  hide the project name on the phone
/ping phone details on|off  also send the start of the answer
/ping phone server <url>    use your own ntfy server
/ping webhook <url> | webhook test | webhook off | webhook details on|off   Slack, Teams, Discord or any URL

LOOK AND SOUND
/ping detail full|short|private   what the notice shows: full = start of the answer; short = no answer text;
                            private = no content, and phone/webhook get no project name
/ping voice on|off          short voice ("project done"), off by default
/ping voice list | voice test | voice auto | voice <name>   see, hear and choose the voice (local voices only)
/ping tray on|off           Windows/Linux: duck in the tray with the number of notices waiting; click to open the session
/ping tray hotkey <keys>    Windows: hotkey to the session that waited longest (default Ctrl+Alt+P)
/ping lang pt-br|en|es|auto language
/ping reset                 back to defaults (phone, webhook and rules too)`

const helpPT = `COMECE AQUI
/ping                       estado (no Claude Code também abre o painel)
/ping help                  esta lista
/ping test [tipo]           mostra um aviso de cada tipo (ou de um tipo)
/ping doctor                o que falta e por que um aviso não apareceu
/ping <qualquer frase>      o Claude transforma em regra, modo ou horário silencioso

LIGAR, DESLIGAR E SILENCIAR
/ping on | off              liga / desliga todos os avisos
/ping mute <tempo> | unmute sem som por um tempo (os avisos aparecem), ex.: 15m, 1h, 2h30m, até 18h, até amanhã (09:00); número sozinho = minutos
/ping once                  avisa o próximo "terminou" desta sessão, mesmo em silêncio
/ping only here | only <tipo> | all     só este projeto / só um tipo / volta a tudo
/ping mute project <nome> [tempo] | mute this   silencia um projeto (padrão 8 h) / o projeto em que você está
/ping off project <nome> | on project <nome>    desliga um projeto / liga de novo
/ping <tipo> on | silent | off          por tipo: com som, sem som, desligado
/ping <tipo> sound <nome|arquivo|padrao|nenhum> | sounds   escolhe o som de um tipo / toca os sons

TIPOS
  terminou     o Claude terminou de responder             (ligado)
  permissão    o Claude pede permissão para uma ferramenta (ligado)
  esperando    o Claude está esperando sua resposta       (ligado)
  erro         a resposta parou com um erro               (ligado)
  subagente    um subagente terminou                      (desligado)
  tarefa       uma tarefa foi concluída                   (desligado)
  negada       uma ferramenta foi bloqueada               (desligado)
  conector     um conector MCP pergunta algo a você       (desligado)
  compactando  a conversa está sendo resumida             (desligado)

FILTROS (QUANDO NÃO AVISAR)
/ping short <seg|off>       sem "terminou" para respostas mais curtas que isso (padrão 30)
/ping focus on|off          sem aviso quando a janela do Claude já está na frente
/ping dnd on|off            sem som com o "Não perturbe" do sistema ligado
/ping presentation on|off   segura os avisos ao apresentar ou em tela cheia e mostra depois
/ping burst on|off          vários avisos ao mesmo tempo viram um só
/ping delay permissão <seg> | delay esperando <seg>   espera um pouco antes de avisar (cancela se você responder)
/ping quiet add --days weekdays --from 12:00 --to 13:00   horário silencioso; --days daily|weekdays|weekend|mon,tue
                            --only error,permission mantém esses tipos; --off esconde os avisos em vez de tirar o som
/ping quiet list | quiet rm <n> | quiet clear

LEMBRETES
/ping snooze <tempo>        tempo do botão "Lembrar" no aviso (padrão 10m)
/ping escalation on|off     insiste se você não responde: aviso agora, de novo aos 5 min, celular aos 15 min
/ping escalation steps 0,5,15   muda esses minutos
/ping away <seg|tempo>      depois desse tempo sem mexer no PC (ou bloqueado) você está ausente: celular/webhook recebem
/ping remind <tempo> <texto> | reminders | reminders clear   seus próprios lembretes

REGRAS E MODOS (mais fácil: escreva uma frase, veja COMECE AQUI)
/ping rules | rule rm <id ou palavras> | rule off <id> | rule on <id>
/ping rule add --type error --contains deploy --phone --text "..."
                            quando: --type --project --contains --branch --min 5m
                            então: --phone --webhook --voice --sound S --urgent --mute --silent --force
/ping mode list | mode <nome> | mode off | mode rm <nome>
/ping mode add <nome> --types error,permission:silent [--sound S] [--phone]   tipos fora da lista não avisam

CELULAR E WEBHOOK (desligados até você configurar)
/ping phone                 configura o celular: abre um QR code; aponte a câmera do celular (app ntfy)
/ping phone test | off | reset   push de teste / desliga / canal secreto novo (se o antigo vazou)
/ping phone show [--text]   mostra o QR code de novo (--text imprime em texto)
/ping phone private on|off  esconde o nome do projeto no celular
/ping phone details on|off  manda também o começo da resposta
/ping phone server <url>    usa seu próprio servidor ntfy
/ping webhook <url> | webhook test | webhook off | webhook details on|off   Slack, Teams, Discord ou qualquer URL

VISUAL E SOM
/ping detail full|short|private   o que o aviso mostra: full = começo da resposta; short = sem texto da resposta;
                            private = sem conteúdo, e celular/webhook não recebem o nome do projeto
/ping voice on|off          voz curta ("projeto terminou"), desligada por padrão
/ping voice list | voice test | voice auto | voice <nome>   ver, ouvir e escolher a voz (só vozes locais)
/ping tray on|off           Windows/Linux: pato na bandeja com o número de avisos esperando; clique para abrir a sessão
/ping tray hotkey <teclas>  Windows: atalho para a sessão que espera há mais tempo (padrão Ctrl+Alt+P)
/ping lang pt-br|en|es|auto idioma
/ping reset                 volta ao padrão (celular, webhook e regras também)`

const helpES = `EMPIEZA AQUÍ
/ping                       estado (en Claude Code también abre el panel)
/ping help                  esta lista
/ping test [tipo]           muestra un aviso de cada tipo (o de un tipo)
/ping doctor                qué falta y por qué un aviso no apareció
/ping <cualquier frase>     Claude la convierte en regla, modo u horario de silencio

ACTIVAR, DESACTIVAR Y SILENCIAR
/ping on | off              activa / desactiva todos los avisos
/ping mute <tiempo> | unmute sin sonido por un tiempo (los avisos aparecen), ej.: 15m, 1h, 2h30m, hasta las 18, hasta mañana (09:00); un número solo = minutos
/ping once                  avisa el próximo "terminó" de esta sesión, aunque esté en silencio
/ping only here | only <tipo> | all     solo este proyecto / solo un tipo / vuelve a todo
/ping mute project <nombre> [tiempo] | mute this   silencia un proyecto (por defecto 8 h) / el proyecto en que estás
/ping off project <nombre> | on project <nombre>   apaga un proyecto / lo activa de nuevo
/ping <tipo> on | silent | off          por tipo: con sonido, sin sonido, apagado
/ping <tipo> sound <nombre|archivo|default|none> | sounds   elige el sonido de un tipo / reproduce los sonidos

TIPOS
  terminó      Claude terminó de responder                (activado)
  permiso      Claude pide permiso para una herramienta   (activado)
  esperando    Claude está esperando tu respuesta         (activado)
  error        la respuesta se detuvo por un error        (activado)
  subagente    un subagente terminó                       (apagado)
  tarea        una tarea se completó                      (apagado)
  denegado     se bloqueó una herramienta                 (apagado)
  conector     un conector MCP te pregunta algo           (apagado)
  compactando  la conversación se está resumiendo         (apagado)

FILTROS (CUÁNDO NO AVISAR)
/ping short <seg|off>       sin "terminó" para respuestas más cortas que eso (por defecto 30)
/ping focus on|off          sin aviso cuando la ventana de Claude ya está al frente
/ping dnd on|off            sin sonido con el "No molestar" del sistema activado
/ping presentation on|off   retiene los avisos al presentar o en pantalla completa y los muestra después
/ping burst on|off          varios avisos al mismo tiempo se vuelven uno
/ping delay permiso <seg> | delay esperando <seg>   espera un poco antes de avisar (se cancela si respondes)
/ping quiet add --days weekdays --from 12:00 --to 13:00   horario de silencio; --days daily|weekdays|weekend|mon,tue
                            --only error,permission mantiene esos tipos; --off oculta los avisos en vez de quitar el sonido
/ping quiet list | quiet rm <n> | quiet clear

RECORDATORIOS
/ping snooze <tiempo>       tiempo del botón "Recordar" del aviso (por defecto 10m)
/ping escalation on|off     insiste si no respondes: aviso ahora, otra vez a los 5 min, celular a los 15 min
/ping escalation steps 0,5,15   cambia esos minutos
/ping away <seg|tiempo>     tras ese tiempo sin usar el PC (o bloqueado) estás ausente: celular/webhook reciben
/ping remind <tiempo> <texto> | reminders | reminders clear   tus propios recordatorios

REGLAS Y MODOS (más fácil: escribe una frase, ver EMPIEZA AQUÍ)
/ping rules | rule rm <id o palabras> | rule off <id> | rule on <id>
/ping rule add --type error --contains deploy --phone --text "..."
                            cuándo: --type --project --contains --branch --min 5m
                            entonces: --phone --webhook --voice --sound S --urgent --mute --silent --force
/ping mode list | mode <nombre> | mode off | mode rm <nombre>
/ping mode add <nombre> --types error,permission:silent [--sound S] [--phone]   los tipos fuera de la lista no avisan

CELULAR Y WEBHOOK (apagados hasta que los configures)
/ping phone                 configura el celular: abre un código QR; apunta la cámara del celular (app ntfy)
/ping phone test | off | reset   push de prueba / apaga / canal secreto nuevo (si el anterior se filtró)
/ping phone show [--text]   muestra el código QR otra vez (--text lo imprime como texto)
/ping phone private on|off  oculta el nombre del proyecto en el celular
/ping phone details on|off  envía también el inicio de la respuesta
/ping phone server <url>    usa tu propio servidor ntfy
/ping webhook <url> | webhook test | webhook off | webhook details on|off   Slack, Teams, Discord o cualquier URL

ASPECTO Y SONIDO
/ping detail full|short|private   qué muestra el aviso: full = inicio de la respuesta; short = sin texto de la respuesta;
                            private = sin contenido, y celular/webhook no reciben el nombre del proyecto
/ping voice on|off          voz corta ("proyecto terminó"), apagada por defecto
/ping voice list | voice test | voice auto | voice <nombre>   ver, oír y elegir la voz (solo voces locales)
/ping tray on|off           Windows/Linux: patito en la bandeja con el número de avisos pendientes; clic para abrir la sesión
/ping tray hotkey <teclas>  Windows: atajo a la sesión que espera hace más tiempo (por defecto Ctrl+Alt+P)
/ping lang pt-br|en|es|auto idioma
/ping reset                 vuelve a los valores por defecto (celular, webhook y reglas también)`
