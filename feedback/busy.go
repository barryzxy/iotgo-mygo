package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Busy is a spinner and text fading to done.
func Busy(busy bool, working, done string) ui.Element {
	c := ui.Current()
	if working == "" || done == "" {
		panic("feedback: Busy needs working and done text")
	}
	t := c.Theme()
	text := done
	if busy {
		text = working
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start)).Role(ui.RoleStatus).Label(text)
	return root.Children(func() {
		ui.Box().Style(s.Width(t.Space(4)), s.Height(t.Space(4))).Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			if busy {
				Spinner(working, SpinnerOptions{Size: SpinSmall}).Transition(fade).Key("spin")
				return
			}
			mark := ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Success)).Key("done")
			mark.Transition(fade)
		})
		ui.Text(text).Style(s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{})
	})
}
