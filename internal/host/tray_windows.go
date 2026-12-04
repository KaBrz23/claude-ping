//go:build windows

package host

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/KaBrz23/claude-ping/internal/app"
	"github.com/KaBrz23/claude-ping/internal/core"
	"github.com/KaBrz23/claude-ping/internal/tray"
)

var (
	trUser32  = windows.NewLazySystemDLL("user32.dll")
	trGdi32   = windows.NewLazySystemDLL("gdi32.dll")
	trShell32 = windows.NewLazySystemDLL("shell32.dll")

	pRegisterClassEx   = trUser32.NewProc("RegisterClassExW")
	pCreateWindowEx    = trUser32.NewProc("CreateWindowExW")
	pDefWindowProc     = trUser32.NewProc("DefWindowProcW")
	pDestroyWindow     = trUser32.NewProc("DestroyWindow")
	pGetMessage        = trUser32.NewProc("GetMessageW")
	pTranslateMessage  = trUser32.NewProc("TranslateMessage")
	pDispatchMessage   = trUser32.NewProc("DispatchMessageW")
	pPostMessage       = trUser32.NewProc("PostMessageW")
	pPostQuitMessage   = trUser32.NewProc("PostQuitMessage")
	pRegisterWinMsg    = trUser32.NewProc("RegisterWindowMessageW")
	pSetTimer          = trUser32.NewProc("SetTimer")
	pKillTimer         = trUser32.NewProc("KillTimer")
	pRegisterHotKey    = trUser32.NewProc("RegisterHotKey")
	pUnregisterHotKey  = trUser32.NewProc("UnregisterHotKey")
	pCreatePopupMenu   = trUser32.NewProc("CreatePopupMenu")
	pAppendMenu        = trUser32.NewProc("AppendMenuW")
	pTrackPopupMenu    = trUser32.NewProc("TrackPopupMenu")
	pDestroyMenu       = trUser32.NewProc("DestroyMenu")
	pGetCursorPos      = trUser32.NewProc("GetCursorPos")
	pSetForegroundWin  = trUser32.NewProc("SetForegroundWindow")
	pCreateIconIndirec = trUser32.NewProc("CreateIconIndirect")
	pDestroyIcon       = trUser32.NewProc("DestroyIcon")
	pGetSystemMetrics  = trUser32.NewProc("GetSystemMetrics")
	pCreateBitmap      = trGdi32.NewProc("CreateBitmap")
	pDeleteObject      = trGdi32.NewProc("DeleteObject")
	pShellNotifyIcon   = trShell32.NewProc("Shell_NotifyIconW")
	pGetModuleHandle   = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW")
)

const (
	wmDestroy    = 0x0002
	wmTimer      = 0x0113
	wmHotkey     = 0x0312
	wmLButtonUp  = 0x0202
	wmRButtonUp  = 0x0205
	wmTrayNotify = 0x8001 // WM_APP+1: callback do ícone
	wmSetCount   = 0x8002 // WM_APP+2: SetCount vindo de outra thread
	wmQuitTray   = 0x8003 // WM_APP+3

	nimAdd    = 0
	nimModify = 1
	nimDelete = 2
	nifMsg    = 1
	nifIcon   = 2
	nifTip    = 4

	tpmRightButton = 0x2
	tpmBottomAlign = 0x20
	tpmReturnCmd   = 0x100
	tpmNoNotify    = 0x80

	mfString    = 0x0
	mfGrayed    = 0x1
	mfDisabled  = 0x2
	mfSeparator = 0x800

	idMute = 2
	idQuit = 3
	idItem = 1000

	timerAnim = 1
	animEvery = 250 // ms, 4 quadros/s
)

type notifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     uintptr
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	WndProc       uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	MenuName      *uint16
	ClassName     *uint16
	HIconSm       uintptr
}

type point struct{ X, Y int32 }

