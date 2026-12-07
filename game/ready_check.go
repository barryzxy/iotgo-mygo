package game

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReadyCheckOptions word the check; Count takes ready and total.
type ReadyCheckOptions struct{ Title, Ready, NotReady, Count, All string }

// ReadyCheck toggles your ready mark beside the others'; cue Select.
func ReadyCheck(others []Seat, ready *bool, o ReadyCheckOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Ready check")
	if ready == nil || len(others) > 15 {
		panic(fmt.Sprintf("game: ReadyCheck %q needs your state and at most 15 others", o.Title))
	}
	names := make([]string, len(others))
	count := 0
	for i, p := range others {
		names[i] = p.Name
		if p.Ready {
			count++
		}
	}
	if len(names) > 0 {
		unique("ReadyCheck", names)
	}
	if *ready {
		count++
	}
	total := len(others) + 1
	def(&o.Ready, "Ready")
	def(&o.NotReady, "Not ready")
	def(&o.Count, "%d of %d ready")
	def(&o.All, "Everyone is ready")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			glyph("users", 16).Style(s.TextColor(s.Palette.Accent))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(count == total)
			if count == total {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(o.All, s.Palette.Success), s.Transform{Scale: 0.7}, 0)
			} else {
				kit.Chip(fmt.Sprintf(o.Count, count, total), s.Palette.Warning)
			}
		})
		// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		meter(float32(count)/float32(total), t.Warning.Mix(t.Success, unit(count == total))).Style(s.Height(t.Space(1.5)))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		seats := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)))
		seats.Children(func() {
			for i, p := range others {
				c.Key(p.Name)
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				chip := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5), t.Space(1), t.Space(1)), s.Radius(999))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				chip.Background(chip.AnimateColor("bg", t.SurfaceHover.Mix(s.Palette.Success.Alpha(0.14), unit(p.Ready)), ui.Snappy))
				kit.Stagger(seats, chip, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					display.Avatar(p.Name, nil).Size(t.Space(6), t.Space(6)).Style(s.FontSize(t.Rem(0.55)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(28)), s.SingleLine(true))
					c.Key(p.Ready)
					mark, ink := "hourglass", s.Palette.TextMuted
					if p.Ready {
						mark, ink = "circle-check", s.Palette.Success
					}
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(glyph(mark, 14).Style(s.TextColor(ink)), s.Transform{Scale: 0.5}, 0)
				})
			}
		})
		label := o.Ready
		if *ready {
			label = o.NotReady
		}
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Padding(t.Space(2.5)), s.Radius(t.Radius)).Checked(*ready))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", t.Success.Mix(t.Success.Mix(t.Text, 0.15), unit(b.Hovered())).Mix(t.SurfaceHover, unit(*ready)), ui.Snappy))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		b.TextColor(b.AnimateColor("ink", t.Background.Mix(t.Text, unit(*ready)), ui.Snappy))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				c.Key(*ready)
				mark := "circle-check"
				if *ready {
					mark = "x"
				}
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph(mark, 16), s.Transform{Scale: 0.5}, 0)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(label).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): this handler changes *ready, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*ready = !*ready
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("ReadyCheck", "ready", *ready)
		})
	})
	return root
}
