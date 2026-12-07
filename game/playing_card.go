package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PlayingCardOptions word the card; Label takes rank and suit.
type PlayingCardOptions struct {
	Label, Down string
	Suits       [4]string
}

// PlayingCard flips over on a click; cue Swipe.
func PlayingCard(k Card, up *bool, o PlayingCardOptions) ui.Element {
	c := ui.Current()
	if up == nil {
		panic(fmt.Sprintf("game: PlayingCard %q needs a side", k.Rank))
	}
	validCard("PlayingCard", k)
	def(&o.Label, "%s of %s")
	def(&o.Down, "Face-down card")
	for i, name := range [...]string{"spades", "hearts", "diamonds", "clubs"} {
		def(&o.Suits[i], name)
	}
	t := c.Theme()
	w, h := t.Space(28), t.Space(40)
	label := o.Down
	if *up {
		label = fmt.Sprintf(o.Label, k.Rank, o.Suits[k.Suit])
	}
	b := ui.ButtonBase().Label(label).Style(s.Width(w), s.Height(h)).Style(s.Radius(t.Radius * 1.2)).Checked(*up)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	flips := ui.Local(b, "flips", func() int { return 0 })
	flipAt := ui.Local(b, "at", func() time.Time { return time.Time{} })
	// Starting and ending full width, a replay cannot jump.
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	width := b.Keyframes("flip", []ui.Keyframe{{Value: 1}, {At: 210 * time.Millisecond, Value: 0, Ease: ui.EaseIn},
		{At: 420 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{Run: uint64(*flips)})
	if *flips == 0 {
		width = 1
	}
	// The shown face turns over once the card is edge-on.
	shown := ui.Local(b, "shown", func() bool { return *up })
	if *shown != *up {
		gone := c.Now().Sub(*flipAt)
		if gone >= 210*time.Millisecond || c.Preferences().ReduceMotion {
			*shown = *up
		} else {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(210*time.Millisecond - gone)
		}
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hover := b.AnimateTo("hover", unit(b.Hovered()), ui.Snappy)
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	b.Style(s.ScaleX(max(0.03, width)), s.ScaleY(1)).Style(s.Translate(0, -t.Space(1.5)*hover))
	// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	b.Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 1 + 3*hover, Blur: 3 + 6*hover, Spread: 0, Color: s.Palette.Text.Alpha(0.08 + 0.06*hover)}))
	b.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(*shown)
		if *shown {
			face(k, w)
		} else {
			back()
		}
	})
	// TODO(mygo 1.0): this handler changes *up, *flips, *flipAt, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		*up = !*up
		*flips++
		*flipAt = c.Now()
		b.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("PlayingCard", "flipped", "up", *up)
	})
	return b
}
