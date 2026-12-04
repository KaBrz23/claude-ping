<p align="center">
  <img src="docs/img/hero.png" alt="Ping, o pato de borracha" width="720">
</p>

# Ping: avisos para o Claude Code

[English](README.md) | **Português (BR)** | [Español](README.es.md)

> **Projeto da comunidade. Sem vínculo, aprovação ou patrocínio da Anthropic. "Claude" e "Claude Code" são marcas da Anthropic; o mascote Ping, o pato de borracha, é arte original e nenhum logo da Anthropic é usado.**

<p align="center">
  <img src="docs/img/ping-anim.gif" alt="Ping, o pato, na bandeja" width="360">
</p>

O Ping avisa quando o Claude Code precisa de você, para você poder olhar para outro lado enquanto ele trabalha. Mostra um aviso nativo quando a sessão termina, pede permissão, espera uma resposta ou dá erro. Também lembra, insiste, manda o aviso para o celular quando você se afasta e segue regras escritas em linguagem natural.

É um plugin com um único binário nativo (Go). Ele só avisa, lembra e silencia. Não é um assistente (veja [Fora do escopo](#fora-do-escopo)).

## Instalação

Você precisa do Claude Code (terminal, VS Code, JetBrains ou app desktop). No Windows, o Claude Code já exige o Git for Windows, e o Ping usa o mesmo Git Bash.

1. No Claude Code, adicione o marketplace e instale o plugin:

   ```
   /plugin marketplace add KaBrz23/claude-ping
   /plugin install ping@claude-ping
   ```

   Quando perguntar, escolha o escopo **user**, para o Ping valer em todos os projetos.
2. Abra uma sessão nova do Claude Code (ou recarregue a janela no VS Code) para os hooks carregarem.
3. Rode `/ping:ping test`: deve aparecer um aviso de cada tipo. Se algo não aparecer, rode `/ping:ping doctor`.

O Claude Code coloca o nome do plugin na frente dos comandos de plugin, então o comando é `/ping:ping`. No resto deste README, `/ping <algo>` quer dizer `/ping:ping <algo>`.

O repositório e o marketplace se chamam `claude-ping`, mas o plugin se chama `ping`, porque o validador de plugins reserva nomes que começam com `claude-`. Os programas compilados vêm da branch `release`, que cada versão atualiza.

**Atualizar:** `/plugin marketplace update claude-ping` e abra uma sessão nova.
**Desinstalar:** `/plugin uninstall ping@claude-ping` e `/plugin marketplace remove claude-ping`.

## Tipos de aviso

| Tipo | Padrão | Quando |
|---|---|---|
| `done` (terminou) | ligado (com som) | o Claude terminou a resposta |
| `permission` (permissão) | ligado | o Claude pede permissão |
| `waiting` (esperando) | ligado | o Claude espera você responder |
| `error` (erro) | ligado | o turno terminou com erro |
| `subagent` | desligado | um subagente começou ou terminou |
| `task` (tarefa) | desligado | uma tarefa foi concluída |
| `denied` (negada) | desligado | uma permissão foi negada |
| `connector` (conector) | desligado | um conector (MCP) pergunta algo |
| `compact` (compactando) | desligado | o contexto está sendo compactado |

Os comandos aceitam os nomes em português (`terminou`, `permissao`, `esperando`, `erro`, `negada`, `conector`, `compactando`...) ou em inglês.

Cada aviso mostra projeto, branch do git, duração e o começo da última resposta (não no modo privacidade), com uma pose e uma cor do pato por tipo. Avisos de permissão e erro ficam na tela até você ver. O botão "Abrir no ..." traz o app certo de volta (VS Code, Cursor, Windows Terminal, Git Bash, PowerShell, cmd, JetBrains...) e foca a aba exata quando consegue.

## Recursos

**Silenciar e limitar**
- `/ping mute 30m`, `/ping unmute`, `/ping off`, `/ping on`.
- `/ping once`: avisa só o próximo "terminou" deste projeto, mesmo em silêncio.
- `/ping only here`, `/ping only error`, `/ping all`.
- Por projeto: `/ping mute project api 2h`, `/ping off project api`, `/ping mute this`.
- Por tipo: `/ping done silent`, `/ping subagent on`, `/ping error sound Mail`.

**Filtros**
- Resposta curta (`/ping short 30`, em segundos), janela em foco (`/ping focus on`), "Não perturbe" do sistema (`/ping dnd on`).
- Horário silencioso: `/ping quiet add --days weekdays --from 12:00 --to 13:00`.
- Modo apresentação (`/ping presentation on`): ao compartilhar a tela ou em tela cheia, os avisos são guardados e não aparecem.

**Menos ruído**
- Espera curta antes de "esperando" e "permissão", cancelada se você já respondeu.
- Sem "esperando" enquanto um subagente roda.
- Rajadas de avisos viram um só.
- O aviso some da central de notificações quando você volta à sessão.

**Lembretes**
- Botão de adiar no aviso (padrão 10 min, `/ping snooze 15m`).
- Escada de insistência: em 0 min o aviso, em 5 min de novo com som mais forte e o pato da bandeja piscando, em 15 min o celular (`/ping escalation off`, `/ping escalation steps 0,5,15`).
- Lembretes pessoais: `/ping remind 30m revisar o PR`, `/ping reminders`, `/ping reminders clear`.
- Ausência para o celular: com o PC bloqueado ou parado (`/ping away 180`), o aviso vai para o celular.

**Regras e modos em linguagem natural**

O `/ping` aceita uma forma curta ou uma frase em português, inglês ou espanhol. O Claude converte a frase em comandos, executa e mostra o que mudou (pergunta quando é ambíguo). O Claude só escreve a regra pelo binário; quem aplica é o binário, então o aviso não fica mais lento. Exemplos:

- `/ping se o deploy falhar, me manda no celular`
- `/ping silencia tudo das 12h às 13h todo dia`
- `/ping fim de semana só erro`
- `/ping cria um modo deploy: só erro e permissão, som alto, celular`, depois `/ping modo deploy`
- `/ping lembra em 30 min de revisar o PR`
- `/ping apaga a regra do deploy`

`/ping rules` lista as regras, `/ping mode list` lista os modos.

**Sons e voz**
- Um som por tipo (som do sistema ou arquivo seu): `/ping done sound Glass`; `/ping sounds` toca cada som com o nome.
- Voz curta ("projeto terminou"), **desligada por padrão**: `/ping voice on`. Diz só o projeto e o tipo, nunca a resposta.

## Canais

- **Tela**: aviso nativo do sistema.
- **Bandeja (Windows)**: um pato com contador que anima enquanto algo espera; o clique lista as sessões. O atalho global **Ctrl+Alt+P** vai para a sessão que espera há mais tempo (`/ping tray`, `/ping tray hotkey Ctrl+Alt+P`, `/ping tray off`).
- **Terminal**: sequência OSC 9, útil por SSH. Desligado por padrão; ligue com `"terminal": true` no `config.json` pessoal.
- **Celular (ntfy)**: `/ping phone` cria um canal secreto aleatório (20+ caracteres), mostra um QR no terminal e manda um push de teste. Instale o app ntfy (Android/iOS) e escaneie o QR. Padrão de privacidade: só tipo, projeto e hora saem, sem trecho da resposta; só é enviado quando você está ausente, na escada de insistência ou por regra. Opções: `/ping phone private on` (sem o nome do projeto), `/ping phone details on` (com o trecho), `/ping phone reset` (canal novo, o antigo para de receber), `/ping phone server <url>` (servidor ntfy próprio), `/ping phone off`, `/ping phone test`, `/ping phone show`. Só HTTPS, limite de 3 s, falha em silêncio. Quem souber o tópico lê seus avisos: não compartilhe.
- **Webhook** para Slack, Teams ou Discord: `/ping webhook <url>`, `/ping webhook test`, `/ping webhook off`. Mesmas travas do celular.

## Resumo dos comandos

| Comando | O que faz |
|---|---|
| `/ping` | estado |
| `/ping help` | todas as formas curtas |
| `/ping on` / `off` | liga / desliga todos os avisos |
| `/ping mute 30m` / `unmute` | silencia o som por um tempo |
| `/ping once` | só o próximo "terminou" |
| `/ping only here` / `only <tipo>` / `all` | limita por projeto / tipo |
| `/ping mute project <nome> [tempo]` / `off project <nome>` / `mute this` | por projeto |
| `/ping <tipo> on\|silent\|off` | por tipo |
| `/ping <tipo> sound <nome\|arquivo\|default\|none>` | som por tipo |
| `/ping short <segundos\|off>` | ignora respostas curtas |
| `/ping focus on\|off` | não avisa com a janela na frente |
| `/ping dnd on\|off` | respeita o "Não perturbe" |
| `/ping presentation on\|off` | guarda avisos ao apresentar |
| `/ping quiet add\|list\|rm` | horário silencioso |
| `/ping rule add ... --text "..."` / `rules` / `rule rm <id>` | regras |
| `/ping mode add <nome> ...` / `mode <nome>` / `mode off` / `mode list` | modos com nome |
| `/ping remind 30m <texto>` / `reminders` | lembretes pessoais |
| `/ping phone ...` / `webhook ...` | celular e webhook |
| `/ping tray ...` | bandeja e atalho |
| `/ping voice on\|off`, `snippet on\|off`, `privacy on\|off` | voz, trecho, modo privacidade |
| `/ping sounds` | toca todos os sons |
| `/ping lang pt-br\|en\|es` | idioma |
| `/ping test [tipo]` | um aviso de cada tipo |
| `/ping doctor` | o que falta e por que um aviso não apareceu |
| `/ping reset` | volta ao padrão (celular e regras também) |

Tipos: `done`, `permission`, `waiting`, `error`, `subagent`, `task`, `denied`, `connector`, `compact`.

## Nome do remetente

O remetente mostrado nos avisos (o nome do app no Windows, macOS e Linux, e o prefixo do título no ntfy e nos webhooks) é **"Claude Code"** por padrão, para você saber de onde o aviso veio. O pato continua sendo o ícone de cada aviso e da bandeja.

## Privacidade e segurança

- Tudo que sai da sua máquina é opt-in: celular (ntfy) e webhook. Sem nenhum dos dois configurado, o Ping não faz nenhuma conexão de rede.
- Esses destinos só podem ser definidos na sua configuração pessoal (`~/.claude/claude-ping/config.json`, ou dentro de `CLAUDE_CONFIG_DIR`), nunca na configuração de um projeto (o `.claude/claude-ping.json` de um repositório só muda filtros, tipos e regras locais, nunca destinos ou canais, e não pode apontar um som para um caminho de arquivo).
- Por padrão o celular e o webhook recebem só tipo, projeto e hora. O trecho da resposta exige `details on`, e `phone private on` tira o nome do projeto. O modo privacidade tira o trecho em todo lugar.
- Segredos (o tópico do ntfy e as URLs de webhook) aparecem mascarados no `/ping` e no `/ping doctor`.
- Só HTTPS, limite de 3 s, falha em silêncio.
- Sem telemetria, sem análise de uso, sem contas.
- O único estado guardado é o que está pendente (lembretes, escada, avisos lidos) mais um pequeno log local.

## Plataformas e limitações

- **Windows**: o Claude Code executa os hooks pelo **Git Bash**, então ele precisa estar instalado. Windows ARM roda o build amd64 por emulação. O foco na aba exata é "melhor esforço" (Windows Terminal via UI Automation); senão foca a janela. A detecção de apresentação e compartilhamento de tela usa o estado de notificação do usuário do Windows, então pode não pegar alguns apps.
- **macOS**: binário universal. Sem botões de ação, sem detecção de "Não perturbe" e sem detecção de apresentação. O autor não rodou em hardware Mac real na data do lançamento (só compila e é testado no CI).
- **Linux**: x86_64 e aarch64. Precisa de um daemon de notificações com D-Bus. No Wayland um programa não consegue focar outras janelas, então o "Abrir no ..." pode não trazer a janela para a frente.
- A bandeja com o pato e o atalho global são só do Windows nesta versão.

## Desempenho

Medido na máquina Windows 11 do autor, do início do hook até o aviso aparecer: cerca de **100 ms**, contra cerca de 16 s do protótipo anterior em bash + PowerShell. Só criar um processo custa cerca de 55 ms nessa máquina, e o Git Bash leva cerca de 140 ms para subir (fora do controle do Ping, e os hooks são assíncronos, então o Claude não espera). É uma máquina só, não uma bateria de benchmarks: os seus números vão variar.

## Fora do escopo

O Ping não vai: resumir ou retomar o que o Claude fez, responder perguntas sobre o histórico, deixar você responder permissões pelo aviso, nem criar apelidos de comando. Outros agentes além do Claude Code podem vir depois.

## Solução de problemas

- `/ping doctor`: mostra o que falta e por que um aviso não apareceu (silenciado, resposta curta, janela em foco, horário silencioso, modo apresentação...).
- `/ping test`: mostra um aviso de cada tipo.
- Windows: confira se o Git for Windows (Git Bash) está instalado.
- Linux: confira se há um daemon de notificações rodando.

## Contribuindo

Veja [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md) (em inglês). As versões estão em [CHANGELOG.md](CHANGELOG.md).

## Licença

[MIT](LICENSE), Copyright (c) 2026 Kauê Braz (KaBrz23).
