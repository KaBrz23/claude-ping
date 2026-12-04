<p align="center">
  <img src="docs/img/hero.png" alt="Ping, o pato de borracha" width="720">
</p>

# Ping: avisos para o Claude Code

[English](README.md) | **Português (BR)** | [Español](README.es.md)

> Projeto da comunidade, sem ligação com a Anthropic. "Claude" e "Claude Code" são marcas da Anthropic.

<p align="center">
  <img src="docs/img/ping-anim.gif" alt="Ping, o pato, na bandeja" width="360">
</p>

## O que ele faz

O Ping avisa quando o Claude Code precisa de você, para você fazer outra coisa em vez de ficar olhando a aba toda hora.

- **Avisos nativos** quando o Claude termina, pede permissão, espera você ou dá erro. Cada aviso mostra projeto, branch e duração, e tem um botão "Abrir no ..." que leva de volta à janela certa (VS Code, Windows Terminal, Git Bash, PowerShell, JetBrains...).
- **Sem barulho à toa**: ignora respostas curtas e a janela que você já está olhando, respeita o "Não perturbe", horários silenciosos e apresentações.
- **Lembretes**: botão "Lembrar em 10 min", aviso que insiste se você não responde e lembretes pessoais.
- **Celular e webhook** (opcionais): manda para o celular (ntfy, configurado com QR code) ou para Slack, Teams ou Discord. Desligados por padrão; só sai o tipo, o projeto e a hora.
- **Regras em linguagem natural**: `/ping se o deploy falhar me manda no celular` ou `/ping fim de semana só erro`.
- **Painel**: `/ping` sozinho abre um painel com botões para ligar/desligar, silenciar, testar e trocar cada tipo de aviso.
- **Pato na bandeja** (Windows) com contador, e **Ctrl+Alt+P** para ir à sessão que espera há mais tempo.

Um programa nativo pequeno (Go), cerca de 100 ms por aviso. Sem telemetria, sem conta.

## Instalação

Você precisa do Claude Code (terminal, VS Code, JetBrains ou app desktop).

1. Adicione o marketplace:

   ```
   /plugin marketplace add KaBrz23/claude-ping
   ```

   Depois instale o plugin:

   ```
   /plugin install ping@claude-ping
   ```

   Escolha o escopo **user**, para o Ping valer em todos os projetos.
2. Abra uma sessão nova do Claude Code (ou recarregue a janela do VS Code).
3. Digite `/ping test` para ver um aviso de cada tipo, e `/ping help` para ver todos os comandos.

O `/ping` responde na hora, sem passar pelo modelo. Numa versão do Claude Code sem suporte a mods, o `/ping` não aparece: use `/ping:ping` (mesmos argumentos).

**Atualizações:** o Claude Code não atualiza sozinho plugins de marketplaces da comunidade. Ligue uma vez: `/plugin` > **Marketplaces** > `claude-ping` > **Enable auto-update**. Para atualizar na mão: `/plugin marketplace update claude-ping` e abra uma sessão nova.
**Desinstalar:** `/plugin uninstall ping@claude-ping` e `/plugin marketplace remove claude-ping`.

## Comece por aqui

