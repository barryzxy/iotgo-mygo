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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetBar.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(theme.InsetBar.Pad())).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, action := range []struct {
			name, glyph string
			days        int
		}{{o.Previous, "chevron-left", -step}, {o.Next, "chevron-right", step}} {
			b := kit.Press(ui.ButtonBase().Label(action.name).Tooltip(action.name).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Key(i)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get))
			b.Children(func() { ui.Icon(icon.Must(action.glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
			// TODO(mygo 1.0): this handler changes *start, *end, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				*start, *end = start.AddDate(0, 0, action.days), end.AddDate(0, 0, action.days)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("RangeBar", "shifted", "days", action.days)
			})
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(1))).Children(func() {
			ui.Icon(icon.Must("calendar")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(start.Format(o.Format)+" – "+end.Format(o.Format)).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).
				ContentTransition(ui.ContentTransition{})
			length := o.Days
			if span == 1 {
				length = o.Day
			}
			kit.Chip(fmt.Sprintf(length, span), s.Palette.TextMuted)
		})
		b := kit.Press(ui.ButtonBase().Label(o.Compare).Style(s.NoShrink(true), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Checked(*compare))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.14), unit(*compare))
		}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(*compare)) }, ui.Snappy).Get))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5))).Children(func() {
				glyph := "git-compare"
				if *compare {
					glyph = "check"
				}
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).ContentTransition(ui.ContentTransition{})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Compare).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): this handler changes *compare, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*compare = !*compare
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("RangeBar", "compare", "value", *compare)
		})
	})
	return root
}
