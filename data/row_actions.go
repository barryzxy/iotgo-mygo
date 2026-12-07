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
		b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).Expanded(*open)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(*open || b.Hovered())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("ellipsis")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		})
		menu(root, b, "RowActions", label, actions, open, func(i int) {
			*chosen = i
			sound.Play(sound.Select)
			kit.Log("RowActions", "chose", "index", i)
		})
	})
	return root
}
