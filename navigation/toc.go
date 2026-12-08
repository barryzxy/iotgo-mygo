package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TOCOptions tune a TOC.
type TOCOptions struct {
	// Title heads the list of headings.
	Title string
}

// TOC lists headings beside their sections; the marker follows scrolling.
func TOC(label string, headings []string, section func(i int), o TOCOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(headings) == 0 || section == nil {
		panic(fmt.Sprintf("navigation: TOC %q needs headings and a section builder", label))
	}
	def(&o.Title, "On this page")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Align(s.Stretch), s.Gap(t.Space(4))).Label(label)
	st := ui.NewScrollState()
	// active is the section the scroll has reached; it moves every frame the
	// scroll settles, so the run of nav buttons redraws from this signal.
	active := ui.NewSignal(0)
	var tops func() []float32
	root.Children(func() {
		tops = sectioned(st, headings, section)
		nav := ui.Column().Style(s.Width(t.Space(44)), s.NoShrink(true), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical)
		id := nav.ID()
		nav.Children(func() {
			kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(2.5)))
			// Which heading is active changes with scrolling; rebuilding the buttons
			// lets the accent bar glide between them via the match on the nav id.
			ui.Dynamic(func() {
				cur := active.Get()
				for i, h := range headings {
					b := kit.Press(ui.ButtonBase().Label(h).Style(s.Width(s.Fill)).Checked(i == cur)).Key(i)
					hot := wireHover(b)
					fg := func() s.Color {
						if i == cur || hot.Get() {
							return s.Palette.Text
						}
						return s.Palette.TextMuted
					}
					b.Style(s.TextColor(fg), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
							bar := ui.Box().Style(s.Width(2), s.Radius(999))
							if i == cur {
								bar.Style(s.Background(s.Palette.Accent)).Style(glide(id))
							}
							ui.Text(h).Style(s.SingleLine(true), s.Padding(t.Space(1), t.Space(2.5)))
						})
					})
					kit.Click(b, sound.Tap, func() {
						st.ScrollTo(0, min(tops()[i], st.MaxY()), ui.Smooth)
						kit.Log("TOC", "jumped", "index", i)
					})
				}
			})
		})
	})
	// Follow the scroll: recompute the active section whenever the position moves.
	ui.Watch(func() int { return reading(tops(), st.Y(), st.MaxY()) }, func(now, _ int) { active.Set(now) })
	kit.Settle(root, []float32{float32(active.Peek())}, func() []float32 { return []float32{float32(reading(tops(), st.Y(), st.MaxY()))} })
	return root
}

// reading is the section the scroll has reached, given the current position y
// and how far it can go maxY. It reads plain floats so it stays testable
// without a laid-out scroll state.
func reading(tops []float32, y, maxY float32) int {
	if len(tops) > 1 && tops[len(tops)-1] == 0 {
		return 0
	}
	if maxY > 0 && y >= maxY-1 {
		return len(tops) - 1
	}
	at := 0
	for i, top := range tops {
		if top <= y+8 {
			at = i
		}
	}
	return at
}
