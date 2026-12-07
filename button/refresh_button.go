package button

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RefreshButton spins its icon while refreshing.
func RefreshButton(label string, refreshing bool) ui.Element {
	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	root.Children(func() {
		glyph := ui.Icon(icon.Must("refresh-cw")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		if refreshing {
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			glyph.Style(s.Rotate(glyph.Loop("spin", time.Second, ui.Linear) * 360))
		}
		ui.Text(label).Style(s.SingleLine(true))
	})
	root.OnClick(func() {
		sound.Play(sound.Tap)
	})
	return root
}
