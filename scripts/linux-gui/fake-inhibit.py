#!/usr/bin/env python3
"""Estande de PowerManagement.Inhibit para o teste de apresentação do Ping.

KDE (powerdevil) e Xfce (xfce4-power-manager) respondem org.freedesktop.PowerManagement.Inhibit.HasInhibit()
quando algum player/navegador/apresentação segura a tela. Aqui a resposta vem da existência de um arquivo:
`touch <arquivo>` = há inibidor, `rm <arquivo>` = não há.
Uso: fake-inhibit.py <arquivo>
"""
import os
import sys

import dbus
import dbus.service
from dbus.mainloop.glib import DBusGMainLoop
from gi.repository import GLib

flag = sys.argv[1]
DBusGMainLoop(set_as_default=True)


class Inhibit(dbus.service.Object):
    @dbus.service.method("org.freedesktop.PowerManagement.Inhibit", out_signature="b")
    def HasInhibit(self):
        return os.path.exists(flag)


bus = dbus.SessionBus()
name = dbus.service.BusName("org.freedesktop.PowerManagement", bus)
Inhibit(bus, "/org/freedesktop/PowerManagement/Inhibit")
GLib.MainLoop().run()
