//go:build windows

package sys

// Toast nativo pelo WinRT via COM (go-ole), sem PowerShell. Dá para pôr Tag/Group
// (substituir o aviso anterior) e remover da Central de Ações pelo Tag.
// Os GUIDs e a ordem das tabelas virtuais vêm da documentação do Windows.UI.Notifications;
// a ideia de falar com o WinRT por COM direto é a mesma do go-toast (MIT/Unlicense).

import (
	"errors"
	"fmt"
	"hash/fnv"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
	"golang.org/x/sys/windows"
)

// AppID é o AUMID dos avisos. Muda junto com o nome do remetente porque o Windows
// guarda em cache o DisplayName de cada AUMID: trocar só o registro não muda o aviso.
var AppID = appIDFor("Claude Code")

func appIDFor(name string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	return fmt.Sprintf("ClaudePing.Notify.%08x", h.Sum32())
}

var (
	combase              = windows.NewLazySystemDLL("combase.dll")
	pWindowsCreateString = combase.NewProc("WindowsCreateString")
	pWindowsDeleteString = combase.NewProc("WindowsDeleteString")

	iidXmlDocumentIO = ole.NewGUID("{6CD0E74E-EE65-4489-9EBF-CA43E87BA637}")
	iidToastFactory  = ole.NewGUID("{04124B20-82C6-4229-B109-FD9ED4662B53}")
	iidToast2        = ole.NewGUID("{9DFB9FD1-143A-490E-90BF-B9FBA7132DE7}")
	iidToastStatics  = ole.NewGUID("{50AC103F-D235-4598-BBEF-98FE4D1A3AD4}")
	iidToastStatics2 = ole.NewGUID("{7AB93C52-0E48-4750-BA9D-1A4113981847}")
)

type hstring uintptr

func newHString(s string) (hstring, error) {
	u, err := windows.UTF16FromString(s)
	if err != nil {
		return 0, err
	}
	var h hstring
	hr, _, _ := pWindowsCreateString.Call(uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&h)))
	if hr != 0 {
		return 0, ole.NewError(hr)
	}
	return h, nil
}

func (h hstring) free() { pWindowsDeleteString.Call(uintptr(h)) }

// iunk é um ponteiro COM genérico: primeira palavra = tabela virtual.
type iunk struct{ vtbl *[64]uintptr }

func (p *iunk) call(slot int, args ...uintptr) uintptr {
	a := append([]uintptr{uintptr(unsafe.Pointer(p))}, args...)
	r, _, _ := syscall.SyscallN(p.vtbl[slot], a...)
	return r
}

func (p *iunk) release() {
	if p != nil {
		p.call(2)
	}
}

