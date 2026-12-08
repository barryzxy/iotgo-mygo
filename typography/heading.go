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
	e := ui.Text(text).Role(ui.RoleHeading).Level(level).Style(s.FontWeight(s.Bold), s.FontSize(ui.Untrack(c.Theme).Rem(sizes[level-1])))
	return kit.Arrive(e, s.Transform{}, 0)
}
