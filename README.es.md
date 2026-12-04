<p align="center">
  <img src="docs/img/hero.png" alt="Ping, el patito de goma" width="720">
</p>

# Ping: avisos para Claude Code

[English](README.md) | [Português (BR)](README.pt-BR.md) | **Español**

> Proyecto de la comunidad, sin relación con Anthropic. "Claude" y "Claude Code" son marcas de Anthropic.

<p align="center">
  <img src="docs/img/ping-anim.gif" alt="Ping, el patito, en la bandeja" width="360">
</p>

## Qué hace

Ping te avisa cuando Claude Code te necesita, para que hagas otra cosa en lugar de mirar la pestaña a cada rato.

- **Avisos nativos** cuando Claude termina, pide permiso, te espera o falla. Cada aviso muestra proyecto, rama y duración, y un botón "Abrir en ..." que te lleva a la ventana correcta (VS Code, Windows Terminal, Git Bash, PowerShell, JetBrains...).
- **Sin ruido**: ignora respuestas cortas y la ventana que ya estás mirando, respeta "No molestar", horarios de silencio y presentaciones.
- **Recordatorios**: botón "Recordar en 10 min", un aviso que insiste si no respondes y recordatorios personales.
- **Celular y webhook** (opcionales): envía al celular (ntfy, configurado con un código QR) o a Slack, Teams o Discord. Apagados por defecto; solo sale el tipo, el proyecto y la hora.
- **Reglas en lenguaje natural**: `/ping si el deploy falla mándamelo al celular` o `/ping fin de semana solo errores`.
- **Panel**: `/ping` solo abre un panel con botones para activar/desactivar, silenciar, probar y cambiar cada tipo de aviso.
- **Patito en la bandeja** (Windows) con contador, y **Ctrl+Alt+P** para ir a la sesión que espera hace más tiempo.

Un programa nativo pequeño (Go), unos 100 ms por aviso. Sin telemetría, sin cuentas.

## Instalación

Necesitas Claude Code (terminal, VS Code, JetBrains o la app de escritorio).

1. Agrega el marketplace:

   ```
   /plugin marketplace add KaBrz23/claude-ping
   ```

   Después instala el plugin:

   ```
   /plugin install ping@claude-ping
   ```

   Elige el alcance **user**, para que Ping funcione en todos los proyectos.
2. Abre una sesión nueva de Claude Code (o recarga la ventana de VS Code).
3. Escribe `/ping test` para ver un aviso de cada tipo, y `/ping help` para ver todos los comandos.

`/ping` responde al instante, sin pasar por el modelo. En una versión de Claude Code sin soporte para mods, `/ping` no aparece: usa `/ping:ping` (mismos argumentos).

**Actualizaciones:** Claude Code no actualiza solo los plugins de marketplaces de la comunidad. Actívalo una vez: `/plugin` > **Marketplaces** > `claude-ping` > **Enable auto-update**. Para actualizar a mano: `/plugin marketplace update claude-ping` y abre una sesión nueva.
**Desinstalar:** `/plugin uninstall ping@claude-ping` y `/plugin marketplace remove claude-ping`.

## Empieza aquí

