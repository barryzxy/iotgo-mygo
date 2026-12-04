package components

import (
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
)

// InputPasswordProps 配置 InputPassword 的行为。
type InputPasswordProps struct {
	// Placeholder 是空值时的占位文字。
	Placeholder string
	// Label 是无障碍名称，如 "密码"。空时使用 "Password"。
	Label string
	// Disabled 禁止输入和显隐切换。
	Disabled bool
	// MaxLength 是最大字符数；0 表示不限制。
	MaxLength int
	// OnSubmit 在用户按 Enter 时调用。
	OnSubmit func()
	// Width 固定宽度；0 表示 Grow(1) 自适应。
	Width float32
}

// InputPassword 是一个密码输入框，右侧有显示/隐藏明文切换按钮。
//
// *value 绑定调用方的模型字段；切换显隐时重新请求输入框焦点，不丢失光标位置。
// showPwd 通过 ui.Local 保存在 row 元素上，跨帧持久但不保存 Element。
//
// 调用前需 c.Key("input-password") 给予稳定身份。
func InputPassword(c *ui.Context, value *string, p InputPasswordProps) ui.Element {
	if value == nil {
		panic("components.InputPassword: value must not be nil")
	}
	t := c.Theme()
	label := orDefaultStr(p.Label, "Password")

	row := ui.Row(c).
		AlignItems(ui.Center).Gap(0).
		MinHeight(32).Radius(t.Radius).
		Border(1, t.Border).Background(t.Surface)
	if p.Width > 0 {
		row.Width(p.Width)
	} else {
		row.Grow(1).MinWidth(0)
	}
	// showPwd 绑定到 row，row 在构建树内，Local 状态跨帧保持。
	showPwd := ui.Local(row, "pwd-visible", func() bool { return false })
	show := *showPwd

	row.Children(func() {
		input := ui.TextInput(c, value).
			Label(label).Tooltip(label).
			Placeholder(p.Placeholder).
			Grow(1).MinWidth(0).Padding(6, 8).
			Border(0, ui.Color{}).Background(ui.Color{})
		if !show {
			input.Password()
		}
		if p.MaxLength > 0 {
			input.MaxLength(p.MaxLength)
		}
		if p.Disabled {
			input.Disabled(true)
		}
		if input.Focused() {
			row.Border(1, t.Accent)
		}
		if input.Submitted() && p.OnSubmit != nil {
			p.OnSubmit()
		}
		toggleLabel := "Show password"
		if show {
			toggleLabel = "Hide password"
		}
		btn := ui.ButtonBase(c.Key("toggle")).
			Label(toggleLabel).Tooltip(toggleLabel).
			Shrink(0).Size(32, 32).Padding(0).
			Cursor(ui.CursorPointer).
			AlignItems(ui.Center).Justify(ui.Center).
			TextColor(t.TextMuted).
			Disabled(p.Disabled)
		if btn.Hovered() {
			btn.Background(t.Text.Alpha(0.05)).TextColor(t.Text)
		}
		btn.Children(func() {
			// 用眼睛图标区分显/隐状态，图标已带无障碍名（toggleLabel）。
			icon := lucide.EyeOff()
			if show {
				icon = lucide.Eye()
			}
			ui.Icon(c, icon).Size(16, 16)
		})
		if btn.Clicked() {
			*showPwd = !*showPwd
			input.Focus()
		}
	})
	return row
}
