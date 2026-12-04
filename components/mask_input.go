package components

import (
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// MaskInputOptions 配置带掩码的输入框。
type MaskInputOptions struct {
	// Mask 是格式模板：'9' 只收数字，'A' 只收字母，'*' 收字母或数字，
	// 其余字符（如 '-' '/' '(' ）作为固定分隔符自动填入、不可编辑。
	// 例："9999-99-99"、"(999) 999-9999"、"AA9999"。
	Mask string
	// Label 是无障碍名。
	Label string
	// Placeholder 空时用 Mask 生成的模板串（把槽位替换成占位符）作为提示。
	Placeholder string
	// Disabled 禁止输入。
	Disabled bool
	// Width 固定宽度；0 表示 Grow(1) 自适应。
	Width float32
	// OnSubmit 在按 Enter 时调用。
	OnSubmit func()
}

// MaskInput 是一个按掩码格式约束并自动排版的输入框。
//
// *value 保存格式化后的字符串（含分隔符）。每轮输入变更时用 unmask 取出用户实际
// 键入的槽位字符，再 applyMask 重新排版写回，分隔符无需用户手输。
// 掩码解析是纯函数（见 applyMask/unmask/maskPlaceholder），在该包内单测。
func MaskInput(c *ui.Context, value *string, o MaskInputOptions) ui.Element {
	if value == nil {
		panic("components.MaskInput: value must not be nil")
	}
	p := theme.Palette(c)
	label := orDefaultStr(o.Label, "Masked input")
	placeholder := o.Placeholder
	if placeholder == "" {
		placeholder = maskPlaceholder(o.Mask)
	}
	row := ui.Row(c).AlignItems(ui.Center).MinHeight(32).
		Radius(theme.Radius(c, theme.RadiusMd)).Border(1, p.Border).Background(p.Card)
	if o.Width > 0 {
		row.Width(o.Width)
	} else {
		row.Grow(1).MinWidth(0)
	}
	row.Children(func() {
		input := ui.TextInput(c, value).Label(label).Tooltip(label).
			Placeholder(placeholder).Grow(1).MinWidth(0).Padding(6, 8).
			Border(0, ui.Color{}).Background(ui.Color{})
		if o.Disabled {
			input.Disabled(true)
		}
		if input.Focused() {
			row.Border(1, p.Accent)
		}
		// 变更即重新排版：先剥离成用户实输入的槽位字符，再套回掩码。
		if input.Changed() && o.Mask != "" {
			*value = applyMask(o.Mask, unmask(o.Mask, *value))
		}
		if input.Submitted() && o.OnSubmit != nil {
			o.OnSubmit()
		}
	})
	return row
}

// slotKind 区分掩码里的槽位与固定字符。
func isSlot(ch rune) (digit, letter, any bool) {
	switch ch {
	case '9':
		return true, false, false
	case 'A':
		return false, true, false
	case '*':
		return true, true, false
	}
	return false, false, false
}

// slotAccepts 判断某个掩码槽位是否接受给定字符。
func slotAccepts(slot, ch rune) bool {
	digit, letter, _ := isSlot(slot)
	if digit && isDigitRune(ch) {
		return true
	}
	if letter && isLetterRune(ch) {
		return true
	}
	return false
}

// applyMask 把用户实际键入的字符（raw，不含分隔符）逐位填入 mask 的槽位，
// 自动写入固定分隔符，遇到 raw 耗尽即截断。多余字符被丢弃。
func applyMask(mask, raw string) string {
	var out []rune
	ri := 0
	runes := []rune(raw)
	for _, m := range []rune(mask) {
		if d, l, a := isSlot(m); d || l || a {
			if ri < len(runes) && slotAccepts(m, runes[ri]) {
				out = append(out, runes[ri])
				ri++
			} else {
				// 该位无合法字符可填，停止格式化（后续槽位留空由用户补）。
				break
			}
		} else {
			out = append(out, m)
		}
	}
	return string(out)
}

// unmask 从（可能已含分隔符的）字符串里只保留属于掩码槽位的字符。
func unmask(mask, value string) string {
	var out []rune
	mi := 0
	mrunes := []rune(mask)
	for _, v := range []rune(value) {
		// 跳过 mask 中到当前为止的固定字符，令 v 对齐到某个槽位。
		for mi < len(mrunes) {
			if d, l, a := isSlot(mrunes[mi]); d || l || a {
				break
			}
			mi++
		}
		if mi >= len(mrunes) {
			break
		}
		if slotAccepts(mrunes[mi], v) {
			out = append(out, v)
			mi++
		} else if v != mrunes[mi] {
			// 用户输入了非槽位、非分隔符的字符，忽略。
			continue
		}
	}
	return string(out)
}

// maskPlaceholder 用掩码模板生成占位提示：数字槽→"0"，字母槽→"A"，任意槽→"_"，
// 其余字符原样保留，整体读起来像 "0000-00-00"。
func maskPlaceholder(mask string) string {
	var out []rune
	for _, m := range []rune(mask) {
		switch {
		case m == '9':
			out = append(out, '0')
		case m == 'A':
			out = append(out, 'A')
		case m == '*':
			out = append(out, '_')
		default:
			out = append(out, m)
		}
	}
	return string(out)
}

func isDigitRune(r rune) bool { return r >= '0' && r <= '9' }

func isLetterRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}
