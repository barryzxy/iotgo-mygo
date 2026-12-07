package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SplitButton pairs a main action with a chevron menu.
func SplitButton(label string, targets []string, selected *int) (root, main ui.Element) {
	c := ui.Current()
	if len(targets) == 0 || selected == nil || *selected < -1 || *selected >= len(targets) {
		panic("button: SplitButton needs targets and valid selection")
	}
	t := c.Theme()
	root = ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Stretch))
	root.Children(func() {
		main = Solid(label).Style(s.Radius(t.Radius, 0, 0, t.Radius))
		chevron := textBase(label+" menu").Style(s.Height(s.Fill), s.Background(s.Palette.
			Accent), s.TextColor(s.Palette.
			AccentText), s.Radius(0, t.Radius, t.Radius, 0))
		chevron.Children(func() {
			ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		})
		chevron.Menu(func(m *ui.Menu) {
			chosen := false
			for i, target := range targets {
				if m.Item(target).Chosen() {
					*selected = i
					root.SetChanged()
					kit.Log("SplitButton", "selected", "index", i)
					chosen = true
				}
			}
			if !chosen {
				sound.Play(sound.Open)
			}
		})
	})
	return root, main
}
