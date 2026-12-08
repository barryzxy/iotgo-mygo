package typography

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BulletList staggers bulleted items into view.
func BulletList(items []string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
		for i, item := range items {
			row := ui.Row().Key(i).Style(s.Gap(t.Space(2)))
			kit.Arrive(row, s.Transform{Y: 4}, time.Duration(i)*40*time.Millisecond).Children(func() {
				kit.Muted("•")
				ui.Text(item).ContentTransition(ui.ContentTransition{})
			})
		}
	})
}
