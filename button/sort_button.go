package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SortDirection is the order a SortButton selects.
type SortDirection int

const (
	SortNone SortDirection = iota
	SortAscending
	SortDescending
)

// SortButton cycles none, ascending and descending.
func SortButton(label string, direction *SortDirection) ui.Element {
	if direction == nil || *direction < SortNone || *direction > SortDescending {
		panic("button: SortButton needs a valid direction")
	}
	dir := ui.NewSignal(int(*direction))
	turn := ui.AnimateTo(func() float32 {
		return 180 * unit(SortDirection(dir.Get()) == SortDescending)
	}, ui.Snappy)

	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	root.Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		ui.Icon(func() *ui.SVG {
			if SortDirection(dir.Get()) == SortNone {
				return icon.Must("arrow-up-down")
			}
			return icon.Must("arrow-up")
		}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Rotate(func() float32 { return turn.Get() })).ContentTransition(ui.ContentTransition{})
	})
	root.OnClick(func() {
		dir.Set((dir.Get() + 1) % 3)
		*direction = SortDirection(dir.Get())
		sound.Play(sound.Tick)
		kit.Log("SortButton", "changed", "direction", dir.Get())
	})
	return root
}
