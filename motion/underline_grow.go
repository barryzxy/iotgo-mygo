package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnderlineGrow grows an underline under text while hovered.
func UnderlineGrow(text string) ui.Element {
	if text == "" {
		panic("motion: UnderlineGrow needs text")
	}
	t := ui.Untrack(ui.Current().Theme)
	hover := ui.NewSignal(false)
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Padding(0, 0, t.Space(1), 0))
	root.OnHover(func(in bool) { hover.Set(in) })
	grow := ui.AnimateTo(func() float32 { return 100 * unit(hover.Get()) }, ui.Snappy)
	return root.Children(func() {
		ui.Text(text)
		ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Bottom(0), s.Height(t.Space(0.5)), s.Radius(t.Space(0.25)), s.Background(s.Palette.Accent), s.Width(func() s.Length { return s.Percent(grow.Get()) }))
	})
}
