package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AddToCartOptions word the button and its brief confirmation.
type AddToCartOptions struct{ Label, Added string }

// flightTime is how long the dot and check last.
const flightTime = 900 * time.Millisecond

// AddToCart adds with a flying dot and check; cue Pop.
func AddToCart(label string, added *bool, o AddToCartOptions) ui.Element {
	c := ui.Current()
	if label == "" || added == nil {
		panic(fmt.Sprintf("shop: AddToCart %q needs a label and state", label))
	}
	def(&o.Label, "Add to cart")
	def(&o.Added, "Added")
	t := c.Theme()
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.AlignSelf(s.Start))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	flight := ui.Local(root, "flight", func() int { return 0 })
	since := ui.Local(root, "since", func() time.Time { return time.Time{} })
	flying := c.Now().Sub(*since) < flightTime
	if flying {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(flightTime - c.Now().Sub(*since))
	}
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.ColumnStart(1), s.RowStart(1), s.Padding(t.Space(2), t.Space(4)), s.Radius(t.Radius)))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(b.Hovered())).Mix(t.Success, unit(flying)), ui.Snappy)).TextColor(s.Palette.AccentText)
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph, text := "shopping-bag", o.Label
				if flying {
					glyph, text = "check", o.Added
				}
				ui.Icon(icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx).ContentTransition(ui.ContentTransition{})
				ui.Text(text).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
			})
		})
		// TODO(mygo 1.0): this handler changes *added, *flight, *since, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*added = true
			*flight++
			*since = c.Now()
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(flightTime)
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("AddToCart", "added", "times", *flight)
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if flying {
			// Keyed by flight: each add launches a new dot.
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(*flight)
			// TODO(mygo 1.0): .Border(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			dot := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.Center), s.JustifySelf(s.Center), s.Radius(999), s.Background(s.Palette.
				Accent), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.
				Background)).Size(t.Space(2.5), t.Space(2.5))

			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			k := dot.Keyframes("crychic.fly", []ui.Keyframe{{Value: 0}, {At: 450 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}})
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			dot.Translate(t.Space(20)*k, -t.Space(10)*k*(2-k)).Scale(1-0.5*k, 1-0.5*k).Style(ui.LiveOpacity(1 - k*k))
		}
	})
	return root
}
