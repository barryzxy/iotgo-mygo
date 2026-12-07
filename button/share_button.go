package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShareButton opens share targets with an open cue.
func ShareButton(label string, targets []string, selected *int) ui.Element {
	if len(targets) == 0 || selected == nil || *selected < -1 || *selected >= len(targets) {
		panic("button: ShareButton needs targets and valid selection")
	}

	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	root.Children(func() {
		ui.Icon(icon.Must("share-2")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		ui.Text(label).Style(s.SingleLine(true))
	})
	root.Menu(func(m *ui.Menu) {
		chosen := false
		for i, target := range targets {
			if m.Item(target).Chosen() {
				*selected = i
				root.SetChanged()
				kit.Log("ShareButton", "selected", "index", i)
				chosen = true
			}
		}
		if !chosen {
			sound.Play(sound.Open)
		}
	})
	return root
}
