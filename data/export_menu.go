package data

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Export is a format name and the text it copies.
type Export struct{ Name, Data string }

// ExportMenu opens formats; choosing one copies its data.
func ExportMenu(label string, exports []Export, chosen *int, open *bool) ui.Element {
	c := ui.Current()
	if label == "" || len(exports) == 0 || chosen == nil || open == nil || *chosen < -1 || *chosen >= len(exports) {
		panic(fmt.Sprintf("data: ExportMenu %q needs exports, a choice or -1, and open", label))
	}
	var actions []Action
	var names []string
	for _, e := range exports {
		actions = append(actions, Action{Label: e.Name, Icon: "copy"})
		names = append(names, e.Name)
	}
	unique("ExportMenu", label, names)
	t := c.Theme()
	root := ui.Box().Style(s.NoShrink(true))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))).Expanded(*open)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(*open || b.Hovered())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("download")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(label)
		})
		menu(root, b, "ExportMenu", label, actions, open, func(i int) {
			*chosen = i
			c.WriteClipboard(exports[i].Data)
			sound.Play(sound.Pop)
			kit.Log("ExportMenu", "copied", "index", i, "bytes", len(exports[i].Data))
		})
	})
	return root
}
