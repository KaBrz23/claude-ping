<p align="center">
  <img src="docs/img/hero.png" alt="Ping, el patito de goma" width="720">
</p>

# Ping: avisos personalizables para Claude Code

[English](README.md) | [Português (BR)](README.pt-BR.md) | **Español**

> Proyecto de la comunidad, sin relación con Anthropic. "Claude" y "Claude Code" son marcas de Anthropic.

**Ping te avisa cuando Claude Code te necesita, y se calla cuando no.** Personalízalo con tus palabras: `/ping si el deploy falla, mándamelo al celular`.

<p align="center">
  <img src="docs/img/demo.gif" alt="Ping en acción: aviso cuando Claude pide permiso, un clic vuelve a la sesión, silencio cuando ya estás mirando, celular cuando estás lejos, reglas en lenguaje natural, patito en la bandeja" width="720">
</p>

**Por qué Ping**

- **Personalízalo con tus palabras.** Reglas, modos y horario de silencio a partir de una frase. Sin archivos de configuración.
- **Callado cuando debe.** Nada cuando ya estás mirando, en respuestas cortas, en No molestar o en presentaciones. Permiso y error siempre avisan.
- **Un clic te lleva a la sesión correcta.** VS Code, Windows Terminal, JetBrains, Git Bash, PowerShell.
- **Insiste cuando estás lejos.** Otra vez en pantalla, luego en el celular (ntfy, configurado con un código QR) o en Slack, Teams o Discord.
- **Pequeño y privado.** Un solo programa, sin dependencias, sin cuenta, sin telemetría. Un patito en la bandeja muestra lo que está esperando (Windows y Linux).

## Qué es

Ping te avisa cuando Claude Code te necesita. Puedes hacer otra cosa y dejar de mirar la pestaña cada minuto.

- **Un aviso en la pantalla** cuando Claude termina, pide permiso, espera tu respuesta o se detiene por un error. Muestra el proyecto, la rama y cuánto tardó. Un botón te lleva de vuelta a la ventana correcta (VS Code, Windows Terminal, Git Bash, PowerShell, JetBrains...).
- **Sin ruido**: sin aviso para respuestas muy cortas o cuando ya estás mirando la ventana. Respeta el "No molestar", los horarios de silencio y las presentaciones.
- **Recordatorios**: botón "Recordar en 10 min", un aviso que insiste si no respondes y tus propios recordatorios.
- **Celular y chat (opcional)**: envía los avisos al celular (app ntfy) o a Slack, Teams o Discord. Apagado hasta que lo configures.
- **Reglas con tus palabras**: `/ping si el deploy falla, mándamelo al celular`.
- **Panel**: `/ping` solo abre un panel con botones.
- **Patito en la bandeja** (Windows y Linux): muestra cuántos avisos te esperan. En Windows, **Ctrl+Alt+P** va a la sesión que espera hace más tiempo.

Un programa pequeño, unos 100 ms por aviso. Sin cuenta, sin telemetría.

## Instalación

Necesitas Claude Code (terminal, VS Code, JetBrains o la app de escritorio).

1. Agrega el marketplace:

   ```
   /plugin marketplace add KaBrz23/claude-ping
   ```

2. Instala el plugin. Elige el alcance **user**, para que Ping funcione en todos los proyectos:

   ```
   /plugin install ping@claude-ping
   ```

3. Abre una sesión nueva de Claude Code (en VS Code: recarga la ventana).

Si `/ping` no aparece, tu versión de Claude Code no admite mods: usa `/ping:ping`, con las mismas palabras después.

## Primeros pasos

1. `/ping test`: ves un aviso de cada tipo. Si no aparece nada, ejecuta `/ping doctor`.
2. `/ping`: abre el panel. Haz clic en un tipo para cambiar entre con sonido, sin sonido y apagado.
3. `/ping mute 1h`: sin sonido por una hora (los avisos siguen apareciendo). `/ping unmute` lo deshace.
4. `/ping help`: todos los comandos.

## Comandos más útiles

