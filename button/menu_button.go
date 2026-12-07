package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuButton is a labeled button that opens the menu build writes.
// Changed reports the click that opened it; items report through build.
func MenuButton(label string, build func(m *ui.Menu)) ui.Element {
	if label == "" || build == nil {
		panic("button: MenuButton needs a label and a build")
	}

	b := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	b.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	b.Menu(build)
	kit.Click(b, sound.Open, func() {
		kit.Log("MenuButton", "opened")
	})
	return b
}
