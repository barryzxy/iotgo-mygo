package marketing

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QA is one question and its answer.
type QA struct{ Question, Answer string }

// FAQOptions word the list.
type FAQOptions struct{ Title string }

// FAQ opens one answer at a time; cue Toggle.
func FAQ(items []QA, open *string, o FAQOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Frequently asked questions")
	questions := make([]string, len(items))
	for i, q := range items {
		if q.Answer == "" {
			panic(fmt.Sprintf("marketing: FAQ question %q needs an answer", q.Question))
		}
		questions[i] = q.Question
	}
	unique("FAQ", questions)
	if len(items) == 0 || open == nil || *open != "" && !slices.Contains(questions, *open) {
		panic(fmt.Sprintf("marketing: FAQ %q needs questions and an open one among them", o.Title))
	}
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("circle-help", o.Title, nil)
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2)))
		list.Children(func() {
			for i, q := range items {
				on := q.Question == *open
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(q.Question))
				item := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleListItem)
				if i > 0 {
					// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
					item.BorderWidth(1, 0, 0, 0).BorderColor(s.Palette.Border)
				}
				kit.Stagger(list, item, i).Children(func() {
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(q.Question).Checked(on).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(3), t.Space(2)), s.Radius(t.Radius)))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
					b.Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.Accent, unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(q.Question).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(t.Accent, unit(on))), s.Grow(1), s.MinWidth(0))
							chev := glyph("chevron-down", 16).Style(s.TextColor(s.Palette.TextMuted))
							// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
							// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
							chev.Rotate(180 * chev.AnimateTo("turn", unit(on), ui.Snappy))
						})
					})
					// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						next := q.Question
						if on {
							next = ""
						}
						*open = next
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("FAQ", "toggled", "index", i, "open", !on)
					})
					layout.Collapse(on, func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(q.Answer).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.Padding(0, t.Space(2), t.Space(3), t.Space(2)), s.Wrap(true))
					})
				})
			}
		})
	})
	return root
}
