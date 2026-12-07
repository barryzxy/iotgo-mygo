package learn

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlashcardOptions word the card's two sides and its hint.
type FlashcardOptions struct{ Question, Answer, Hint string }

// Flashcard flips between question and answer; cue Swipe.
func Flashcard(front, back string, flipped *bool, o FlashcardOptions) ui.Element {
	c := ui.Current()
	if flipped == nil || strings.TrimSpace(front) == "" || strings.TrimSpace(back) == "" {
		panic(fmt.Sprintf("learn: Flashcard %q needs a front, a back and a side", front))
	}
	def(&o.Question, "Question")
	def(&o.Answer, "Answer")
	def(&o.Hint, "Click to flip")
	t := c.Theme()
	text := front
	if *flipped {
		text = back
	}
	// TODO(mygo 1.0): .MinHeight(t.Space(48)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Label(text).Style(s.Width(s.Fill), s.MinHeight(t.Space(48)), s.Radius(t.Radius*1.5)).Checked(*flipped)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	flips := ui.Local(b, "flips", func() int { return 0 })
	flipAt := ui.Local(b, "at", func() time.Time { return time.Time{} })
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	width := b.Keyframes("flip", []ui.Keyframe{{Value: 1}, {At: 180 * time.Millisecond, Value: 0, Ease: ui.EaseIn},
		{At: 360 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{Run: uint64(*flips)})
	if *flips == 0 {
		width = 1
	}
	// The shown side turns over once the card is edge-on.
	shown := ui.NewSignal[bool](*flipped)
	if shown.Peek() != *flipped {
		gone := c.Now().Sub(*flipAt)
		if gone >= 180*time.Millisecond || c.Preferences().ReduceMotion {
			shown.Set(*flipped)
		} else {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(180*time.Millisecond - gone)
		}
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hover := b.AnimateTo("hover", unit(b.Hovered()), ui.Snappy)
	ink := s.Palette.Accent
	if shown.Peek() {
		ink = s.Palette.Success
	}
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	b.Style(s.ScaleX(max(0.03, width)), s.ScaleY(1)).Style(s.Translate(0, -t.Space(1)*hover))
	// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(ink.Alpha(0.06), unit(shown.Peek())) }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink, 0.5*unit(shown.Peek())+0.3*hover) }, ui.Snappy).Get)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 1 + 3*hover, Blur: 3 + 6*hover, Spread: 0, Color: s.Palette.Text.Alpha(0.06 + 0.05*hover)}))
	b.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(shown.Peek())
		side, body, mark := o.Question, front, "circle-help"
		if shown.Peek() {
			side, body, mark = o.Answer, back, "lightbulb"
		}
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(t.Space(4)), s.Gap(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(ink)).Children(func() {
				glyph(mark, 14)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(side).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
			})
			ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(body).Style(s.FontSize(t.Rem(1.15)), s.FontWeight(s.Bold), s.TextAlign(s.Center), s.Width(s.Fill))
			})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
				glyph("repeat", 12)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Hint).Style(s.FontSize(t.Rem(0.68)), s.MinWidth(0), s.SingleLine(true))
			})
		})
	})
	// TODO(mygo 1.0): this handler changes *flipped, *flips, *flipAt, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		*flipped = !*flipped
		*flips++
		*flipAt = c.Now()
		b.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("Flashcard", "flipped", "answer", *flipped)
	})
	return b
}
