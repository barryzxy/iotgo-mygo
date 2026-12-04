package components

// toggles.go 是表单里的三个切换件。都从 ui 的 *Base 起（CheckboxBase、
// RadioBase、SwitchBase）：勾选、单选、开关的行为与无障碍语义（角色、
// Space 切换、Changed 汇报）由 MyGo 负责，这里只画指示器并按 token 取色。
// 选中态永远带形状（对勾 / 圆点 / 滑块位置），不只靠颜色，色盲用户也读得懂。

import (
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// ToggleProps 配置 Checkbox / Radio / Switch 的共同外观与回调。
type ToggleProps struct {
	// Size 是尺寸档，决定指示器与文字大小；零值 theme.SizeDefault。
	Size theme.Size
	// Disabled 禁止交互，整行降不透明度。
	Disabled bool
	// Hint 是标签下方的次要说明，可空。用 FormView 时说明与错误由它统一排，
	// 不必再填这里。
	Hint string
	// OnChange 在用户切换后调用：Checkbox / Switch 给切换后的值，
	// Radio 在本项被选中时给 true（单选没有「取消选中」这一步）。
	OnChange func(on bool)
}

// Checkbox 绘制一个带标签的勾选框，整行可点，点击切换 *checked。
//
// 与 ui.Checkbox 的区别是配色与尺寸全部来自 theme token，并且可选一行说明。
// 调用前需 c.Key 给予稳定身份（一组勾选框里给每个 c.Key(name)）。
func Checkbox(c *ui.Context, checked *bool, label string, p ToggleProps) ui.Element {
	if checked == nil {
		panic("components.Checkbox: checked must not be nil")
	}
	return drawChoice(c, ui.CheckboxBase(c, checked), label, *checked, false, p)
}

// Radio 绘制一个单选项：点击把 value 写进 *selected。
//
// 一组单选项请用 ui.RadioGroup(c, func(){ ... }) 包起来，那样整组只占一个
// Tab 停靠点、方向键可以互相切换；单独调用只失去这层键盘便利。
// 调用前需 c.Key 给予稳定身份。
func Radio[T comparable](c *ui.Context, selected *T, value T, label string, p ToggleProps) ui.Element {
	if selected == nil {
		panic("components.Radio: selected must not be nil")
	}
	return drawChoice(c, ui.RadioBase(c, selected, value), label, *selected == value, true, p)
}

// drawChoice 是勾选框与单选项的共同实现：一行 = 指示器 + 标签（+ 说明）。
// row 由调用方给出，因此 Changed / Hovered 查询的是 MyGo 那个有语义的元件。
func drawChoice(c *ui.Context, row ui.Element, label string, checked, radio bool, p ToggleProps) ui.Element {
	pal := theme.Palette(c)
	choiceRow(c, row, label, p)
	hover := !p.Disabled && row.Hovered()
	row.Children(func() {
		drawIndicator(c, pal, theme.Icon(c, p.Size), checked, radio, hover)
		drawToggleText(c, pal, label, p)
	})
	if row.Changed() && p.OnChange != nil {
		// 到这一步 checked 已是交互后的值：勾选框是新状态，
		// 单选则是「本项被选中」的 true。
		p.OnChange(checked)
	}
	return row
}

// Switch 绘制一个带标签的开关，整行可点，切换 *on 并用动画移动拇指。
//
// 轨道以图标档为基准：MD 档 u=16 时轨道 36×20、拇指 16，与原生 ui.Switch
// 一致，但跟随尺寸档与系统字号缩放。开关两端是「开 / 关」两个状态而非
// 一次动作，因此不需要额外的文字确认。
// 调用前需 c.Key 给予稳定身份。
func Switch(c *ui.Context, on *bool, label string, p ToggleProps) ui.Element {
	if on == nil {
		panic("components.Switch: on must not be nil")
	}
	pal := theme.Palette(c)
	row := ui.SwitchBase(c, on)
	choiceRow(c, row, label, p)
	row.Children(func() {
		drawSwitchTrack(c, pal, row, *on, !p.Disabled && row.Hovered(), p.Size)
		drawToggleText(c, pal, label, p)
	})
	if row.Changed() && p.OnChange != nil {
		p.OnChange(*on)
	}
	return row
}

// drawSwitchTrack 画开关的轨道与拇指。位移用 row 的动画值驱动：
// 状态挂在可聚焦的 row 上，拇指只是把它画出来，这样键盘（Space）切换
// 与鼠标点击走同一条动画。
func drawSwitchTrack(c *ui.Context, pal theme.Colors, row ui.Element, on, hover bool, size theme.Size) {
	u := theme.Icon(c, size)
	w, h := u*2.25, u*1.25
	pad := (h - u) / 2
	travel := w - u - 2*pad
	pos := row.AnimateTo("knob", onOff(on), theme.Anim(theme.MotionState))

	want := pal.Muted
	knob := pal.Surface
	if on {
		want, knob = pal.Primary, pal.PrimaryFg
	}
	if hover {
		want = contrastUp(want, pal.Foreground, .08)
	}
	track := ui.Box(c).Shrink(0).Size(w, h).Padding(pad).
		Radius(theme.Radius(c, theme.RadiusFull)).Clip()
	track.Background(track.AnimateColor("track", want, theme.Fade(theme.MotionState)))
	if !on {
		track.Border(theme.Edge(c), pal.Input)
	}
	track.Children(func() {
		ui.Box(c).Size(u, u).Radius(theme.Radius(c, theme.RadiusFull)).
			Background(knob).Translate(pos*travel, 0)
	})
}

// choiceRow 给三种切换件套上同一份行样式：整行可点、有指针、有最小行高，
// 禁用时降不透明度而不是只换个颜色。
func choiceRow(c *ui.Context, row ui.Element, label string, p ToggleProps) ui.Element {
	row.Label(label).Tooltip(label).
		MinHeight(theme.Height(c, theme.ShapeRow, p.Size)).
		Gap(theme.Space(c, 2)).AlignItems(ui.Center).
		Disabled(p.Disabled)
	if p.Disabled {
		row.Opacity(.5)
	} else {
		row.Cursor(ui.CursorPointer)
	}
	return row
}

// drawToggleText 画标签与可选的次要说明。标签不强制单行：表单列宽有限时
// 让长标签换行，比截断成「启用设备远程…」更好读。
func drawToggleText(c *ui.Context, pal theme.Colors, label string, p ToggleProps) {
	if label == "" && p.Hint == "" {
		return
	}
	ui.Column(c).Grow(1).MinWidth(0).Gap(theme.Space(c, 0.5)).AlignItems(ui.Start).Children(func() {
		if label != "" {
			ui.Text(c, label).FontSize(theme.FontSize(c, 1)).Grow(1).MinWidth(0)
		}
		if p.Hint != "" {
			ui.Text(c, p.Hint).FontSize(theme.FontSize(c, .85)).
				TextColor(pal.MutedForeground).Grow(1).MinWidth(0)
		}
	})
}

// onOff 把布尔变成动画目标值，避开 MyGo 内部那个 b2f。
func onOff(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
