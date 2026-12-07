package content

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Helpful is a page vote.
type Helpful int

// Votes.
const (
	Unrated Helpful = iota
	Helped
	NotHelped
)

// WasHelpfulOptions word the question and answers.
type WasHelpfulOptions struct{ Question, Yes, No, Thanks string }

// WasHelpful asks yes or no about a page; cue Pop.
func WasHelpful(vote *Helpful, o WasHelpfulOptions) ui.Element {
	c := ui.Current()
	def(&o.Question, "Was this page helpful?")
	def(&o.Yes, "Yes")
	def(&o.No, "No")
	def(&o.Thanks, "Thanks for the feedback.")
	if vote == nil || *vote < Unrated || *vote > NotHelped {
		panic(fmt.Sprintf("content: WasHelpful %q needs a known vote", o.Question))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad())).Role(ui.RoleGroup)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		line := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center))
		seen := line.LayoutBounds().W
		kit.Settle(line, []float32{seen}, func() []float32 { return []float32{line.LayoutBounds().W} })
		// Labels get the line less pill padding and icon.
		room := t.Space(30)
		if seen > 0 {
			room = max(t.Space(6), seen-t.Space(10))
		}
		line.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Basis(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Question).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Grow(1), s.Basis(t.Space(40)), s.MinWidth(0))
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("answers")
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(max(seen, t.Space(30))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2)), s.MinWidth(0), s.MaxWidth(max(seen, t.Space(30)))).Children(func() {
				for _, a := range [2]struct {
					v          Helpful
					text, mark string
				}{{Helped, o.Yes, "thumbs-up"}, {NotHelped, o.No, "thumbs-down"}} {
					on := *vote == a.v
					ink := s.Palette.Success
					if a.v == NotHelped {
						ink = s.Palette.Danger
					}
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(a.text).Checked(on).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(ink.Alpha(0.14), unit(on)), ui.Snappy))
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					b.Border(1, b.AnimateColor("line", t.Border.Mix(ink, unit(on)), ui.Snappy))
					b.Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							c.Key(on)
							// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(ink, unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							mk := glyph(a.mark, 14).Style(s.TextColor(t.TextMuted.Mix(ink, unit(on))))
							if on {
								// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
								kit.Arrive(mk, s.Transform{Scale: 0.5, Rotate: -20}, 0)
							}
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .TextColor(t.Text.Mix(ink, unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .MaxWidth(room) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(a.text).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(ink, unit(on))), s.NoShrink(true), s.MaxWidth(room), s.SingleLine(true))
						})
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && !on {
						*vote = a.v
						root.SetChanged()
						sound.Play(sound.Pop)
						kit.Log("WasHelpful", "vote", "value", int(a.v))
					}
				}
			})
		})
		if *vote != Unrated {
			c.Key("thanks")
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Arrive(kit.Muted(o.Thanks).Style(s.FontSize(t.Rem(0.78)), s.Width(s.Fill), s.Wrap(true)), s.Transform{Y: t.Space(1)}, 0)
		}
	})
}
