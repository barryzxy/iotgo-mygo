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

// install 是窗口根视图每帧的主题安装点：明暗先由 Base 定基调，再交给 theme.Apply
// 派生强调色、字号、圆角与滚动条。Apply 对同一份主题是空操作，每帧调用不额外分配。
// 音效开关也在这里同步——它是进程级的，但跟着主题一起看更直观。
func (a *App) install() {
	c := ui.Current()
	if a.mode != 0 {
		c.SetTheme(theme.Base(a.mode == 2))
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
	sound.SetEnabled(a.cues)
	sound.SetVolume(float64(clamp01(a.volume)))
	// Tester 读不到窗口主题，就把真装出去的那份记在 App 上：
	// 面板与安装点断了线，测试与状态栏都能立刻看出来。
	if got := c.Theme(); got != nil {
		a.applied, a.dark = style.Palette.Accent, got.Dark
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
func (a *App) themePage() {
	c := ui.Current()
	t := c.Theme()
	ui.Column().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		layout.PageHeader("主题", layout.PageHeaderOptions{
			Subtitle: "theme.Apply 装这一帧的主题，其余组件只读 token",
			Actions: func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(a.themeLabel()).Style(style.FontSize(t.Rem(0.82)))
			},
		}).Style(style.NoShrink(true))
		layout.ScrollArea(layout.ScrollAreaOptions{}, func() {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
func (a *App) controlPanel() {
	c := ui.Current()
	t := c.Theme()
	layout.Section("外观", func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("theme/mode")
			choice.Segments("明暗", modeLabels, &a.mode)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Start)).Children(func() {
				a.accentChip(-1)
				for i := range accents {
					a.accentChip(i)
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(6)), style.Align(style.Start)).Children(func() {
				c.Key("theme/font")
				choice.Segments("字号", fontLabels, &a.fontIdx)
				c.Key("theme/radius")
				choice.Segments("圆角", radiusLabels, &a.radiusIdx)
			})
			// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(6)), style.Align(style.Center)).Children(func() {
				c.Key("theme/thin")
				choice.Switch("细滚动条", &a.thin)
				c.Key("theme/cues")
				choice.Switch("组件音效", &a.cues)
				ui.Column().Style(style.Gap(0), style.Grow(1), style.MinWidth(0)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf("音量 %.0f%%", a.volume*100)).Style(style.FontSize(t.Rem(0.8)))
					c.Key("theme/volume")
					// TODO(mygo 1.0): ui.Slider takes a signal in 1.0, not a pointer: keep a.volume in a *ui.Signal and pass it
					ui.Slider(&a.volume, 0, 1).Style(style.Grow(1))
				})
			})
		})
	})
}

// accentChip 是一个可选的强调色；idx 传 -1 是「跟随系统」那一档，
// 它也画主题的当前主色，免得这一档只剩一个空圈。
func (a *App) accentChip(idx int) {
	c := ui.Current()
	t := c.Theme()
	name, color, picked := "系统", style.Palette.Accent, a.accent < 0
	if idx >= 0 {
		name, color, picked = accents[idx].name, accents[idx].color, a.accent == idx
	}
	border, bg := style.Palette.Border, style.Palette.Surface
	if picked {
		border, bg = style.Palette.Accent, style.Palette.Accent.Alpha(.12)
	}
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(2)), style.Radius(theme.Radius(theme.RadiusFull)), style.BorderWidth(1), style.BorderColor(border), style.Background(bg), style.Cursor(style.CursorPointer)).Label(name + " 强调色").Children(func() {
		ui.Box().Size(12, 12).Style(style.Radius(theme.Radius(theme.RadiusFull)), style.Background(color), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(name).Style(style.FontSize(t.Rem(0.85)), style.TextColor(style.Palette.Text), style.SingleLine(true))
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … }) (left as it is: the if has an init, an else, or leaves the function)
	if el.Clicked() {
		if picked {
			return // 再点一次不改变选择，避免误触后无处可退。
		}
		a.accent = idx
		sound.Play(sound.Select)
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	}
}

// palettePanel 把 theme.Palette 的语义色铺成一条：名字与十六进制色值都写出来，
// 不单靠颜色传达含义。
func (a *App) palettePanel() {
	c := ui.Current()
	t := c.Theme()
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
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
					// TODO(mygo 1.0): .Height(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(s.color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(style.Height(t.Space(8)), style.Width(style.Fill), style.Radius(t.Radius), style.Background(s.color), style.BorderWidth(1), style.BorderColor(style.Palette.
						Border)).
						Label(s.name + " " + hexOf(s.color))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(s.name).Style(style.FontSize(t.Rem(0.8)), style.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	t := c.Theme()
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
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
			for _, r := range roles {
				st := theme.Style(r.role)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(1), 0)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Width(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(r.name).Style(style.Font(theme.MonoFont()), style.FontSize(t.Rem(0.78)), style.Width(t.Space(20)), style.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(st.Size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Font(st.Font) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Font(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("永初 Aa 1234").Style(style.FontSize(st.Size), style.Font(st.Font), style.TextColor(style.Palette.
						Text), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	t := c.Theme()
	layout.Section("活组件样例", func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Start)).Children(func() {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("theme/field")
				input.TextField("设备名称", &a.holdName, input.TextFieldOptions{
					Help: "跟着主题走：边框、聚焦环与提示文字",
				}).Style(style.Grow(1), style.MinWidth(0))
				display.Stat("采集点", 128).Style(style.NoShrink(true))
				display.StatCard("在线率", 92.5, 3.4).Style(style.NoShrink(true))
			})
			c.Key("theme/spark")
			chart.Sparkline("近十次采样",
				[]float64{38, 44, 51, 47, 58, 66, 61, 72, 69, 78}, chart.SparklineOptions{}).
				Style(style.Width(style.Fill))
		})
	})
}
