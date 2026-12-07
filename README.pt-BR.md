<p align="center">
  <img src="docs/img/hero.png" alt="Ping, o pato de borracha" width="720">
</p>

# Ping: avisos personalizáveis para o Claude Code

[English](README.md) | **Português (BR)** | [Español](README.es.md)

> Projeto da comunidade, sem ligação com a Anthropic. "Claude" e "Claude Code" são marcas da Anthropic.

**O Ping avisa quando o Claude Code precisa de você, e fica quieto quando não precisa.** Personalize falando: `/ping se o deploy falhar, me manda no celular`.

<p align="center">
  <img src="docs/img/demo.gif" alt="O Ping em ação: aviso quando o Claude pede permissão, um clique volta à sessão, silêncio quando você já está olhando, celular quando você está longe, regras em linguagem natural, pato na bandeja" width="720">
</p>

**Por que o Ping**

- **Personalize falando.** Regras, modos e horário de silêncio a partir de uma frase. Sem arquivo de configuração.
- **Quieto quando deve.** Nada quando você já está olhando, em respostas curtas, no Não Perturbe ou em apresentações. Permissão e erro sempre avisam.
- **Um clique leva à sessão certa.** VS Code, Windows Terminal, JetBrains, Git Bash, PowerShell.
- **Insiste quando você está longe.** De novo na tela, depois no celular (ntfy, configurado com QR code) ou no Slack, Teams ou Discord.
- **Pequeno e privado.** Um programa só, sem dependências, sem conta, sem telemetria. Um pato na bandeja mostra o que está esperando (Windows e Linux).

## O que é

O Ping avisa quando o Claude Code precisa de você. Você pode fazer outra coisa e parar de olhar a aba a cada minuto.

- **Um aviso na tela** quando o Claude termina, pede permissão, espera sua resposta ou para com um erro. Ele mostra o projeto, a branch e quanto tempo levou. Um botão leva de volta à janela certa (VS Code, Windows Terminal, Git Bash, PowerShell, JetBrains...).
- **Sem barulho à toa**: sem aviso para respostas muito curtas ou quando você já está olhando a janela. Respeita o "Não perturbe", horários silenciosos e apresentações.
- **Lembretes**: botão "Lembrar em 10 min", aviso que insiste se você não responde e seus próprios lembretes.
- **Celular e chat (opcional)**: manda os avisos para o celular (app ntfy) ou para Slack, Teams ou Discord. Desligado até você configurar.
- **Regras com as suas palavras**: `/ping se o deploy falhar me manda no celular`.
- **Painel**: `/ping` sozinho abre um painel com botões.
- **Pato na bandeja** (Windows e Linux): mostra quantos avisos esperam por você. No Windows, **Ctrl+Alt+P** vai para a sessão que espera há mais tempo.

Um programa pequeno, cerca de 100 ms por aviso. Sem conta, sem telemetria.

## Instalação

Você precisa do Claude Code (terminal, VS Code, JetBrains ou app desktop).

1. Adicione o marketplace:

   ```
   /plugin marketplace add KaBrz23/claude-ping
   ```

2. Instale o plugin. Escolha o escopo **user**, para o Ping valer em todos os projetos:

   ```
   /plugin install ping@claude-ping
   ```

3. Abra uma sessão nova do Claude Code (no VS Code: recarregue a janela).

Se o `/ping` não aparecer, sua versão do Claude Code não tem suporte a mods: use `/ping:ping`, com as mesmas palavras depois.

## Primeiros passos

1. `/ping test`: você vê um aviso de cada tipo. Se nada aparecer, rode `/ping doctor`.
2. `/ping`: abre o painel. Clique num tipo para trocar entre com som, sem som e desligado.
3. `/ping mute 1h`: sem som por uma hora (os avisos continuam aparecendo). `/ping unmute` desfaz.
4. `/ping help`: todos os comandos.

## Comandos mais úteis

