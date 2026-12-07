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
	t := c.Theme()
	d := t.Space(3)
	root := ui.ButtonBase().Label(label).Style(s.Width(d*2), s.Height(d*2)).Style(s.NoShrink(true))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() bool { return false })
	kit.Click(root, sound.Open, func() {
		*open = !*open
		kit.Log("Beacon", "toggled", "open", *open)
	})
	root.Children(func() {
		halo := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Radius(999))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		k := halo.Loop("pulse", 1600*time.Millisecond, ui.EaseOut)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		halo.Style(s.Background(s.Palette.Accent.Alpha(0.4*(1-k)))).Style(s.ScaleX(0.5+0.7*k), s.ScaleY(0.5+0.7*k))
		// TODO(mygo 1.0): .Border(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(d), s.Height(d)).Style(s.Radius(999), s.Background(s.Palette.Accent), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Background))
	})
	ui.PopoverBase(root, open, func(p ui.Element) {
		p.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.MaxWidth(t.Space(60))).Style(s.Padding(theme.InsetRow.Pad())).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 20, Spread: 0, Color: kit.Shade(0.18)}))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(p, s.Transform{Y: -t.Space(1), Scale: 0.96}, 0)
		ui.Text(tip)
	})
	return root
}
