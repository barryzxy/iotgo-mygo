package layout

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var islandSpring = ui.Snappy

// Island is an inverted pill; its size springs.
func Island(content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.Gap(t.Space(2)), s.Padding(theme.InsetRow.Pad()), s.Radius(999), s.Overflow(s.ClipX), s.Background(s.Palette.
		Text), s.TextColor(s.Palette.
		Background), theme.Cast(theme.LayerCard), ui.Animate(&ui.Transition{Animation: islandSpring, Size: true})).Children(content)
}
