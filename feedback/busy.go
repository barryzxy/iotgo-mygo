package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Busy is a spinner and text fading to done.
func Busy(busy func() bool, working, done string) ui.Element {
	c := ui.Current()
	if working == "" || done == "" {
		panic("feedback: Busy needs working and done text")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start)).Role(ui.RoleStatus).
		Label(func() string {
			if busy() {
				return working
			}
			return done
		})
	return root.Children(func() {
		ui.Box().Style(s.Width(t.Space(4)), s.Height(t.Space(4))).Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Show(busy, func() {
				Spinner(working, SpinnerOptions{Size: SpinSmall}).Style(fadeExit).Key("spin")
			}, func() {
				mark := ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Success)).Key("done")
				mark.Style(fadeExit)
			})
		})
		ui.Text(func() string {
			if busy() {
				return working
			}
			return done
		}).Style(s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{})
	})
}
