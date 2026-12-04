//go:build windows

package sys

import (
	"os"
	"runtime"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

const GOOS = "windows"

// Notify mostra o toast. Som de arquivo próprio é tocado por PlaySoundFile (depois do Show).
func Notify(t Toast) error {
	return ShowToast(t, IsFilePath(t.Sound))
}

// PlaySoundFile toca o som de arquivo do aviso, se for esse o caso.
func PlaySoundFile(t Toast) {
	if t.Sound != "" && !t.Silent && IsFilePath(t.Sound) {
		PlayFile(t.Sound)
	}
}

func Remove(tag, group string) { _ = RemoveToast(tag, group) }

func RemoveAllGroup(group string) { _ = RemoveGroup(group) }

// Speak fala um texto curto com o SAPI (voz padrão do Windows).
func Speak(text string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err != nil {
		// já inicializada nesta thread é aceitável
		_ = err
	}
	defer ole.CoUninitialize()
	u, err := oleutil.CreateObject("SAPI.SpVoice")
	if err != nil {
		return
	}
	defer u.Release()
	d, err := u.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return
	}
	defer d.Release()
	_, _ = oleutil.CallMethod(d, "Speak", text)
}

// SleepMs auxiliar usado nos testes de latência.
func SleepMs(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

// TerminalBell escreve um OSC 9 (aviso do terminal) no console, se houver um anexado.
func TerminalBell(msg string) {
	f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString("\x1b]9;" + msg + "\x07")
}
