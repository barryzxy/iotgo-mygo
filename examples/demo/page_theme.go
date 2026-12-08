package main

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/chart"
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// accents 是强调色预设。取的是分类色板里那几个色相，明暗两种底上都站得住；
// 「跟随系统」单列（a.accent = -1），不塞进数组，免得把 nil 混进颜色表。
var accents = []struct {
	name  string
	color style.Color
}{
	{"蓝", style.RGB(59, 130, 246)},
	{"绿", style.RGB(34, 197, 94)},
	{"琥珀", style.RGB(245, 158, 11)},
	{"红", style.RGB(239, 68, 68)},
	{"紫", style.RGB(139, 92, 246)},
	{"青", style.RGB(20, 184, 166)},
	{"粉", style.RGB(236, 72, 153)},
	{"靛", style.RGB(99, 102, 241)},
}

// modeLabels / fontLabels / radiusLabels 是三档选择器的文字，下标即 App 里的取值。
var (
	modeLabels   = []string{"跟随系统", "浅色", "深色"}
	fontSizes    = []float32{0, 13, 15, 17}
	fontLabels   = []string{"系统", "13", "15", "17"}
	radiusValues = []float32{0, 2, 6, 12}
	radiusLabels = []string{"系统", "方", "常规", "圆润"}
)

// install 是窗口的主题安装点：明暗先由 Base 定基调，再交给 theme.Apply 派生强调色、
// 字号、圆角与滚动条。音效开关也在这里同步——它是进程级的，但跟着主题一起看更直观。
//
// 它开窗时跑一次，之后每次主区重画前再跑一次：字号与圆角是装进窗口的那份主题里
// 的，档位变了必须重装，重画出来的 token 才是新的。明暗只在档位真的换人时装——
// theme.Base 每次返回一份新主题，每轮都装会让主题信号一直变，读它的绑定跟着白跑。
func (a *App) install() {
	c := ui.Current()
	if a.mode != a.themeMode {
		a.themeMode = a.mode
		if a.mode == 0 {
			c.SetTheme(nil) // 交回窗口：跟随系统明暗
		} else {
			c.SetTheme(theme.Base(a.mode == 2))
		}
	}
	var accent *style.Color
	if a.accent >= 0 && a.accent < len(accents) {
		accent = &accents[a.accent].color
	}
	theme.Apply(theme.Options{
		Accent:         accent,
		FontSize:       fontSizes[min(a.fontIdx, len(fontSizes)-1)],
		Radius:         radiusValues[min(a.radiusIdx, len(radiusValues)-1)],
		ThinScrollbars: a.thin,
	})
	// 音效开关是进程级的：值没变就别再调一遍。SetEnabled 每次都写一条 debug 事件，
	// 主区每重画一轮就把状态栏里刚点出来的那条组件事件顶掉，状态栏就没法看了。
	if sound.Enabled() != a.cues {
		sound.SetEnabled(a.cues)
	}
	sound.SetVolume(clamp01(a.volume.Peek()))
	// Tester 读不到窗口主题，就把真装出去的那份记在 App 上：
	// 面板与安装点断了线，测试与状态栏都能立刻看出来。
	//
	// 读的是 Theme.Accent 而不是 style.Palette.Accent：Palette 里的颜色是主题
	// 令牌（一个下标），到绘制才解析成 RGB，拿它跟预设色比对永远不等。
	if got := ui.Untrack(c.Theme); got != nil {
		a.applied, a.dark = got.Accent, got.Dark
	}
}

// clamp01 兜住滑杆可能给出的越界值，音量只认 0 到 1。
func clamp01(v float64) float64 {
	return min(max(v, 0), 1)
}

// themeLabel 是状态栏上的一行当前主题摘要，改一处就能看到生效。
func (a *App) themeLabel() string {
	accent := "系统主色"
	if a.accent >= 0 && a.accent < len(accents) {
		accent = accents[a.accent].name
	}
	out := []string{
		modeLabels[min(a.mode, len(modeLabels)-1)],
		accent,
		"字号 " + fontLabels[min(a.fontIdx, len(fontLabels)-1)],
		"圆角 " + radiusLabels[min(a.radiusIdx, len(radiusLabels)-1)],
	}
	if a.thin {
		out = append(out, "细滚动条")
	}
	if a.cues {
		out = append(out, "音效")
	}
	return strings.Join(out, " · ")
}

