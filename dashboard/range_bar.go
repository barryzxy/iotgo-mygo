package dashboard

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RangeBarOptions word the bar; Day and Days take the length.
type RangeBarOptions struct{ Compare, Previous, Next, Format, Day, Days string }

// RangeBar steps a range by its length; cue Select.
func RangeBar(start, end *time.Time, compare *bool, o RangeBarOptions) ui.Element {
	c := ui.Current()
	if start == nil || end == nil || start.After(*end) || compare == nil {
		panic("dashboard: RangeBar needs a start before its end and a compare flag")
	}
	def(&o.Compare, "Compare")
	def(&o.Previous, "Previous")
	def(&o.Next, "Next")
	def(&o.Format, "Jan 2, 2006")
	def(&o.Day, "%d day")
	def(&o.Days, "%d days")
	// Calendar days from Unix seconds: Sub saturates past 292 years.
	day := func(d time.Time) int64 {
		return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400
	}
	span := int(day(*end) - day(*start))
	step := max(1, span)
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(theme.InsetBar.Pad())).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		for i, action := range []struct {
			name, glyph string
			days        int
		}{{o.Previous, "chevron-left", -step}, {o.Next, "chevron-right", step}} {
			b := kit.Press(ui.ButtonBase().Label(action.name).Tooltip(action.name).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Key(i)
			bHot := kit.
				Hover(b)

			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get))
			b.Children(func() { ui.Icon(icon.Must(action.glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
			b.OnClick(func() {
				*start, *end = start.AddDate(0, 0, action.days), end.AddDate(0, 0, action.days)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("RangeBar", "shifted", "days", action.days)
			})
		}
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(1))).Children(func() {
			ui.Icon(icon.Must("calendar")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
			ui.Text(start.Format(o.Format)+" – "+end.Format(o.Format)).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).
				ContentTransition(ui.ContentTransition{})
			length := o.Days
			if span == 1 {
				length = o.Day
			}
			kit.Chip(fmt.Sprintf(length, span), s.Palette.TextMuted)
		})
		b := kit.Press(ui.ButtonBase().Label(o.Compare).Style(s.NoShrink(true), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Checked(*compare))
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.14), unit(*compare))
		}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(*compare)) }, ui.Snappy).Get))
		b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5))).Children(func() {
				glyph := "git-compare"
				if *compare {
					glyph = "check"
				}
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).ContentTransition(ui.ContentTransition{})
				ui.Text(o.Compare).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		b.OnClick(func() {
			*compare = !*compare
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("RangeBar", "compare", "value", *compare)
		})
	})
	return root
}
