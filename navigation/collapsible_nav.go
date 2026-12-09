package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CollapsibleNavOptions 调整 CollapsibleNav。
type CollapsibleNavOptions struct {
	// Collapse 与 Expand 是折叠按钮文案。
	Collapse, Expand string
}

// CollapsibleNav 把侧栏收成图标。open 存在 signal
// 镜像宿主 *bool；单一 ui.AnimateTo spring 同时驱动列宽
// 与标签淡出，折叠动画无需逐帧重建。
func CollapsibleNav(label string, list []NavItem, active *int, open *bool, o CollapsibleNavOptions) ui.Element {
	items("CollapsibleNav", label, list, active)
	if open == nil {
		panic("navigation: CollapsibleNav needs an open state")
	}
	def(&o.Collapse, "Collapse")
	def(&o.Expand, "Expand")
	t := ui.Untrack(ui.Current().Theme)
	narrow, wide := t.Space(16), t.Space(56)
	root := ui.Column().Style(s.Gap(t.Space(0.5)), s.Padding(t.Space(2)), s.Overflow(s.Clip)).FocusGroup(ui.Vertical).Label(label)
	isOpen := ptrBool(open)
	k := ui.AnimateTo(func() float32 { return unit(isOpen.Get()) }, ui.Bouncy)
	root.Style(s.Width(func() float32 { return narrow + (wide-narrow)*k.Get() })).Children(func() {
		ui.Dynamic(func() {
			on := isOpen.Get()
			name, glyph := o.Expand, "panel-left-open"
			if on {
				name, glyph = o.Collapse, "panel-left-close"
			}
			b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(s.Fill), s.Radius(t.Radius),
				s.Background(s.Palette.SurfaceHover.Alpha(0)),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})).Expanded(on)).Key("toggle")
			b.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetRow.Pad()), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					ui.Text(name).Style(s.SingleLine(true), s.TextColor(s.Palette.TextMuted), s.Opacity(func() float32 { return k.Get() }))
				})
			})
			kit.Click(b, sound.Toggle, func() {
				isOpen.Set(!isOpen.Peek())
				kit.Log("CollapsibleNav", "toggled", "open", isOpen.Peek())
			})
		})
		navList("CollapsibleNav", root, list, active, func() float32 { return 1 - k.Get() })
	})
	return root
}
