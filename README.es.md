<p align="center">
  <img src="docs/img/hero.png" alt="Ping, el patito de goma" width="720">
</p>

# Ping: avisos para Claude Code

[English](README.md) | [Português (BR)](README.pt-BR.md) | **Español**

> **Proyecto de la comunidad. Sin vínculo, aprobación ni patrocinio de Anthropic. "Claude" y "Claude Code" son marcas de Anthropic; la mascota Ping, el patito de goma, es arte original y no se usa ningún logo de Anthropic.**

<p align="center">
  <img src="docs/img/ping-anim.gif" alt="Ping, el patito, en la bandeja" width="360">
</p>

Ping te avisa cuando Claude Code te necesita, para que puedas mirar a otro lado mientras trabaja. Muestra un aviso nativo cuando la sesión termina, pide permiso, espera una respuesta o falla. También te recuerda, insiste, manda el aviso al celular cuando te alejas y sigue reglas escritas en lenguaje natural.

Es un plugin con un solo binario nativo (Go). Solo avisa, recuerda y silencia. No es un asistente (ver [Fuera del alcance](#fuera-del-alcance)).

## Instalación

Necesitas Claude Code (terminal, VS Code, JetBrains o la app de escritorio). En Windows, Claude Code ya exige Git for Windows, y Ping usa el mismo Git Bash.

1. En Claude Code, agrega el marketplace e instala el plugin:

   ```
   /plugin marketplace add KaBrz23/claude-ping
   /plugin install ping@claude-ping
   ```

   Cuando lo pregunte, elige el alcance **user**, para que Ping funcione en todos los proyectos.
2. Abre una sesión nueva de Claude Code (o recarga la ventana en VS Code) para que los hooks se carguen.
3. Ejecuta `/ping:ping test`: debe aparecer un aviso de cada tipo. Si algo no aparece, ejecuta `/ping:ping doctor`.

Claude Code pone el nombre del plugin delante de los comandos de plugin, así que el comando es `/ping:ping`. En el resto de este README, `/ping <algo>` significa `/ping:ping <algo>`.

El repositorio y el marketplace se llaman `claude-ping`, pero el plugin se llama `ping`, porque el validador de plugins reserva los nombres que empiezan con `claude-`. Los programas compilados vienen de la rama `release`, que cada versión actualiza.

**Actualizar:** `/plugin marketplace update claude-ping` y abre una sesión nueva.
**Desinstalar:** `/plugin uninstall ping@claude-ping` y `/plugin marketplace remove claude-ping`.

## Tipos de aviso

| Tipo | Por defecto | Cuándo |
|---|---|---|
| `done` (terminó) | activado (con sonido) | Claude terminó la respuesta |
| `permission` (permiso) | activado | Claude pide permiso |
| `waiting` (esperando) | activado | Claude espera tu respuesta |
| `error` | activado | el turno terminó con error |
| `subagent` | desactivado | un subagente empezó o terminó |
| `task` (tarea) | desactivado | se completó una tarea |
| `denied` (denegado) | desactivado | se denegó un permiso |
| `connector` (conector) | desactivado | un conector (MCP) te pregunta algo |
| `compact` | desactivado | se está compactando el contexto |

Los comandos aceptan los nombres en inglés o en portugués (`terminou`, `permissao`, `esperando`, `erro`...).

Cada aviso muestra proyecto, rama de git, duración y el inicio de la última respuesta (no en modo privacidad), con una pose y un color del patito por tipo. Los avisos de permiso y error se quedan en pantalla hasta que los veas. El botón "Abrir en ..." trae de vuelta la app correcta (VS Code, Cursor, Windows Terminal, Git Bash, PowerShell, cmd, JetBrains...) y enfoca la pestaña exacta cuando puede.

## Funciones

**Silenciar y limitar**
- `/ping mute 30m`, `/ping unmute`, `/ping off`, `/ping on`.
- `/ping once`: avisa solo el próximo "terminó" de este proyecto, aunque esté en silencio.
- `/ping only here`, `/ping only error`, `/ping all`.
- Por proyecto: `/ping mute project api 2h`, `/ping off project api`, `/ping mute this`.
- Por tipo: `/ping done silent`, `/ping subagent on`, `/ping error sound Mail`.

**Filtros**
- Respuesta corta (`/ping short 30`, en segundos), ventana en foco (`/ping focus on`), "No molestar" del sistema (`/ping dnd on`).
- Horario silencioso: `/ping quiet add --days weekdays --from 12:00 --to 13:00`.
- Modo presentación (`/ping presentation on`): al compartir pantalla o en pantalla completa, los avisos se guardan y no se muestran.

**Menos ruido**
- Espera corta antes de "esperando" y "permiso", cancelada si ya respondiste.
- Sin "esperando" mientras corre un subagente.
- Las ráfagas de avisos se vuelven uno.
- El aviso desaparece del centro de notificaciones cuando vuelves a la sesión.

**Recordatorios**
- Botón de posponer en el aviso (por defecto 10 min, `/ping snooze 15m`).
- Escalera de insistencia: en 0 min el aviso, en 5 min otra vez con sonido más fuerte y el patito de la bandeja parpadeando, en 15 min el celular (`/ping escalation off`, `/ping escalation steps 0,5,15`).
- Recordatorios personales: `/ping remind 30m revisar el PR`, `/ping reminders`, `/ping reminders clear`.
- Ausencia al celular: con el PC bloqueado o inactivo (`/ping away 180`), el aviso va al celular.

**Reglas y modos en lenguaje natural**

`/ping` acepta una forma corta o una frase en español, inglés o portugués. Claude convierte la frase en comandos, los ejecuta y muestra qué cambió (pregunta si es ambiguo). Claude solo escribe la regla a través del binario; quien la aplica es el binario, así que el aviso no se vuelve más lento. Ejemplos:

- `/ping si el deploy falla, mándamelo al celular`
- `/ping silencia todo de 12h a 13h todos los días`
- `/ping fin de semana solo errores`
- `/ping crea un modo deploy: solo error y permiso, sonido alto, celular`, luego `/ping modo deploy`
- `/ping recuérdame en 30 min revisar el PR`
- `/ping borra la regla del deploy`

`/ping rules` lista las reglas, `/ping mode list` lista los modos.

**Sonidos y voz**
- Un sonido por tipo (del sistema o un archivo tuyo): `/ping done sound Glass`; `/ping sounds` reproduce cada sonido con su nombre.
- Voz corta ("proyecto terminó"), **desactivada por defecto**: `/ping voice on`. Dice solo el proyecto y el tipo, nunca la respuesta.

## Canales

- **Pantalla**: aviso nativo del sistema.
- **Bandeja (Windows)**: un patito con contador que se anima mientras algo espera; el clic lista las sesiones. El atajo global **Ctrl+Alt+P** va a la sesión que espera hace más tiempo (`/ping tray`, `/ping tray hotkey Ctrl+Alt+P`, `/ping tray off`).
- **Terminal**: secuencia OSC 9, útil por SSH. Desactivado por defecto; actívalo con `"terminal": true` en el `config.json` personal.
- **Celular (ntfy)**: `/ping phone` crea un canal secreto aleatorio (20+ caracteres), muestra un QR en la terminal y envía un push de prueba. Instala la app ntfy (Android/iOS) y escanea el QR. Valores de privacidad por defecto: solo salen tipo, proyecto y hora, sin fragmento de la respuesta; solo se envía cuando estás ausente, en la escalera de insistencia o por regla. Opciones: `/ping phone private on` (sin el nombre del proyecto), `/ping phone details on` (con el fragmento), `/ping phone reset` (canal nuevo, el anterior deja de recibir), `/ping phone server <url>` (servidor ntfy propio), `/ping phone off`, `/ping phone test`, `/ping phone show`. Solo HTTPS, límite de 3 s, falla en silencio. Quien sepa el tema puede leer tus avisos: no lo compartas.
- **Webhook** para Slack, Teams o Discord: `/ping webhook <url>`, `/ping webhook test`, `/ping webhook off`. Mismos límites que el celular.

## Resumen de comandos

| Comando | Qué hace |
|---|---|
| `/ping` | estado |
| `/ping help` | todas las formas cortas |
| `/ping on` / `off` | activa / desactiva todos los avisos |
| `/ping mute 30m` / `unmute` | silencia el sonido por un tiempo |
| `/ping once` | solo el próximo "terminó" |
| `/ping only here` / `only <tipo>` / `all` | limita por proyecto / tipo |
| `/ping mute project <nombre> [tiempo]` / `off project <nombre>` / `mute this` | por proyecto |
| `/ping <tipo> on\|silent\|off` | por tipo |
| `/ping <tipo> sound <nombre\|archivo\|default\|none>` | sonido por tipo |
| `/ping short <segundos\|off>` | ignora respuestas cortas |
| `/ping focus on\|off` | no avisa con la ventana al frente |
| `/ping dnd on\|off` | respeta "No molestar" |
| `/ping presentation on\|off` | guarda avisos al presentar |
| `/ping quiet add\|list\|rm` | horario silencioso |
| `/ping rule add ... --text "..."` / `rules` / `rule rm <id>` | reglas |
| `/ping mode add <nombre> ...` / `mode <nombre>` / `mode off` / `mode list` | modos con nombre |
| `/ping remind 30m <texto>` / `reminders` | recordatorios personales |
| `/ping phone ...` / `webhook ...` | celular y webhook |
| `/ping tray ...` | bandeja y atajo |
| `/ping voice on\|off`, `snippet on\|off`, `privacy on\|off` | voz, fragmento, modo privacidad |
| `/ping sounds` | reproduce todos los sonidos |
| `/ping lang pt-br\|en\|es` | idioma |
| `/ping test [tipo]` | un aviso de cada tipo |
| `/ping doctor` | qué falta y por qué un aviso no apareció |
| `/ping reset` | vuelve a los valores por defecto (celular y reglas también) |

Tipos: `done`, `permission`, `waiting`, `error`, `subagent`, `task`, `denied`, `connector`, `compact`.

## Nombre del remitente

El remitente que se muestra en los avisos (el nombre de la app en Windows, macOS y Linux, y el prefijo del título en ntfy y en los webhooks) es **"Claude Code"** por defecto, para que sepas de dónde vino el aviso. El patito sigue siendo el icono de cada aviso y de la bandeja.

## Privacidad y seguridad

- Todo lo que sale de tu máquina es opt-in: celular (ntfy) y webhook. Sin ninguno de los dos configurado, Ping no hace ninguna conexión de red.
- Esos destinos solo se pueden definir en tu configuración personal (`~/.claude/claude-ping/config.json`, o dentro de `CLAUDE_CONFIG_DIR`), nunca en la configuración de un proyecto (el `.claude/claude-ping.json` de un repositorio solo cambia filtros, tipos y reglas locales, nunca destinos ni canales, y no puede apuntar un sonido a una ruta de archivo).
- Por defecto el celular y el webhook reciben solo tipo, proyecto y hora. El fragmento de la respuesta requiere `details on`, y `phone private on` quita el nombre del proyecto. El modo privacidad quita el fragmento en todas partes.
- Los secretos (el tema de ntfy y las URL de webhook) aparecen enmascarados en `/ping` y `/ping doctor`.
- Solo HTTPS, límite de 3 s, falla en silencio.
- Sin telemetría, sin analítica, sin cuentas.
- El único estado que se guarda es lo pendiente (recordatorios, escalera, avisos leídos) más un pequeño log local.

## Plataformas y limitaciones

- **Windows**: Claude Code ejecuta los hooks a través de **Git Bash**, así que debe estar instalado. Windows ARM ejecuta el build amd64 por emulación. El foco en la pestaña exacta es "mejor esfuerzo" (Windows Terminal vía UI Automation); si no, enfoca la ventana. La detección de presentación y de pantalla compartida usa el estado de notificación de usuario de Windows, así que puede no detectar algunas apps.
- **macOS**: binario universal. Sin botones de acción, sin detección de "No molestar" y sin detección de presentación. El autor no lo ejecutó en hardware Mac real al momento del lanzamiento (solo compila y se prueba en CI).
- **Linux**: x86_64 y aarch64. Necesita un daemon de notificaciones con D-Bus. En Wayland un programa no puede enfocar otras ventanas, así que "Abrir en ..." puede no traer la ventana al frente.
- La bandeja con el patito y el atajo global son solo de Windows en esta versión.

## Rendimiento

Medido en la máquina Windows 11 del autor, desde el inicio del hook hasta que aparece el aviso: unos **100 ms**, frente a unos 16 s del prototipo anterior en bash + PowerShell. Solo crear un proceso cuesta unos 55 ms en esa máquina, y Git Bash tarda unos 140 ms en arrancar (fuera del control de Ping, y los hooks son asíncronos, así que Claude no espera). Es una sola máquina, no una batería de benchmarks: tus números variarán.

## Fuera del alcance

Ping no va a: resumir o retomar lo que hizo Claude, responder preguntas sobre el historial, dejarte responder permisos desde el aviso, ni crear alias de comandos. Otros agentes además de Claude Code podrían venir después.

## Solución de problemas

- `/ping doctor`: muestra qué falta y por qué un aviso no apareció (silenciado, respuesta corta, ventana en foco, horario silencioso, modo presentación...).
- `/ping test`: muestra un aviso de cada tipo.
- Windows: comprueba que Git for Windows (Git Bash) esté instalado.
- Linux: comprueba que haya un daemon de notificaciones en ejecución.

## Contribuir

Ver [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md) (en inglés). Las versiones están en [CHANGELOG.md](CHANGELOG.md).

## Licencia

[MIT](LICENSE), Copyright (c) 2026 Kauê Braz (KaBrz23).
