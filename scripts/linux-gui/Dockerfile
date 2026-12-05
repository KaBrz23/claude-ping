# Sessão gráfica mínima para testar o Ping no Linux de verdade: Xvfb, D-Bus de sessão, dunst (servidor de
# avisos), openbox, xfce4-panel (hospeda a bandeja StatusNotifier) e ferramentas de captura.
# O Go vem da própria imagem (GOTOOLCHAIN=auto baixa a versão do go.mod).
FROM golang:1.24-bookworm

ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update -qq && apt-get install -y -qq --no-install-recommends \
      xvfb dbus dbus-x11 dunst openbox xfce4-panel xfconf xdotool wmctrl x11-utils x11-apps xterm \
      imagemagick xdg-utils python3 python3-dbus python3-gi gir1.2-glib-2.0 \
      fonts-dejavu-core adwaita-icon-theme procps ca-certificates \
    && rm -rf /var/lib/apt/lists/*

ENV GOTOOLCHAIN=auto \
    GOFLAGS=-buildvcs=false \
    HOME=/root
WORKDIR /src
