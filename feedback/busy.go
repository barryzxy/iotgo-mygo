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
		ui.Box().Size(t.Space(4), t.Space(4)).Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			if busy {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("spin")
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				Spinner(working, SpinnerOptions{Size: SpinSmall}).Transition(fade)
				return
			}
			c.Key("done")
			mark := ui.Icon(icon.Must("check")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.Success))
			mark.Transition(fade)
		})
		ui.Text(text).Style(s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{})
	})
}