| Comando | Qué hace |
|---|---|
| `/ping` | estado y panel |
| `/ping test` | un aviso de cada tipo |
| `/ping mute <tiempo>` / `unmute` | sin sonido por un tiempo, ej.: `15m`, `1h`, `2h30m`, `hasta las 18`, `hasta mañana` (09:00); un número solo = minutos |
| `/ping on` / `off` | activa / desactiva todos los avisos |
| `/ping <tipo> on\|silent\|off` | un tipo con sonido / sin sonido / apagado, ej.: `/ping terminó silent` |
| `/ping only here` / `all` | solo el proyecto en que estás / vuelve a todo |
| `/ping doctor` | por qué un aviso no apareció |
| `/ping phone` | configura los avisos en el celular ([cómo](#configurar-el-celular)) |
| `/ping <cualquier frase>` | Claude la convierte en regla ([ejemplos](#reglas-y-modos)) |
| `/ping help` | todos los comandos |

## Tipos de aviso

| Tipo | Cuándo | Por defecto |
|---|---|---|
| `terminó` | Claude terminó de responder | activado |
| `permiso` | Claude pide permiso para usar una herramienta | activado |
| `esperando` | Claude está esperando tu respuesta | activado |
| `error` | la respuesta se detuvo por un error (error de la API, límite de uso...) | activado |
| `subagente` | un subagente terminó | apagado |
| `tarea` | una tarea se completó | apagado |
| `denegado` | se bloqueó una herramienta | apagado |
| `conector` | un conector MCP te pregunta algo | apagado |
| `compactando` | la conversación se está resumiendo | apagado |

Los nombres en inglés y portugués (`done`, `permission`, `terminou`, `permissão`...) también funcionan.

## Todos los comandos

**Activar, desactivar y silenciar**

| Comando | Qué hace |
|---|---|
| `/ping on` / `off` | activa / desactiva todos los avisos |
| `/ping mute <tiempo>` / `unmute` | sin sonido por un tiempo; los avisos siguen apareciendo |
| `/ping once` | avisa el próximo "terminó" de esta sesión, aunque esté en silencio |
| `/ping only here` | solo avisos del proyecto en que estás |
| `/ping only <tipo>` / `all` | solo un tipo / vuelve a todo |
| `/ping mute project <nombre> [tiempo]` / `mute this` | silencia un proyecto (por defecto 8 h) / el proyecto en que estás |
| `/ping off project <nombre>` / `on project <nombre>` | apaga un proyecto / lo activa de nuevo |
| `/ping <tipo> on\|silent\|off` | por tipo: con sonido, sin sonido, apagado |

**Filtros (cuándo no avisar)**

| Comando | Qué hace |
|---|---|
| `/ping short <seg\|off>` | sin "terminó" para respuestas más cortas que eso (por defecto 30 segundos) |
| `/ping focus on\|off` | sin aviso cuando la ventana de Claude ya está al frente (permiso y error avisan siempre) |
| `/ping dnd on\|off` | sin sonido con el "No molestar" del sistema activado |
| `/ping presentation on\|off` | retiene los avisos mientras presentas o una app está en pantalla completa, y los muestra después |
| `/ping burst on\|off` | varios avisos al mismo tiempo se vuelven uno |
| `/ping delay permiso <seg>` / `delay esperando <seg>` | espera un poco antes de avisar; se cancela si respondes antes (0 a 60) |
| `/ping quiet add --days weekdays --from 12:00 --to 13:00` | horario de silencio. `--days daily\|weekdays\|weekend\|mon,tue`; `--only error,permission` mantiene esos tipos; `--off` oculta los avisos en vez de solo quitar el sonido |
| `/ping quiet list` / `quiet rm <n>` / `quiet clear` | lista / borra uno / borra todos los horarios de silencio |

**Recordatorios**

| Comando | Qué hace |
|---|---|
| `/ping snooze <tiempo>` | tiempo del botón "Recordar" del aviso (por defecto 10 min) |
| `/ping escalation on\|off` | insiste si no respondes: aviso ahora, otra vez a los 5 min, celular a los 15 min (permiso, esperando y error) |
| `/ping escalation steps 0,5,15` | cambia esos minutos |
| `/ping away <seg\|tiempo>` | tras ese tiempo sin usar el PC (o con la pantalla bloqueada) cuentas como ausente, y el celular/webhook reciben los avisos (por defecto 3 min) |
| `/ping remind <tiempo> <texto>` / `reminders` / `reminders clear` | tus propios recordatorios, ej.: `/ping remind 30m revisar el PR` |

**Reglas y modos**

| Comando | Qué hace |
|---|---|
| `/ping rules` | lista las reglas |
| `/ping rule rm <id o palabras>` / `rule off <id>` / `rule on <id>` | borra / pausa / reanuda una regla |
| `/ping rule add --type error --contains deploy --phone --text "..."` | regla a mano. Cuándo: `--type`, `--project`, `--contains`, `--branch`, `--min 5m`. Entonces: `--phone`, `--webhook`, `--voice`, `--sound`, `--urgent`, `--mute`, `--silent`, `--force` (ignora los filtros) |
| `/ping mode list` / `mode <nombre>` / `mode off` / `mode rm <nombre>` | lista / activa / apaga / borra un modo |
| `/ping mode add reunion --types permission:silent` | modo a mano: los tipos fuera de la lista no avisan con él activado; también `--sound`, `--phone` |

**Celular y webhook**

| Comando | Qué hace |
|---|---|
| `/ping phone` | configura el celular ([pasos](#configurar-el-celular)) |
| `/ping phone test` / `off` | envía una prueba / apaga el celular |
| `/ping phone show [--text]` | muestra el código QR otra vez (`--text` lo imprime como texto en la terminal) |
| `/ping phone reset` | canal secreto nuevo (úsalo si el anterior se filtró) |
| `/ping phone private on\|off` | oculta el nombre del proyecto en el celular |
| `/ping phone details on\|off` | envía también el inicio de la respuesta al celular |
| `/ping phone server <url>` | usa tu propio servidor ntfy en vez de ntfy.sh |
| `/ping webhook <url>` / `webhook test` / `webhook off` | Slack, Teams, Discord o cualquier URL que acepte JSON |
| `/ping webhook details on\|off` | envía también el inicio de la respuesta al webhook |

**Aspecto y sonido**

| Comando | Qué hace |
|---|---|
| `/ping <tipo> sound <nombre\|archivo\|default\|none>` | sonido de un tipo: un sonido del sistema, un archivo tuyo, el de por defecto o ninguno |
| `/ping sounds` | lista y reproduce los sonidos |
| `/ping detail full\|short\|private` | qué muestra el aviso ([detalles](#privacidad)) |
| `/ping voice on\|off` | una voz corta dice "proyecto terminó" (apagada por defecto) |
| `/ping voice list` / `voice test` / `voice auto` / `voice <nombre>` | ve las voces de tu computadora / oye una / deja que Ping elija / elige una |
| `/ping tray on\|off` | Windows y Linux: el patito en la bandeja. Su insignia cuenta los avisos que te esperan; clic para verlos y abrir la sesión (en Linux, el clic izquierdo abre la sesión que espera hace más tiempo); clic derecho para silenciar 1 hora o salir |
| `/ping tray hotkey <teclas>` | Windows: el atajo a la sesión que espera hace más tiempo (por defecto `Ctrl+Alt+P`). Usa Ctrl, Alt, Shift o Win más una letra, número o F1-F12, ej.: `Ctrl+Shift+F9` |
| `/ping lang pt-br\|en\|es\|auto` | idioma (auto = el idioma del sistema) |
| `/ping reset` | vuelve a los valores por defecto (celular, webhook y reglas también) |

## Reglas y modos

Escribe lo que quieres después de `/ping`, en español, inglés o portugués. Claude lo convierte en regla, modo u horario de silencio, lo aplica y muestra qué cambió:

```
/ping si el deploy falla, mándamelo al celular
/ping fines de semana solo errores
/ping crea un modo "reunión": solo permiso, sin sonido
/ping sin avisos de 12:00 a 13:00 en días laborables
```

`/ping rules` y `/ping mode list` muestran lo que tienes. Un modo es un conjunto de ajustes con nombre que activas y apagas (`/ping mode reunion`, `/ping mode off`).

## Configurar el celular

El celular usa [ntfy](https://ntfy.sh), una app gratuita de notificaciones.

1. Instala la app **ntfy** en el celular (Android o iPhone).
2. Ejecuta `/ping phone`. Ping crea un canal secreto y abre una imagen de código QR en la computadora.
3. Apunta la **cámara** del celular al código QR. En Android, la app ntfy se abre ya suscrita a tu canal.
4. Si no se abre (por ejemplo en iPhone): abre ntfy, toca **+** y escribe el tema que mostró `/ping phone`.
5. Ping envía un aviso de prueba. ¿Llegó? Listo.

Notas:
- Sin pantalla para mostrar la imagen (SSH, WSL sin `wslview`, Linux sin escritorio), Ping muestra la ruta de la imagen y el tema. `/ping phone show --text` imprime el código QR como texto.
- El celular no recibe todos los avisos. Recibe uno cuando estás lejos del PC, cuando un aviso lleva 15 minutos sin respuesta o cuando una regla lo pide.
- Quien sepa el tema puede leer tus avisos. No lo compartas. `/ping phone reset` crea uno nuevo.

## Privacidad

Nada sale de tu computadora si no activas el celular o el webhook. No hay cuenta ni telemetría.

Cuando están activados, el celular y el webhook reciben solo el tipo de aviso, el nombre del proyecto y la hora. Reciben el inicio de la respuesta solo si activas `/ping phone details on` o `/ping webhook details on`. La imagen del QR es un archivo local y se borra con `/ping phone off` y `/ping phone reset`.

`/ping detail` elige cuánto muestra el aviso:

| Nivel | En tu pantalla | Celular y webhook |
|---|---|---|
| `full` (por defecto) | el inicio de la respuesta de Claude | tipo, proyecto, hora |
| `short` | sin el texto de la respuesta | tipo, proyecto, hora |
| `private` | ningún contenido: sin texto de la respuesta, motivo del error ni nombre del subagente | tipo y hora, con "una sesión" en lugar del nombre del proyecto |

El celular y el webhook solo se pueden configurar en tu configuración personal, nunca desde la carpeta de un proyecto.

## Sistemas

Ping funciona en Windows, macOS y Linux. Se probó a mano en Windows 11. Linux se prueba en una sesión de escritorio real dentro de Docker (panel Xfce, dunst) en cada cambio. macOS se verifica en Macs reales en GitHub Actions (detección de presentación, comando de notificación); el aviso en sí y el clic sobre él aún no se probaron a mano en un Mac.

| Función | Windows | macOS | Linux |
|---|---|---|---|
| Avisos, sonidos, voz, recordatorios, reglas, celular, webhook | sí | sí | sí (necesita un servicio de notificaciones) |
| Botones en el aviso ("Abrir en...", "Recordar") | sí | no (hacer clic en el aviso abre la sesión si `terminal-notifier` está instalado: `brew install terminal-notifier`; `/ping doctor` te avisa) | si tu servicio de notificaciones los admite |
| No molestar | sí (Windows 11) | sí, lo maneja el Foco de macOS (los archivos de sonido propios y la voz aún suenan) | GNOME y KDE |
| Presentación / pantalla completa | sí | sí (Keynote, PowerPoint, Zoom, Teams, FaceTime, video en el navegador... con `pmset`) | sí (apps que mantienen la pantalla encendida, o una ventana a pantalla completa en X11; tu propia terminal a pantalla completa no cuenta) |
| Patito en la bandeja | sí (más el atajo Ctrl+Alt+P) | no | sí en KDE, Xfce, Cinnamon, MATE, LXQt y waybar; GNOME necesita la extensión AppIndicator. Sin atajo: el clic izquierdo abre la sesión que espera hace más tiempo |

Más detalles:
- **Windows** necesita Git Bash (Claude Code ya necesita Git for Windows). Windows ARM ejecuta la versión x64. Ping intenta enfocar la pestaña exacta; si no puede, enfoca la ventana. Compartir la pantalla en una app de reuniones solo se detecta en pantalla completa.
- **Linux**: para detectar pantalla completa en X11, instala `xprop` (paquete `x11-utils`); es opcional.
- **Linux** con Wayland: "Abrir en..." puede no traer la ventana al frente.
- Sin soporte de mods no hay panel ni `/ping` solo: usa `/ping:ping`, que responde a través del modelo.

## Actualizar y desinstalar

Claude Code no actualiza solo los plugins de marketplaces de la comunidad. Actívalo una vez: `/plugin` > **Marketplaces** > `claude-ping` > **Enable auto-update**. Para actualizar a mano: `/plugin marketplace update claude-ping` y abre una sesión nueva.

Para desinstalar: `/plugin uninstall ping@claude-ping` y `/plugin marketplace remove claude-ping`.

## Licencia

[MIT](LICENSE). Contribuciones: [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md). Cambios de cada versión: [CHANGELOG.md](CHANGELOG.md).
