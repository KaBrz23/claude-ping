// Package sys isola tudo que depende do sistema operacional: avisos nativos,
// janelas, som, ausência, modo apresentação, registro do app.
package sys

import (
	"net/url"
	"strings"
)

// Button é um botão do aviso; URI é aberta por protocolo ao clicar.
type Button struct {
	Label string
	URI   string
}

// Toast é um aviso nativo, independente do sistema.
type Toast struct {
	Tag     string // substitui o aviso anterior com a mesma tag
	Group   string
	Title   string
	Body    string
	Snippet string
	Attr    string // linha pequena (projeto · branch · hora)
	Icon    string // caminho do PNG
	Sound   string // nome do sistema, caminho de arquivo ou "" (mudo)
	Urgent  bool   // fica na tela até ser visto
	Launch  string // URI ao clicar no corpo
	Buttons []Button
	Silent  bool
}

// xmlEsc escapa texto/atributo para XML.
func xmlEsc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	// remove caracteres de controle que quebram o XML
	s = strings.Map(func(c rune) rune {
		if c < 0x20 && c != '\t' && c != '\n' {
			return -1
		}
		return c
	}, s)
	return r.Replace(s)
}

func fileURI(p string) string {
	p = strings.ReplaceAll(p, `\`, "/")
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	u := url.URL{Scheme: "file", Path: p}
	return strings.Replace(u.String(), "file:///", "file:///", 1)
}

// ToastXML monta o XML do toast do Windows (também usado nos testes em qualquer sistema).
func ToastXML(t Toast, soundIsFile bool) string {
	var b strings.Builder
	b.WriteString("<toast")
	if t.Urgent {
		b.WriteString(` scenario="reminder"`)
	}
	if t.Launch != "" {
		b.WriteString(` activationType="protocol" launch="` + xmlEsc(t.Launch) + `"`)
	}
	b.WriteString("><visual><binding template=\"ToastGeneric\">")
	if t.Icon != "" {
		b.WriteString(`<image placement="appLogoOverride" src="` + xmlEsc(fileURI(t.Icon)) + `"/>`)
	}
	b.WriteString("<text>" + xmlEsc(t.Title) + "</text>")
	if t.Body != "" {
		b.WriteString("<text>" + xmlEsc(t.Body) + "</text>")
	}
	if t.Snippet != "" {
		b.WriteString("<text>" + xmlEsc(t.Snippet) + "</text>")
	}
	if t.Attr != "" {
		b.WriteString(`<text placement="attribution">` + xmlEsc(t.Attr) + "</text>")
	}
	b.WriteString("</binding></visual>")
	if len(t.Buttons) > 0 || t.Urgent {
		b.WriteString("<actions>")
		for _, bt := range t.Buttons {
			b.WriteString(`<action content="` + xmlEsc(bt.Label) + `" arguments="` + xmlEsc(bt.URI) + `" activationType="protocol"/>`)
		}
		if t.Urgent {
			b.WriteString(`<action content="OK" arguments="dismiss" activationType="system"/>`)
		}
		b.WriteString("</actions>")
	}
	switch {
	case t.Silent || t.Sound == "" || soundIsFile:
		b.WriteString(`<audio silent="true"/>`)
	default:
		b.WriteString(`<audio src="ms-winsoundevent:Notification.` + xmlEsc(t.Sound) + `"/>`)
	}
	b.WriteString("</toast>")
	return b.String()
}

// IsFilePath diz se o "som" é um arquivo (tem separador de caminho).
func IsFilePath(s string) bool { return strings.ContainsAny(s, `/\`) }
