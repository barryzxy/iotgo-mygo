package account

import (
	"fmt"
	"math"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Resource is one metered account resource; Icon is optional.
type Resource struct {
	Name, Unit, Icon string
	Used, Limit      float64
}

// UsageOptions word the card; Format takes used, limit and unit.
type UsageOptions struct{ Title, Format, Over string }

// Usage shows usage meters by resource.
func Usage(resources []Resource, o UsageOptions) ui.Element {
	c := ui.Current()
	if len(resources) == 0 {
		panic("account: Usage needs resources")
	}
	names := make([]string, len(resources))
	for i, r := range resources {
		if r.Unit == "" || r.Used < 0 || r.Limit <= 0 || !finite(r.Used) || !finite(r.Limit) {
			panic(fmt.Sprintf("account: Usage %q needs a unit, a used amount of at least 0 and a positive limit", r.Name))
		}
		names[i] = r.Name
	}
	unique("Usage", names)
	def(&o.Title, "Usage this month")
	def(&o.Format, "%s of %s %s")
	def(&o.Over, "Over limit")
	t := c.Theme()
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("gauge", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3.5)), s.Padding(t.Space(4)))
		list.Children(func() {
			for i, r := range resources {
				share := r.Used / r.Limit
				if !finite(share) {
					panic(fmt.Sprintf("account: Usage %q share overflows", r.Name))
				}
				pct := math.Round(share * 100)
				if !finite(pct) {
					panic(fmt.Sprintf("account: Usage %q percent overflows", r.Name))
				}
				if share < 1 {
					pct = min(pct, 99)
				}
				ink := s.Palette.Accent
				switch {
				case share >= 1:
					ink = s.Palette.Danger
				case share >= 0.8:
					ink = s.Palette.Warning
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(r.Name)
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				kit.Stagger(list, col, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						mark := r.Icon
						def(&mark, "gauge")
						glyph(mark, 16).Style(s.TextColor(s.Palette.TextMuted))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MinWidth(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(r.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(t.Space(20)), s.SingleLine(true))
						used := strconv.FormatFloat(r.Used, 'g', -1, 64)
						limit := strconv.FormatFloat(r.Limit, 'g', -1, 64)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprintf(o.Format, used, limit, r.Unit)).Style(s.FontSize(t.Rem(0.78)), s.TextColor(s.Palette.TextMuted), s.MinWidth(0), s.SingleLine(true))
					})
					meter(float32(min(1, share)), ink)
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						pct := kit.Numeric(strconv.FormatFloat(pct, 'f', 0, 64)+"%").Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Grow(1))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						pct.TextColor(pct.AnimateColor("ink", ink, ui.Snappy))
						if share > 1 {
							kit.Chip(o.Over, s.Palette.Danger)
						}
					})
				})
			}
		})
	})
	return root
}
