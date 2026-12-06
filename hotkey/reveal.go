package hotkey

import (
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
func Revealed(c *ui.Context) bool {
	if revealMods == 0 || c == nil {
		return false
	}
	return c.Modifiers()&revealMods != 0 && !c.FocusTakesText()
}
