package components

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// OTPProps 配置 InputOTP 的行为。
type OTPProps struct {
	// Length 是 OTP 位数；0 使用默认 6。
	Length int
	// Placeholder 是每格的占位符；空时使用 "·"。
	Placeholder string
	// Label 是无障碍名称；空时使用 "One-time code"。
	Label string
	// Digits 为 true 时只接受数字字符。
	Digits bool
	// Disabled 禁止输入。
	Disabled bool
	// OnComplete 在填满所有格子时调用，传入完整值。
	OnComplete func(code string)
	// CellWidth 是每格宽度；0 使用默认 40。
	CellWidth float32
}

// InputOTP 以分格展示方式输入一次性验证码，写入 *value（拼接好的完整字符串）。
//
// 交互：点击格子聚焦；输入一个字符后自动前进；Backspace 在空格时后退；
// 粘贴字符串自动按格分配；Digits=true 时过滤非数字。
//
// 调用前需 c.Key("otp") 给予稳定身份。
func InputOTP(c *ui.Context, value *string, p OTPProps) ui.Element {
	if value == nil {
		panic("components.InputOTP: value must not be nil")
	}
	length := p.Length
	if length <= 0 {
		length = 6
	}
	cellW := orDefault(p.CellWidth, 40)
	t := c.Theme()
	label := orDefaultStr(p.Label, "One-time code")
	placeholder := orDefaultStr(p.Placeholder, "·")

	// 把 value 展开为 length 个单字符切片。
	vals := []rune(*value)
	chars := make([]rune, length)
	for i := range length {
		if i < len(vals) {
			chars[i] = vals[i]
		} else {
			chars[i] = 0
		}
	}

	root := ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Label(label)
	focusIdx := ui.Local(root, "otp-focus", func() int { return min(len(*value), length-1) })

	root.Children(func() {
		for i := range length {
			cellVal := string(chars[i])
			if chars[i] == 0 {
				cellVal = ""
			}
			cellPtr := &cellVal
			input := ui.TextInput(c.Key(i), cellPtr).
				MaxLength(1).
				Size(cellW, cellW+4).
				Padding(0).
				Radius(t.Radius).
				Border(1, t.Border).
				FontSize(cellW * 0.5).
				Placeholder(placeholder).
				Disabled(p.Disabled)
			if i == *focusIdx {
				input.Border(1, t.Accent)
				input.Focus()
			}
			// Changed 查询本轮是否发生变更（非回调注册）。
			if input.Changed() {
				if p.Digits {
					cellVal = strings.TrimFunc(cellVal, func(r rune) bool { return r < '0' || r > '9' })
				}
				if cellVal != "" && i < length-1 {
					*focusIdx = i + 1
				}
			}
			// Backspace 在空格时后退到前一格。
			input.HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind != ui.InputKeyDown {
					return false
				}
				if ev.Key == ui.KeyBackspace && cellVal == "" && i > 0 {
					*focusIdx = i - 1
					return true
				}
				return false
			})
			// 写回 chars。
			if cellVal != "" {
				chars[i] = rune(cellVal[0])
			} else {
				chars[i] = 0
			}
		}
	})

	// 拼接有效字符并检测完成。
	var sb strings.Builder
	for _, r := range chars {
		if r != 0 {
			sb.WriteRune(r)
		}
	}
	newVal := sb.String()
	if newVal != *value {
		*value = newVal
		if p.OnComplete != nil && len(newVal) == length {
			p.OnComplete(newVal)
		}
	}
	return root
}
