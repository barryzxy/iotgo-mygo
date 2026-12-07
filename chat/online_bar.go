package chat

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OnlineBar shows avatars of who is online; new ones pop.
func OnlineBar(label string, names []string) ui.Element {
	c := ui.Current()
	if label == "" || len(names) == 0 {
		panic(fmt.Sprintf("chat: OnlineBar %q needs a label and names", label))
	}
	seen := map[string]bool{}
	for _, n := range names {
		if n == "" || seen[n] {
			panic(fmt.Sprintf("chat: OnlineBar %q names must be unique and not empty", label))
		}
		seen[n] = true
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	known := ui.Local(root, "known", func() map[string]bool { return map[string]bool{} })
	return root.Children(func() {
		for _, n := range names {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(n)
			_, was := (*known)[n]
			row := ui.Box()
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *ui.Local(row, "fresh", func() bool { return !was }) {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(row, s.Transform{Scale: 0.5}, 0)
			}
			row.Children(func() {
				display.AvatarStatus(n, nil, display.PresenceOnline)
			})
		}
		for _, n := range names {
			(*known)[n] = true
		}
		for n := range *known {
			if !seen[n] {
				delete(*known, n)
			}
		}
	})
}
