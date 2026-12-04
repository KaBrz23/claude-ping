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
- **Sem barulho à toa**: ignora respostas curtas e a janela que você já está olhando, respeita o "Não perturbe", horários silenciosos e compartilhamento de tela.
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
3. Digite `/ping test` para ver um aviso de cada tipo.

O `/ping` responde na hora, sem passar pelo modelo. Numa versão do Claude Code sem suporte a mods, o `/ping` não aparece: use `/ping:ping` (mesmos argumentos).

**Atualizar:** `/plugin marketplace update claude-ping` e abra uma sessão nova.
**Desinstalar:** `/plugin uninstall ping@claude-ping` e `/plugin marketplace remove claude-ping`.

## Comece por aqui

| Comando | O que faz |
|---|---|
| `/ping` | abre o painel e mostra o estado |
| `/ping test` | um aviso de cada tipo |
| `/ping mute 1h` | silêncio por uma hora (`/ping unmute` desfaz) |
| `/ping doctor` | por que um aviso não apareceu |
| `/ping <qualquer frase>` | o Claude transforma em regra (veja [Regras e modos](#regras-e-modos)) |

## Comandos

**Ligar, desligar e silenciar**

| Comando | O que faz |
|---|---|
| `/ping on` / `off` | liga / desliga todos os avisos |
| `/ping mute 30m` / `unmute` | silencia por um tempo |
| `/ping once` | avisa só o próximo "terminou", mesmo em silêncio |
| `/ping only here` | só avisos do projeto em que você está agora |
| `/ping only <tipo>` / `all` | só um tipo / volta a todos |
| `/ping mute project <nome> [tempo]` / `off project <nome>` | silencia ou desliga um projeto |
| `/ping <tipo> on\|silent\|off` | por tipo: com som, sem som, desligado |

**Filtros**

| Comando | O que faz |
|---|---|
| `/ping short <segundos\|off>` | ignora respostas mais curtas que isso |
| `/ping focus on\|off` | não avisa com a janela do Claude na frente |
| `/ping dnd on\|off` | respeita o "Não perturbe" do sistema |
| `/ping presentation on\|off` | segura os avisos enquanto você compartilha a tela |
| `/ping quiet add --days weekdays --from 12:00 --to 13:00` / `quiet list` / `quiet rm <n>` | horários silenciosos |

**Lembretes**

| Comando | O que faz |
|---|---|
| `/ping snooze 15m` | tempo do botão "Lembrar" |
| `/ping escalation off` | para de insistir quando você não responde |
| `/ping escalation steps 0,5,15` | quando insistir: aviso agora, de novo em 5 min, celular em 15 min |
| `/ping remind 30m <texto>` / `reminders` / `reminders clear` | lembretes pessoais |

**Celular e webhook**

| Comando | O que faz |
|---|---|
| `/ping phone` | configura o celular: canal secreto, QR code e push de teste (instale o app ntfy antes) |
| `/ping phone test` / `off` | push de teste / desliga o celular |
| `/ping phone reset` | canal secreto novo (use se o antigo vazou) |
| `/ping phone private on` | avisos no celular sem o nome do projeto |
| `/ping phone details on` | o celular recebe também o trecho da resposta |
| `/ping phone server <url>` | usa teu próprio servidor ntfy em vez do ntfy.sh |
| `/ping webhook <url>` / `webhook test\|off` | Slack, Teams ou Discord |

**Visual e som**

| Comando | O que faz |
|---|---|
| `/ping <tipo> sound <nome\|arquivo\|default\|none>` / `sounds` | som por tipo / toca todos os sons |
| `/ping voice on\|off` | voz curta ("projeto terminou"), desligada por padrão |
| `/ping privacy on\|off` | esconde o trecho da resposta em todo lugar |
| `/ping tray` / `tray off` | pato na bandeja e atalho (Windows) |
| `/ping lang pt-br\|en\|es` | idioma |
| `/ping reset` | volta ao padrão (celular e regras também) |

Tipos: `terminou`, `permissao`, `esperando`, `erro` (ligados por padrão), `subagente`, `tarefa`, `negada`, `conector`, `compactando` (desligados por padrão).

## Regras e modos

O que não for forma curta vai para o Claude, que transforma em regra, modo com nome ou horário silencioso e mostra o que mudou:

```
/ping se o deploy falhar me manda no celular
/ping fim de semana só erro
/ping cria um modo reunião: só permissão, sem som
/ping sem avisos das 12:00 às 13:00 em dias úteis
```

Depois: `/ping rules` lista as regras, `/ping rule rm <id>` apaga uma, `/ping mode reunião` liga um modo, `/ping mode off` desliga, `/ping mode list` mostra todos.

Quem souber o canal do teu celular consegue ler teus avisos: não compartilhe, e use `/ping phone reset` se vazar. Celular e webhook só podem ser configurados na tua configuração pessoal, nunca por um projeto.

## Limitações

- **Windows**: precisa do Git Bash (o Claude Code já exige o Git for Windows). Windows ARM roda a versão amd64 por emulação. Focar a aba exata é melhor esforço; senão, foca a janela. A detecção de compartilhamento de tela pode não pegar alguns apps.
- **macOS**: sem botões no aviso, sem detecção de "Não perturbe" e de apresentação. Ainda não testado em um Mac de verdade (só compilado e testado no CI).
- **Linux**: precisa de um serviço de notificações (D-Bus). No Wayland, o "Abrir no ..." pode não trazer a janela para a frente.
- O pato na bandeja e o atalho são só no Windows.
- Sem suporte a mods não há painel nem `/ping` puro: use `/ping:ping`, que responde pelo modelo.

## Licença

[MIT](LICENSE). Contribuições: [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md). Versões: [CHANGELOG.md](CHANGELOG.md).
