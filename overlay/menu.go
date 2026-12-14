package overlay

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuItem 是一条标签、一个 Lucide 图标、一段快捷键文案、一个分组标题，以及它到底
// 能不能被取用。禁用是把这一行留着：藏掉宿主跑不动的行，会让菜单在光标底下
// 改变形状。那样的一行读起来就是纸上的一点墨，本来也不吃点击。
type MenuItem struct {
	Label, Icon, Keys, Group string
	Disabled                 bool
}

// Menu 是一颗按钮，点开一份成样式的条目列表。
func Menu(label string, list []MenuItem, chosen *int, open *bool) ui.Element {
	c := ui.Current()
	items("Menu", label, list, chosen)
	if open == nil {
		panic("overlay: Menu needs open")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	openSig := hostOpen(root, open)
	mark := hostInt(root, chosen)
	root.Children(func() {
		trigger := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(1.5)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))).Expanded(openSig)
		triggerHot := wireHover(trigger)
		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(openSig.Get() || triggerHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Text(label).Style(s.SingleLine(true))
			turn := ui.AnimateTo(func() float32 { return unit(openSig.Get()) }, ui.Snappy)
			ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Rotate(func() float32 { return 180 * turn.Get() }))
		})
		trigger.OnClick(func() {
			openSig.Set(!openSig.Get())
			root.SetChanged()
		})
		ui.PopoverBase(trigger, openSig, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.Padding(t.Space(1))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			entries(list, mark.Get, func(i int) {
				*chosen = i
				openSig.Set(false)
				sound.Play(sound.Select)
				kit.Log("Menu", "chose", "index", i)
			})
		})
		onClosed(openSig, func() { root.SetChanged() })
	})
	moved(openSig, "Menu", func() { sound.Play(sound.Open) }, nil)
	return root
}