| Comando | O que faz |
|---|---|
| `/ping` | estado e painel |
| `/ping test` | um aviso de cada tipo |
| `/ping mute <tempo>` / `unmute` | sem som por um tempo, ex.: `15m`, `1h`, `2h30m`, `até 18h`, `até amanhã` (09:00); número sozinho = minutos |
| `/ping on` / `off` | liga / desliga todos os avisos |
| `/ping <tipo> on\|silent\|off` | um tipo com som / sem som / desligado, ex.: `/ping terminou silent` |
| `/ping only here` / `all` | só o projeto em que você está / volta a tudo |
| `/ping doctor` | por que um aviso não apareceu |
| `/ping phone` | configura os avisos no celular ([como](#configurar-o-celular)) |
| `/ping <qualquer frase>` | o Claude transforma em regra ([exemplos](#regras-e-modos)) |
| `/ping help` | todos os comandos |

## Tipos de aviso

| Tipo | Quando | Padrão |
|---|---|---|
| `terminou` | o Claude terminou de responder | ligado |
| `permissão` | o Claude pede permissão para usar uma ferramenta | ligado |
| `esperando` | o Claude está esperando sua resposta | ligado |
| `erro` | a resposta parou com um erro (erro da API, limite de uso...) | ligado |
| `subagente` | um subagente terminou | desligado |
| `tarefa` | uma tarefa foi concluída | desligado |
| `negada` | uma ferramenta foi bloqueada | desligado |
| `conector` | um conector MCP pergunta algo a você | desligado |
| `compactando` | a conversa está sendo resumida | desligado |

Os nomes em inglês e espanhol (`done`, `permission`, `terminó`, `permiso`...) também funcionam, e `permissao` sem acento também.

## Todos os comandos

**Ligar, desligar e silenciar**

| Comando | O que faz |
|---|---|
| `/ping on` / `off` | liga / desliga todos os avisos |
| `/ping mute <tempo>` / `unmute` | sem som por um tempo; os avisos continuam aparecendo |
| `/ping once` | avisa o próximo "terminou" desta sessão, mesmo em silêncio |
| `/ping only here` | só avisos do projeto em que você está |
| `/ping only <tipo>` / `all` | só um tipo / volta a tudo |
| `/ping mute project <nome> [tempo]` / `mute this` | silencia um projeto (padrão 8 h) / o projeto em que você está |
| `/ping off project <nome>` / `on project <nome>` | desliga um projeto / liga de novo |
| `/ping <tipo> on\|silent\|off` | por tipo: com som, sem som, desligado |

**Filtros (quando não avisar)**

| Comando | O que faz |
|---|---|
| `/ping short <seg\|off>` | sem "terminou" para respostas mais curtas que isso (padrão 30 segundos) |
| `/ping focus on\|off` | sem aviso quando a janela do Claude já está na frente (permissão e erro avisam sempre) |
| `/ping dnd on\|off` | sem som com o "Não perturbe" do sistema ligado |
| `/ping presentation on\|off` | segura os avisos enquanto você apresenta ou um app está em tela cheia, e mostra depois |
| `/ping burst on\|off` | vários avisos ao mesmo tempo viram um só |
| `/ping delay permissão <seg>` / `delay esperando <seg>` | espera um pouco antes de avisar; cancela se você responder antes (0 a 60) |
| `/ping quiet add --days weekdays --from 12:00 --to 13:00` | horário silencioso. `--days daily\|weekdays\|weekend\|mon,tue`; `--only error,permission` mantém esses tipos; `--off` esconde os avisos em vez de só tirar o som |
| `/ping quiet list` / `quiet rm <n>` / `quiet clear` | lista / apaga um / apaga todos os horários silenciosos |

**Lembretes**

| Comando | O que faz |
|---|---|
| `/ping snooze <tempo>` | tempo do botão "Lembrar" no aviso (padrão 10 min) |
| `/ping escalation on\|off` | insiste se você não responde: aviso agora, de novo aos 5 min, celular aos 15 min (permissão, esperando e erro) |
| `/ping escalation steps 0,5,15` | muda esses minutos |
| `/ping away <seg\|tempo>` | depois desse tempo sem mexer no PC (ou com a tela bloqueada) você conta como ausente, e o celular/webhook recebem os avisos (padrão 3 min) |
| `/ping remind <tempo> <texto>` / `reminders` / `reminders clear` | seus próprios lembretes, ex.: `/ping remind 30m revisar o PR` |

**Regras e modos**

| Comando | O que faz |
|---|---|
| `/ping rules` | lista as regras |
| `/ping rule rm <id ou palavras>` / `rule off <id>` / `rule on <id>` | apaga / pausa / retoma uma regra |
| `/ping rule add --type error --contains deploy --phone --text "..."` | regra na mão. Quando: `--type`, `--project`, `--contains`, `--branch`, `--min 5m`. Então: `--phone`, `--webhook`, `--voice`, `--sound`, `--urgent`, `--mute`, `--silent`, `--force` (ignora os filtros) |
| `/ping mode list` / `mode <nome>` / `mode off` / `mode rm <nome>` | lista / liga / desliga / apaga um modo |
| `/ping mode add reuniao --types permission:silent` | modo na mão: tipos fora da lista não avisam com ele ligado; também `--sound`, `--phone` |

**Celular e webhook**

| Comando | O que faz |
|---|---|
| `/ping phone` | configura o celular ([passos](#configurar-o-celular)) |
| `/ping phone test` / `off` | manda um teste / desliga o celular |
| `/ping phone show [--text]` | mostra o QR code de novo (`--text` imprime em texto no terminal) |
| `/ping phone reset` | canal secreto novo (use se o antigo vazou) |
| `/ping phone private on\|off` | esconde o nome do projeto no celular |
| `/ping phone details on\|off` | manda também o começo da resposta para o celular |
| `/ping phone server <url>` | usa seu próprio servidor ntfy em vez do ntfy.sh |
| `/ping webhook <url>` / `webhook test` / `webhook off` | Slack, Teams, Discord ou qualquer URL que aceite JSON |
| `/ping webhook details on\|off` | manda também o começo da resposta para o webhook |

**Visual e som**

| Comando | O que faz |
|---|---|
| `/ping <tipo> sound <nome\|arquivo\|padrao\|nenhum>` | som de um tipo: um som do sistema, um arquivo seu, o padrão ou nenhum |
| `/ping sounds` | lista e toca os sons |
| `/ping detail full\|short\|private` | o que o aviso mostra ([detalhes](#privacidade)) |
| `/ping voice on\|off` | uma voz curta diz "projeto terminou" (desligada por padrão) |
| `/ping voice list` / `voice test` / `voice auto` / `voice <nome>` | vê as vozes do seu computador / ouve uma / deixa o Ping escolher / escolhe uma |
| `/ping tray on\|off` | Windows e Linux: o pato na bandeja. O selo conta os avisos esperando por você; clique para vê-los e abrir a sessão (no Linux, o clique esquerdo abre a sessão que espera há mais tempo); botão direito para silenciar por 1 hora ou sair |
| `/ping tray hotkey <teclas>` | Windows: o atalho para a sessão que espera há mais tempo (padrão `Ctrl+Alt+P`). Use Ctrl, Alt, Shift ou Win mais uma letra, número ou F1-F12, ex.: `Ctrl+Shift+F9` |
| `/ping lang pt-br\|en\|es\|auto` | idioma (auto = o idioma do sistema) |
| `/ping reset` | volta ao padrão (celular, webhook e regras também) |

## Regras e modos

Escreva o que você quer depois do `/ping`, em português, inglês ou espanhol. O Claude transforma em regra, modo ou horário silencioso, aplica e mostra o que mudou:

```
/ping se o deploy falhar me manda no celular
/ping fim de semana só erro
/ping cria um modo reunião: só permissão, sem som
/ping sem avisos das 12:00 às 13:00 em dias úteis
```

`/ping rules` e `/ping mode list` mostram o que você tem. Um modo é um conjunto de ajustes com nome que você liga e desliga (`/ping mode reuniao`, `/ping mode off`).

## Configurar o celular

O celular usa o [ntfy](https://ntfy.sh), um app gratuito de notificações.

1. Instale o app **ntfy** no celular (Android ou iPhone).
2. Rode `/ping phone`. O Ping cria um canal secreto e abre uma imagem de QR code no computador.
3. Aponte a **câmera** do celular para o QR code. No Android, o app ntfy abre já inscrito no seu canal.
4. Se não abrir (por exemplo no iPhone): abra o ntfy, toque em **+** e digite o tópico que o `/ping phone` mostrou.
5. O Ping manda um aviso de teste. Chegou? Pronto.

Observações:
- Sem tela para mostrar a imagem (SSH, WSL sem `wslview`, Linux sem área de trabalho), o Ping mostra o caminho da imagem e o tópico. `/ping phone show --text` imprime o QR code em texto.
- O celular não recebe todos os avisos. Ele recebe quando você está longe do PC, quando um aviso fica 15 minutos sem resposta ou quando uma regra manda.
- Quem souber o tópico consegue ler seus avisos. Não compartilhe. `/ping phone reset` cria um novo.

## Privacidade

Nada sai do seu computador se você não ligar o celular ou o webhook. Não há conta nem telemetria.

Quando ligados, o celular e o webhook recebem só o tipo do aviso, o nome do projeto e a hora. Eles recebem o começo da resposta só se você ligar `/ping phone details on` ou `/ping webhook details on`. A imagem do QR é um arquivo local e é apagada por `/ping phone off` e `/ping phone reset`.

O `/ping detail` escolhe quanto o aviso mostra:

| Nível | Na sua tela | Celular e webhook |
|---|---|---|
| `full` (padrão) | o começo da resposta do Claude | tipo, projeto, hora |
| `short` | sem o texto da resposta | tipo, projeto, hora |
| `private` | nenhum conteúdo: sem texto da resposta, motivo do erro nem nome do subagente | tipo e hora, com "uma sessão" no lugar do nome do projeto |

Celular e webhook só podem ser configurados na sua configuração pessoal, nunca pela pasta de um projeto.

## Sistemas

O Ping roda no Windows, macOS e Linux. Foi testado na mão no Windows 11. O Linux é testado numa sessão de desktop de verdade dentro do Docker (painel Xfce, dunst) a cada mudança. O macOS é verificado em Macs de verdade no GitHub Actions (detecção de apresentação, comando de notificação); o aviso em si e o clique nele ainda não foram testados na mão num Mac.

| Recurso | Windows | macOS | Linux |
|---|---|---|---|
| Avisos, sons, voz, lembretes, regras, celular, webhook | sim | sim | sim (precisa de um serviço de notificações) |
| Botões no aviso ("Abrir no...", "Lembrar") | sim | não (clicar no aviso abre a sessão se o `terminal-notifier` estiver instalado: `brew install terminal-notifier`; o `/ping doctor` avisa) | se o seu serviço de notificações tiver |
| Não perturbe | sim (Windows 11) | sim, pelo Foco do macOS (arquivos de som próprios e voz ainda tocam) | GNOME e KDE |
| Apresentação / tela cheia | sim | sim (Keynote, PowerPoint, Zoom, Teams, FaceTime, vídeo no navegador... via `pmset`) | sim (apps que mantêm a tela ligada, ou uma janela em tela cheia no X11; o seu próprio terminal em tela cheia não conta) |
| Pato na bandeja | sim (mais o atalho Ctrl+Alt+P) | não | sim no KDE, Xfce, Cinnamon, MATE, LXQt e waybar; o GNOME precisa da extensão AppIndicator. Sem atalho: o clique esquerdo abre a sessão que espera há mais tempo |

Mais detalhes:
- **Windows** precisa do Git Bash (o Claude Code já precisa do Git for Windows). Windows ARM roda a versão x64. O Ping tenta focar a aba exata; se não conseguir, foca a janela. Compartilhar a tela num app de reunião só é detectado em tela cheia.
- **Linux**: para detectar tela cheia no X11, instale o `xprop` (pacote `x11-utils`); é opcional.
- **Linux** no Wayland: o "Abrir no..." pode não trazer a janela para a frente.
- Sem suporte a mods não há painel nem `/ping` puro: use `/ping:ping`, que responde pelo modelo.

## Atualizar e desinstalar

O Claude Code não atualiza sozinho plugins de marketplaces da comunidade. Ligue uma vez: `/plugin` > **Marketplaces** > `claude-ping` > **Enable auto-update**. Para atualizar na mão: `/plugin marketplace update claude-ping` e abra uma sessão nova.

Para desinstalar: `/plugin uninstall ping@claude-ping` e `/plugin marketplace remove claude-ping`.

## Licença

[MIT](LICENSE). Contribuições: [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md). O que mudou em cada versão: [CHANGELOG.md](CHANGELOG.md).
