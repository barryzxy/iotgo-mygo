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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		for _, n := range names {
			// 视图只建一次：每个头像都在自己的位置上进场。
			row := ui.Box().Key(n)
			kit.Arrive(row, s.Transform{Scale: 0.5}, 0)
			row.Children(func() {
				display.AvatarStatus(n, nil, display.PresenceOnline)
			})
		}
	})
}
