package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// MenuButton is a labeled button that opens the menu build writes.
// Changed reports the click that opened it; items report through build.
func MenuButton(c *ui.Context, label string, build func(m *ui.Menu)) ui.Element {
	if label == "" || build == nil {
		panic("button: MenuButton needs a label and a build")
	}
	t := c.Theme()
	b := textBase(c, label).Border(1, t.Border).Background(t.Surface)
	b.Children(func() { ui.Text(c, label).SingleLine() })
	b.Menu(build)
	if kit.Clicked(b, sound.Open) {
		kit.Log("MenuButton", "opened")
	}
	return b
}
