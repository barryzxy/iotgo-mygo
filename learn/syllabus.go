package learn

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Week is one syllabus week; done weeks lead.
type Week struct {
	Title  string
	Topics []string
	Done   bool
}

// SyllabusOptions word the list; Week takes a number.
type SyllabusOptions struct{ Title, Week, Topics, Topic, Now string }

// Syllabus folds weeks open to their topics; cues Open, Close.
func Syllabus(weeks []Week, open *int, o SyllabusOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Syllabus")
	if open == nil || len(weeks) == 0 || *open < -1 || *open >= len(weeks) {
		panic(fmt.Sprintf("learn: Syllabus %q needs weeks and an open week in range", o.Title))
	}
	titles := make([]string, len(weeks))
	current := len(weeks)
	for i, w := range weeks {
		if len(w.Topics) == 0 {
			panic(fmt.Sprintf("learn: Syllabus week %q needs topics", w.Title))
		}
		unique("Syllabus", w.Topics)
		if w.Done && current < i {
			panic(fmt.Sprintf("learn: Syllabus week %q is done after an open one", w.Title))
		}
		if !w.Done && current == len(weeks) {
			current = i
		}
		titles[i] = w.Title
	}
	unique("Syllabus", titles)
	def(&o.Week, "Week %d")
	def(&o.Topics, "%d topics")
	def(&o.Topic, "1 topic")
	def(&o.Now, "This week")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("calendar-range", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		list.Children(func() {
			for i, w := range weeks {
				on := *open == i
				ink := s.Palette.TextMuted
				switch {
				case w.Done:
					ink = s.Palette.Success
				case i == current:
					ink = s.Palette.Accent
				}
				item := ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius)).Key(strconv.Quote(w.Title))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				item.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.SurfaceHover.Alpha(0.6), unit(on)) }, ui.Snappy).Get))
				kit.Stagger(list, item, i).Children(func() {
					// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(w.Title).Style(s.Width(s.Fill), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.Align(s.Stretch)).
						Expanded(on))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Background.Alpha(0).Mix(t.SurfaceHover, unit(b.Hovered())) }, ui.Snappy).Get))
					b.Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .Background(ink.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							badge := ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.14)), s.TextColor(ink))
							badge.Children(func() {
								c.Key(w.Done)
								if w.Done {
									glyph("check", 16)
								} else {
									// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									ui.Text(fmt.Sprint(i+1)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
								}
							})
							// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(fmt.Sprintf(o.Week, i+1)).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(w.Title).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							})
							if i == current {
								kit.Chip(o.Now, s.Palette.Accent)
							}
							count := fmt.Sprintf(o.Topics, len(w.Topics))
							if len(w.Topics) == 1 {
								count = o.Topic
							}
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(count).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
							c.Key("chevron")
							chev := glyph("chevron-down", 16).Style(s.TextColor(s.Palette.TextMuted))
							// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
							// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
							chev.Rotate(ui.AnimateTo(func() float32 { return 180 * unit(on) }, ui.Snappy).Get)
						})
					})
					// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						cue := sound.Open
						*open = i
						if on {
							*open, cue = -1, sound.Close
						}
						root.SetChanged()
						sound.Play(cue)
						kit.Log("Syllabus", "toggled", "week", i, "open", !on)
					})
					layout.Collapse(on, func() {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(0, t.Space(3), t.Space(3), t.Space(13))).Children(func() {
							for _, topic := range w.Topics {
								// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
									ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(ink))
									// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									ui.Text(topic).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
								})
							}
						})
					})
				})
			}
		})
	})
	return root
}