| Comando | Qué hace |
|---|---|
| `/ping` | abre el panel y muestra el estado |
| `/ping help` | todos los comandos, agrupados |
| `/ping test` | un aviso de cada tipo |
| `/ping mute 1h` | silencio por una hora (`/ping unmute` lo deshace) |
| `/ping doctor` | por qué un aviso no apareció |
| `/ping <cualquier frase>` | Claude la convierte en regla (ver [Reglas y modos](#reglas-y-modos)) |

## Tipos de aviso

| Tipo | Cuándo | Por defecto |
|---|---|---|
| `terminó` | Claude terminó de responder | activado |
| `permiso` | Claude pide permiso para usar una herramienta | activado |
| `esperando` | Claude está esperando tu respuesta | activado |
| `error` | el turno falló (error de la API, límite de uso...) | activado |
| `subagente` | un subagente terminó | apagado |
| `tarea` | una tarea se completó | apagado |
| `denegado` | se denegó una herramienta | apagado |
| `conector` | un conector MCP te pregunta algo | apagado |
| `compactando` | la conversación se está compactando | apagado |

Actívalo o apágalo con `/ping <tipo> on|silent|off` (silent = aparece sin sonido). Los nombres en inglés (`done`, `permission`...) también funcionan.

## Comandos

**Activar, desactivar y silenciar**

| Comando | Qué hace |
|---|---|
| `/ping on` / `off` | activa / desactiva todos los avisos |
| `/ping status` | estado de todo (lo mismo que `/ping` en una terminal) |
| `/ping mute 30m` / `unmute` | silencia por un tiempo: los avisos aparecen, sin sonido |
| `/ping once` | avisa solo el próximo "terminó" de esta sesión, aunque esté en silencio |
| `/ping only here` | solo avisos del proyecto en el que estás ahora |
| `/ping only <tipo>` / `all` | solo un tipo / vuelve a todos |
| `/ping mute project <nombre> [tiempo]` / `mute this` | silencia un proyecto (por defecto 8 h) / el actual |
| `/ping off project <nombre>` / `on project <nombre>` | apaga un proyecto / lo vuelve a activar |
| `/ping <tipo> on\|silent\|off` | por tipo: con sonido, sin sonido, apagado |

**Filtros**

| Comando | Qué hace |
|---|---|
| `/ping short <segundos\|off>` | ignora respuestas más cortas que eso (por defecto 30 s) |
| `/ping focus on\|off` | no avisa con la ventana de Claude ya al frente (permiso y error avisan igual) |
| `/ping dnd on\|off` | sin sonido con el "No molestar" del sistema activado |
| `/ping presentation on\|off` | retiene los avisos mientras presentas o una app está en pantalla completa, y los muestra después |
| `/ping burst on\|off` | varios avisos a la vez se vuelven uno |
| `/ping delay permiso <seg>` / `delay esperando <seg>` | espera antes de avisar; se cancela si respondes antes |
| `/ping quiet add --days weekdays --from 12:00 --to 13:00` | horario de silencio; `--days daily\|weekdays\|weekend\|mon,tue`, `--only error,permission` mantiene esos, `--off` oculta en lugar de solo quitar el sonido |
| `/ping quiet list` / `quiet rm <n>` | lista / borra horarios de silencio |

**Recordatorios**

| Comando | Qué hace |
|---|---|
| `/ping snooze 15m` | tiempo del botón "Recordar" |
| `/ping escalation on\|off` | insiste cuando no respondes |
| `/ping escalation steps 0,5,15` | cuándo insistir: aviso ahora, otra vez a los 5 min, celular a los 15 min |
| `/ping away <seg>` | inactivo o bloqueado ese tiempo cuenta como ausente: celular y webhook reciben el aviso |
| `/ping remind 30m <texto>` / `reminders` / `reminders clear` | recordatorios personales |

**Reglas y modos**

| Comando | Qué hace |
|---|---|
| `/ping rules` / `rule rm <id>` | lista / borra reglas |
| `/ping rule add --type error --contains deploy --phone --text "..."` | regla a mano; también `--project`, `--branch`, `--min 5m`, `--webhook`, `--voice`, `--sound`, `--urgent`, `--mute`, `--silent`, `--force` |
| `/ping mode list` / `mode <nombre>` / `mode off` / `mode rm <nombre>` | modos con nombre |
| `/ping mode add reunion --types permission:silent` | modo a mano; también `--sound`, `--phone` |

**Celular y webhook**

| Comando | Qué hace |
|---|---|
| `/ping phone` | configura el celular: canal secreto, código QR y push de prueba (instala antes la app ntfy) |
| `/ping phone test` / `off` / `show` | push de prueba / apaga el celular / muestra el código QR otra vez |
| `/ping phone reset` | canal secreto nuevo (úsalo si el anterior se filtró) |
| `/ping phone private on` | avisos en el celular sin el nombre del proyecto |
| `/ping phone details on` | el celular recibe también el fragmento de la respuesta |
| `/ping phone server <url>` | usa tu propio servidor ntfy en lugar de ntfy.sh |
| `/ping webhook <url>` / `webhook test\|off` | Slack, Teams o Discord |
| `/ping webhook details on` | el webhook recibe también el fragmento de la respuesta |

**Aspecto y sonido**

| Comando | Qué hace |
|---|---|
| `/ping <tipo> sound <nombre\|archivo\|default\|none>` / `sounds` | sonido por tipo / reproduce todos los sonidos |
| `/ping voice on\|off` | voz corta ("proyecto terminó"), apagada por defecto |
| `/ping voice list\|test\|auto\|<nombre>` | lista las voces locales, oye una muestra, elección automática, elige una (sin conexión, sin voz en la nube) |
| `/ping privacy on\|off` | oculta el fragmento de la respuesta en todos lados |
| `/ping snippet on\|off` | muestra el inicio de la respuesta en el aviso |
| `/ping tray on\|off` / `tray hotkey Ctrl+Alt+P` | patito en la bandeja / su atajo (Windows) |
| `/ping lang pt-br\|en\|es` | idioma |
| `/ping reset` | vuelve a los valores por defecto (celular y reglas también) |

## Reglas y modos

Lo que no sea una forma corta va a Claude, que lo convierte en regla, modo con nombre u horario de silencio y muestra qué cambió:

```
/ping si el deploy falla mándamelo al celular
/ping fin de semana solo errores
/ping crea un modo reunión: solo permiso, sin sonido
/ping sin avisos de 12:00 a 13:00 en días laborables
```

Quien conozca el canal de tu celular puede leer tus avisos: no lo compartas, y usa `/ping phone reset` si se filtra. Celular y webhook solo se configuran en tu configuración personal, nunca desde un proyecto.

## Limitaciones

- **Windows**: necesita Git Bash (Claude Code ya exige Git for Windows). Windows ARM usa la versión amd64 por emulación. Enfocar la pestaña exacta es de mejor esfuerzo; si no, enfoca la ventana. `presentation` detecta la pantalla completa y el modo presentación de Windows; compartir la pantalla en una app de reuniones sin pantalla completa aún no se detecta. `dnd` lee el estado de "No molestar" / Asistente de concentración de Windows 11 (solo prioridad y solo alarmas cuentan como activado); `/ping doctor` muestra lo que Ping lee.
- **macOS**: sin botones en el aviso, sin detección de "No molestar" ni de presentación. Todavía no probado en un Mac real (solo compilado y probado en CI).
- **Linux**: necesita un servicio de notificaciones (D-Bus). En Wayland, "Abrir en ..." puede no traer la ventana al frente.
- El patito en la bandeja y el atajo son solo para Windows.
- Sin soporte para mods no hay panel ni `/ping` a secas: usa `/ping:ping`, que responde a través del modelo.

## Licencia

[MIT](LICENSE). Contribuciones: [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md). Versiones: [CHANGELOG.md](CHANGELOG.md).