| Comando | O que faz |
|---|---|
| `/ping` | abre o painel e mostra o estado |
| `/ping help` | todos os comandos, agrupados |
| `/ping test` | um aviso de cada tipo |
| `/ping mute 1h` | silêncio por uma hora (`/ping unmute` desfaz) |
| `/ping doctor` | por que um aviso não apareceu |
| `/ping <qualquer frase>` | o Claude transforma em regra (veja [Regras e modos](#regras-e-modos)) |

## Tipos de aviso

| Tipo | Quando | Padrão |
|---|---|---|
| `terminou` | o Claude terminou de responder | ligado |
| `permissao` | o Claude pede permissão para usar uma ferramenta | ligado |
| `esperando` | o Claude está esperando sua resposta | ligado |
| `erro` | o turno falhou (erro da API, limite de uso...) | ligado |
| `subagente` | um subagente terminou | desligado |
| `tarefa` | uma tarefa foi concluída | desligado |
| `negada` | uma ferramenta foi negada | desligado |
| `conector` | um conector MCP pergunta algo a você | desligado |
| `compactando` | a conversa está sendo compactada | desligado |

Ligue ou desligue com `/ping <tipo> on|silent|off` (silent = aparece sem som). Os nomes em inglês (`done`, `permission`...) também funcionam.

## Comandos

**Ligar, desligar e silenciar**

| Comando | O que faz |
|---|---|
| `/ping on` / `off` | liga / desliga todos os avisos |
| `/ping status` | estado de tudo (o mesmo que `/ping` num terminal) |
| `/ping mute 30m` / `unmute` | silencia por um tempo: os avisos aparecem, sem som |
| `/ping once` | avisa só o próximo "terminou" desta sessão, mesmo em silêncio |
| `/ping only here` | só avisos do projeto em que você está agora |
| `/ping only <tipo>` / `all` | só um tipo / volta a todos |
| `/ping mute project <nome> [tempo]` / `mute this` | silencia um projeto (padrão 8 h) / o atual |
| `/ping off project <nome>` / `on project <nome>` | desliga um projeto / religa |
| `/ping <tipo> on\|silent\|off` | por tipo: com som, sem som, desligado |

**Filtros**

| Comando | O que faz |
|---|---|
| `/ping short <segundos\|off>` | ignora respostas mais curtas que isso (padrão 30 s) |
| `/ping focus on\|off` | não avisa com a janela do Claude já na frente (permissão e erro avisam mesmo assim) |
| `/ping dnd on\|off` | sem som com o "Não perturbe" do sistema ligado |
| `/ping presentation on\|off` | segura os avisos enquanto você apresenta ou um app está em tela cheia, e mostra depois |
| `/ping burst on\|off` | vários avisos de uma vez viram um só |
| `/ping delay permissao <seg>` / `delay esperando <seg>` | espera antes de avisar; cancela se você responder antes |
| `/ping quiet add --days weekdays --from 12:00 --to 13:00` | horário silencioso; `--days daily\|weekdays\|weekend\|mon,tue`, `--only error,permission` mantém esses, `--off` esconde em vez de só tirar o som |
| `/ping quiet list` / `quiet rm <n>` | lista / apaga horários silenciosos |

**Lembretes**

| Comando | O que faz |
|---|---|
| `/ping snooze 15m` | tempo do botão "Lembrar" |
| `/ping escalation on\|off` | insiste quando você não responde |
| `/ping escalation steps 0,5,15` | quando insistir: aviso agora, de novo em 5 min, celular em 15 min |
| `/ping away <seg>` | parado ou bloqueado esse tempo conta como ausente: celular e webhook recebem o aviso |
| `/ping remind 30m <texto>` / `reminders` / `reminders clear` | lembretes pessoais |

**Regras e modos**

| Comando | O que faz |
|---|---|
| `/ping rules` / `rule rm <id>` | lista / apaga regras |
| `/ping rule add --type error --contains deploy --phone --text "..."` | regra na mão; também `--project`, `--branch`, `--min 5m`, `--webhook`, `--voice`, `--sound`, `--urgent`, `--mute`, `--silent`, `--force` |
| `/ping mode list` / `mode <nome>` / `mode off` / `mode rm <nome>` | modos com nome |
| `/ping mode add reuniao --types permission:silent` | modo na mão; também `--sound`, `--phone` |

**Celular e webhook**

| Comando | O que faz |
|---|---|
| `/ping phone` | configura o celular: canal secreto, QR code e push de teste (instale o app ntfy antes) |
| `/ping phone test` / `off` / `show` | push de teste / desliga o celular / mostra o QR code de novo |
| `/ping phone reset` | canal secreto novo (use se o antigo vazou) |
| `/ping phone private on` | avisos no celular sem o nome do projeto |
| `/ping phone details on` | o celular recebe também o trecho da resposta |
| `/ping phone server <url>` | use seu próprio servidor ntfy em vez do ntfy.sh |
| `/ping webhook <url>` / `webhook test\|off` | Slack, Teams ou Discord |
| `/ping webhook details on` | o webhook recebe também o trecho da resposta |

**Visual e som**

| Comando | O que faz |
|---|---|
| `/ping <tipo> sound <nome\|arquivo\|default\|none>` / `sounds` | som por tipo / toca todos os sons |
| `/ping voice on\|off` | voz curta ("projeto terminou"), desligada por padrão |
| `/ping voice list\|test\|auto\|<nome>` | lista as vozes locais, ouve uma amostra, escolha automática, escolhe uma (offline, sem voz na nuvem) |
| `/ping privacy on\|off` | esconde o trecho da resposta em todo lugar |
| `/ping snippet on\|off` | mostra o começo da resposta no aviso |
| `/ping tray on\|off` / `tray hotkey Ctrl+Alt+P` | pato na bandeja / o atalho dele (Windows) |
| `/ping lang pt-br\|en\|es` | idioma |
| `/ping reset` | volta ao padrão (celular e regras também) |

## Regras e modos

O que não for forma curta vai para o Claude, que transforma em regra, modo com nome ou horário silencioso e mostra o que mudou:

```
/ping se o deploy falhar me manda no celular
/ping fim de semana só erro
/ping cria um modo reunião: só permissão, sem som
/ping sem avisos das 12:00 às 13:00 em dias úteis
```

Quem souber o canal do seu celular consegue ler seus avisos: não compartilhe, e use `/ping phone reset` se vazar. Celular e webhook só podem ser configurados na sua configuração pessoal, nunca por um projeto.

## Limitações

- **Windows**: precisa do Git Bash (o Claude Code já exige o Git for Windows). Windows ARM roda a versão amd64 por emulação. Focar a aba exata é melhor esforço; senão, foca a janela. O `presentation` detecta tela cheia e o modo apresentação do Windows; compartilhar a tela num app de reunião sem tela cheia ainda não é detectado. O `dnd` lê o "Não perturbe" / Foco do Windows 11 (só prioridade e só alarmes contam como ligado); o `/ping doctor` mostra o que o Ping está lendo.
- **macOS**: sem botões no aviso, sem detecção de "Não perturbe" e de apresentação. Ainda não testado em um Mac de verdade (só compilado e testado no CI).
- **Linux**: precisa de um serviço de notificações (D-Bus). No Wayland, o "Abrir no ..." pode não trazer a janela para a frente.
- O pato na bandeja e o atalho são só no Windows.
- Sem suporte a mods não há painel nem `/ping` puro: use `/ping:ping`, que responde pelo modelo.

## Licença

[MIT](LICENSE). Contribuições: [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md). Versões: [CHANGELOG.md](CHANGELOG.md).
