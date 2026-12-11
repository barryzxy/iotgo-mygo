package notebook

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ink 是画一扇笔记本窗口要用的那几支颜色，从主题的语义色派生。
//
// 为什么本包不直接写 theme.Colors.Foreground：调用点散在两千行里，说的是「次要文字」
// 「细边框」「侧栏底」这一层意思，而 theme 的字段名跟着设计系统走（MutedForeground、
// Border、Muted），一行 style.TextColor(...) 里塞三个陌生名字，读的人得先翻译一遍。
// 这一层不做别的，只是把主题里那一个含义换成窗口这边一直在说的那个词——它不持色值，
// 每次现取，所以明暗、强调色、高对比度换了立刻生效。
//
// faint 是这一层唯一真正「造」出来的一档：主题只到 MutedForeground，而树里的计数、
// 行宽提示这些字比次要文字还要退一步。这里按 alpha 合成，不回到硬编码 hex——那是
// theme 包存在的理由（「同一个含义在库里只有一个来源」）。
type ink struct {
	// text 是正文与标题的墨色。
	text style.Color
	// muted 是次要文字：说明、单位、树里那句「几篇几层」。
	muted style.Color
	// faint 是退到几乎不抢戏的那一档，只在「不说也不影响」的地方用。
	faint style.Color
	// hairline 是 1 DIP 的分隔与描边。
	hairline style.Color
	// sidebar 是侧栏与内嵌凹槽的底，比页面暗一点（深色主题里亮一点）。
	sidebar style.Color
	// accent 是用户选的强调色：选中那一行、专注那一块、当前分区。
	accent style.Color
	// hover 是悬停底。
	hover style.Color

	// 下面几支是窗口里偶尔要说的一句话，含义与 theme 一一对应，不再解释。
	bg       style.Color
	dim      style.Color
	edge     style.Color
	press    style.Color
	selected style.Color
	onAccent style.Color
	danger   style.Color
	warning  style.Color
	success  style.Color
	dark     bool
}

// nw.ink 取当前这一扇窗口要用的那几支色。主题从哪来只有一条路：Book.themeFn——先问宿主
// 接进来的那一份，没接才读当前那一帧（ui.Current，出了绘制轮次会 panic）。
//
// 为什么不是一个包级函数：本包有几条路是在画帧之外被叫到的（一次格式化之后要聚焦那一块、
// 导出那一路要算一张图），包级的写法等于假定「现在正有一帧在跑」，而那正是上面那几条路
// 给不了的。颜色在这一层从来只是顺带，不该把一条逻辑路径绑在绘制轮次上。
func (nw *Window) ink() ink { return nw.a.ink() }

// themeFn 是窗口这一头的同一个入口：有几处不止要那几支色，还要拿着主题本身去问高度与
// 字号（块菜单、补全那一带），那也一样只从宿主那一份主题走。
func (nw *Window) themeFn() *ui.Theme { return nw.a.themeFn() }

// inkOfTheme 从一份主题派生那几支色。t 为空（宿主没接 Theme、又恰好不在绘制轮次里）就退
// 到亮色主题：宁可导出那一张图的颜色偏一档，也不能让那条路断在这里。
//
// 走 PaletteOf 而不是 Palette 只为了多拿 t.Dark 那一格：主题在「是不是深色」这件事上
// 是唯一权威，而 theme.Colors 没把这个判断透出来（它自己内部用），本包那几处
// 「深色里把某支色抬高一点」的分支就得直接读它，不再拿亮度反推一遍。
func inkOfTheme(t *ui.Theme) ink {
	if t == nil {
		t = ui.LightTheme()
	}
	c := theme.PaletteOf(t)
	return ink{
		text:     c.Foreground,
		muted:    c.MutedForeground,
		faint:    c.MutedForeground.Alpha(0.72),
		hairline: c.Border,
		sidebar:  c.Muted,
		accent:   c.Accent,
		hover:    c.SubtleHover,
		bg:       c.Background,
		dim:      c.Muted,
		edge:     c.BorderStrong,
		press:    c.SubtlePress,
		selected: c.Selected,
		onAccent: c.AccentFg,
		danger:   c.Danger,
		warning:  c.Warning,
		success:  c.Success,
		dark:     t.Dark,
	}
}
