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
func QuotaBar(label string, used func() float64, limit float64, o QuotaBarOptions) ui.Element {
	c := ui.Current()
	u0 := used()
	if label == "" || !(limit > 0) || math.IsInf(limit, 0) || !(u0 >= 0) || math.IsInf(u0, 0) {
		panic("feedback: QuotaBar needs a label, used >= 0 and a finite limit > 0")
	}
	if o.Format == "" {
		o.Format = "%.0f of %.0f"
	}
	t := ui.Untrack(c.Theme)
	rad := t.Space(0.75)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
	return root.Children(func() {
		ui.Row().Children(func() {
			ui.Text(label).Style(s.Grow(1))
			kit.Numeric(func() string { return fmt.Sprintf(o.Format, used(), limit) }).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.85)))
		})
		bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1.5)), s.Radius(rad), s.Background(s.Palette.Border), s.Overflow(s.Clip)).
			Role(ui.RoleMeter).Label(label).Range(0, limit, u0)
		bar.Children(func() {
			fill := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Bottom(0), s.Radius(rad))
			w := ui.AnimateTo(func() float32 {
				k := min(used()/limit, 1)
				return float32(k)
			}, ui.Smooth)
			fill.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				u := used()
				k := min(u/limit, 1)
				switch {
				case u >= limit:
					return s.Palette.Danger
				case k > 0.8:
					return s.Palette.Warning
				}
				return s.Palette.Accent
			}, quick).Get)).Style(s.Width(func() s.Length { return s.Percent(w.Get() * 100) }))
		})
	})
}
