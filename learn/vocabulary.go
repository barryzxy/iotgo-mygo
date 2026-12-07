package learn

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Word is a term; Tone is Hz, 0 for none.
type Word struct {
	Term, Reading, Meaning, Example string
	Tone                            float64
}

// VocabularyOptions word the list; Played, if set, counts tones.
type VocabularyOptions struct {
	Title, Count, Listen string
	Played               *int
}

// Vocabulary lists words; a row opens its example; cue Tap.
func Vocabulary(words []Word, open *int, o VocabularyOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Vocabulary")
	if open == nil || len(words) == 0 || *open < -1 || *open >= len(words) || o.Played != nil && *o.Played < 0 {
		panic(fmt.Sprintf("learn: Vocabulary %q needs words and an open row in range", o.Title))
	}
	terms := make([]string, len(words))
	for i, w := range words {
		if strings.TrimSpace(w.Meaning) == "" || w.Tone != 0 && !(w.Tone >= 20 && w.Tone <= 20000) {
			panic(fmt.Sprintf("learn: Vocabulary %q needs a meaning and a tone of 0 or 20–20000 Hz", w.Term))
		}
		terms[i] = w.Term
	}
	unique("Vocabulary", terms)
	def(&o.Count, "%d words")
	def(&o.Listen, "Listen to %s")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	played := ui.NewSignal(map[string]time.Time{})
	root.Children(func() {
		kit.CardHead("languages", o.Title, func() { kit.Chip(fmt.Sprintf(o.Count, len(words)), style.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(2)))
		list.Children(func() {
			for i, w := range words {
				on := *open == i
				item := ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius)).Key(strconv.Quote(w.Term))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				item.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(style.Palette.Accent.Alpha(0.07), unit(on)) }, ui.Snappy).Get))
				kit.Stagger(list, item, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						b := kit.Press(ui.ButtonBase().Label(w.Term).Style(style.Grow(1), style.MinWidth(0), style.Padding(t.Space(2), t.Space(2.5)), style.Radius(t.Radius), style.Align(style.Stretch)).Checked(on))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
							return style.Palette.Background.Alpha(0).Mix(t.SurfaceHover, unit(b.Hovered() && !on))
						}, ui.Snappy).Get))
						b.Children(func() {
							// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
								// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
									// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
										// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
										// TODO(mygo 1.0): .MaxWidth(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
										ui.Text(w.Term).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(t.Space(36)), style.SingleLine(true))
										if w.Reading != "" {
											// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
											kit.Muted(w.Reading).Style(style.FontSize(t.Rem(0.72)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
										}
									})
									// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									kit.Muted(w.Meaning).Style(style.FontSize(t.Rem(0.78)), style.Width(style.Fill), style.Wrap(true))
								})
								chev := glyph("chevron-down", 16).Style(style.TextColor(style.Palette.TextMuted))
								// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
								// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
								chev.Rotate(ui.AnimateTo(func() float32 { return 180 * unit(on) }, ui.Snappy).Get)
							})
						})
						// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						b.OnClick(func() {
							*open = i
							if on {
								*open = -1
							}
							root.SetChanged()
							sound.Play(sound.Tap)
							kit.Log("Vocabulary", "opened", "row", *open)
						})
						if w.Tone == 0 {
							return
						}
						s := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Listen, w.Term)).Style(style.Width(t.Space(9)), style.Height(t.Space(9))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.NoShrink(true))).Key("listen")
						fresh := c.Now().Sub((*played)[w.Term]) < 300*time.Millisecond
						if fresh {
							// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
							c.After(300*time.Millisecond - c.Now().Sub((*played)[w.Term]))
						}
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						s.Background(ui.AnimateColorTo(func() style.Color {
							return style.Palette.Accent.Alpha(0.1).Mix(style.Palette.Accent.Alpha(0.22), unit(s.Hovered() || fresh))
						}, ui.Snappy).Get)
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						s.TextColor(style.Palette.Accent)
						s.Children(func() {
							g := glyph("volume-2", 16)
							// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
							k := g.AnimateTo("bump", 1+0.25*unit(fresh), ui.Bouncy)
							g.Scale(k, k)
						})
						// TODO(mygo 1.0): this handler changes (*played)[w.Term], *o.Played, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						s.OnClick(func() {
							(*played)[w.Term] = c.Now()
							sound.PlayNote(w.Tone)
							if o.Played != nil && *o.Played < math.MaxInt {
								*o.Played++
								root.SetChanged()
							}
							kit.Log("Vocabulary", "listened", "row", i)
						})
					})
					layout.Collapse(on && w.Example != "", func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(0, t.Space(3), t.Space(2.5), t.Space(3))).Children(func() {
							// TODO(mygo 1.0): .Width(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Style(style.Width(t.Space(0.75)), style.Height(style.Fill), style.Radius(999), style.Background(style.Palette.Accent.Alpha(0.5)))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.TextMuted, 0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(w.Example).Style(style.FontSize(t.Rem(0.78)), style.TextColor(t.Text.Mix(t.TextMuted, 0.3)), style.Grow(1), style.MinWidth(0))
						})
					})
				})
			}
		})
	})
	return root
}