// themePage 是主题页：上半是可调的开关，下半是随主题变的样例，
// 改一下就能看清 token 到底流到了哪些组件里。
//
// 整页都在主区的 DynamicOn 里，档位一换就整车重画：字号、圆角、间距都是建件时
// 定下的常量，主题改了不重建，样例就还是旧尺寸。
func (a *App) themePage() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		layout.PageHeader("主题", layout.PageHeaderOptions{
			Subtitle: "theme.Apply 装这一帧的主题，其余组件只读 token",
			Actions: func() {
				kit.Muted(a.themeLabel()).Style(style.FontSize(t.Rem(0.82)))
			},
		}).Style(style.NoShrink(true))
		layout.ScrollArea(layout.ScrollAreaOptions{}, func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Children(func() {
				a.controlPanel()
				a.palettePanel()
				a.typePanel()
				a.previewPanel()
			})
		}).Style(style.Grow(1), style.MinHeight(0))
	})
}

// controlPanel 是明暗、强调色、字号、圆角、滚动条与音效。
//
// 每一样挂两条路：指针给库件双向绑定，OnChange 把「用户改了」记到 rev 上。音效
// 与音量例外——它们只影响进程级的声音，当场落地就行，不必让整页重画。
func (a *App) controlPanel() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	layout.Section("外观", func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Children(func() {
			// 这五件都绑指针，改动先落在件自己的信号上：重画必须约到下一轮，
			// 否则写回宿主的 watch 会被整块的 DynamicOn 一起拆掉（见 bumpLater）。
			choice.Segments("明暗", modeLabels, &a.mode).Key("theme/mode").OnChange(a.bumpLater)
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Start)).Children(func() {
				a.accentChip(-1)
				for i := range accents {
					a.accentChip(i)
				}
			})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(6)), style.Align(style.Start)).Children(func() {
				choice.Segments("字号", fontLabels, &a.fontIdx).Key("theme/font").OnChange(a.bumpLater)
				choice.Segments("圆角", radiusLabels, &a.radiusIdx).Key("theme/radius").OnChange(a.bumpLater)
			})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(6)), style.Align(style.Center)).Children(func() {
				choice.Switch("细滚动条", &a.thin).Key("theme/thin").OnChange(a.bumpLater)
				// 音效开关也走 bumpLater：install 每轮都按 a.cues 同步进程音效，
				// 这里读的 a.cues 要等写回落地才是新值。
				choice.Switch("组件音效", &a.cues).Key("theme/cues").OnChange(a.bumpLater)
				ui.Column().Style(style.Gap(0), style.Grow(1), style.MinWidth(0)).Children(func() {
					// 音量文字直接读信号：滑杆是拖出来的，跟着 rev 重画整页会把拖动
					// 中的那个滑杆一起换掉，手一松就再也接不上。
					kit.Muted(func() string { return fmt.Sprintf("音量 %.0f%%", a.volume.Get()*100) }).
						Style(style.FontSize(t.Rem(0.8)))
					ui.Slider(a.volume, 0, 1).Style(style.Grow(1)).Key("theme/volume")
				})
			})
		})
	})
}

// accentChip 是一个可选的强调色；idx 传 -1 是「跟随系统」那一档，
// 它也画主题的当前主色，免得这一档只剩一个空圈。
//
// 选中态是 App 里的一个下标，所以点完要把 rev 推上去：chip 自己不会跟着变，
// 主区按新强调色重画一遍，亮起来的那一圈才是真的。
func (a *App) accentChip(idx int) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	name, color, picked := "系统", style.Palette.Accent, a.accent < 0
	if idx >= 0 {
		name, color, picked = accents[idx].name, accents[idx].color, a.accent == idx
	}
	border, bg := style.Palette.Border, style.Palette.Surface
	if picked {
		border, bg = style.Palette.Accent, style.Palette.Accent.Alpha(.12)
	}
	el := ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(2)), style.Radius(theme.Radius(theme.RadiusFull)), style.BorderWidth(1), style.BorderColor(border), style.Background(bg), style.Cursor(style.CursorPointer)).Label(name + " 强调色").Children(func() {
		ui.Box().Style(style.Width(12), style.Height(12)).Style(style.Radius(theme.Radius(theme.RadiusFull)), style.Background(color), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border))
		ui.Text(name).Style(style.FontSize(t.Rem(0.85)), style.TextColor(style.Palette.Text), style.SingleLine(true))
	})
	el.OnClick(func() {
		if picked {
			return // 再点一次不改变选择，避免误触后无处可退。
		}
		a.accent = idx
		sound.Play(sound.Select)
		a.bump()
	})
}

