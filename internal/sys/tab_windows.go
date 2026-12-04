//go:build windows

package sys

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
	"unicode/utf16"

	"github.com/KaBrz23/claude-ping/internal/core"
)

// tabScript acha o TabItem do Windows Terminal (UI Automation) cujo nome contém CP_TAB e, se
// não achar, CP_PROJ, e o seleciona. Os nomes vêm por variável de ambiente (sem aspas para escapar).
const tabScript = `$ErrorActionPreference='Stop'
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
$ae=[System.Windows.Automation.AutomationElement]
$root=$ae::FromHandle([IntPtr][int64]$env:CP_HWND)
$cond=New-Object System.Windows.Automation.PropertyCondition($ae::ControlTypeProperty,[System.Windows.Automation.ControlType]::TabItem)
$tabs=$root.FindAll([System.Windows.Automation.TreeScope]::Descendants,$cond)
foreach($want in @($env:CP_TAB,$env:CP_PROJ)){
  if(-not $want){continue}
  foreach($t in $tabs){
    if($t.Current.Name.IndexOf($want,[StringComparison]::OrdinalIgnoreCase) -ge 0){
      $t.GetCurrentPattern([System.Windows.Automation.SelectionItemPattern]::Pattern).Select()
      exit 0
    }
  }
}
`

// focusTabImpl tenta, no Windows Terminal, selecionar a aba da sessão depois de a janela ir para a
// frente. É MELHOR ESFORÇO: roda só no clique (nunca no caminho quente do aviso), faz uma única
// chamada ao powershell.exe com UI Automation, tem limite de 3 s e falha em silêncio. Se não há
// título de aba guardado (w.Tab) e nenhuma aba contém o nome do projeto, não faz nada.
func focusTabImpl(w core.Window, project string) {
	defer func() { _ = recover() }()
	if w.App != "wt" || w.HWND == 0 || (w.Tab == "" && project == "") {
		return
	}
	u := utf16.Encode([]rune(tabScript))
	b := make([]byte, 0, len(u)*2)
	for _, c := range u {
		b = append(b, byte(c), byte(c>>8))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-EncodedCommand", base64.StdEncoding.EncodeToString(b))
	cmd.Env = append(os.Environ(), fmt.Sprintf("CP_HWND=%d", w.HWND), "CP_TAB="+w.Tab, "CP_PROJ="+project)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	_ = cmd.Run()
}
