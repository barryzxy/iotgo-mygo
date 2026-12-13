package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Beacon is a pulsing hotspot; a click opens its tip.
func Beacon(label, tip string) ui.Element {
	c := ui.Current()
	if label == "" || tip == "" {
		panic("feedback: Beacon needs a label and a tip")
	}
	t := ui.Untrack(c.Theme)
	d := t.Space(3)
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	root := ui.ButtonBase().Label(label).Style(s.Width(d*2), s.Height(d*2), s.NoShrink(true))
	kit.Click(root, sound.Open, func() {
		open.Set(!open.Get())
		kit.Log("Beacon", "toggled", "open", open.Get())
	})
	root.Children(func() {
		halo := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Radius(999))
		pulse := ui.Loop(1600*time.Millisecond, ui.EaseOut)
		halo.Style(s.Background(func() s.Color {
			return s.Palette.Accent.Alpha(0.4 * (1 - pulse.Get()))
		}), s.ScaleX(func() float32 { return 0.5 + 0.7*pulse.Get() }),
			s.ScaleY(func() float32 { return 0.5 + 0.7*pulse.Get() }))
		ui.Box().Style(s.Width(d), s.Height(d), s.Radius(999), s.Background(s.Palette.Accent), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Background))
	})
	ui.PopoverBase(root, open, func(p ui.Element) {
		p.Style(s.Margin(t.Space(1), 0, 0, 0), s.MaxWidth(t.Space(60)), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius),
			s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 20, Spread: 0, Color: kit.Shade(0.18)}))
		kit.Arrive(p, s.Transform{Y: -t.Space(1), Scale: 0.96}, 0)
		ui.Text(tip)
	})
	return root
}
