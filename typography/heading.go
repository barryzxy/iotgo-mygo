package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Heading is a leveled heading fading in.
func Heading(text string, level int) ui.Element {
	c := ui.Current()
	if level < 1 || level > 6 {
		panic("typography: Heading level must be 1 through 6")
	}
	sizes := [...]float32{2, 1.5, 1.25, 1.1, 1, 0.85}
	// TODO(mygo 1.0): .FontSize(c.Theme().Rem(sizes[level-1])) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.Text(text).Role(ui.RoleHeading).Level(level).Style(s.FontWeight(s.Bold), s.FontSize(c.Theme().Rem(sizes[level-1])))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(e, s.Transform{}, 0)
}
