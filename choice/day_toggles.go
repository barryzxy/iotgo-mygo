package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DayTogglesOptions tune DayToggles.
type DayTogglesOptions struct {
	// Letters show and Names name the days, Sunday first.
	Letters, Names [7]string
}

// DayToggles is weekday letters, each toggled on or off.
func DayToggles(label string, days *[7]bool, o DayTogglesOptions) ui.Element {
	c := ui.Current()
	if label == "" || days == nil {
		panic("choice: DayToggles needs a label and days")
	}
	if o.Letters == ([7]string{}) {
		o.Letters = [7]string{"S", "M", "T", "W", "T", "F", "S"}
	}
	if o.Names == ([7]string{}) {
		o.Names = [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	}
	distinct("DayToggles", o.Names[:])
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.AlignSelf(s.Start)).Label(label).FocusGroup(ui.Horizontal)
	return root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i := range days {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): ui.ToggleBase takes a signal in 1.0, not a pointer: keep days[i] in a *ui.Signal and pass it
			b := ui.ToggleBase(&days[i]).Label(o.Names[i]).Tooltip(o.Names[i]).Size(t.Space(9), t.Space(9)).Style(s.Radius(999))
			bg, fg := s.Palette.Surface, s.Palette.Text
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if days[i] {
				bg, fg = s.Palette.Accent, s.Palette.AccentText
			} else if b.Hovered() {
				bg = s.Palette.SurfaceHover
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(b.AnimateColor("bg", bg, quick)).TextColor(b.AnimateColor("fg", fg, quick))
			kit.Press(b).Children(func() { ui.Text(o.Letters[i]).Style(s.FontWeight(s.Bold)) })
			if kit.Changed(b, sound.Toggle) {
				n := 0
				for _, on := range days {
					if on {
						n++
					}
				}
				root.SetChanged()
				kit.Log("DayToggles", "toggled", "count", n)
			}
		}
	})
}
