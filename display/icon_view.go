package display

import (
	s "github.com/egoist/mygo/style"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/egoist/mygo/ui"
)

// IconViewOptions tune an IconView.
type IconViewOptions struct {
	// Size is the icon's edge in DIPs; zero is 16.
	Size float32
}

// IconView shows a Lucide icon with swapping content.
func IconView(name string, o IconViewOptions) ui.Element {
	c := ui.Current()
	if o.Size == 0 {
		o.Size = ui.Untrack(c.Theme).Space(4)
	}
	if !finite(float64(o.Size)) || o.Size <= 0 {
		panic("display: IconView size must be finite and positive")
	}
	return ui.Icon(icon.Must(name)).Style(s.Width(o.Size), s.Height(o.Size)).ContentTransition(ui.ContentTransition{})
}
