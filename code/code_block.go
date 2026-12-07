package code

import (
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CodeBlockOptions name the file and the copy button.
type CodeBlockOptions struct {
	// Title is a file name shown before the language.
	Title string
	Copy  string
}

// CodeBlock is numbered, highlighted code with a language and copy.
func CodeBlock(lang, code string, o CodeBlockOptions) (root, copy ui.Element) {
	c := ui.Current()
	if lang == "" || code == "" {
		panic("code: CodeBlock needs a language and code")
	}
	def(&o.Copy, "Copy")
	def(&o.Title, lang)
	t := c.Theme()
	root = ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Role(ui.RoleGroup).Label(o.Title)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		codeHeader(o.Title, lang, func() { copy = button.CopyButton(o.Copy, code) })
		codeBody(lang, code, true, nil, nil)
	})
	copy.OnClick(func() {
		root.SetChanged()
		kit.Log("CodeBlock", "copied", "runes", utf8.RuneCountInString(code))
	})
	return root, copy
}
