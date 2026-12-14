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

// Export 是格式名及其复制的文本。
type Export struct{ Name, Data string }

// ExportMenu 展开格式；选定后将 data 复制到剪贴板。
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
	// 开合先镜像成信号，再同时交给按钮的读数与 menu：原先 `.Expanded(*open)` 与底色里的
	// `*open || bHot.Get()` 读的都是装配那一眼的值，短路还会把 hover 那一半也带下水。
	openSig := host(open)
	root := ui.Box().Style(s.NoShrink(true))
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))).Expanded(openSig.Get)
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(openSig.Get() || bHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("download")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(label)
		})
		menu(root, b, "ExportMenu", label, actions, openSig, func(i int) {
			*chosen = i
			c.WriteClipboard(exports[i].Data)
			sound.Play(sound.Pop)
			kit.Log("ExportMenu", "copied", "index", i, "bytes", len(exports[i].Data))
		})
	})
	return root
}
