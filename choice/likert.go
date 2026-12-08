package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LikertOptions tune a Likert.
type LikertOptions struct {
	Labels []string
}

// Likert is a disagree to agree scale; -1 is unanswered.
func Likert(statement string, value *int, o LikertOptions) ui.Element {
	c := ui.Current()
	if len(o.Labels) == 0 {
		o.Labels = []string{"Strongly disagree", "Disagree", "Neutral", "Agree", "Strongly agree"}
	}
	distinct("Likert", o.Labels)
	if statement == "" || value == nil || *value < -1 || *value >= len(o.Labels) {
		panic("choice: Likert needs a statement and a value from -1 to len(Labels)-1")
	}
	t := ui.Untrack(c.Theme)
	sel := ptrInt(value)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		ui.Text(statement).Style(s.FontWeight(s.Bold))
		group := ui.RadioGroup(func() {
			for i, name := range o.Labels {
				i := i
				b := ui.RadioBase(sel, i).Label(name).Style(s.Grow(1), s.Basis(0), s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Padding(t.Space(2), t.Space(1)), s.Radius(t.Radius), s.Align(s.Center)).Key(i)
				b.Style(s.Dynamic(func() s.Attr {
					if sel.Get() == i {
						return s.Of(s.Background(s.Palette.Accent.Alpha(0.08)))
					}
					return s.Of(s.Hover(s.Background(s.Palette.SurfaceHover)))
				}), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
				b.Children(func() {
					dot(func() bool { return sel.Get() == i })
					ui.Text(name).Style(s.FontSize(t.Rem(0.85)), s.TextAlign(s.Center))
				})
				kit.Change(b, sound.Select, func() {
					root.SetChanged()
					kit.Log("Likert", "answered", "value", sel.Get())
				})
			}
		})
		group.Label(statement).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Start))
	})
}
