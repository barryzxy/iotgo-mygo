package data

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RowActions 是打开操作菜单的「…」按钮。
func RowActions(label string, actions []Action, chosen *int, open *bool) ui.Element {
	c := ui.Current()
	actionsValid("RowActions", actions)
	if label == "" || chosen == nil || open == nil || *chosen < -1 || *chosen >= len(actions) {
		panic("data: RowActions needs a label, a choice and open")
	}
	t := ui.Untrack(c.Theme)
	// 与 ExportMenu 同一处坑：开合要先进信号，按钮的展开态与底色才跟弹层同步；
	// 直接在读数里写 *open，装配那一趟算完就再不跑。
	openSig := host(open)
	root := ui.Box().Style(s.NoShrink(true))
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).Expanded(openSig.Get)
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(openSig.Get() || bHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("ellipsis")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		})
		menu(root, b, "RowActions", label, actions, openSig, func(i int) {
			*chosen = i
			sound.Play(sound.Select)
			kit.Log("RowActions", "chose", "index", i)
		})
	})
	return root
}
