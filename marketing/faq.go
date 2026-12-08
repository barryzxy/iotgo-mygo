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
	// The open question is mirrored in a signal: the row's colour, its
	// turning chevron and the collapse all bind to it.
	sel := ptrString(open)
	root.Children(func() {
		kit.CardHead("circle-help", o.Title, nil)
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2)))
		list.Children(func() {
			for i, q := range items {
				on := func() bool { return sel.Get() == q.Question }
				item := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleListItem).Key(strconv.Quote(q.Question))
				if i > 0 {
					item.Style(s.BorderWidth(1, 0, 0, 0)).Style(s.BorderColor(s.Palette.Border))
				}
				kit.Stagger(list, item, i).Children(func() {
					b := kit.Press(ui.ButtonBase().Label(q.Question).Checked(on).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(3), t.Space(2)), s.Radius(t.Radius)))
					bHot := kit.Hover(
						b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
					turn := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
					b.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
							ui.Text(q.Question).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on())) }, ui.Snappy).Get), s.Grow(1), s.MinWidth(0))
							chev := glyph("chevron-down", 16).Style(s.TextColor(s.Palette.TextMuted))
							chev.Style(s.Rotate(func() float32 { return 180 * turn.Get() }))
						})
					})
					b.OnClick(func() {
						next := q.Question
						if on() {
							next = ""
						}
						sel.Set(next)
						sound.Play(sound.Toggle)
						kit.Log("FAQ", "toggled", "index", i, "open", !on())
					})
					layout.Collapse(on, func() {
						kit.Muted(q.Answer).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.Padding(0, t.Space(2), t.Space(3), t.Space(2)), s.Wrap(true))
					})
				})
			}
		})
	})
	return root
}
