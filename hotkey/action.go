package hotkey

// Action 是一个可绑定快捷键的动作。它是显示与触发共用的唯一身份：
// 界面上的键帽、设置页的录制行、按键时的派发，都从同一条记录取，
// 于是用户改键之后不会有哪一处还留着旧键。
//
// Label 与 Hint 由宿主翻译好再传进来；本包不带翻译目录，与 components
// 的 HotkeyInputWords 同一个口径。
type Action struct {
	// ID 是稳定标识（"save"、"comm"），键位覆盖表以它为键，勿用文案当键。
	ID string
	// Group 是清单与设置页里的分组标题（"会话"、"屏幕"）。空则单组。
	Group string
	// Label 是动作名，进 tooltip、无障碍名与快捷键清单。
	Label string
	// Hint 是一句话说明，可空；清单里跟在动作名之后。
	Hint string
	// Default 是出厂键串（"mod+s"、"f1"），空表示默认不绑键。
	Default string
	// Enabled 报告此刻该不该做这个动作：派发端拿它决定听不听键，ActionButton
	// 拿它决定按钮灰不灰。nil 视为一直可用；页面态、连接态、选中行是否存在都在
	// 这个闭包里算，每帧重读一次。
	Enabled func() bool
	// Run 是动作本体。它改宿主状态即可，重绘由按键所在的那一帧带走。
	Run func()
	// Repeat 允许按键自动重复连续触发（步进、滚动类）。零值 false：
	// 一个开关、一次跳转，只吃第一次按下。
	Repeat bool
}

// Available 报告动作此刻能不能做。派发端拿它决定听不听键，显示端拿它决定按钮
// 灰不灰——两边读同一个闭包，才不会脸上已经灰了、键却偷偷把动作跑了一遍。
func (a Action) Available() bool { return a.Enabled == nil || a.Enabled() }

// sameChord 报告两个键串是否按同一组键（写法差异不算差异）。
// 解析不出键的串只与自身相等，免得两条坏值互相顶掉。
func sameChord(a, b string) bool {
	if a == b {
		return a != ""
	}
	aMods, aKey, aok := Binding(a, Auto)
	bMods, bKey, bok := Binding(b, Auto)
	return aok && bok && aMods == bMods && aKey == bKey
}
