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

// HandOptions word the cards; Label takes rank and suit.
type HandOptions struct {
	Label string
	Suits [4]string
}

// Hand fans cards; hover lifts; clicks pick one; cue Swipe.
func Hand(cards []Card, picked *int, o HandOptions) ui.Element {
	c := ui.Current()
	if picked == nil || len(cards) == 0 || len(cards) > 13 || *picked < -1 || *picked >= len(cards) {
		panic("game: Hand needs 1 to 13 cards and a pick in range")
	}
	names := make([]string, len(cards))
	for i, k := range cards {
		validCard("Hand", k)
		names[i] = fmt.Sprint(k.Rank, "/", k.Suit)
	}
	unique("Hand", names)
	def(&o.Label, "%s of %s")
	for i, name := range [...]string{"spades", "hearts", "diamonds", "clubs"} {
		def(&o.Suits[i], name)
	}
	t := c.Theme()
	w, h := t.Space(18), t.Space(26)
	n := len(cards)
	step := min(t.Space(10), w*0.6)
	mid := float64(n-1) / 2
	// Size the box to every rotated, dropped card.
	lo, hi, bottom := float32(math.Inf(1)), float32(math.Inf(-1)), float32(0)
	for i := range n {
		off := float64(i) - mid
		sin, cos := math.Sincos(off * 6 * math.Pi / 180)
		sin = math.Abs(sin)
		cx := float32(i)*step + w/2
		hw := float32(float64(w)/2*cos + float64(h)/2*sin)
		hh := float32(float64(w)/2*sin + float64(h)/2*cos)
		lo, hi = min(lo, cx-hw), max(hi, cx+hw)
		bottom = max(bottom, t.Space(8)+h/2+float32(off*off)*t.Space(0.6)+hh)
	}
	left := t.Space(2) - lo
	// TODO(mygo 1.0): .Width(hi - lo + t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(bottom + t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(hi-lo+t.Space(4)), s.Height(bottom+t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, k := range cards {
			off := float64(i) - mid
			angle := float32(off * 6)
			drop := float32(off*off) * t.Space(0.6)
			on := *picked == i
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(names[i])
			// TODO(mygo 1.0): .Left(left + float32(i)*step) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Top(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.ButtonBase().Label(fmt.Sprintf(o.Label, k.Rank, o.Suits[k.Suit])).Style(s.Position(s.Absolute), s.Left(left+float32(i)*step), s.Top(t.Space(8)), s.Radius(t.Radius)).Size(w, h).Checked(on)
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			lift := b.AnimateTo("lift", max(unit(b.Hovered())*0.6, unit(on)), ui.Snappy)
			// One transform: Arrive would overwrite the lift.
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			deal := b.Keyframes("deal", []ui.Keyframe{{Value: 1}, {At: 300 * time.Millisecond, Value: 0, Ease: ui.EaseOut}},
				ui.KeyframeOptions{Delay: time.Duration(i) * 50 * time.Millisecond})
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			b.Translate(0, drop-lift*t.Space(7)+deal*t.Space(10)).Rotate(angle*(1-lift*0.7) - float32(off)*12*deal).Style(ui.LiveOpacity(1 - deal))
			// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(s.Palette.Background).Border(1, b.AnimateColor("line", t.Border.Mix(t.Accent, unit(on)), ui.Snappy)).
				Shadow(0, 1+3*lift, 3+6*lift, 0, s.Palette.Text.Alpha(0.08+0.06*lift))
			b.Children(func() { face(k, w) })
			// TODO(mygo 1.0): this handler changes *picked, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				if on {
					*picked = -1
				} else {
					*picked = i
				}
				root.SetChanged()
				sound.Play(sound.Swipe)
				kit.Log("Hand", "picked", "index", *picked)
			})
		}
	})
	return root
}
