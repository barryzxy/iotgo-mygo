package code

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// CodeEditorOptions tune a CodeEditor.
type CodeEditorOptions struct {
	// Height of the editor; zero gives the default.
	Height float32
	// Name is the file shown above; empty hides the bar.
	Name string
	// Format words the caret; Lines counts; Edited names the dot.
	Format, Lines, Edited string
}

// CodeEditor is MyGo's code editor between file and status bars.
func CodeEditor(st *editor.State, o CodeEditorOptions) ui.Element {
	c := ui.Current()
	if st == nil {
		panic("code: CodeEditor needs a state")
	}
	t := c.Theme()
	size("CodeEditor", &o.Height, t.Space(80))
	def(&o.Format, "Ln %d, Col %d")
	def(&o.Lines, "%d lines")
	def(&o.Edited, "Edited")
	root := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(o.Name)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		if o.Name != "" {
			c.Key("bar")
			codeHeader(o.Name, "", func() {
				edited := st.Buffer != nil && st.Buffer.Modified()
				dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.NoShrink(true), s.Margin(0, t.Space(2)), s.Radius(999), s.Background(s.Palette.Accent)).Label(o.Edited)
				k := dot.AnimateTo("on", unit(edited), ui.Bouncy)
				dot.Style(s.ScaleX(k), s.ScaleY(k)).Style(ui.LiveOpacity(k))
			})
		}
		// Keyed: the bar appearing must not move the editor.

		editor.View(st).Grow(1).FillWidth()
		watchEditor(root, st, "CodeEditor")
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			lang, lines := "Plain text", 0
			if st.Buffer != nil {
				lines = st.Buffer.LineCount()
				if l := st.Buffer.Language(); l != nil && l.Name != "" {
					lang = l.Name
				}
			}
			langChip(lang)
			kit.Numeric(fmt.Sprintf(o.Lines, lines)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
			ui.Box().Style(s.Grow(1))
			pos := st.CursorPos()
			kit.Numeric(fmt.Sprintf(o.Format, pos.Line+1, pos.Col+1)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		}).Key("status").Key("view")

	})
	return root
}
