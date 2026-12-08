package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Bar rows start, center and end slots; nil stays empty.
func Bar(start, center, end func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetBar.Pad())).Children(func() {
		for i, fill := range []func(){start, center, end} {
			slot := ui.Row().Key(i).Style(s.Gap(t.Space(2)))
			switch i {
			case 0:
				slot.Style(s.Grow(1)).Style(s.Basis(0))
			case 2:
				slot.Style(s.Grow(1)).Style(s.Basis(0)).Style(s.Justify(s.End))
			}
			kit.Arrive(slot, s.Transform{}, time.Duration(i)*60*time.Millisecond)
			if fill != nil {
				slot.Children(fill)
			}
		}
	})
}
