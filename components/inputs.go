package components

// inputs.go 保留早期发布的密码框 API，实现已经并到 input.go 的外壳里：
// 显隐切换、边框三态、说明与错误行都由 Input 负责，这里只做参数翻译，
// 避免同一个「密码框」在库里长两套。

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
// 用 Lock 图标做字段类型提示，但无障碍名仍是文字标签（图标不替代译文）。
//
// 调用前需 c.Key("input-password") 给予稳定身份。
func InputPassword(c *ui.Context, value *string, p InputPasswordProps) ui.Element {
	return Input(c, value, InputProps{
		Label:       orDefaultStr(p.Label, "Password"),
		Placeholder: p.Placeholder,
		Disabled:    p.Disabled,
		MaxLength:   p.MaxLength,
		Width:       p.Width,
		Icon:        lucide.Lock(),
		Reveal:      true,
		OnSubmit:    p.OnSubmit,
	})
}
