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
	t := ui.Untrack(c.Theme)
	openAt := ptrInt(open)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("calendar-range", o.Title, nil)
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		list.Children(func() {
			for i, w := range weeks {
				on := func() bool { return openAt.Get() == i }
				ink := s.Palette.TextMuted
				switch {
				case w.Done:
					ink = s.Palette.Success
				case i == current:
					ink = s.Palette.Accent
				}
				item := ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius)).Key(strconv.Quote(w.Title))
				item.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover.Alpha(0.6), unit(on())) }, ui.Snappy).Get))
				kit.Stagger(list, item, i).Children(func() {
					b := kit.Press(ui.ButtonBase().Label(w.Title).Style(s.Width(s.Fill), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.Align(s.Stretch)).
						Expanded(on))
					bHot := kit.Hover(
						b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Alpha(0).Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
					b.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
							badge := ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.14)), s.TextColor(ink))
							badge.Children(func() {
								if w.Done {
									glyph("check", 16)
								} else {
									ui.Text(fmt.Sprint(i+1)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
								}
							})
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
								kit.Muted(fmt.Sprintf(o.Week, i+1)).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
								ui.Text(w.Title).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							})
							if i == current {
								kit.Chip(o.Now, s.Palette.Accent)
							}
							count := fmt.Sprintf(o.Topics, len(w.Topics))
							if len(w.Topics) == 1 {
								count = o.Topic
							}
							kit.Muted(count).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))

							// 1.0 里转角是样式属性，绑在「这一周开着」的读数上。
							glyph("chevron-down", 16).Style(s.TextColor(s.Palette.TextMuted), s.Rotate(func() float32 { return 180 * unit(on()) })).Key("chevron")
						})
					})
					b.OnClick(func() {
						cue := sound.Open
						if on() {
							openAt.Set(-1)
							cue = sound.Close
						} else {
							openAt.Set(i)
						}
						sound.Play(cue)
						kit.Log("Syllabus", "toggled", "week", i, "open", !on())
					})
					layout.Collapse(on, func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(0, t.Space(3), t.Space(3), t.Space(13))).Children(func() {
							for _, topic := range w.Topics {
								ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
									ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(ink))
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
