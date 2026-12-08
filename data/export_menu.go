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
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.NoShrink(true))
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))).Expanded(*open)
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(*open || bHot.Get())) }, ui.Snappy).Get)).Children(func() {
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
