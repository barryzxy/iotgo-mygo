package data

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RowActions is a "…" button opening actions.
func RowActions(label string, actions []Action, chosen *int, open *bool) ui.Element {
	c := ui.Current()
	actionsValid("RowActions", actions)
	if label == "" || chosen == nil || open == nil || *chosen < -1 || *chosen >= len(actions) {
		panic("data: RowActions needs a label, a choice and open")
	}
	t := c.Theme()
	root := ui.Box().Style(s.NoShrink(true))
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Size(t.Space(8), t.Space(8)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).Expanded(*open)
		b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(*open || b.Hovered())), ui.Snappy)).Children(func() {
			ui.Icon(icon.Must("ellipsis")).Size(theme.IconSizePx, theme.IconSizePx)
		})
		menu(root, b, "RowActions", label, actions, open, func(i int) {
			*chosen = i
			sound.Play(sound.Select)
			kit.Log("RowActions", "chose", "index", i)
		})
	})
	return root
}
