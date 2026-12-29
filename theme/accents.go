// accents.go 补齐强调色的派生角色：淡底、强调态的描边、拿强调色写字那一支。
//
// 库里三百多处手写着 s.Palette.Accent.Alpha(0.12) 这类字面数，不分明暗：同一
// 份额压在浅色页面上刚好，压到深色底上几乎看不出来，于是深色主题的选中行、
// chip 底、focus 垫色一律比浅色弱一截。参考实现（cyenoch/mygoui 的
// AccentSubtle）正是把这一档按明暗分开定：浅色 .13、深色 .2。
//
// 淡底那一支用 s.LightDark 成对交回，所以它仍是 token——引擎在绘制时按当帧
// 主题解，宿主换明暗不需要把子树重装配一轮。要跨色相混出来的那一支（描边）
// 做不到：style 明说 Palette 的 token 混合会当成黑色算，必须先解成实色，
// 于是它跟着 Palette() 走快照，换主题由 shell 的重装配那一轮带上。
package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccentWash 是强调色淡底的静止那一档：选中行、chip 底、focus 垫色、
// 半透的进度填充都取这一档。深色更浓，才在暗底上留出同样的一层。
var AccentWash = Shares{Light: .13, Dark: .2}

// AccentWashHover 与 AccentWashPress 是软底按钮（ButtonSoft）在静止之上的两级。
// 它们必须跟 AccentWash 一起按明暗标：只把静止那一档改成成对 token、悬停与按下
// 仍旧写 .18/.24，深色主题里就会出现静止 .20 、悬停 .18 的倒挂——一上手反而变淡。
var (
	AccentWashHover = Shares{Light: .18, Dark: .27}
	AccentWashPress = Shares{Light: .24, Dark: .34}
)

// accentSoftWash 在程开时就定下那一对 token：LightDark 按值认对，但每次调用都
// 要上锁查一次表，而迁移过来的调用点全在 s.Dynamic 的绘制轮里（button.Toggle、
// IconButton 那一族），钉在包变量上就是纯读。定在包变量上还有一个好处：它占
// 的那一对在任何窗口建起来之前就登记了，不会被别的包的临时配对挤到额度外。
var accentSoftWash = s.LightDark(
	s.Palette.Accent.Alpha(AccentWash.Light),
	s.Palette.Accent.Alpha(AccentWash.Dark),
)

// AccentSoft 返回强调色的淡底，明暗两档成对交回，绘制时按当帧主题解。
// 它替掉 s.Palette.Accent.Alpha(0.12) 那类不分明暗的字面数。
//
// 两个参数都是常量，所以一个进程里只占 LightDark 的一对：引擎认得 224 对且
// 从不回收，故这一支只能这么定死着用。要把份额随进度或动画连乘（形如
// Alpha(0.12 * unit(on))），就别走成对 token——每变一次字节值就白吃一对，
// 几百帧下来额度见底，此后所有 LightDark 静默按浅色显示。那种地方仍旧直接
// 写 s.Palette.Accent.Alpha(…)，它改的是 token 的 alpha 字节，不占额度。
// 同理，拿到一对 LightDark 后再 Mix 也是「每帧混一次就吃一对」，要混就在
// 包变量里混定。
func AccentSoft() s.Color { return accentSoftWash }

// accentSoftHover 与 accentSoftPress 把软底在静止之上的两级也定在包变量上：两档
// 都是固定份额，各自只占 LightDark 的一对，绘制轮里纯读。三档的升序由
// TestAccentSoftLadder 钉住。
var (
	accentSoftHover = s.LightDark(
		s.Palette.Accent.Alpha(AccentWashHover.Light),
		s.Palette.Accent.Alpha(AccentWashHover.Dark),
	)
	accentSoftPress = s.LightDark(
		s.Palette.Accent.Alpha(AccentWashPress.Light),
		s.Palette.Accent.Alpha(AccentWashPress.Dark),
	)
)

// AccentSoftHover 返回软底悬停那一档，与 AccentSoft 同系：两者取一个升序，
// 而升序必须在明暗两档各自成立。
func AccentSoftHover() s.Color { return accentSoftHover }

// AccentSoftPress 返回软底按下那一档。
func AccentSoftPress() s.Color { return accentSoftPress }

// AccentBorder 返回强调态的描边：把静止描边朝强调色拉一档，用于选中的卡片、
// 聚焦的输入框。整圈直接描 Accent 会把一块面板染成一颗按钮，拉一半既看得出
// 「这一张被选了」，又还属于主题的那套线。
//
// 它读当帧主题，交回的是实色而非 token：换主题要把用到它的那一块重画一轮
// （接 shell 的窗口由 Theme 钩子代劳）。
//
// 该谁来调：宿主自绘「这一张被选了」那圈线的时候（选中的卡片、聚焦的自定义
// 框）。库件自己的强调态描边另有其路——button.ButtonOutline 走
// borderInk(Palette.Border, Palette.Accent, Palette.AccentPressed)，choice/appkit/data
// 那几处 hover、focus 直接描 Palette.Accent——都是 token，引擎逐帧解，悬停与
// 按下才动得起来。这一支跨色相混合，做不成 token，只能交快照，所以不去顶替
// 上面那条链，只补它覆盖不到的「要混色才画得出的那圈线」。
func AccentBorder() s.Color {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	if t == nil {
		t = ui.LightTheme()
	}
	return StrongLine.Mix(t.Border, t.Accent, t.Dark)
}

// AccentInk 返回「用强调色写字」时的那一支：浅色下压暗、深色下抬亮，直到它
// 在面底色上够正文对比度。直接写 s.Palette.Accent 写字，浅底上的蓝、深底上的
// 紫这类中间光位的强调色常常差那 4.5 之外的一口气。
// 与 AccentBorder 同理，这是快照而不是 token。
//
// 该谁来调：宿主在面上写一句要拿强调色标出来的正文或说明。库件的强调色字
// （button 的 ink(Palette.Accent, …)、图标着色）仍是 token，为的是 hover/press 能
// 逐帧换色，且那些位置字够大、又是短动作名，差一点对比读得清；这一支多走的
// 那道对比校正（与 Colors.Tint 交出 badge 前景时同一个 readableInk）是给成句的字
// 准备的。
func AccentInk() s.Color {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	if t == nil {
		t = ui.LightTheme()
	}
	return readableInk(t.Accent, t.Surface, t.Text, t.Dark)
}
