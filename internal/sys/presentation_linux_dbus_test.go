//go:build linux

package sys

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// Serviços de inibição falsos no barramento de sessão (rodam com `dbus-run-session -- go test`).

type fakeGnomeSM struct {
	inhibited bool
	gotFlags  uint32
}

func (f *fakeGnomeSM) IsInhibited(flags uint32) (bool, *dbus.Error) {
	f.gotFlags = flags
	return f.inhibited, nil
}

type fakePM struct{ has bool }

func (f *fakePM) HasInhibit() (bool, *dbus.Error) { return f.has, nil }

func sessionOrSkip(t *testing.T) *dbus.Conn {
	t.Helper()
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("sem barramento de sessão (use dbus-run-session)")
	}
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Skipf("sem barramento de sessão: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func TestPresentationDBusNoServices(t *testing.T) {
	sessionOrSkip(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if dbusInhibited(ctx) {
		t.Error("sem serviços de sessão não há apresentação")
	}
}

func TestPresentationDBusGnomeInhibitor(t *testing.T) {
	srv := sessionOrSkip(t)
	f := &fakeGnomeSM{}
	if err := srv.Export(f, "/org/gnome/SessionManager", "org.gnome.SessionManager"); err != nil {
		t.Fatal(err)
	}
	if rep, err := srv.RequestName("org.gnome.SessionManager", dbus.NameFlagDoNotQueue); err != nil || rep != dbus.RequestNameReplyPrimaryOwner {
		t.Skipf("nome já usado: %v %v", rep, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if dbusInhibited(ctx) {
		t.Error("sem inibidor não é apresentação")
	}
	f.inhibited = true
	if !dbusInhibited(ctx) {
		t.Error("IsInhibited=true deveria ser apresentação")
	}
	if f.gotFlags != 8 {
		t.Errorf("flag perguntada = %d, quero 8 (idle)", f.gotFlags)
	}
}

func TestPresentationDBusPowerManagementInhibitor(t *testing.T) {
	srv := sessionOrSkip(t)
	f := &fakePM{}
	if err := srv.Export(f, "/org/freedesktop/PowerManagement/Inhibit", "org.freedesktop.PowerManagement.Inhibit"); err != nil {
		t.Fatal(err)
	}
	if rep, err := srv.RequestName("org.freedesktop.PowerManagement", dbus.NameFlagDoNotQueue); err != nil || rep != dbus.RequestNameReplyPrimaryOwner {
		t.Skipf("nome já usado: %v %v", rep, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if dbusInhibited(ctx) {
		t.Error("HasInhibit=false não é apresentação")
	}
	f.has = true
	if !dbusInhibited(ctx) {
		t.Error("HasInhibit=true deveria ser apresentação")
	}
}

func TestPresentationDBusUserState(t *testing.T) {
	srv := sessionOrSkip(t)
	t.Setenv("DISPLAY", "") // só D-Bus; sem X11 nem xprop
	t.Setenv("WAYLAND_DISPLAY", "wayland-test")
	f := &fakePM{has: true}
	_ = srv.Export(f, "/org/freedesktop/PowerManagement/Inhibit", "org.freedesktop.PowerManagement.Inhibit")
	if rep, err := srv.RequestName("org.freedesktop.PowerManagement", dbus.NameFlagDoNotQueue); err != nil || rep != dbus.RequestNameReplyPrimaryOwner {
		t.Skipf("nome já usado: %v %v", rep, err)
	}
	start := time.Now()
	pres, _ := UserState()
	if !pres {
		t.Error("UserState deveria detectar o inibidor")
	}
	if time.Since(start) > presentationBudget+200*time.Millisecond {
		t.Errorf("demorou %v", time.Since(start))
	}
}

func TestPresentationNoDisplayIsFalse(t *testing.T) {
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	if detectPresentation() {
		t.Error("sem tela não há apresentação")
	}
}
