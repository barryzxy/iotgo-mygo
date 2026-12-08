package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Chip is an avatar and text pill lifting on hover.
func Chip(label string, avatar *ui.Bitmap) ui.Element {
	c := ui.Current()
	if avatar == nil {
		panic("display: Chip needs an avatar")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Padding(theme.InsetChip.Pad()), s.Radius(999), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	kit.Lift(root).Children(func() {
		avatarCircle(label, avatar, t.Space(6))
		ui.Text(label)
	})
	return root
}
