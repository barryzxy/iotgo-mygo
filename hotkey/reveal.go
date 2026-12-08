package hotkey

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 悬浮揭示：组合键不占控件的脸，按住一个「揭示键」时全窗口把它浮出来。
// 判定是无状态的——每帧现读 c.Modifiers()，MyGo 保证修饰键变化时会重绘，
// 所以这里不存元素、不存计时器，也就没有跨帧状态错乱的可能。

// revealMods 是揭示键，默认 Alt。它是全应用的约定而不是每帧状态，
// 因此允许做成包级变量：宿主启动时改一次，测试里改掉再 cleanup 还原。
var revealMods = ui.Alt

// SetRevealMods 换掉揭示键（如让给 Cmd，或设 0 关掉悬浮揭示）。
func SetRevealMods(m ui.Modifiers) { revealMods = m }

// RevealMods 返回当前的揭示键。
func RevealMods() ui.Modifiers { return revealMods }

// Revealed 报告此刻是否处于揭示态：揭示键被按住，且焦点不在吃文本的控件上
// （在输入框里按住 Alt 不该把满屏键帽浮出来挡住打字）。组件画组合键徽标、
// 宿主铺悬浮层，都读它这一个判断。
func Revealed() bool {
	c := ui.Current()
	if revealMods == 0 || c == nil {
		return false
	}
	// 这一句必须留在追踪里：它在 ui.Show 的条件里被读，按一下揭示键，
	// 条件要重算、浮层才出现。包 Untrack 会让按住 Alt 一动不动。
	return c.Modifiers()&revealMods != 0 && !c.FocusTakesText()
}

// Float 把组合键键帽浮到 anchor 下方，仅在揭示态出现。走 ui.Overlay 而不参与
// 布局：按住揭示键时整排工具条不会一起抖一下。
//
// anchor 只在当前绘制轮里有效，所以必须与控件同帧调用，不要存到下一帧。
func Float(anchor ui.Element, keys string, p Options) {
	if Kind(keys) != ShapeChord || anchor == (ui.Element{}) {
		return
	}
	ui.Show(func() bool { return Revealed() }, func() {
		c := ui.Current()
		t := ui.Untrack(c.Theme)
		bg, fg := s.Palette.Inverse, s.Palette.InverseText
		if bg == (s.Color{}) {
			bg, fg = s.Palette.Text, s.Palette.Background
		}
		if p.Color == (s.Color{}) {
			p.Color = fg
		}
		// 1.0 的 AttachTo 把面板摆在 anchor 的一侧，原来的 .Margin(t.Space(1)) 做的是同一件事
		// ——它就是两侧的那道缝，所以收进 Placement.Offset，不再挂在键帽的样式上（挂在样式上
		// 会把键帽本身撑大，缝也就不只是缝了）。
		ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom, Offset: t.Space(1)}, func(ui.Element) {
			Caps(keys, p).Style(s.Padding(2, 0, 2, 0), s.Radius(t.Radius), s.Background(bg), s.TextColor(fg))
		})
	})
}
