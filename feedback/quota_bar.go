package feedback

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuotaBarOptions tune a QuotaBar.
type QuotaBarOptions struct {
	// Format writes used and limit; "%.0f of %.0f" when empty.
	Format string
}

// QuotaBar is used of a limit; Warning past 80%.
func QuotaBar(label string, used, limit float64, o QuotaBarOptions) ui.Element {
	c := ui.Current()
	if label == "" || !(limit > 0) || math.IsInf(limit, 0) || !(used >= 0) || math.IsInf(used, 0) {
		panic("feedback: QuotaBar needs a label, used >= 0 and a finite limit > 0")
	}
	if o.Format == "" {
		o.Format = "%.0f of %.0f"
	}
	t := c.Theme()
	k := min(used/limit, 1)
	tint := s.Palette.Accent
	switch {
	case used >= limit:
		tint = s.Palette.Danger
	case k > 0.8:
		tint = s.Palette.Warning
	}
	rad := t.Space(0.75)
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
	return root.Children(func() {
		ui.Row().Children(func() {
			ui.Text(label).Style(s.Grow(1))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Format, used, limit)).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.85)))
		})
		// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(rad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1.5)), s.Radius(rad), s.Background(s.Palette.Border), s.Overflow(s.Clip)).
			Role(ui.RoleMeter).Label(label).Range(0, limit, used)
		bar.Children(func() {
			// TODO(mygo 1.0): .Radius(rad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			fill := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Bottom(0), s.Radius(rad))
			// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			fill.Style(s.Background(ui.AnimateColorTo(func() s.Color { return tint }, quick).Get)).Style(s.Width(s.Percent(fill.AnimateTo("w", float32(k)*100, ui.Smooth))))
		})
	})
}
