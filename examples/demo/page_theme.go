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
	"github.com/egoist/mygo/ui"
)

// accents 是强调色预设。取的是分类色板里那几个色相，明暗两种底上都站得住；
// 「跟随系统」单列（a.accent = -1），不塞进数组，免得把 nil 混进颜色表。
var accents = []struct {
	name  string
	color ui.Color
}{
	{"蓝", ui.RGB(59, 130, 246)},
	{"绿", ui.RGB(34, 197, 94)},
	{"琥珀", ui.RGB(245, 158, 11)},
	{"红", ui.RGB(239, 68, 68)},
	{"紫", ui.RGB(139, 92, 246)},
	{"青", ui.RGB(20, 184, 166)},
	{"粉", ui.RGB(236, 72, 153)},
	{"靛", ui.RGB(99, 102, 241)},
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
func (a *App) install(c *ui.Context) {
	if a.mode != 0 {
		c.SetTheme(theme.Base(a.mode == 2))
	}
	var accent *ui.Color
	if a.accent >= 0 && a.accent < len(accents) {
		accent = &accents[a.accent].color
	}
	theme.Apply(c, theme.Options{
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
func (a *App) themePage(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Grow(1).MinHeight(0).Children(func() {
		layout.PageHeader(c, "主题", layout.PageHeaderOptions{
			Subtitle: "theme.Apply 装这一帧的主题，其余组件只读 token",
			Actions: func() {
				kit.Muted(c, a.themeLabel()).FontSize(t.Rem(0.82))
			},
		}).Shrink(0)
		layout.ScrollArea(c, layout.ScrollAreaOptions{}, func() {
			ui.Column(c).FillWidth().Gap(t.Space(3)).Children(func() {
				a.controlPanel(c)
				a.palettePanel(c)
				a.typePanel(c)
				a.previewPanel(c)
			})
		}).Grow(1).MinHeight(0)
	})
}

// controlPanel 是明暗、强调色、字号、圆角、滚动条与音效。
func (a *App) controlPanel(c *ui.Context) {
	t := c.Theme()
	layout.Section(c, "外观", func() {
		ui.Column(c).FillWidth().Gap(t.Space(3)).Children(func() {
			c.Key("theme/mode")
			choice.Segments(c, "明暗", modeLabels, &a.mode)
			ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Start).Children(func() {
				a.accentChip(c, -1)
				for i := range accents {
					a.accentChip(c, i)
				}
			})
			ui.Row(c).FillWidth().Gap(t.Space(6)).AlignItems(ui.Start).Children(func() {
				c.Key("theme/font")
				choice.Segments(c, "字号", fontLabels, &a.fontIdx)
				c.Key("theme/radius")
				choice.Segments(c, "圆角", radiusLabels, &a.radiusIdx)
			})
			ui.Row(c).FillWidth().Gap(t.Space(6)).AlignItems(ui.Center).Children(func() {
				c.Key("theme/thin")
				choice.Toggle(c, "细滚动条", &a.thin)
				c.Key("theme/cues")
				choice.Toggle(c, "组件音效", &a.cues)
				ui.Column(c).Gap(0).Grow(1).MinWidth(0).Children(func() {
					kit.Muted(c, fmt.Sprintf("音量 %.0f%%", a.volume*100)).FontSize(t.Rem(0.8))
					c.Key("theme/volume")
					ui.Slider(c, &a.volume, 0, 1).Grow(1)
				})
			})
		})
	})
}

// accentChip 是一个可选的强调色；idx 传 -1 是「跟随系统」那一档，
// 它也画主题的当前主色，免得这一档只剩一个空圈。
func (a *App) accentChip(c *ui.Context, idx int) {
	t := c.Theme()
	name, color, picked := "系统", t.Accent, a.accent < 0
	if idx >= 0 {
		name, color, picked = accents[idx].name, accents[idx].color, a.accent == idx
	}
	border, bg := t.Border, t.Surface
	if picked {
		border, bg = t.Accent, t.Accent.Alpha(.12)
	}
	el := ui.Row(c).Gap(t.Space(1.5)).AlignItems(ui.Center).Padding(t.Space(1), t.Space(2)).
		Radius(theme.Radius(c, theme.RadiusFull)).Border(1, border).Background(bg).
		Cursor(ui.CursorPointer).Label(name + " 强调色").Children(func() {
		ui.Box(c).Size(12, 12).Radius(theme.Radius(c, theme.RadiusFull)).
			Background(color).Border(1, t.Border)
		ui.Text(c, name).FontSize(t.Rem(0.85)).TextColor(t.Text).SingleLine()
	})
	if el.Clicked() {
		if picked {
			return // 再点一次不改变选择，避免误触后无处可退。
		}
		a.accent = idx
		sound.Play(sound.Select)
		c.Invalidate()
	}
}

// palettePanel 把 theme.Palette 的语义色铺成一条：名字与十六进制色值都写出来，
// 不单靠颜色传达含义。
func (a *App) palettePanel(c *ui.Context) {
	t := c.Theme()
	p := theme.Palette(c)
	swatches := []swatch{
		{"Background", p.Background}, {"Surface", p.Surface}, {"Card", p.Card},
		{"Popover", p.Popover}, {"Muted", p.Muted}, {"Input", p.Input},
		{"Border", p.Border}, {"BorderStrong", p.BorderStrong},
		{"Primary", p.Primary}, {"Secondary", p.Secondary}, {"Accent", p.Accent},
		{"Success", p.Success}, {"Warning", p.Warning}, {"Danger", p.Danger},
		{"Info", p.Info}, {"Ring", p.Ring}, {"Selection", p.Selection},
		{"Inverse", p.Inverse}, {"Link", p.Link}, {"Scrollbar", p.Scrollbar},
	}
	layout.Section(c, "语义色板 theme.Palette", func() {
		items := make([]func(), len(swatches))
		for i, s := range swatches {
			s := s
			items[i] = func() {
				ui.Column(c).FillWidth().Gap(t.Space(1)).Children(func() {
					ui.Box(c).Height(t.Space(8)).FillWidth().Radius(t.Radius).
						Background(s.color).Border(1, t.Border).
						Label(s.name + " " + hexOf(s.color))
					ui.Text(c, s.name).FontSize(t.Rem(0.8)).SingleLine()
					kit.Muted(c, hexOf(s.color)).Font(theme.MonoFont()).FontSize(t.Rem(0.72)).SingleLine()
				})
			}
		}
		layout.AutoGrid(c, 116, items)
	})
}

// swatch 是一块语义色：名字是在 Colors 里的字段名，方便直接回去查。
type swatch struct {
	name  string
	color ui.Color
}

// hexOf 给色值一个可读的十六进制，方便对照设计稿。
func hexOf(col ui.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", col.R, col.G, col.B)
}

// typePanel 列出字阶角色：theme.Style 给出的字号、行高、字重与字体。
func (a *App) typePanel(c *ui.Context) {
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
	layout.Section(c, "字阶 theme.Style", func() {
		ui.Column(c).FillWidth().Gap(t.Space(1)).Children(func() {
			for _, r := range roles {
				st := theme.Style(c, r.role)
				ui.Row(c).FillWidth().Gap(t.Space(3)).AlignItems(ui.Center).
					Padding(t.Space(1), 0).Children(func() {
					kit.Muted(c, r.name).Font(theme.MonoFont()).FontSize(t.Rem(0.78)).
						Width(t.Space(20)).Shrink(0)
					ui.Text(c, "永初 Aa 1234").FontSize(st.Size).Font(st.Font).
						TextColor(t.Text).Grow(1).MinWidth(0).SingleLine()
					kit.Muted(c, fmt.Sprintf("%.1f/%.1f · %d", st.Size, st.Line, st.Weight)).
						Font(theme.MonoFont()).FontSize(t.Rem(0.75)).Shrink(0)
				})
			}
		})
	})
}

// previewPanel 是一小块活组件：按钮、角标、输入、进度与图表各来一样，
// 主题改动是否真的穿到组件，看这里比看色板直接。
func (a *App) previewPanel(c *ui.Context) {
	t := c.Theme()
	layout.Section(c, "活组件样例", func() {
		ui.Column(c).FillWidth().Gap(t.Space(3)).Children(func() {
			ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
				button.Solid(c, "主要")
				button.Outline(c, "次要")
				button.Soft(c, "柔和")
				button.Ghost(c, "无边")
				button.Destructive(c, "危险")
				display.Badge(c, "运行", display.BadgeOptions{Variant: display.BadgeSuccess})
				display.Badge(c, "告警", display.BadgeOptions{Variant: display.BadgeWarning})
				display.Badge(c, "故障", display.BadgeOptions{Variant: display.BadgeDanger})
			})
			ui.Row(c).FillWidth().Gap(t.Space(3)).AlignItems(ui.Start).Children(func() {
				c.Key("theme/field")
				input.TextField(c, "设备名称", &a.holdName, input.TextFieldOptions{
					Help: "跟着主题走：边框、聚焦环与提示文字",
				}).Grow(1).MinWidth(0)
				display.Stat(c, "采集点", 128).Shrink(0)
				display.StatCard(c, "在线率", 92.5, 3.4).Shrink(0)
			})
			c.Key("theme/spark")
			chart.Sparkline(c, "近十次采样",
				[]float64{38, 44, 51, 47, 58, 66, 61, 72, 69, 78}, chart.SparklineOptions{}).
				FillWidth()
		})
	})
}
