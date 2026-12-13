package media

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// opener is a pill whose chevron turns; text follows the chosen item.
func opener(name string, text func() string, open *ui.Signal[bool]) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 无障碍名要带上选中的那一项（"Speed: 1×"）：1.0 里按钮的名字只认 Label，
	// 里面那颗 Numeric 是另一个节点，拼不进名字，所以这里用绑定读选项文字。
	b := kit.Press(ui.ButtonBase().Label(func() string { return name + ": " + text() }).Tooltip(name).Style(s.AlignSelf(s.Start), s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border))).
		Expanded(open)
	bHot := kit.Hover(b)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get() || open.Get())) }, ui.Snappy).Get))
	return b.Children(func() {
		// 名字读信号：选完一项只换字，不重挂整颗按钮。
		kit.Numeric(text).ContentTransition(ui.ContentTransition{Numeric: true})
		ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx),
			s.Rotate(func() float32 { return 180 * unit(open.Get()) }),
			ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}))
	})
}

// menu lists names under trigger, checking one: sel and shown are the mirrors
// the component shares with the trigger, so both read one state.
func menu(trigger ui.Element, component, label string, names []string, sel *ui.Signal[int], shown *ui.Signal[bool]) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	kit.TrackOpen(shown)
	trigger.OnClick(func() {
		shown.Set(!shown.Get())
		trigger.SetChanged()
		if shown.Get() {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
		kit.Log(component, "toggled", "open", shown.Get())
	})
	ui.PopoverBase(trigger, shown, func(panel ui.Element) {
		panel.Style(s.Margin(t.Space(1), 0, 0, 0), s.MinWidth(t.Space(36)), s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: t.Space(2), Blur: t.Space(6), Spread: 0, Color: kit.Shade(0.16)}), s.Origin(0, 0)).
			Role(ui.RoleMenu).Label(label)
		kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
		// 勾在哪一行由选中项决定：换一项就换勾与起步焦点，整列跟着换 Key 重建。
		ui.DynamicOn(sel.Get, func(chosen int) {
			ui.Column().Style(s.Width(s.Fill)).FocusGroup(ui.Vertical).Children(func() {
				for i, name := range names {
					i, name := i, name
					item := kit.Press(ui.ButtonBase().Label(name).Checked(func() bool { return i == sel.Get() }).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))).Key(i)
					itemHot := kit.Hover(item)
					item.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(itemHot.Get())) }, ui.Snappy).Get)).Children(func() {
						ui.Box().Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.NoShrink(true)).Children(func() {
							if i == chosen {
								kit.Arrive(ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(s.Palette.Accent)), s.Transform{Scale: 0.4}, 0)
							}
						})
						ui.Text(name).Style(s.SingleLine(true))
					})
					if i == chosen {
						item.AutoFocus()
					}
					item.OnClick(func() {
						sel.Set(i)
						shown.Set(false)
						trigger.SetChanged()
						sound.Play(sound.Select)
						kit.Log(component, "chose", "index", i)
					})
				}
			})
		})
	})
}
