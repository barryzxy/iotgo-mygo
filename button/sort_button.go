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

// Sort directions.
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

	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	root.Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		name := "arrow-up-down"
		if *direction != SortNone {
			name = "arrow-up"
		}
		arrow := ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		arrow.Style(s.Rotate(ui.AnimateTo(func() float32 { return 180 * unit(*direction == SortDescending) }, ui.Snappy).Get))
	})
	// TODO(mygo 1.0): this handler changes *direction, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*direction = (*direction + 1) % 3
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("SortButton", "changed", "direction", *direction)
	})
	return root
}