// palettePanel 把 theme.Palette 的语义色铺成一条：名字与十六进制色值都写出来，
// 不单靠颜色传达含义。
func (a *App) palettePanel() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	p := theme.Palette()
	swatches := []swatch{
		{"Background", p.Background}, {"Surface", p.Surface}, {"Card", p.Card},
		{"Popover", p.Popover}, {"Muted", p.Muted}, {"Input", p.Input},
		{"Border", p.Border}, {"BorderStrong", p.BorderStrong},
		{"Primary", p.Primary}, {"Secondary", p.Secondary}, {"Accent", p.Accent},
		{"Success", p.Success}, {"Warning", p.Warning}, {"Danger", p.Danger},
		{"Info", p.Info}, {"Ring", p.Ring}, {"Selection", p.Selection},
		{"Inverse", p.Inverse}, {"Link", p.Link}, {"Scrollbar", p.Scrollbar},
	}
	layout.Section("语义色板 theme.Palette", func() {
		items := make([]func(), len(swatches))
		for i, s := range swatches {
			s := s
			items[i] = func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
					ui.Box().Style(style.Height(t.Space(8)), style.Width(style.Fill), style.Radius(t.Radius), style.Background(s.color), style.BorderWidth(1), style.BorderColor(style.Palette.
						Border)).
						Label(s.name + " " + hexOf(s.color))
					ui.Text(s.name).Style(style.FontSize(t.Rem(0.8)), style.SingleLine(true))
					kit.Muted(hexOf(s.color)).Style(style.Font(theme.MonoFont()), style.FontSize(t.Rem(0.72)), style.SingleLine(true))
				})
			}
		}
		layout.AutoGrid(116, items)
	})
}

// swatch 是一块语义色：名字是在 Colors 里的字段名，方便直接回去查。
type swatch struct {
	name  string
	color style.Color
}

// hexOf 给色值一个可读的十六进制，方便对照设计稿。
func hexOf(col style.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", col.R, col.G, col.B)
}

// typePanel 列出字阶角色：theme.Style 给出的字号、行高、字重与字体。
func (a *App) typePanel() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	roles := []struct {
		role theme.Role
		name string
	}{
		{theme.RoleXS, "RoleXS"}, {theme.RoleSM, "RoleSM"}, {theme.RoleBody, "RoleBody"},
		{theme.RoleLG, "RoleLG"}, {theme.RoleXL, "RoleXL"}, {theme.RoleH4, "RoleH4"},
		{theme.RoleH2, "RoleH2"}, {theme.RoleCode, "RoleCode"}, {theme.RoleLabel, "RoleLabel"},
		{theme.RoleHelp, "RoleHelp"},
	}
	layout.Section("字阶 theme.Style", func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
			for _, r := range roles {
				st := theme.Style(r.role)
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(1), 0)).Children(func() {
					kit.Muted(r.name).Style(style.Font(theme.MonoFont()), style.FontSize(t.Rem(0.78)), style.Width(t.Space(20)), style.NoShrink(true))
					ui.Text("永初 Aa 1234").Style(style.FontSize(st.Size), style.Font(st.Font), style.TextColor(style.Palette.
						Text), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					kit.Muted(fmt.Sprintf("%.1f/%.1f · %d", st.Size, st.Line, st.Weight)).
						Style(style.Font(theme.MonoFont()), style.FontSize(t.Rem(0.75)), style.NoShrink(true))
				})
			}
		})
	})
}

// previewPanel 是一小块活组件：按钮、角标、输入、进度与图表各来一样，
// 主题改动是否真的穿到组件，看这里比看色板直接。
func (a *App) previewPanel() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	layout.Section("活组件样例", func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				button.Solid("主要")
				button.Outline("次要")
				button.Soft("柔和")
				button.Ghost("无边")
				button.Destructive("危险")
				display.Badge("运行", display.BadgeOptions{Variant: display.BadgeSuccess})
				display.Badge("告警", display.BadgeOptions{Variant: display.BadgeWarning})
				display.Badge("故障", display.BadgeOptions{Variant: display.BadgeDanger})
			})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Start)).Children(func() {
				input.TextField("设备名称", &a.holdName, input.TextFieldOptions{
					Help: "跟着主题走：边框、聚焦环与提示文字",
				}).Style(style.Grow(1), style.MinWidth(0)).Key("theme/field")
				// Stat 的读数收一个函数：数跟着信号走时不必重画整块，示例给个常量。
				display.Stat("采集点", func() float64 { return 128 }).Style(style.NoShrink(true))
				display.StatCard("在线率", func() float64 { return 92.5 }, 3.4).Style(style.NoShrink(true))
			})
			chart.Sparkline("近十次采样",
				[]float64{38, 44, 51, 47, 58, 66, 61, 72, 69, 78}, chart.SparklineOptions{}).
				Style(style.Width(style.Fill)).Key("theme/spark")
		})
	})
}
