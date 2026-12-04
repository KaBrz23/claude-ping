# Decisões de projeto

## Nome do remetente: "Claude Code" (decisão do usuário, 2026-12-03)
- O nome de aplicativo mostrado nos avisos (AUMID `DisplayName` no Windows, nome do app no macOS/Linux,
  prefixo do título no ntfy e nos webhooks) é **"Claude Code"** por padrão, para que dê para saber de onde
  o aviso veio. Sem comando para trocar (`/ping name` e `/ping icon` removidos em 2026-12-03: só sujeira).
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

## Detecção da janela de origem (Windows)
Foto única dos processos (Toolhelp32) + EnumWindows, sobe pelos pais. Console clássico: `AttachConsole` no shell
ancestral + `GetConsoleWindow` (no Windows Terminal a janela fantasma do ConPTY tem como dona a janela do terminal,
então cada janela é exata). A corrente do mintty (Git Bash) quebra porque o mintty se desacopla; fallback por classe
de janela `mintty` e, no `UserPromptSubmit`, pela janela em primeiro plano (o usuário acabou de apertar Enter nela).
Resultado medido: VS Code, Windows Terminal (PowerShell e cmd), mintty/Git Bash, PowerShell e cmd em console clássico.

## Aba exata
Windows Terminal: melhor esforço por UI Automation (um `powershell.exe` só no clique, não no caminho do aviso, 3 s de
limite). VS Code/Cursor: link `vscode://file/<pasta>` foca a janela do projeto. Outros: janela inteira.

## Host (bandeja + agendador)
Único processo de segundo plano (instância única por mutex; no Mac/Linux, arquivo de trava). Sobe sob demanda pelo hook
quando há bandeja ligada (Windows), lembrete, aviso segurado ou escada pendente; sai sozinho (90 s sem nada a fazer;
com bandeja, após `idleExitHours`). Estado = arquivos pequenos por sessão (`state/<sid>.json`), sem banco.

## Não Perturbe e apresentação no Windows
- Não Perturbe (Assistente de foco) é lido do WNF `WNF_SHEL_QUIETHOURS_ACTIVE_PROFILE_CHANGED` (`0x0D83063EA3BF1C75`, via
  `NtQueryWnfStateData`): 0 desligado, 1 só prioridade, 2 só alarmes (1 e 2 contam como ligado). O `/ping doctor` mostra o nível.
  O valor 6 do `SHQueryUserNotificationState` (`QUNS_QUIET_TIME`) NÃO é o Não Perturbe: é a primeira hora depois de instalar o
  Windows, e não é mais usado.
- `presentation` usa o `SHQueryUserNotificationState` (2 tela cheia, 3 D3D em tela cheia, 4 modo apresentação). Compartilhar a tela
  num app de reunião sem tela cheia NÃO é detectado; fica para quando der para testar ao vivo.

## Launcher `bin/claude-ping`
Script bash versionado que escolhe o binário do sistema; é o que o `/ping:ping` (commands/ping.md) usa. Os hooks e o mod chamam
os binários direto.

## Não verificado
macOS e Linux com tela real; clique nos botões do aviso do macOS (não existe botão lá); tray visual (ícone, menu,
atalho) só confirmado por chamadas bem-sucedidas; Teams/Slack/Discord reais; ntfy real (só servidor local de teste);
Não Perturbe do Windows com ele ligado (a leitura devolve "desligado" com ele desligado; falta ver mudar ao ligar);
compartilhamento de tela.
