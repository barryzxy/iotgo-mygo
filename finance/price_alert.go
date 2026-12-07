package finance

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlertDirection selects the alert threshold direction.
type AlertDirection uint8

// Alert directions.
const (
	Above AlertDirection = iota
	Below
)

// PriceAlertOptions word the alert; each takes a price.
type PriceAlertOptions struct{ Above, Below, Now, Triggered, Watching string }

// PriceAlert rings its bell when a price crosses; cue Notify.
func PriceAlert(direction AlertDirection, target, current float64, currency string, active *bool, o PriceAlertOptions) ui.Element {
	c := ui.Current()
	if direction > Below || target <= 0 || current < 0 || !finite(target) || !finite(current) || currency == "" || active == nil {
		panic(fmt.Sprintf("finance: PriceAlert needs a direction, a positive target and bound state, got %v", target))
	}
	def(&o.Above, "Price above %s")
	def(&o.Below, "Price below %s")
	def(&o.Now, "Now %s")
	def(&o.Triggered, "Price alert triggered")
	def(&o.Watching, "Watching")
	t := c.Theme()
	triggered := direction == Above && current >= target || direction == Below && current <= target
	near := current / target
	if direction == Below {
		near = 1
		if current > 0 {
			near = target / current
		}
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Background(root.AnimateColor("bg", t.Background.Mix(s.Palette.Warning.Alpha(0.1), unit(triggered)), ui.Snappy))
	ink := root.AnimateColor("ink", t.Accent.Mix(t.Warning, unit(triggered)), ui.Snappy)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Background(ink.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bell := ui.Box().Size(t.Space(10), t.Space(10)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.14)), s.TextColor(ink))
			bell.Children(func() {
				glyph := "bell"
				if triggered {
					glyph = "bell-ring"
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(triggered)
				ring := ui.Icon(icon.Must(glyph)).Size(18, 18)
				if triggered {
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
					swing := ring.Keyframes("crychic.ring", []ui.Keyframe{{Value: 0}, {At: 120 * time.Millisecond, Value: 18},
						{At: 240 * time.Millisecond, Value: -14}, {At: 360 * time.Millisecond, Value: 8}, {At: 480 * time.Millisecond, Value: 0}})
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					ring.Rotate(swing)
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				rule := o.Above
				if direction == Below {
					rule = o.Below
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf(rule, moneyText(target, currency)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Now, moneyText(current, currency))).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
			})
			if triggered {
				c.Key("fired")
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(o.Triggered, s.Palette.Warning), s.Transform{Scale: 0.8}, 0)
			} else {
				c.Key("watching")
				kit.Chip(o.Watching, s.Palette.TextMuted)
			}
		})
		// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1.5)), s.Radius(999), s.Background(s.Palette.Surface))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		fill := bar.AnimateTo("near", float32(min(1, near)), ui.Smooth)
		bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			if fill > 0 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*fill), H: r.H}, ink, 999)
			}
		}))
	})
	if triggered && !*active {
		*active = true
		root.SetChanged()
		sound.Play(sound.Notify)
		kit.Log("PriceAlert", "triggered")
	}
	return root
}
