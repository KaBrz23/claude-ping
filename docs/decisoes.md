# Decisões de projeto

## Nome do remetente: "Claude Code" (decisão do usuário, 2026-12-03)
- O nome de aplicativo mostrado nos avisos (AUMID `DisplayName` no Windows, nome do app no macOS/Linux,
  prefixo do título no ntfy e nos webhooks) é **"Claude Code"** por padrão, para que dê para saber de onde
  o aviso veio. Configurável com `/ping name <texto>` (`/ping name reset` volta ao padrão).
- O pato Ping continua sendo o ícone/logo por tipo de aviso e na bandeja.
- O README declara que é um projeto da comunidade, sem vínculo com a Anthropic, e não usa logos/marcas dela.

## Nome do plugin: `ping` (o validador reserva `claude-*`)
`claude plugin validate` recusa nomes de plugin que começam com `claude-` (parecem da Anthropic). O repositório e o
marketplace continuam `claude-ping`, mas o plugin se chama `ping`: instalar com
`/plugin marketplace add KaBrz23/claude-ping` e `/plugin install ping@claude-ping`.

## Hooks sem processo extra
O comando do hook é um `case "$OSTYPE"` com builtins do bash + `exec` do binário certo (sem fork, sem script
intermediário). Bash do Git no Windows custa ~140 ms para subir (fora do nosso controle); o piso de criação de
processo nesta máquina é ~55 ms até para um programa Go vazio.

## Binários
`bin/claude-ping-windows.exe` (console) e `-gui.exe` (sem janela: protocolo `claude-ping:`, host/bandeja);
`claude-ping-darwin` (universal), `claude-ping-linux-{x86_64,aarch64}`. Windows ARM roda o amd64 por emulação.
Os binários não ficam no git de desenvolvimento: o workflow de release os compila e os commita na tag.

## "once", "mute" e escopo
- `once`: o próximo "terminou" da sessão (do projeto atual) avisa mesmo em silêncio/tipo desligado/resposta curta; `/ping off` global ainda vale.
- `mute <tempo>`: some o som; o aviso continua aparecendo (silencioso). Horário silencioso: mesmo comportamento, ou `--off` para não aparecer.
- `only here`/`mute this`/`once` usam o projeto (raiz do git do cwd), porque o comando do Claude não conhece o session_id.

## Cancelamento do aviso de permissão
Espera curta (3 s) e cancela se o transcript cresceu ou outro hook limpou o pendente. Se hooks assíncronos
gravarem no transcript e causarem falso cancelamento, aumentar/ajustar `delay` (`/ping delay permission 0` desliga a espera).
