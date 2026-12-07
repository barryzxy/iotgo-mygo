package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MoreButton shows three dots and opens a menu.
func MoreButton(label string, targets []string, selected *int) ui.Element {
	c := ui.Current()
	if label == "" || len(targets) == 0 || selected == nil || *selected < -1 || *selected >= len(targets) {
		panic("button: MoreButton needs a label, targets and selection")
	}
	t := c.Theme()
	root := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Style(s.Width(t.Space(10)), s.Height(t.Space(10))))
	root.Children(func() { ui.Icon(icon.Must("ellipsis")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
	root.Menu(func(m *ui.Menu) {
		chosen := false
		for i, target := range targets {
			if m.Item(target).Chosen() {
				*selected = i
				root.SetChanged()
				kit.Log("MoreButton", "selected", "index", i)
				chosen = true
			}
		}
		if !chosen {
			sound.Play(sound.Open)
		}
	})
	return root
}
