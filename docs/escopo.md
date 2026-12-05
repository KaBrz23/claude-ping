# claude-ping: escopo aprovado (2026-12-03)

Plugin público (MIT) de avisos para o Claude Code. Repositório: `KaBrz23/claude-ping`.
Comando único: `/ping` (sem apelidos). Mascote: **Ping, o pato de borracha** (pixel art, contorno escuro).
Projeto da comunidade, não oficial da Anthropic (deixar claro no README). Sem logo/marcas da Anthropic.

Foco: **avisar, lembrar, regras de aviso, sons e silenciar**. Não é assistente: não resume, não responde
perguntas sobre o histórico, não age no Claude.

## 1. Avisos
- 9 tipos: terminou, permissão, esperando, erro (ligados com som) · subagente, tarefa, negada, conector,
  compactando (desligados).
- Conteúdo: projeto, branch do git, duração, trecho da última resposta (some no detail private).
- Mascote numa pose/cor por tipo. Permissão e erro ficam na tela até serem vistos.
- Botão "Abrir no <app>": VS Code, Cursor, Windows Terminal, Git Bash, PowerShell, cmd, JetBrains...
  Foca a aba exata quando der (Windows Terminal por título da aba; VS Code pela janela do projeto);
  senão, a janela.

## 2. Silenciar e filtrar
- `on` / `off` / `mute <tempo>` / `unmute`.
- `once` (só o próximo "terminou" desta sessão), `only here`, `only <agente|tarefa>`, `all`.
- Por projeto: `mute project <nome> [tempo]`, `off project <nome>`, `mute this`.
- Por tipo: `<tipo> on|silent|off`.
- Filtros: resposta curta (segundos), janela em foco, "Não perturbe" do sistema, horário silencioso,
  **modo apresentação automático** (hoje: tela cheia e modo apresentação do Windows: guarda e não mostra;
  detectar compartilhamento de tela em Teams/Zoom/Meet/Slack/Discord ainda não existe, precisa de teste ao vivo).
- Menos ruído: espera curta antes de "esperando"/"permissão" e cancela se você respondeu; não dispara
  "esperando" com subagente rodando; agrupa rajadas; aviso some da central quando você volta à sessão.

## 3. Lembretes
- Botão "Lembrar em 10 min" no aviso.
- Escada de insistência: 0 min aviso · 5 min de novo + som forte + barra piscando · 15 min celular.
- Lembrete pessoal: `/ping lembra em 30 min de revisar o PR`.
- Ausência (PC bloqueado/parado): aviso vai para o celular.

## 4. Regras e modos (linguagem natural)
- O `/ping` aceita forma curta ou frase (pt/en/es). O Claude converte em comandos/regras e mostra o que
  mudou; pergunta quando é ambíguo.
- Regras: condição (projeto, tipo, palavra na resposta, duração) → ação (canal, som, prioridade,
  silenciar). Ex.: "se o deploy falhar, me manda no celular". `/ping rules` lista; apagar por frase.
- Modos com nome: "cria um modo deploy: só erro e permissão, som alto, celular"; `/ping modo deploy`.
- Agenda falada: "silencia todo dia das 12h às 13h", "fim de semana só erro".
- O Claude só escreve a regra num arquivo; o núcleo aplica (sem custo de tempo no aviso).

## 5. Sons e voz
- Som por tipo (do sistema ou arquivo próprio). `/ping sounds` toca cada som com o nome.
- Voz curta ("ddce terminou"), **desligada por padrão** (`/ping voice on`). Não lê o trecho.

## 6. Canais
- Tela (toast nativo), bandeja (pato com contador, anima quando há espera; clique lista as sessões),
  atalho global para a sessão que espera há mais tempo, terminal (OSC 9, para SSH).
- **Celular (ntfy)**: `/ping phone` cria canal secreto aleatório (20+ caracteres), abre numa janela de imagem (PNG local `phone-qr.png`, 0600, apagado em `phone off`/`reset`; o QR em texto só sai em terminal de verdade) um QR com link `ntfy://` (a câmera abre o app ntfy já inscrito no Android; no iPhone e onde não abrir, digitar o tópico no app),
  manda push de teste. Padrão: só tipo + projeto + hora, sem trecho; só envia em ausência, escada ou
  regra. `phone private` (sem projeto), `phone details on`, `phone reset`, `phone server <url>`
  (servidor próprio), `phone off`. HTTPS, limite 3 s, falha em silêncio.
- **Webhook** (Slack/Teams/Discord) com as mesmas travas.
- Travas de tudo que sai da máquina: só na configuração pessoal (nunca de projeto), sem trecho por
  padrão, segredo mascarado no `/ping` e no `doctor`.

## 7. Base
- Núcleo único em Go, aviso em < 0,2 s (protótipo em scripts: ~16 s). Windows, Mac, Linux; CI nos 3.
- Falha em silêncio (nunca atrapalha o Claude). Estado mínimo: só o pendente (lembretes, escada, lidos).
- `/ping test` (um de cada tipo), `/ping doctor` (o que falta + por que um aviso não apareceu).
- Idiomas pt / en / es. Detalhe private.

## Fora do escopo
Resumo do que foi feito (`resume`), perguntas sobre o histórico, responder pelo aviso, resumo do fim do
dia, voz lendo trecho, histórico longo, apelidos de comando, suporte a outros agentes (talvez v2).

## Fases
1. Núcleo Go no Windows + `/ping` básico + filtros de ruído + teste real em 5 hosts.
2. Mac e Linux + CI nos 3 sistemas.
3. Conteúdo rico, lembretes, celular, webhook, voz, agenda, regras e modos, modo apresentação.
4. Bandeja + atalho + foco na aba.
5. Mascote final, README (en/pt/es) com GIF, publicação. Lançamento só com tudo pronto.
