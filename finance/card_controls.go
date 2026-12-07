package finance

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CardControlsOptions word the card; notes sit under each switch.
type CardControlsOptions struct{ Title, Freeze, FreezeNote, Online, OnlineNote, Limit, Frozen string }

// CardControls switches freeze and online, sets a limit; cue Toggle.
func CardControls(frozen, online *bool, limit *float64, currency string, o CardControlsOptions) ui.Element {
	c := ui.Current()
	if frozen == nil || online == nil || limit == nil || *limit < 0 || *limit > 10000 || !finite(*limit) || currency == "" {
		panic("finance: CardControls needs states, a 0–10000 limit and a currency")
	}
	def(&o.Title, "Card controls")
	def(&o.Freeze, "Freeze card")
	def(&o.FreezeNote, "Block all new payments")
	def(&o.Online, "Online payments")
	def(&o.OnlineNote, "Allow web and in-app purchases")
	def(&o.Limit, "Spending limit")
	def(&o.Frozen, "Frozen")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("credit-card", o.Title, func() {
			if *frozen {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(o.Frozen, s.Palette.Accent), s.Transform{Scale: 0.8}, 0)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		list.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, item := range []struct {
				name, note, glyph string
				value             *bool
			}{{o.Freeze, o.FreezeNote, "snowflake", frozen}, {o.Online, o.OnlineNote, "globe", online}} {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := kit.Press(ui.ButtonBase().Label(item.name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(*item.value))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					tile(item.glyph, palette(t, i))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(item.name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(item.note).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
					})
					toggle(*item.value)
				})
				// TODO(mygo 1.0): this handler changes *item.value, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				row.OnClick(func() {
					*item.value = !*item.value
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("CardControls", "toggled", "control", i, "value", *item.value)
				})
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2))).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
					tile("gauge", palette(t, 2))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Limit).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					money(*limit, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
				})
				slider := ui.Slider(limit, 0, 10000).Label(o.Limit).Style(s.Width(s.Fill))
				if kit.Changed(slider, sound.Tick) {
					root.SetChanged()
					kit.Log("CardControls", "limit", "value", *limit)
				}
			})
		})
	})
	return root
}

// toggle draws a switch track whose knob slides.
func toggle(on bool) {
	c := ui.Current()
	t := c.Theme()
	track := ui.Box().Size(t.Space(9), t.Space(5)).Style(s.NoShrink(true), s.Radius(999))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	track.Background(track.AnimateColor("track", t.SurfaceHover.Mix(t.Accent, unit(on)), ui.Snappy))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	x := track.AnimateTo("knob", unit(on), ui.Snappy)
	track.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		d := r.H - t.Space(1)
		p.Fill(ui.Rect{X: r.X + t.Space(0.5) + (r.W-d-t.Space(1))*x, Y: r.Y + t.Space(0.5), W: d, H: d}, s.Palette.Background, 999)
	}))
}
