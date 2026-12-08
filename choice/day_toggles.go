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
	t := ui.Untrack(c.Theme)
	states := make([]*ui.Signal[bool], 7)
	for i := range states {
		states[i] = ptrBool(&days[i])
	}
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.AlignSelf(s.Start)).Label(label).FocusGroup(ui.Horizontal)
	return root.Children(func() {
		for i := range days {
			i := i
			state := states[i]
			b := ui.ToggleBase(state).Label(o.Names[i]).Tooltip(o.Names[i]).Style(s.Width(t.Space(9)), s.Height(t.Space(9))).Style(s.Radius(999)).Key(i)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				if state.Get() {
					return s.Palette.Accent
				}
				return s.Palette.Surface
			}, quick).Get), s.TextColor(ui.AnimateColorTo(func() s.Color {
				if state.Get() {
					return s.Palette.AccentText
				}
				return s.Palette.Text
			}, quick).Get), s.Hover(s.Background(s.Palette.SurfaceHover)), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
			kit.Press(b).Children(func() { ui.Text(o.Letters[i]).Style(s.FontWeight(s.Bold)) })
			kit.Change(b, sound.Toggle, func() {
				n := 0
				for _, on := range days {
					if on {
						n++
					}
				}
				root.SetChanged()
				kit.Log("DayToggles", "toggled", "count", n)
			})
		}
	})
}
