//go:build !windows && !darwin && !linux

package sys

import "github.com/KaBrz23/claude-ping/internal/core"

// Sistemas sem suporte (BSDs, etc.): tudo vira no-op, o plugin só não avisa.

const GOOS = "other"

func Notify(t Toast) error                                { return nil }
func PlaySoundFile(t Toast)                               {}
func Remove(tag, group string)                            {}
func RemoveAllGroup(group string)                         {}
func Speak(text string, o SpeakOpts)                      {}
func Voices() []Voice                                     { return nil }
func OriginPrompt(project string) (core.Window, []string) { return Origin(project) }
func Origin(project string) (core.Window, []string)       { return core.Window{}, nil }
func ValidWindow(w core.Window) bool                      { return false }
func IsFocused(w core.Window, p string) (bool, bool)      { return false, false }
func Focus(w core.Window) bool                            { return false }
func Flash(w core.Window)                                 {}
func UserIdleSecs() int                                   { return 0 }
func Locked() bool                                        { return false }
func UserState() (bool, bool)                             { return false, false }
func Away(secs int) bool                                  { return false }
func PlayFile(path string)                                {}
func Register(icon, name string)                          {}
func StartDetached(args ...string) error                  { return nil }
func OpenURI(uri string)                                  {}
func AcquireSingleton(name string) (func(), bool)         { return func() {}, true }
func GuiExe() string                                      { return "" }

func FocusTab(w core.Window, project string) {}
func TerminalBell(msg string)                {}

func Prewarm() {}
