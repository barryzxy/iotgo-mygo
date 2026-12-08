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
	t := ui.Untrack(c.Theme)
	size("CodeEditor", &o.Height, t.Space(80))
	def(&o.Format, "Ln %d, Col %d")
	def(&o.Lines, "%d lines")
	def(&o.Edited, "Edited")
	root := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(o.Name)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	// 编辑点跟着缓冲区版本走；信号建在装配期，Watch 挂到 editor.View 之后，
	// 因为 st.Version() 会 ensure 编辑器，得先让 View 按当前主题装好。
	dirty := func() bool { return st.Buffer != nil && st.Buffer.Modified() }
	mod := ui.NewSignal(dirty())
	root.Children(func() {
		if o.Name != "" {
			codeHeader(o.Name, "", func() {
				dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2)), s.NoShrink(true), s.Margin(0, t.Space(2)), s.Radius(999), s.Background(s.Palette.Accent)).Label(o.Edited)
				// 点只在有改动时弹出：动画建一次，缩放与不透明度读它。
				k := ui.AnimateTo(func() float32 { return unit(mod.Get()) }, ui.Bouncy)
				dot.Style(s.Scale(func() float32 { return k.Get() })).Style(ui.LiveOpacity(k))
			})
		}
		// 文件条在装配时就定下有没有，编辑器不必靠键维持位置。
		editor.View(st).Style(s.Grow(1), s.Width(s.Fill))
		ui.Watch(func() uint64 { return st.Version() }, func(_, _ uint64) { mod.Set(dirty()) })
		watchEditor(st, "CodeEditor")
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			lang := "Plain text"
			if st.Buffer != nil {
				if l := st.Buffer.Language(); l != nil && l.Name != "" {
					lang = l.Name
				}
			}
			langChip(lang)
			kit.Numeric(func() string {
				lines := 0
				if st.Buffer != nil {
					lines = st.Buffer.LineCount()
				}
				return fmt.Sprintf(o.Lines, lines)
			}).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
			ui.Box().Style(s.Grow(1))
			kit.Numeric(func() string {
				pos := st.CursorPos()
				return fmt.Sprintf(o.Format, pos.Line+1, pos.Col+1)
			}).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		}).Key("status")
	})
	return root
}
