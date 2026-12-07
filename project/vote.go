package project

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoteOptions word the card; Vote formats each button's label.
type VoteOptions struct{ Title, Vote, Total, One, Top string }

// Vote adds dot votes on cards; cue Pop.
func Vote(cards []string, votes *[]int, o VoteOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Dot vote")
	def(&o.Vote, "Vote for %s")
	def(&o.Total, "%d votes")
	def(&o.One, "1 vote")
	def(&o.Top, "Top")
	if len(cards) == 0 || votes == nil || len(*votes) != len(cards) {
		panic(fmt.Sprintf("project: Vote %q needs one count per card", o.Title))
	}
	unique("Vote", cards)
	total, top := 0, 0
	for i, n := range *votes {
		if n < 0 || total > math.MaxInt-n {
			panic(fmt.Sprintf("project: Vote %q has an invalid count %d for %q", o.Title, n, cards[i]))
		}
		total += n
		top = max(top, n)
	}
	count := fmt.Sprintf(o.Total, total)
	if total == 1 {
		count = o.One
	}
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("vote", o.Title, func() { kit.Chip(count, s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(2.5)))
		list.Children(func() {
			for i, text := range cards {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(text)
				n := (*votes)[i]
				lead := n > 0 && n == top
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				row.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(lead)) }, ui.Snappy).Get))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Accent.Alpha(0.06), unit(lead)) }, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(text).Style(s.FontSize(t.Rem(0.82)), s.Grow(1), s.MinWidth(0))
							if lead {
								// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
								kit.Arrive(kit.Chip(o.Top, s.Palette.Accent), s.Transform{Scale: 0.7}, 0)
							}
						})
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
							for d := range min(n, 5) {
								kit.Arrive(ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.Radius(999), s.Background(s.Palette.Accent)), s.Transform{Scale: 0.3}, 0).Key(d)
							}
							if n > 5 {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(fmt.Sprintf("+%d", n-5)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
							}
						})
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.Accent, unit(lead))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprint(n)).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.NoShrink(true), s.TextColor(t.Text.Mix(t.Accent, unit(lead))))
					full := n == math.MaxInt || total == math.MaxInt
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Vote, text)).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).Disabled(full))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.Accent.Alpha(0.12).Mix(s.Palette.Accent.Alpha(0.22), unit(b.Hovered()))
					}, ui.Snappy).Get))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					b.Style(s.TextColor(s.Palette.Accent)).Children(func() { glyph("plus", 16) })
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					b.OnClick(func() {
						if !full {
							(*votes)[i]++
							root.SetChanged()
							sound.Play(sound.Pop)
							kit.Log("Vote", "voted", "index", i, "count", (*votes)[i])
						}
					})
				})
			}
		})
	})
	return root
}