type winMsg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type iconInfo struct {
	FIcon    uint32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

// winTray implementa Tray. Tudo que mexe em janela roda na thread dedicada (run).
type winTray struct {
	cfg  core.Config
	lang string
	done chan struct{}
	once sync.Once

	hwnd        uintptr
	taskbarMsg  uint32
	count       int32 // escrito por SetCount, lido na thread da janela
	curCount    int
	frame       int
	timerOn     bool
	added       bool
	iconSize    int
	icons       map[string]uintptr
	hotkeyOK    bool
	hotkeyMods  uint32
	hotkeyVK    uint32
	pendingHWND atomic.Uintptr
}

var theTray *winTray // só há uma bandeja por processo (o wndproc é global)

func (t *winTray) SetCount(n int) {
	atomic.StoreInt32(&t.count, int32(n))
	if h := t.pendingHWND.Load(); h != 0 {
		pPostMessage.Call(h, wmSetCount, 0, 0)
	}
}

func (t *winTray) Done() <-chan struct{} { return t.done }

func trayDebug(format string, a ...any) {
	if os.Getenv("CLAUDE_PING_DEBUG") != "1" {
		return
	}
	f, err := os.OpenFile(filepath.Join(core.Dir(), "tray-debug.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s "+format+"\n", append([]any{time.Now().Format("15:04:05.000")}, a...)...)
}

// startTray sobe a thread da bandeja e espera o ícone (no máx. 3 s). Devolve nil se falhar.
func startTray(cfg *core.Config) Tray {
	defer func() { _ = recover() }()
	t := &winTray{cfg: *cfg, lang: core.ResolveLang(cfg.Lang), done: make(chan struct{}), icons: map[string]uintptr{}}
	ready := make(chan bool, 1)
	theTray = t
	go t.run(ready)
	select {
	case ok := <-ready:
		if !ok {
			return nil
		}
		return t
	case <-time.After(3 * time.Second):
		trayDebug("timeout subindo a bandeja")
		return nil
	}
}

func (t *winTray) run(ready chan<- bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer t.once.Do(func() { close(t.done) })
	defer func() {
		if r := recover(); r != nil {
			trayDebug("pânico: %v", r)
			select {
			case ready <- false:
			default:
			}
		}
	}()

	hinst, _, _ := pGetModuleHandle.Call(0)
	cls, _ := windows.UTF16PtrFromString("ClaudePingTray")
	wc := wndClassEx{WndProc: syscall.NewCallback(trayWndProc), HInstance: hinst, ClassName: cls}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	// janela de topo escondida (message-only não recebe o broadcast TaskbarCreated)
	hwnd, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(cls)), 0x80000000, 0, 0, 0, 0, 0, 0, hinst, 0)
	if hwnd == 0 {
		trayDebug("CreateWindowEx falhou")
		ready <- false
		return
	}
	t.hwnd = hwnd
	t.pendingHWND.Store(hwnd)
	tb, _ := windows.UTF16PtrFromString("TaskbarCreated")
	m, _, _ := pRegisterWinMsg.Call(uintptr(unsafe.Pointer(tb)))
	t.taskbarMsg = uint32(m)
	sz, _, _ := pGetSystemMetrics.Call(49) // SM_CXSMICON
	t.iconSize = int(sz)
	if t.iconSize < 16 {
		t.iconSize = 16
	}
	t.curCount = int(atomic.LoadInt32(&t.count))
	t.addIcon()
	if mods, vk, ok := parseHotkey(t.cfg.Tray.Hotkey); ok {
		r, _, _ := pRegisterHotKey.Call(hwnd, 1, uintptr(mods), uintptr(vk))
		t.hotkeyOK = r != 0
		t.hotkeyMods, t.hotkeyVK = mods, vk
		trayDebug("hotkey %q registrado=%v", t.cfg.Tray.Hotkey, t.hotkeyOK)
	}
	trayDebug("bandeja criada hwnd=%#x icone_adicionado=%v tamanho=%d", hwnd, t.added, t.iconSize)
	ready <- true

	var msg winMsg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
	for _, h := range t.icons {
		pDestroyIcon.Call(h)
	}
	trayDebug("bandeja encerrada")
}

func trayWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	t := theTray
	if t == nil {
		r, _, _ := pDefWindowProc.Call(hwnd, msg, wparam, lparam)
		return r
	}
	defer func() {
		if r := recover(); r != nil {
			trayDebug("pânico no wndproc: %v", r)
		}
	}()
	switch uint32(msg) {
	case wmSetCount:
		t.refresh()
		return 0
	case wmTimer:
		if wparam == timerAnim {
			t.frame = (t.frame + 1) % tray.Frames
			t.modify()
		}
		return 0
	case wmTrayNotify:
		switch uint32(lparam & 0xFFFF) {
		case wmLButtonUp:
			t.showMenu(false)
		case wmRButtonUp:
			t.showMenu(true)
		}
		return 0
	case wmHotkey:
		go app.FocusLongest()
		return 0
	case wmQuitTray:
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		if t.hotkeyOK {
			pUnregisterHotKey.Call(hwnd, 1)
		}
		if t.timerOn {
			pKillTimer.Call(hwnd, timerAnim)
		}
		t.notify(nimDelete, 0, "")
		pPostQuitMessage.Call(0)
		return 0
	}
	if t.taskbarMsg != 0 && uint32(msg) == t.taskbarMsg {
		// o explorer reiniciou: o ícone sumiu, adiciona de novo
		t.added = false
		t.addIcon()
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wparam, lparam)
	return r
}

// refresh aplica o contador novo: liga/desliga a animação e troca ícone e dica.
func (t *winTray) refresh() {
	n := int(atomic.LoadInt32(&t.count))
	if n == t.curCount {
		return
	}
	t.curCount = n
	if n > 0 && !t.timerOn {
		pSetTimer.Call(t.hwnd, timerAnim, animEvery, 0)
		t.timerOn = true
	} else if n == 0 && t.timerOn {
		pKillTimer.Call(t.hwnd, timerAnim)
		t.timerOn = false
		t.frame = 0
	}
	t.modify()
}

