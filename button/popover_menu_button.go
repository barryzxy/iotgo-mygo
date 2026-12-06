package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// PopoverMenuButtonOptions tune a PopoverMenuButton.
type PopoverMenuButtonOptions = ui.PopoverMenuButtonOptions

// PopoverMenuButton is a MenuButton whose menu MyGo draws in the window itself,
// in the theme's look, as PopoverMenu draws a right-click's menu.
func PopoverMenuButton(c *ui.Context, label string, build func(m *ui.Menu), o PopoverMenuButtonOptions) ui.Element {
	if label == "" || build == nil {
		panic("button: PopoverMenuButton needs a label and a build")
	}
	t := c.Theme()
	b := textBase(c, label).Border(1, t.Border).Background(t.Surface)
	b.Children(func() { ui.Text(c, label).SingleLine() })
	b.PopoverMenuButton(build, o)
	if kit.Clicked(b, sound.Open) {
		kit.Log("PopoverMenuButton", "opened")
	}
	return b
}
