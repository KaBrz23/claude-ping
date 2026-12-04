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
- **Sin ruido**: ignora respuestas cortas y la ventana que ya estás mirando, respeta "No molestar", horarios de silencio y pantalla compartida.
- **Recordatorios**: botón "Recordar en 10 min", un aviso que insiste si no respondes y recordatorios personales.
- **Celular y webhook** (opcionales): envía al celular (ntfy, configurado con un código QR) o a Slack, Teams o Discord. Apagados por defecto; solo sale el tipo, el proyecto y la hora.
- **Reglas en lenguaje natural**: `/ping si el deploy falla mándamelo al celular` o `/ping fin de semana solo errores`.
- **Patito en la bandeja** (Windows) con contador, y **Ctrl+Alt+P** para ir a la sesión que espera hace más tiempo.

Un programa nativo pequeño (Go), unos 100 ms por aviso. Sin telemetría, sin cuentas.

## Instalación

Necesitas Claude Code (terminal, VS Code, JetBrains o la app de escritorio).

1. En Claude Code:

   ```
   /plugin marketplace add KaBrz23/claude-ping
   /plugin install ping@claude-ping
   ```

   Elige el alcance **user**, para que Ping funcione en todos los proyectos.
2. Abre una sesión nueva de Claude Code (o recarga la ventana de VS Code).
3. Ejecuta `/ping:ping test` para ver un aviso de cada tipo.

Claude Code pone el nombre del plugin delante de sus comandos, así que el comando es `/ping:ping`. Abajo, `/ping <algo>` significa `/ping:ping <algo>`.

**Actualizar:** `/plugin marketplace update claude-ping` y abre una sesión nueva.
**Desinstalar:** `/plugin uninstall ping@claude-ping` y `/plugin marketplace remove claude-ping`.

## Comandos

| Comando | Qué hace |
|---|---|
| `/ping` | estado |
| `/ping help` | todas las formas cortas |
| `/ping test [tipo]` | un aviso de cada tipo (o solo de uno) |
| `/ping doctor` | qué falta y por qué un aviso no apareció |
| `/ping on` / `off` | activa / desactiva todos los avisos |
| `/ping mute 30m` / `unmute` | silencia por un tiempo |
| `/ping once` | avisa solo el próximo "terminó", aunque esté en silencio |
| `/ping only here` / `only <tipo>` / `all` | solo este proyecto / solo un tipo / vuelve a todo |
| `/ping mute project <nombre> [tiempo]` / `off project <nombre>` | por proyecto |
| `/ping <tipo> on\|silent\|off` | por tipo |
| `/ping <tipo> sound <nombre\|archivo\|default\|none>` / `sounds` | sonido por tipo / reproduce todos los sonidos |
| `/ping short <segundos\|off>` | ignora respuestas más cortas que eso |
| `/ping focus on\|off` | no avisa con la ventana de Claude al frente |
| `/ping dnd on\|off` / `presentation on\|off` | respeta "No molestar" / retiene avisos al compartir pantalla |
| `/ping quiet add --days weekdays --from 12:00 --to 13:00` / `quiet list` / `quiet rm <n>` | horarios de silencio |
| `/ping snooze 15m` | tiempo del botón "Recordar" |
| `/ping escalation off` / `escalation steps 0,5,15` | avisa de nuevo a los 5 min, celular a los 15 min |
| `/ping remind 30m <texto>` / `reminders` / `reminders clear` | recordatorios personales |
| `/ping phone` | configura el celular: canal secreto, código QR y push de prueba (instala antes la app ntfy) |
| `/ping phone test\|off\|reset\|private on\|details on\|server <url>` | opciones del celular |
| `/ping webhook <url>` / `webhook test\|off` | Slack, Teams o Discord |
| `/ping tray` / `tray off` | patito en la bandeja y atajo (Windows) |
| `/ping voice on\|off` | voz corta ("proyecto terminó"), apagada por defecto |
| `/ping privacy on\|off` | oculta el fragmento de la respuesta en todos lados |
| `/ping lang pt-br\|en\|es` | idioma |
| `/ping rules` / `rule rm <id>` | lista / borra reglas |
| `/ping mode list` / `mode <nombre>` / `mode off` | modos con nombre |
| `/ping reset` | vuelve a los valores por defecto (celular y reglas también) |
| `/ping <cualquier frase>` | Claude la convierte en regla, modo u horario y muestra qué cambió |

Tipos: `terminó`, `permiso`, `esperando`, `error` (activados por defecto), `subagente`, `tarea`, `denegado`, `conector`, `compactando` (apagados por defecto).

Quien conozca el canal de tu celular puede leer tus avisos: no lo compartas, y usa `/ping phone reset` si se filtra. Celular y webhook solo se configuran en tu configuración personal, nunca desde un proyecto.

## Limitaciones

- **Windows**: necesita Git Bash (Claude Code ya exige Git for Windows). Windows ARM usa la versión amd64 por emulación. Enfocar la pestaña exacta es de mejor esfuerzo; si no, enfoca la ventana. La detección de pantalla compartida puede no detectar algunas apps.
- **macOS**: sin botones en el aviso, sin detección de "No molestar" ni de presentación. Todavía no probado en un Mac real (solo compilado y probado en CI).
- **Linux**: necesita un servicio de notificaciones (D-Bus). En Wayland, "Abrir en ..." puede no traer la ventana al frente.
- El patito en la bandeja y el atajo son solo para Windows.

## Licencia

[MIT](LICENSE). Contribuciones: [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md). Versiones: [CHANGELOG.md](CHANGELOG.md).
