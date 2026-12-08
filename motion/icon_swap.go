package motion

import (
	s "github.com/egoist/mygo/style"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/egoist/mygo/ui"
)

// IconSwap shows the named Lucide icon, swapping in on change.
func IconSwap(name string) ui.Element {
	c := ui.Current()
	d := ui.Untrack(c.Theme).Space(6)
	return ui.Icon(icon.Must(name)).Style(s.Width(d), s.Height(d)).ContentTransition(ui.ContentTransition{})
}
