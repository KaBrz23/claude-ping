//go:build windows

package sys

import (
	"encoding/base64"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unicode/utf16"

	"golang.org/x/sys/windows/registry"
)

// Voz no Windows: 100% local. Preferência: vozes OneCore (WinRT Windows.Media.SpeechSynthesis,
// mais naturais que o SAPI de mesa); sem elas, SAPI (System.Speech). Vozes "Online" nunca entram.
// A fala roda num PowerShell desacoplado (a partida custa ~0,5 s, mas o hook não espera por ele).

// Voices lista as vozes locais instaladas (OneCore e SAPI de mesa).
func Voices() []Voice {
	var out []Voice
	for _, src := range []struct{ path, engine string }{
		{`SOFTWARE\Microsoft\Speech_OneCore\Voices\Tokens`, "onecore"},
		{`SOFTWARE\Microsoft\Speech\Voices\Tokens`, "sapi"},
	} {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, src.path, registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			continue
		}
		names, _ := k.ReadSubKeyNames(-1)
		k.Close()
		for _, n := range names {
			a, err := registry.OpenKey(registry.LOCAL_MACHINE, src.path+`\`+n+`\Attributes`, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			name, _, _ := a.GetStringValue("Name")
			lang, _, _ := a.GetStringValue("Language")
			a.Close()
			if name == "" {
				continue
			}
			if i := strings.Index(lang, ";"); i >= 0 {
				lang = lang[:i]
			}
			if src.engine == "sapi" {
				// o SAPI de mesa mostra "Microsoft Maria Desktop"; o nome do token é o que o motor aceita
				name = strings.TrimSpace(name)
			}
			out = append(out, Voice{Name: name, ID: name, Lang: lcidTag(lang), Engine: src.engine})
		}
	}
	return out
}

const speakScript = `
$ErrorActionPreference = 'Stop'
$t = $env:CP_TEXT; $vn = $env:CP_VOICE; $eng = $env:CP_ENGINE; $wav = $env:CP_WAV
$rate = [double]::Parse($env:CP_RATE, [Globalization.CultureInfo]::InvariantCulture)
function Use-OneCore {
  Add-Type -AssemblyName System.Runtime.WindowsRuntime
  [void][Windows.Media.SpeechSynthesis.SpeechSynthesizer, Windows.Media.SpeechSynthesis, ContentType=WindowsRuntime]
  $asTask = ([System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object {
    $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation` + "`" + `1' })[0]
  $s = New-Object Windows.Media.SpeechSynthesis.SpeechSynthesizer
  if ($vn) {
    $v = [Windows.Media.SpeechSynthesis.SpeechSynthesizer]::AllVoices | Where-Object { $_.DisplayName -eq $vn } | Select-Object -First 1
    if ($v) { $s.Voice = $v }
  }
  $s.Options.SpeakingRate = $rate
  $op = $s.SynthesizeTextToStreamAsync($t)
  $task = $asTask.MakeGenericMethod([Windows.Media.SpeechSynthesis.SpeechSynthesisStream]).Invoke($null, @($op))
  $task.Wait(15000) | Out-Null
  $ms = New-Object System.IO.MemoryStream
  [System.IO.WindowsRuntimeStreamExtensions]::AsStreamForRead($task.Result).CopyTo($ms)
  if ($wav) { [IO.File]::WriteAllBytes($wav, $ms.ToArray()); return }
  $ms.Position = 0
  $p = New-Object System.Media.SoundPlayer($ms)
  $p.PlaySync()
}
function Use-Sapi {
  Add-Type -AssemblyName System.Speech
  $y = New-Object System.Speech.Synthesis.SpeechSynthesizer
  if ($vn) { try { $y.SelectVoice($vn) } catch {} }
  $y.Rate = [int][Math]::Round(($rate - 1) * 10)
  if ($wav) { $y.SetOutputToWaveFile($wav) }
  $y.Speak($t)
  $y.Dispose()
}
try {
  if ($eng -eq 'sapi') { Use-Sapi } else { Use-OneCore }
} catch {
  $vn = ''
  try { Use-Sapi } catch {}
}
`

var encodedSpeakScript = func() string {
	u := utf16.Encode([]rune(speakScript))
	b := make([]byte, 0, len(u)*2)
	for _, c := range u {
		b = append(b, byte(c), byte(c>>8))
	}
	return base64.StdEncoding.EncodeToString(b)
}()

// Speak fala o texto sem bloquear: dispara o PowerShell desacoplado e volta na hora.
// O texto e a voz vão por variáveis de ambiente (nada é interpolado no script).
func Speak(text string, o SpeakOpts) {
	text = stripCtl(text)
	if text == "" {
		return
	}
	var v Voice
	if p, ok := PickVoice(Voices(), o.Lang, o.Voice); ok {
		v = p
	}
	ps := os.Getenv("SystemRoot") + `\System32\WindowsPowerShell\v1.0\powershell.exe`
	if _, err := os.Stat(ps); err != nil {
		ps = "powershell.exe"
	}
	c := exec.Command(ps, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden", "-EncodedCommand", encodedSpeakScript)
	c.Env = append(os.Environ(), "CP_TEXT="+text, "CP_VOICE="+v.ID, "CP_ENGINE="+v.Engine, "CP_RATE=1.05", "CP_WAV="+os.Getenv("CLAUDE_PING_SPEAK_WAV"))
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000200 | 0x08000000, HideWindow: true} // NEW_PROCESS_GROUP | NO_WINDOW (console app: sem DETACHED)
	if err := c.Start(); err != nil {
		return
	}
	_ = c.Process.Release()
}
