package motion

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RollingDigits shows value in large digits that roll on change.
func RollingDigits(read func() int64) ui.Element {
	if read == nil {
		panic("motion: RollingDigits needs a value")
	}
	t := ui.Untrack(ui.Current().Theme)
	return ui.Box().Style(s.FontSize(t.Rem(2)), s.FontWeight(s.Bold)).Children(func() {
		ui.DynamicOn(read, func(v int64) {
			ui.Text(strconv.FormatInt(v, 10)).Style(s.FontFeatures("tnum")).ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
}
