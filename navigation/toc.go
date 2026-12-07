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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Align(s.Stretch), s.Gap(t.Space(4))).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
	st := ui.Local(root, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
	var tops func() []float32
	active := 0
	root.Children(func() {
		tops = sectioned(st, headings, section)
		active = reading(tops(), st)
		// TODO(mygo 1.0): .Width(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		nav := ui.Column().Style(s.Width(t.Space(44)), s.NoShrink(true), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical)
		id := nav.ID()
		nav.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(2.5)))
			for i, h := range headings {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				b := kit.Press(ui.ButtonBase().Label(h).Style(s.Width(s.Fill)).Checked(i == active))
				fg := s.Palette.TextMuted
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if i == active || b.Hovered() {
					fg = s.Palette.Text
				}
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.TextColor(b.AnimateColor("fg", fg, ui.Snappy)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
						bar := ui.Box().Style(s.Width(2), s.Radius(999))
						if i == active {
							// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							bar.Background(s.Palette.Accent).Transition(glide(id))
						}
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(h).Style(s.SingleLine(true), s.Padding(t.Space(1), t.Space(2.5)))
					})
				})
				if kit.Clicked(b, sound.Tap) {
					st.ScrollTo(0, min(tops()[i], st.MaxY), ui.Smooth)
					root.SetChanged()
					kit.Log("TOC", "jumped", "index", i)
				}
			}
		})
	})
	kit.Settle(root, []float32{float32(active)}, func() []float32 { return []float32{float32(reading(tops(), st))} })
	return root
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// reading is the section the scroll has reached.
func reading(tops []float32, st *ui.ScrollState) int {
	if len(tops) > 1 && tops[len(tops)-1] == 0 {
		return 0
	}
	if st.MaxY > 0 && st.Y >= st.MaxY-1 {
		return len(tops) - 1
	}
	at := 0
	for i, top := range tops {
		if top <= st.Y+8 {
			at = i
		}
	}
	return at
}
