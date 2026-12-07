package game

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoinOptions word the coin; Count takes side and tally.
type CoinOptions struct {
	Heads, Tails, Flip, Count string
	Rand                      func(n int) int
}

// Coin flips a coin edge over edge; cue Pop.
func Coin(heads *bool, o CoinOptions) ui.Element {
	c := ui.Current()
	def(&o.Flip, "Flip")
	if heads == nil {
		panic(fmt.Sprintf("game: Coin %q needs a side", o.Flip))
	}
	def(&o.Heads, "Heads")
	def(&o.Tails, "Tails")
	def(&o.Count, "%s %d")
	if o.Rand == nil {
		o.Rand = pick
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	flips := ui.Local(root, "flips", func() int { return 0 })
	tally := ui.Local(root, "tally", func() [2]int { return [2]int{} })
	root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(*flips)
		size := t.Space(24)
		coin := ui.Box().Size(size, size).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
		spin := float32(1)
		if *flips > 0 {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			spin = coin.Keyframes("spin", []ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		}
		// Six half turns land on the result face.
		turn := float64(spin) * 6 * math.Pi
		up := *heads
		if int(turn/math.Pi)%2 == 1 && spin < 1 {
			up = !up
		}
		width := float32(math.Max(0.04, math.Abs(math.Cos(turn))))
		lift := float32(math.Sin(float64(spin) * math.Pi))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		coin.Scale(width, 1).Translate(0, -t.Space(8)*lift)
		coin.Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2
			p.FillPath(ring(cx, cy, rr), s.Palette.Warning)
			p.FillPath(ring(cx, cy, rr*0.84), t.Warning.Mix(t.Background, 0.25))
		})
		coin.Children(func() {
			mark := "crown"
			if !up {
				mark = "star"
			}
			// TODO(mygo 1.0): .TextColor(t.Warning.Mix(t.Text, 0.45)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			glyph(mark, size*0.42).Style(s.TextColor(t.Warning.Mix(t.Text, 0.45)))
		})
		side := o.Tails
		if *heads {
			side = o.Heads
		}
		c.Key("side")
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		res := ui.Text(side).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.NoShrink(true))
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		res.Style(ui.LiveOpacity(res.AnimateTo("shown", unit(spin >= 1), ui.Smooth)))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			kit.Chip(fmt.Sprintf(o.Count, o.Heads, tally[0]), s.Palette.Warning)
			kit.Chip(fmt.Sprintf(o.Count, o.Tails, tally[1]), s.Palette.TextMuted)
		})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(o.Flip).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(b.Hovered())), ui.Snappy)).TextColor(s.Palette.AccentText)
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("coins", 16)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Flip).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): this handler changes *heads, tally[n], *flips, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			n := o.Rand(2)
			if n < 0 || n > 1 {
				panic(fmt.Sprintf("game: Coin %q Rand gave %d for 2 sides", o.Flip, n))
			}
			*heads = n == 0
			tally[n]++
			*flips++
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("Coin", "flipped", "heads", *heads)
		})
	})
	return root
}