func (p *iunk) qi(iid *ole.GUID) (*iunk, error) {
	var out *iunk
	hr := p.call(0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	if hr != 0 {
		return nil, ole.NewError(hr)
	}
	return out, nil
}

func hrErr(hr uintptr, what string) error {
	if hr == 0 {
		return nil
	}
	return errors.New(what + ": " + ole.NewError(hr).Error())
}

func factory(class string, iid *ole.GUID) (*iunk, error) {
	insp, err := ole.RoGetActivationFactory(class, iid)
	if err != nil {
		return nil, err
	}
	return (*iunk)(unsafe.Pointer(insp)), nil
}

func initCOM() func() {
	runtime.LockOSThread()
	_ = ole.RoInitialize(1) // MTA
	return func() { runtime.UnlockOSThread() }
}

func newXML(xml string) (*iunk, error) {
	insp, err := ole.RoActivateInstance("Windows.Data.Xml.Dom.XmlDocument")
	if err != nil {
		return nil, err
	}
	doc := (*iunk)(unsafe.Pointer(insp))
	io, err := doc.qi(iidXmlDocumentIO)
	if err != nil {
		return nil, err
	}
	defer io.release()
	hs, err := newHString(xml)
	if err != nil {
		return nil, err
	}
	defer hs.free()
	if err := hrErr(io.call(6, uintptr(hs)), "LoadXml"); err != nil { // IXmlDocumentIO.LoadXml
		return nil, err
	}
	return doc, nil
}

type warmT struct {
	once     sync.Once
	fac      *iunk
	st       *iunk
	notifier *iunk
	err      error
}

var warm warmT

func (w *warmT) init() {
	w.once.Do(func() {
		_ = ole.RoInitialize(1) // MTA: os objetos valem em qualquer thread
		w.fac, w.err = factory("Windows.UI.Notifications.ToastNotification", iidToastFactory)
		if w.err != nil {
			return
		}
		w.st, w.err = factory("Windows.UI.Notifications.ToastNotificationManager", iidToastStatics)
		if w.err != nil {
			return
		}
		app, err := newHString(AppID)
		if err != nil {
			w.err = err
			return
		}
		defer app.free()
		w.err = hrErr(w.st.call(7, uintptr(app), uintptr(unsafe.Pointer(&w.notifier))), "CreateToastNotifierWithId")
	})
}

// Prewarm prepara o WinRT em paralelo com o resto do hook (reduz a latência do primeiro aviso).
func Prewarm() { go warm.init() }

// ShowToast mostra o aviso. Devolve quando o Windows aceitou (não espera o usuário).
func ShowToast(t Toast, soundIsFile bool) error {
	warm.init()
	if warm.err != nil {
		return warm.err
	}
	xml := ToastXML(t, soundIsFile)
	doc, err := newXML(xml)
	if err != nil {
		return err
	}
	defer doc.release()
	var toast *iunk
	if err := hrErr(warm.fac.call(6, uintptr(unsafe.Pointer(doc)), uintptr(unsafe.Pointer(&toast))), "CreateToastNotification"); err != nil {
		return err
	}
	defer toast.release()

	if t.Tag != "" || t.Group != "" {
		t2, err := toast.qi(iidToast2)
		if err == nil {
			if t.Tag != "" {
				if h, e := newHString(t.Tag); e == nil {
					t2.call(6, uintptr(h)) // put_Tag
					h.free()
				}
			}
			if t.Group != "" {
				if h, e := newHString(t.Group); e == nil {
					t2.call(8, uintptr(h)) // put_Group
					h.free()
				}
			}
			t2.release()
		}
	}
	return hrErr(warm.notifier.call(6, uintptr(unsafe.Pointer(toast))), "Show") // IToastNotifier.Show
}

func history() (*iunk, func(), error) {
	done := initCOM()
	st, err := factory("Windows.UI.Notifications.ToastNotificationManager", iidToastStatics2)
	if err != nil {
		done()
		return nil, nil, err
	}
	var h *iunk
	if err := hrErr(st.call(6, uintptr(unsafe.Pointer(&h))), "get_History"); err != nil {
		st.release()
		done()
		return nil, nil, err
	}
	st.release()
	return h, func() { h.release(); done() }, nil
}

// RemoveToast tira da tela e da Central de Ações o aviso com tag/grupo.
func RemoveToast(tag, group string) error {
	h, done, err := history()
	if err != nil {
		return err
	}
	defer done()
	t, _ := newHString(tag)
	g, _ := newHString(group)
	a, _ := newHString(AppID)
	defer t.free()
	defer g.free()
	defer a.free()
	return hrErr(h.call(8, uintptr(t), uintptr(g), uintptr(a)), "RemoveGroupedTagWithId")
}

// RemoveGroup tira todos os avisos do grupo.
func RemoveGroup(group string) error {
	h, done, err := history()
	if err != nil {
		return err
	}
	defer done()
	g, _ := newHString(group)
	a, _ := newHString(AppID)
	defer g.free()
	defer a.free()
	return hrErr(h.call(7, uintptr(g), uintptr(a)), "RemoveGroupWithId")
}
