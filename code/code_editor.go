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
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(o.Name)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		if o.Name != "" {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("bar")
			codeHeader(o.Name, "", func() {
				edited := st.Buffer != nil && st.Buffer.Modified()
				// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				dot := ui.Box().Size(t.Space(2), t.Space(2)).Style(s.NoShrink(true), s.Margin(0, t.Space(2)), s.Radius(999), s.Background(s.Palette.Accent)).Label(o.Edited)
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				k := dot.AnimateTo("on", unit(edited), ui.Bouncy)
				// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				dot.Scale(k, k).Style(ui.LiveOpacity(k))
			})
		}
		// Keyed: the bar appearing must not move the editor.
		c.Key("view")
		editor.View(st).Grow(1).FillWidth()
		watchEditor(root, st, "CodeEditor")
		c.Key("status")
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Lines, lines)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
			ui.Box().Style(s.Grow(1))
			pos := st.CursorPos()
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Format, pos.Line+1, pos.Col+1)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
	return root
}