func (t *winTray) currentIcon() uintptr {
	if t.curCount <= 0 {
		return t.icon("idle", tray.Idle(), "")
	}
	txt := tray.BadgeText(t.curCount)
	return t.icon(fmt.Sprintf("a%d-%s", t.frame, txt), tray.Attn(t.frame), txt)
}

// icon devolve (e guarda) o HICON do .ico com o selo desenhado por cima.
func (t *winTray) icon(key string, ico []byte, badge string) uintptr {
	if h, ok := t.icons[key]; ok {
		return h
	}
	img, err := tray.Decode(ico, t.iconSize)
	if err != nil {
		trayDebug("decode %s: %v", key, err)
		return 0
	}
	tray.DrawBadge(img, badge)
	w := t.iconSize
	bgra := make([]byte, len(img.Pix))
	for i := 0; i+3 < len(img.Pix); i += 4 {
		bgra[i], bgra[i+1], bgra[i+2], bgra[i+3] = img.Pix[i+2], img.Pix[i+1], img.Pix[i], img.Pix[i+3]
	}
	mask := make([]byte, ((w+15)/16*2)*w)
	color, _, _ := pCreateBitmap.Call(uintptr(w), uintptr(w), 1, 32, uintptr(unsafe.Pointer(&bgra[0])))
	mk, _, _ := pCreateBitmap.Call(uintptr(w), uintptr(w), 1, 1, uintptr(unsafe.Pointer(&mask[0])))
	if color == 0 || mk == 0 {
		pDeleteObject.Call(color)
		pDeleteObject.Call(mk)
		return 0
	}
	ii := iconInfo{FIcon: 1, HbmMask: mk, HbmColor: color}
	h, _, _ := pCreateIconIndirec.Call(uintptr(unsafe.Pointer(&ii)))
	pDeleteObject.Call(color)
	pDeleteObject.Call(mk)
	t.icons[key] = h
	return h
}

func (t *winTray) notify(op uint32, icon uintptr, tip string) bool {
	nd := notifyIconData{HWnd: t.hwnd, UID: 1, UFlags: nifMsg | nifIcon | nifTip, UCallbackMessage: wmTrayNotify, HIcon: icon}
	nd.CbSize = uint32(unsafe.Sizeof(nd))
	if tip != "" {
		u, _ := windows.UTF16FromString(tip)
		copy(nd.SzTip[:127], u)
	}
	r, _, _ := pShellNotifyIcon.Call(uintptr(op), uintptr(unsafe.Pointer(&nd)))
	return r != 0
}

func (t *winTray) addIcon() {
	t.added = t.notify(nimAdd, t.currentIcon(), tipText(t.lang, t.curCount))
}

func (t *winTray) modify() {
	if !t.added {
		t.addIcon()
		return
	}
	t.notify(nimModify, t.currentIcon(), tipText(t.lang, t.curCount))
}

// showMenu mostra a lista de sessões esperando; no botão direito, também silenciar e sair.
func (t *winTray) showMenu(full bool) {
	cfg := core.LoadConfig()
	lang := core.ResolveLang(cfg.Lang)
	now := time.Now()
	items := app.WaitingItems()
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	add := func(flags uint32, id uintptr, text string) {
		var p *uint16
		if text != "" {
			p, _ = windows.UTF16PtrFromString(text)
		}
		pAppendMenu.Call(menu, uintptr(flags), id, uintptr(unsafe.Pointer(p)))
	}
	if len(items) == 0 {
		add(mfString|mfGrayed|mfDisabled, 0, menuText(core.T(lang, "tray.empty"), 80))
	}
	for i, it := range items {
		add(mfString, uintptr(idItem+i), waitLabel(lang, it, now))
	}
	muted := cfg.MutedAt(now)
	if full {
		add(mfSeparator, 0, "")
		if muted {
			add(mfString, idMute, menuText(core.T(lang, "tray.unmute"), 80))
		} else {
			add(mfString, idMute, menuText(core.T(lang, "tray.mute1h"), 80))
		}
		add(mfString, idQuit, menuText(core.T(lang, "tray.quit"), 80))
	}
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWin.Call(t.hwnd) // sem isso o menu não fecha ao clicar fora
	r, _, _ := pTrackPopupMenu.Call(menu, tpmRightButton|tpmBottomAlign|tpmReturnCmd|tpmNoNotify, uintptr(pt.X), uintptr(pt.Y), 0, t.hwnd, 0)
	pPostMessage.Call(t.hwnd, 0, 0, 0) // WM_NULL
	id := int(r)
	switch {
	case id >= idItem && id < idItem+len(items):
		sid := items[id-idItem].Session.SID
		go app.FocusSession(sid)
	case id == idMute:
		c := core.LoadConfig()
		if c.MutedAt(time.Now()) {
			c.MuteUntil = ""
		} else {
			c.MuteUntil = core.FmtTime(time.Now().Add(time.Hour))
		}
		_ = c.Save()
	case id == idQuit:
		pPostMessage.Call(t.hwnd, wmQuitTray, 0, 0)
	}
}
