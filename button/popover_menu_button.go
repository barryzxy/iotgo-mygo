package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PopoverMenuButtonOptions tune a PopoverMenuButton.
type PopoverMenuButtonOptions = ui.PopoverMenuButtonOptions

// PopoverMenuButton is a MenuButton whose menu MyGo draws in the window itself,
// in the theme's look, as PopoverMenu draws a right-click's menu.
func PopoverMenuButton(label string, build func(m *ui.Menu), o PopoverMenuButtonOptions) ui.Element {
	if label == "" || build == nil {
		panic("button: PopoverMenuButton needs a label and a build")
	}

	b := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	b.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	b.PopoverMenuButton(build, o)
	kit.Click(b, sound.Open, func() {
		kit.Log("PopoverMenuButton", "opened")
	})
	return b
}
